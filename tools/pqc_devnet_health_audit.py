#!/usr/bin/env python3
"""Read-only live EL/CL checks; cached CL sync flags alone cannot qualify health."""
import argparse
import concurrent.futures
import json
from pathlib import Path
import time
import urllib.request


def read_json(url, payload=None):
    request = urllib.request.Request(url, data=json.dumps(payload).encode() if payload else None,
                                     headers={'Content-Type': 'application/json'})
    with urllib.request.urlopen(request, timeout=10) as response:
        return json.load(response)


def sample(rpcs, cls, read=read_json, now=None):
    now = int(time.time()) if now is None else now
    result = {'time': now, 'execution': [], 'consensus': [], 'errors': []}

    def execution(url):
        response = read(url, {'jsonrpc': '2.0', 'id': 1, 'method': 'eth_getBlockByNumber', 'params': ['latest', False]})
        if response.get('error') or not response.get('result'):
            raise ValueError('EL returned no latest header: ' + str(response.get('error')))
        block = response['result']
        timestamp = int(block['timestamp'], 16)
        if not -12 <= now - timestamp <= 60:
            raise ValueError('EL latest header is stale or in the future')
        return {'url': url, 'number': int(block['number'], 16), 'hash': block['hash'], 'timestamp': timestamp}

    def consensus(url):
        sync = read(url + '/eth/v1/node/syncing')['data']
        if any(sync[key] for key in ('is_syncing', 'is_optimistic', 'el_offline')):
            raise ValueError('CL is syncing, optimistic or execution-offline')
        finalized = read(url + '/eth/v1/beacon/states/head/finality_checkpoints')['data']['finalized']
        return {'url': url, 'head_slot': int(sync['head_slot']), 'finalized': finalized}

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        work = [(kind, url, pool.submit(fn, url)) for kind, urls, fn in (
            ('execution', rpcs, execution), ('consensus', cls, consensus)) for url in urls]
        for kind, url, future in work:
            try:
                result[kind].append(future.result())
            except Exception as error:
                result['errors'].append({'kind': kind, 'url': url, 'error': str(error)})
    for kind, key in (('execution', 'number'), ('consensus', 'head_slot')):
        values = [row[key] for row in result[kind]]
        if values and max(values) - min(values) > 2:
            result['errors'].append({'kind': kind, 'error': 'peer heads differ by more than two'})
    # Compare roots at the same checkpoint epoch; adjacent epochs can be read
    # during a normal checkpoint update, so record rather than conflate them.
    roots = {}
    for row in result['consensus']:
        checkpoint = row['finalized']
        roots.setdefault(checkpoint['epoch'], set()).add(checkpoint['root'])
    if any(len(value) != 1 for value in roots.values()):
        result['errors'].append({'kind': 'consensus', 'error': 'conflicting finalized roots at the same epoch'})
    result['healthy'] = not result['errors'] and len(result['execution']) == len(rpcs) and len(result['consensus']) == len(cls)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rpc', action='append', required=True)
    parser.add_argument('--cl', action='append', required=True)
    parser.add_argument('--samples', type=int, default=12)
    parser.add_argument('--interval', type=float, default=10)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if args.samples < 2 or args.interval <= 0:
        parser.error('at least two samples and a positive interval are required')
    observations = []
    for index in range(args.samples):
        observation = sample(args.rpc, args.cl)
        observations.append(observation)
        args.output.write_text(json.dumps({'samples': observations}, indent=2) + '\n')
        print(json.dumps({'sample': index, 'healthy': observation['healthy'], 'errors': observation['errors']}), flush=True)
        if index + 1 < args.samples:
            time.sleep(args.interval)
    def minimum(row, kind, value):
        return min(value(v) for v in row[kind]) if row[kind] else -1
    first, last = observations[0], observations[-1]
    progress = {
        'execution_advanced': minimum(last, 'execution', lambda v: v['number']) > minimum(first, 'execution', lambda v: v['number']),
        'finality_advanced': minimum(last, 'consensus', lambda v: int(v['finalized']['epoch'])) > minimum(first, 'consensus', lambda v: int(v['finalized']['epoch']))}
    accepted = all(v['healthy'] for v in observations) and all(progress.values())
    args.output.write_text(json.dumps({'accepted': accepted, **progress, 'samples': observations}, indent=2) + '\n')
    if not accepted:
        raise SystemExit(1)


if __name__ == '__main__':
    main()

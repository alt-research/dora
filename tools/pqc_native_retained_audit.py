#!/usr/bin/env python3
"""Reverify every retained canonical aggregate and two attacks with the real SDK.

Run in the qualified EL Python venv after pqc_display_audit.py. Docker inherits
the explicitly selected daemon. Workers have no network or mounted volumes;
only public proof bytes and claims are provided. No signing/proving action runs.
"""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import subprocess
import time
import urllib.request

from eth_hash.auto import keccak

SDK = '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b'


def read(base, path):
    with urllib.request.urlopen(base + path, timeout=25) as response:
        value = response.read((1 << 20) + 1)
    if len(value) > 1 << 20:
        raise ValueError('public material exceeds profile bound')
    return value


def verify(image, proof, claims, expected):
    job = {'Version': 2, 'Action': 'verify', 'Proof': base64.b64encode(proof).decode(),
           'Claims': [{'Key': list(key), 'Message': list(message)} for message, key in claims]}
    run = subprocess.run(['docker', 'run', '--rm', '-i', '--network', 'none',
                          '--memory=768m', '--cpus=2', '--pids-limit=256',
                          '--entrypoint', 'pq8288-worker', image, '--serve-one'],
                         input=json.dumps(job), text=True, capture_output=True, timeout=120)
    if run.returncode or len(run.stdout) > 2 << 20:
        raise ValueError('native worker failed locally; no invalidity verdict is inferred')
    value = json.loads(run.stdout)
    if value.get('Version') != 2 or value.get('LeanVMRevision') != SDK or value.get('Status') != expected:
        raise ValueError('native SDK result or identity differs: ' + str(value.get('Status')))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--dora', required=True)
    parser.add_argument('--evidence', type=Path, required=True)
    parser.add_argument('--image', required=True)
    parser.add_argument('--worker-sha256', required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    if not args.image.startswith('sha256:'):
        raise ValueError('use an immutable image identity')
    checksum = subprocess.check_output(['docker', 'run', '--rm', '--network', 'none',
        '--memory=128m', '--entrypoint', 'sha256sum', args.image, '/usr/local/bin/pq8288-worker'], text=True).split()[0]
    if checksum != args.worker_sha256:
        raise ValueError('actual worker bytes do not match the qualified receipt')
    evidence = json.loads(args.evidence.read_text())
    if not evidence['claims_header_wire_and_downloads_checked'] or evidence['dora'] != args.dora:
        raise ValueError('independent public material audit must pass first')
    rows = []
    seen = set()
    for row in evidence['rows']:
        if row['payload_canonical'] != 'canonical' or row['material'] != 'aggregate' or row['execution_hash'] in seen:
            continue
        seen.add(row['execution_hash'])
        path = '/slot/' + row['root'] + '/pqc'
        current = json.loads(read(args.dora, path + '?format=json'))
        if current['execution_hash'] != row['execution_hash'] or current['payload_canonical'] != 'canonical':
            raise ValueError('retained canonical mapping changed during audit')
        proof = read(args.dora, path + '/proof')
        if len(proof) != row['proof_bytes'] or '0x' + keccak(proof).hex() != row['proof_hash']:
            raise ValueError('proof differs from independently bound material')
        claims = sorted((bytes.fromhex(c['message'][2:]), bytes.fromhex(c['key'][2:]))
                        for c in current['aggregation']['claims'])
        if len(claims) != row['claims'] or not claims:
            raise ValueError('native statement differs from independently derived claims')
        verify(args.image, proof, claims, 'valid')
        verify(args.image, bytes([proof[0] ^ 1]) + proof[1:], claims, 'invalid')
        changed = [(bytes([claims[0][0][0] ^ 1]) + claims[0][0][1:], claims[0][1])] + claims[1:]
        verify(args.image, proof, changed, 'invalid')
        rows.append({'slot': row['slot'], 'root': row['root'], 'execution_hash': row['execution_hash'],
                     'proof_sha256': hashlib.sha256(proof).hexdigest(), 'claims': len(claims),
                     'native_status': 'valid', 'corrupt_proof': 'invalid', 'changed_claim': 'invalid'})
        print(json.dumps({'verified_aggregates': len(rows), 'slot': row['slot']}), flush=True)
    if len(rows) != evidence['canonical_aggregate_blocks']:
        raise ValueError('native audit did not cover every canonical aggregate')
    report = {'time': int(time.time()), 'dora': args.dora, 'image': args.image,
              'worker_sha256': checksum, 'sdk_revision': SDK, 'aggregate_blocks': len(rows),
              'native_valid_cases': len(rows), 'negative_controls': 2 * len(rows),
              'signing_or_proving_jobs': 0, 'rows': rows}
    args.output.write_text(json.dumps(report, indent=2) + '\n')
    print(json.dumps({k: v for k, v in report.items() if k != 'rows'}))


if __name__ == '__main__':
    main()

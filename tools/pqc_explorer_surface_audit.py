#!/usr/bin/env python3
"""Read-only inventory of every registered public explorer GET surface.

Keep HTTP success, JSON validity, displayed data and normative qualification
separate. Public HTML responses are retained locally for independent review.
This does not sign, submit transactions, refresh clients or change node state.
"""
import argparse
import concurrent.futures
import hashlib
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import time
import urllib.error
import urllib.parse
import urllib.request


class Document(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []
        self.text = []
        self.rows = []
        self.row_links = []
        self._row = None
        self._row_links = None
        self._cell = None
        self._ignore = 0

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag in ('script', 'style'):
            self._ignore += 1
        if tag == 'a' and attrs.get('href'):
            self.links.append(attrs['href'])
            if self._row_links is not None:
                self._row_links.append(attrs['href'])
        if tag == 'tr':
            self._row = []
            self._row_links = []
        if tag in ('th', 'td') and self._row is not None:
            self._cell = []

    def handle_endtag(self, tag):
        if tag in ('script', 'style'):
            self._ignore = max(0, self._ignore - 1)
        if tag in ('th', 'td') and self._cell is not None:
            self._row.append(' '.join(self._cell).strip())
            self._cell = None
        if tag == 'tr' and self._row is not None:
            self.rows.append(self._row)
            self.row_links.append(self._row_links)
            self._row = None
            self._row_links = None

    def handle_data(self, value):
        if self._ignore or not value.strip():
            return
        text = ' '.join(value.split())
        self.text.append(text)
        if self._cell is not None:
            self._cell.append(text)


def decode_json(body):
    """Require one complete JSON document; HTML after a JSON prefix is a defect."""
    return json.loads(body)


def routes(source):
    text = (source / 'cmd/dora-explorer/main.go').read_text()
    result = []
    for path, handler, methods in re.findall(
            r'router\.HandleFunc\("([^"]+)",\s*handlers\.(\w+)\)\.Methods\(([^\n]+)\)', text):
        if '"GET"' in methods:
            result.append((path, handler))
    for path, handler, methods in re.findall(
            r'\{"([^"]+)",\s*api\.(\w+),\s*\[\]string\{([^}]+)\}', text):
        if '"GET"' in methods:
            result.append(('/api' + path, handler))
    return sorted(set(result))


def read_response(base, path, output):
    started = time.monotonic()
    record = {'path': path}
    try:
        try:
            response = urllib.request.urlopen(base + path, timeout=40)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            body = response.read((8 << 20) + 1)
            record.update(status=response.code, content_type=response.headers.get('Content-Type', ''))
        if len(body) > 8 << 20:
            raise ValueError('response exceeds 8 MiB audit bound')
        digest = hashlib.sha256(body).hexdigest()
        (output / 'responses' / digest).write_bytes(body)
        record.update(bytes=len(body), sha256=digest)
        if 'json' in record['content_type']:
            try:
                data = decode_json(body)
                record['json_valid'] = True
                record['json_keys'] = list(data) if isinstance(data, dict) else None
                if isinstance(data, dict):
                    record['api_status'] = data.get('status')
            except ValueError as error:
                record['json_valid'] = False
                record['json_error'] = str(error)
        elif 'html' in record['content_type']:
            doc = Document()
            doc.feed(body.decode('utf-8'))
            record.update(text=' '.join(doc.text), links=doc.links, rows=doc.rows, row_links=doc.row_links)
            record['template_error'] = any(s in record['text'] for s in (
                'Internal server error', 'error calling ', 'template: ', '<no value>'))
    except Exception as error:
        record['transport_error'] = str(error)
    record['seconds'] = round(time.monotonic() - started, 3)
    return record


def transaction_fixtures(campaign, native=False):
    """Select actual public workload identities without inventing bootstrap rows."""
    if not native:
        return json.loads((campaign/'bootstrap/transactions.json').read_text()), 363
    metadata = json.loads((campaign/'native-campaign.json').read_text())
    report = json.loads((campaign/'captures/native-workload-v1/workload-report.json').read_text())
    binding = json.loads((campaign/'captures/native-workload-v1/binding.json').read_text())
    profile = 'eip8288-7188434f-pq780d3d1f-il-v1'
    sdk = '9d84a9bf3f07f812c6ad7b7126787defa8db61f4'
    if (metadata.get('profile') != profile or metadata.get('sdk') != sdk
            or report.get('profile') != profile or report.get('sdk') != sdk
            or report.get('native_transaction_workload_passed') is not True
            or binding.get('genesis_validators_root') != metadata.get('genesis_validators_root')):
        raise ValueError('native surface audit requires the successful bound SDK022 workload')
    rows = report.get('cases', [])
    if not rows:
        raise ValueError('native workload has no actual transaction fixtures')
    transactions = []
    for row in rows:
        identity, sender, slot = row.get('id', ''), row.get('receipt', {}).get('from', ''), row.get('slot')
        if (not re.fullmatch(r'0x[0-9a-fA-F]{64}', identity)
                or not re.fullmatch(r'0x[0-9a-fA-F]{40}', sender)
                or type(slot) is not int or not 0 < slot < 2**64
                or row.get('both_el_canonical_and_state_checked') is not True):
            raise ValueError('incomplete native canonical transaction fixture')
        transactions.append({'id': identity, 'sender': sender})
    return transactions, rows[0]['slot']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--dora', required=True)
    parser.add_argument('--cl', required=True)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--native', action='store_true', help='Use our successful source-bound native022 workload')
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    (args.output / 'responses').mkdir(exist_ok=True)
    transactions, sample_slot = transaction_fixtures(args.campaign, args.native)
    with urllib.request.urlopen(args.cl + '/eth/v1/node/identity', timeout=10) as r:
        peer = json.load(r)['data']['peer_id']
    with urllib.request.urlopen(args.cl + '/eth/v1/beacon/states/head/validators', timeout=20) as r:
        validators = json.load(r)['data']
    sample_root, sample_epoch = '0x'+'00'*32, 1
    if args.native:
        with urllib.request.urlopen(args.cl+'/eth/v1/beacon/headers/'+str(sample_slot), timeout=20) as response:
            sample_root = json.load(response)['data']['root']
        with urllib.request.urlopen(args.cl+'/eth/v1/config/spec', timeout=20) as response:
            slots_per_epoch = int(json.load(response)['data']['SLOTS_PER_EPOCH'])
        if slots_per_epoch <= 0:
            raise ValueError('actual consensus epoch length is invalid')
        sample_epoch = sample_slot // slots_per_epoch
    params = dict(slotOrHash=str(sample_slot), slot=str(sample_slot), epoch=str(sample_epoch), root=sample_root,
                  numberOrHash='1', address=transactions[0]['sender'],
                  hash=transactions[0]['id'], idxOrPubKey='0', indexOrPubkey='0',
                  index='0', type='slots', clientName='el-1', peerId=peer,
                  eth1address=transactions[0]['sender'],
                  withdrawalCredentialsOrEth1address=validators[0]['validator']['withdrawal_credentials'],
                  prover='0')
    inventory = []
    targets = set()
    for pattern, handler in routes(args.source):
        row = dict(pattern=pattern, handler=handler)
        if pattern.startswith('/debug'):
            row['unprobed_reason'] = 'debug surface; not a public data route'
        elif '{kind:' in pattern:
            row['unprobed_reason'] = 'every real PQ proof/wire is covered by pqc_display_audit.py'
        else:
            path = re.sub(r'\{([^}:]+)(?::[^}]+)?\}', lambda m: params.get(m[1], m[0]), pattern)
            if '{' in path:
                row['unprobed_reason'] = 'no live parameter fixture'
            else:
                row['path'] = path
                targets.add(path)
        inventory.append(row)
    targets.update(('/validators?json&c=1000', '/builders?json', '/validators/summary?json',
                    '/validators/withdrawal-dashboard?json', '/validators?p=2',
                    '/validators?p=3', '/transactions?p=2', '/transactions?p=3',
                    '/pqc?before=1', '/pqc?before=bad', '/slot/0', '/epoch/0',
                    f'/slot/{sample_slot}?download=payload-json', f'/slot/{sample_slot}?download=header-json',
                    f'/slot/{sample_slot}?download=header-ssz'))
    if args.native:
        targets.add(f'/slot/{sample_slot}/bidseen?authentication=1')
    targets.update('/validator/' + v['index'] for v in validators)
    targets.update('/api/v1/validator/' + v['index'] for v in validators)
    targets.update('/validator/' + v['validator']['pubkey'] for v in validators)
    targets.update('/api/v1/validator/' + v['validator']['pubkey'] for v in validators)
    targets.update('/tx/' + tx['id'] for tx in transactions)
    key = validators[0]['validator']['pubkey']
    targets.update(('/search?q=' + key, '/search/validator?q=' + key[2:10],
                    '/api/v1/validator_names?indices=0,127',
                    '/api/v1/validator_names?pubkeys=' + key,
                    '/api/v1/validators/status?indices=0,127',
                    '/api/v1/validators?limit=1000',
                    '/api/v1/validators?pubkey=' + key,
                    '/validators?f&f.pubkey=' + key,
                    '/validators/withdrawal-dashboard?address=' + transactions[0]['sender'],
                    '/token/0x' + 'ff' * 19 + 'fe'))
    targets.update('/validator/0?v=' + tab for tab in ('blocks', 'attestations', 'deposits', 'withdrawals', 'withdrawalrequests', 'consolidationrequests'))
    rows = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
        for i, row in enumerate(pool.map(lambda path: read_response(args.dora, path, args.output), sorted(targets))):
            rows.append(row)
            if i % 50 == 0:
                print(json.dumps({'completed': i + 1, 'total': len(targets)}), flush=True)
    # A cold render can be correct while serialization pads a 32-byte key on a
    # cache hit. Exercise both representations twice using the same cache key.
    for path in ('/validators?json&c=50', '/validators'):
        for hit in (1, 2):
            row = read_response(args.dora, path, args.output)
            row['cache_probe'] = hit
            rows.append(row)
    # Follow the real keyset cursor links, rather than treating an arbitrary
    # page number as a cursor. A small frozen workload must fit within this cap.
    pagination = []
    for family in ['/transactions'] + ['/address/' + sender for sender in sorted({tx['sender'] for tx in transactions})]:
        current = next((row for row in rows if row['path'] == family), None)
        if current is None:
            current = read_response(args.dora, family, args.output)
            rows.append(current)
        visited = {family}
        chain = [family]
        for _ in range(32):
            candidates = []
            for href in current.get('links', []):
                link = urllib.parse.urlsplit(href)
                path = link.path or family
                query = urllib.parse.parse_qs(link.query)
                candidate = path + ('?' + link.query if link.query else '')
                if path == family and 'p' in query and candidate not in visited:
                    candidates.append(candidate)
            if not candidates:
                break
            current = read_response(args.dora, candidates[-1], args.output)
            visited.add(current['path'])
            chain.append(current['path'])
            rows.append(current)
        pagination.append({'family': family, 'pages': chain, 'bound': 32})
    report = {'time': int(time.time()), 'dora': args.dora, 'registered_get_surfaces': inventory,
              'requests': len(rows), 'pagination': pagination, 'rows': rows,
              'transport_errors': [x['path'] for x in rows if x.get('transport_error')],
              'invalid_json': [x['path'] for x in rows if x.get('json_valid') is False],
              'template_errors': [x['path'] for x in rows if x.get('template_error')],
              'http_non_200': [{'path': x['path'], 'status': x.get('status')} for x in rows if x.get('status') != 200]}
    (args.output / 'surface-report.json').write_text(json.dumps(report, indent=2) + '\n')
    (args.output / 'cl-validators.json').write_text(json.dumps(validators, indent=2) + '\n')
    print(json.dumps({k: v for k, v in report.items() if k not in ('rows', 'registered_get_surfaces')}))


if __name__ == '__main__':
    main()

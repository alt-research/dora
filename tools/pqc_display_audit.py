#!/usr/bin/env python3
"""Read-only independent devnet explorer audit; uses its qualified EL Python venv.

No keys, JWTs, signer databases or prove endpoints are accessed. The optional
existing aggregation token is read only to assert it is absent from public data.
"""
import argparse
import concurrent.futures
import copy
import json
from pathlib import Path
import re
import sys
import time
import urllib.error
import urllib.request


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--dora', required=True)
    parser.add_argument('--rpc', action='append', required=True)
    parser.add_argument('--campaign', type=Path, required=True)
    parser.add_argument('--el-source', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.el_source/'pkg/devnet/pq8288-genesis'))
    import verify
    import rlp

    base = args.dora.rstrip('/')
    token_path = args.campaign/'aggregator.token'
    token = token_path.read_text().strip().encode() if token_path.exists() else None

    def read(path):
        with urllib.request.urlopen(base+path, timeout=25) as response:
            body = response.read((8 << 20)+1)
        if len(body) > 8 << 20:
            raise ValueError('public response exceeds audit budget')
        if token and token in body:
            raise ValueError('credential appears in public response')
        return body

    html = read('/pqc').decode()
    links = list(dict.fromkeys(re.findall(r'href="(/slot/0x[0-9a-f]{64}/pqc)"', html)))
    if not links or 'Older payloads' in html:
        raise ValueError('audit needs the complete small-campaign inventory on one page')
    originals = {v['id']: v for v in json.loads((args.campaign/'bootstrap/transactions.json').read_text())}
    receipts = sorted((args.campaign/'captures').glob('full-acceptance-*.json'))
    original_receipt = json.loads(receipts[-1].read_text()) if receipts else None

    def audit(link):
        block = json.loads(read(link+'?format=json'))
        if block['root'] != block['envelope_root'] or not block['payload_available']:
            raise ValueError('missing/misbound retained envelope')
        envelope = json.loads(read('/slot/'+block['root']+'?download=payload-json'))['message']
        if envelope['beacon_block_root'] != block['root']:
            raise ValueError('original envelope root differs')
        payload = envelope['payload']
        if payload['block_hash'] != block['execution_hash']:
            raise ValueError('original execution identity differs')
        analysis = block['aggregation']
        proof = verify.data(payload['dependency_proof'])
        if analysis['proof_bytes'] != len(proof) or analysis['proof_hash'] != '0x'+verify.digest(proof).hex():
            raise ValueError('displayed proof bytes/hash differ')
        header = verify.rpc(args.rpc[0], 'eth_getBlockByHash', [block['execution_hash'], False])
        verify.check_header(header)
        verify.check_transactions_root(header['transactionsRoot'], payload['transactions'])
        if block['commitments']['status'] != 'match' or header['dependencyProofHash'] != analysis['proof_hash'] or header['blockDepsHash'] != analysis['dependencies_hash']:
            raise ValueError('displayed commitments differ from actual header')
        canonical = verify.rpc(args.rpc[0], 'eth_getBlockByNumber', [header['number'], False])['hash']
        status = 'canonical' if canonical == header['hash'] else 'orphaned'
        if status != block['payload_canonical']:
            raise ValueError('EL canonical mapping was mislabeled')
        txids = []
        claims = set()
        for tx in analysis['transactions']:
            index = tx['index']
            wire = payload['transactions'][index]
            if read(link+'/tx/'+str(index)) != verify.data(wire) or tx['wire_bytes'] != len(verify.data(wire)):
                raise ValueError('retained wire download differs')
            original = originals[tx['hash']]
            if analysis['status'] == 'inline':
                if wire != original['raw']:
                    raise ValueError('inline original signature material differs')
                stripped = copy.deepcopy(rlp.decode(verify.data(wire)[1:]))
                for frame in stripped[3]:
                    if frame[0] == b'\x03':
                        frame[5] = [frame[5][:64], 7740]
                encoded = '0x'+(b'\x06'+rlp.encode(stripped)).hex()
                verify.check_transaction(original['raw'], encoded, tx['hash'])
            else:
                txclaims, _ = verify.check_transaction(original['raw'], wire, tx['hash'])
                claims.update(txclaims)
            txids.append(tx['hash'])
        ordered = sorted(claims)
        expected_claims = [{'key': '0x'+key.hex(), 'message': '0x'+message.hex()} for message, key in ordered]
        if analysis['claims'] != expected_claims or analysis['claim_count'] != len(expected_claims):
            raise ValueError('public claim list differs from independent frozen wire derivation')
        dependency_hash = '0x'+verify.digest(b''.join(message+key for message, key in ordered)).hex()
        if dependency_hash != analysis['dependencies_hash']:
            raise ValueError('private dependency digest differs')
        if proof:
            if read(link+'/proof') != proof:
                raise ValueError('proof download differs from original envelope')
        else:
            try:
                read(link+'/proof')
            except urllib.error.HTTPError as error:
                if error.code != 404:
                    raise
            else:
                raise ValueError('inline block exposed an aggregate proof')
        if status == 'canonical':
            for rpc in args.rpc[1:]:
                if verify.rpc(rpc, 'eth_getBlockByNumber', [header['number'], False])['hash'] != header['hash']:
                    raise ValueError('EL peers disagree on canonical execution block')
            for txid in txids:
                receipt = verify.rpc(args.rpc[0], 'eth_getTransactionReceipt', [txid])
                if receipt['status'] != '0x1' or receipt['blockHash'] != header['hash']:
                    raise ValueError('displayed canonical transaction receipt differs')
        consensus = block['consensus']
        if consensus['signature_bytes'] != 2404:
            raise ValueError('proposer signature is not the actual XMSS schema')
        return {'slot': block['slot'], 'root': block['root'], 'execution_hash': header['hash'], 'payload_canonical': status,
                'indexed_payload_status': block['indexed_payload_status'], 'material': analysis['status'],
                'proof_bytes': len(proof), 'claims': len(expected_claims), 'transactions': txids,
                'proof_hash': analysis['proof_hash'], 'dependency_hash': dependency_hash,
                'xmss_leaf_index': consensus['leaf_index'], 'requests': block['request_count'],
                'parent_requests': block['parent_request_count']}

    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        rows = list(pool.map(audit, links))
    canonical = {row['execution_hash']: row for row in rows if row['payload_canonical'] == 'canonical'}
    txids = {tx for row in canonical.values() for tx in row['transactions']}
    if txids != set(originals):
        raise ValueError('canonical display does not cover exactly the frozen transaction inventory')
    if original_receipt and set(canonical) != set(original_receipt['verified_workload_blocks']):
        raise ValueError('canonical payload set differs from the accepted campaign')
    canonical_roots = {tx: row['root'] for row in canonical.values() for tx in row['transactions']}
    def audit_transaction(txid):
        page = read('/tx/'+txid).decode()
        if txid not in page or 'PQC / EIP-8288' not in page or '/slot/'+canonical_roots[txid]+'/pqc' not in page:
            raise ValueError('transaction page does not link its actual canonical PQ evidence: '+txid)
        return txid
    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        public_transactions = list(pool.map(audit_transaction, sorted(txids)))
    for path in ['/pqc?before=0', '/pqc?before=-1', '/pqc?before=2147483648']:
        try:
            read(path)
        except urllib.error.HTTPError as error:
            if error.code != 400:
                raise
        else:
            raise ValueError('invalid cursor accepted')
    report = {'time': int(time.time()), 'dora': base, 'revealed_payload_rows': len(rows),
              'distinct_canonical_payloads': len(canonical), 'canonical_aggregate_blocks': sum(row['material'] == 'aggregate' for row in canonical.values()),
              'canonical_inline_blocks': sum(row['material'] == 'inline' for row in canonical.values()),
              'losing_payloads_retained': sum(row['payload_canonical'] == 'orphaned' for row in rows),
              'distinct_canonical_transactions': len(txids), 'canonical_proof_bytes': sum(row['proof_bytes'] for row in canonical.values()),
              'indexed_metadata_disagreements': sum(row['indexed_payload_status'] != row['payload_canonical'] for row in rows),
              'el_peers': len(args.rpc), 'public_transaction_pages': len(public_transactions), 'original_expected_roots_unchanged': True,
              'claims_header_wire_and_downloads_checked': True, 'native_signature_reverification': False,
              'native_signature_scope': 'Existing accepted EL campaign; this audit checks identical public proof bytes and commitments, not a new SDK verifier.',
              'rows': rows}
    args.output.write_text(json.dumps(report, indent=2)+'\n')
    print(json.dumps({key: value for key, value in report.items() if key != 'rows'}))


if __name__ == '__main__':
    main()

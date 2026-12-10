#!/usr/bin/env python3
"""Bind native explorer facts/downloads to our actual EL/CL workload evidence.

Read-only. Reuses the genuinely SDK-qualified canonical workload identities and
checks the exact retained bytes against both nodes. It never invokes a prover,
uses SDK019 on native proofs, or infers verification from a UI badge.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import urllib.request

PROFILE = 'eip8288-7188434f-pq780d3d1f-il-v1'
SDK = '9d84a9bf3f07f812c6ad7b7126787defa8db61f4'


def consensus_wire_values(value):
    """Compare consensus JSON hex fields as exact bytes, preserving every field.

    Execution addresses can use EIP55 checksum case in the Go codec and lower
    case in the CL. Case changes no byte; leading bytes, list order, signatures,
    proofs, numeric strings and unknown/missing fields remain significant.
    """
    if isinstance(value, dict):
        return {key:consensus_wire_values(item) for key,item in value.items()}
    if isinstance(value, list):
        return [consensus_wire_values(item) for item in value]
    if isinstance(value, str) and value.startswith('0x'):
        return bytes.fromhex(value[2:])
    return value


def check_signature(summary, raw, digest):
    if len(raw) != 1556:
        raise ValueError('actual native authentication must be1556 bytes')
    empty = not any(raw)
    leaf = None if empty else int.from_bytes(raw[:4], 'little')
    if (summary.get('family') != 'leanXMSS SDK0.22' or summary.get('bytes') != len(raw)
            or summary.get('hash') != '0x'+digest(raw).hex()
            or summary.get('empty') is not empty or summary.get('leaf') != leaf):
        raise ValueError('displayed native signature family/bytes/leaf/hash differs')


def check_transaction(display, raw, statement, rlp):
    fields = rlp.decode(raw[1:])
    frames = fields[4]
    if (display.get('error') or display['hash'] != statement['id']
            or display['signature_hash'] != statement['signature_hash']
            or display['wire_bytes'] != len(raw) or display['frame_count'] != len(frames)
            or display['sender'].lower() != '0x'+fields[3].hex()
            or display['nonce_seq'] != int.from_bytes(fields[2], 'big')
            or display.get('nonce_keys', []) != [hex(int.from_bytes(key,'big')) for key in fields[1]]
            or display['assert_count'] != sum(int.from_bytes(frame[0],'big') == 4 for frame in frames)
            or display['recent_root_count'] != sum(frame[0] == b'\x01' and frame[2] == bytes.fromhex('8272D9679689Ea2f307140CdF9002D27dC00Ffff') for frame in frames)):
        raise ValueError('displayed current Frame identity/nonce/ASSERT/recent-root facts differ')


def fixtures(campaign):
    directory = campaign/'captures/native-workload-v1'
    baseline = json.loads((directory/'workload-report.json').read_text())
    multi = json.loads((directory/'multi-dependency-report.json').read_text())
    if (baseline.get('profile') != PROFILE or baseline.get('native_transaction_workload_passed') is not True
            or multi.get('profile') != PROFILE or multi.get('multi_dependency_functional_gate_passed') is not True
            or baseline.get('sdk') != SDK or multi.get('sdk') != SDK):
        raise ValueError('both genuine native functional gates must pass first')
    rows = []
    for case in baseline['cases']:
        audit = json.loads((directory/(case['case']+'-block-audit.json')).read_text())
        if (audit.get('execution_block') != case['block_hash'] or not audit.get('independent_header_and_mpt')
                or not (audit.get('real_sdk_proof_verified') is True or audit.get('actual_inline_sdk_verified') is True)
                or audit.get('consensus',{}).get('real_sdk_xmss_verified') is not True):
            raise ValueError('baseline block lacks its actual independent audit')
        rows.append((case['slot'],case['block_hash']))
    for case in multi['cases']:
        for block in case['blocks']:
            if not block['real_sdk_proof_verified'] or not block['both_execution_clients_canonical']:
                raise ValueError('multi-dependency block lacks its genuine SDK audit')
            rows.append((block['consensus']['slot'],block['execution_block']))
    first_path = campaign/'captures/native-first-mode5-audit.json'
    if first_path.exists():
        first=json.loads(first_path.read_text())
        if first.get('sdk')!=SDK or first.get('real_sdk_proof_verified') is not True:
            raise ValueError('actual builder preregistration lacks its native SDK audit')
        rows.append((first['consensus']['slot'],first['execution_block']))
    return sorted(set(rows))


def run(args):
    sys.path.insert(0,str(args.el_source/'pkg/devnet/pq8288-genesis'))
    import native_audit as audit
    import native_network as native
    import verify
    import rlp
    value = native.metadata(args.campaign.resolve())
    if value['profile'] != PROFILE:
        raise ValueError('explicit current native profile required')
    binding=json.loads((args.campaign/'captures/native-workload-v1/binding.json').read_text())
    if binding.get('genesis_validators_root') != value['genesis_validators_root'] or binding.get('el') != value['el']:
        raise ValueError('workload image/genesis binding differs')
    token = (args.campaign/'aggregator.token').read_text().strip().encode()
    output = args.output
    output.mkdir(parents=True,exist_ok=False)
    (output/'responses').mkdir()
    def read(path):
        with urllib.request.urlopen(args.dora.rstrip('/')+path,timeout=30) as response:
            body=response.read((8<<20)+1)
        if len(body)>8<<20 or token in body:
            raise ValueError('public response exceeds budget or exposes an operator credential')
        digest=hashlib.sha256(body).hexdigest()
        (output/'responses'/digest).write_bytes(body)
        return body
    rows=[]
    jwt=verify.jwt(verify.data('0x'+(args.campaign/'jwt.hex').read_text().strip()))
    for slot,execution_hash in fixtures(args.campaign):
        headers=[native.rest(value,i,'/eth/v1/beacon/headers/'+str(slot))['data'] for i in [1,2]]
        if headers[0]!=headers[1] or not headers[0]['canonical']:
            raise ValueError('CL canonical retained headers disagree')
        root=headers[0]['root'];path='/slot/'+root+'/pqc'
        detail=json.loads(read(path+'?format=json'))
        if (detail['profile']!=PROFILE or detail['root']!=root or detail['envelope_root']!=root
                or detail['execution_hash']!=execution_hash or detail['payload_canonical']!='canonical'
                or not detail['payload_available'] or detail['commitments']['status']!='match'):
            raise ValueError('native explorer payload/profile/canonical/header mapping differs')
        blocks=[native.rpc(value,i,'eth_getBlockByHash',[execution_hash,False]) for i in [1,2]]
        for i,block in enumerate(blocks,1):
            canonical=native.rpc(value,i,'eth_getBlockByNumber',[block['number'],False])
            if canonical['hash']!=execution_hash:
                raise ValueError('actual EL canonical mapping changed')
        if blocks[0]['transactions']!=blocks[1]['transactions']:
            raise ValueError('retained EL transaction identities differ')
        verify.check_header(blocks[0])
        body=verify.rpc(f'http://127.0.0.1:{50002+value["port_offset"]}',
            'engine_getPayloadBodiesByHashV3',[[execution_hash]],jwt)[0]
        wires=body['transactions'];verify.check_transactions_root(blocks[0]['transactionsRoot'],wires)
        envelope=json.loads(read('/slot/'+root+'?download=payload-json'))
        cl_envelopes=[native.rest(value,i,'/eth/v1/beacon/execution_payload_envelopes/'+root)['data'] for i in [1,2]]
        if (consensus_wire_values(envelope)!=consensus_wire_values(cl_envelopes[0])
                or consensus_wire_values(cl_envelopes[0])!=consensus_wire_values(cl_envelopes[1])):
            raise ValueError('original signed envelope download differs from retained CL objects')
        if (envelope['message']['payload']['transactions']!=wires
                or envelope['message']['payload']['block_hash']!=execution_hash):
            raise ValueError('original envelope transactions/execution identity differ')
        analysis=detail['aggregation']
        proof=verify.data(body['dependencyProof']);claims=[]
        if (analysis['profile']!=PROFILE or not analysis['native'] or not analysis['supported']
                or analysis['rows_limited'] or analysis['proof_bytes']!=len(proof)
                or analysis['proof_hash']!='0x'+verify.digest(proof).hex()
                or blocks[0]['dependencyProofHash']!=analysis['proof_hash']):
            raise ValueError('displayed native proof material/identity differs')
        if proof and read(path+'/proof')!=proof:
            raise ValueError('public proof download differs from the genuinely verified canonical proof')
        if sorted(display['index'] for display in analysis['transactions']) != list(range(len(wires))):
            raise ValueError('displayed transaction positions are incomplete or duplicated')
        for display in analysis['transactions']:
            raw=verify.data(wires[display['index']]);statement=audit.transaction_statement(raw)
            if statement is None:continue
            check_transaction(display,raw,statement,rlp)
            if statement['id']!=blocks[0]['transactions'][display['index']] or read(path+'/tx/'+str(display['index']))!=raw:
                raise ValueError('actual transaction wire download/ID differs')
            claims.extend(statement['claims'])
        ordered,digest=audit.dependency_digest(claims)
        expected=[{'key':'0x'+key.hex(),'message':'0x'+message.hex()} for key,message in ordered]
        if (analysis['claims']!=expected or analysis['claim_count']!=len(ordered)
                or analysis['dependencies_hash']!='0x'+digest.hex()
                or blocks[0]['blockDepsHash']!=analysis['dependencies_hash']):
            raise ValueError('displayed dependency union or private circuit digest differs')
        if len(analysis['transactions'])!=len(wires) or analysis['transaction_count']!=len(wires):
            raise ValueError('displayed transaction inventory is incomplete')
        header=headers[0]['header'];signature=verify.data(header['signature']);consensus=detail['consensus']
        if (consensus['signature_bytes']!=1556 or consensus['signature_hash']!='0x'+verify.digest(signature).hex()
                or not consensus['leaf_available'] or consensus['leaf_index']!=int.from_bytes(signature[:4],'little')):
            raise ValueError('displayed proposer signature facts differ')
        if json.loads(read('/slot/'+root+'?download=header-json'))!=header:
            raise ValueError('original signed header download differs')
        check_signature(detail['envelope_signature'],verify.data(envelope['signature']),verify.digest)
        signed_block=native.rest(value,1,'/eth/v2/beacon/blocks/'+root)['data']
        bid=signed_block['message']['body']['signed_execution_payload_bid']
        check_signature(detail['builder_bid']['signature'],verify.data(bid['signature']),verify.digest)
        request_fields=['validator_preregistrations','builder_preregistrations','voluntary_exits','validator_pq_registrations','builder_pq_registrations']
        current_requests=envelope['message']['execution_requests']
        parent_requests=signed_block['message']['body']['parent_execution_requests']
        if (detail['requests_limited'] or detail['request_count'] != sum(len(current_requests.get(key,[]) or []) for key in request_fields)
                or detail['parent_request_count'] != sum(len(parent_requests.get(key,[]) or []) for key in request_fields)):
            raise ValueError('displayed current/parent PQ lifecycle request inventory differs')
        if detail['builder_bid']['index']!=int(bid['message']['builder_index']):
            raise ValueError('displayed builder identity differs')
        read(path);read('/slot/'+root)
        rows.append({'slot':slot,'beacon_root':root,'execution_hash':execution_hash,
                     'transactions':len(wires),'aggregate_claims':len(ordered),'proof_bytes':len(proof),
                     'both_el_cl_retention_and_downloads_match':True})
        print(json.dumps(rows[-1]),flush=True)
    report={'profile':PROFILE,'sdk':native.SDK,'blocks':rows,
            'native_display_material_gate_passed':True,'proving_or_signing_jobs':0,
            'crypto_authority':'Exact canonical bytes bound to previously genuine SDK-qualified native workload artifacts',
            'whole_network_and_ci_accepted':False}
    (output/'report.json').write_text(json.dumps(report,indent=2)+'\n')
    return report


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--campaign',type=Path,required=True)
    parser.add_argument('--el-source',type=Path,required=True)
    parser.add_argument('--dora',required=True)
    parser.add_argument('--output',type=Path,required=True)
    report=run(parser.parse_args())
    print(json.dumps({'blocks':len(report['blocks']),'native_display_material_gate_passed':True}))


if __name__=='__main__':main()

#!/usr/bin/env python3
"""Freeze an independent private-header encoding oracle; not a valid proof/block.

Reuses unchanged EIP8288 typed transaction bytes and a public legacy base header.
Existing expected fixture bytes are immutable; --check never writes.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import rlp
from trie import HexaryTrie
from Crypto.Hash import keccak
HERE=Path(__file__).resolve().parent

def h(data):return keccak.new(digest_bits=256,data=data).digest()
def unhex(s):return bytes.fromhex(s.removeprefix('0x'))
def main():
    args=argparse.ArgumentParser(description=__doc__);args.add_argument('--check',action='store_true');check=args.parse_args().check
    source=(HERE/'dependency8288-independent.json').read_bytes()
    legacy=(HERE/'private-aggregate.json').read_bytes()
    vector=json.loads(source)['cases'][-1]
    tx=unhex(vector['wire']);signing=unhex(vector['signing_hash']);proof=b'\x01\x02\x03'
    fields=rlp.decode(tx[1:]);frame=fields[4][0];data=frame[5]
    if len(fields)!=7 or len(data)!=96 or data[:32]!=bytes(31)+b'\x10':raise ValueError('unexpected unchanged keyed vector')
    key=data[64:96];message=signing if data[32:64]==bytes(32) else data[32:64]
    digest=h(key+message)
    trie=HexaryTrie({});trie[rlp.encode(0)]=tx
    header=copy.deepcopy(json.loads(legacy)['header'])
    header['transactionsRoot']='0x'+trie.root_hash.hex();header['dependencyProofHash']='0x'+h(proof).hex();header['blockDepsHash']='0x'+digest.hex()
    names=['parentHash','sha3Uncles','miner','stateRoot','transactionsRoot','receiptsRoot','logsBloom','difficulty','number','gasLimit','gasUsed','timestamp','extraData','mixHash','nonce','baseFeePerGas','withdrawalsRoot','blobGasUsed','excessBlobGas','parentBeaconBlockRoot','requestsHash','blockAccessListHash','slotNumber','dependencyProofHash','blockDepsHash']
    integers={'difficulty','number','gasLimit','gasUsed','timestamp','baseFeePerGas','blobGasUsed','excessBlobGas','slotNumber'}
    values=[int(header[n],16) if n in integers else unhex(header[n]) for n in names]
    header['hash']='0x'+h(rlp.encode(values)).hex();header['transactions']=[vector['transaction_hash']]
    out={'profile':'eip8288-7188434f-pq780d3d1f-il-v1','header':header,'proof':'0x'+proof.hex(),'transactions':[vector['wire']],
         'provenance':{'scope':'independent encoding only; dummy proof is not cryptographic evidence','eip_vector_sha256':hashlib.sha256(source).hexdigest(),'legacy_public_base_sha256':hashlib.sha256(legacy).hexdigest()}}
    encoded=(json.dumps(out,indent=2)+'\n').encode();path=HERE/'native-header.json'
    if path.exists():
        if path.read_bytes()!=encoded:raise ValueError('Refusing to replace frozen native header oracle')
    elif check:raise ValueError('Missing native header oracle')
    else:path.write_bytes(encoded)
    print(json.dumps({'check':check,'header_hash':header['hash']}))
if __name__=='__main__':main()

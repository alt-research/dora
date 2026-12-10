import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

spec=importlib.util.spec_from_file_location('native_display',Path(__file__).with_name('pqc_native022_display_audit.py'))
audit=importlib.util.module_from_spec(spec);spec.loader.exec_module(audit)


class NativeDisplayAuditTests(unittest.TestCase):
    def test_consensus_hex_case_is_byte_equivalent_without_hiding_changed_wire(self):
        original={'message':{'payload':{'fee_recipient':'0xAbCd','withdrawals':[{'address':'0xEFab'}],
                                       'dependency_proof':'0x12AB'}},'signature':'0xCdEf','slot':'42'}
        lower=copy.deepcopy(original)
        lower['message']['payload']['fee_recipient']='0xabcd'
        lower['message']['payload']['withdrawals'][0]['address']='0xefab'
        self.assertEqual(audit.consensus_wire_values(original),audit.consensus_wire_values(lower))
        for changed in [dict(original,signature='0xcdee'),dict(original,signature='0x00cdef'),
                        dict(original,slot=42),dict(original,unknown=True)]:
            self.assertNotEqual(audit.consensus_wire_values(original),audit.consensus_wire_values(changed))
        for invalid in ['0xabc','0xnot-hex']:
            with self.assertRaises(ValueError):audit.consensus_wire_values({'signature':invalid})

    def test_signature_facts_bind_family_leaf_zero_empty_and_exact_bytes(self):
        # Pure wire-facts test; SHA256 here is an injected digest, not an SDK verifier.
        wire=bytes(4)+bytes([1])+bytes(1551)
        summary={'family':'leanXMSS SDK0.22','bytes':1556,'hash':'0x'+hashlib.sha256(wire).hexdigest(),'empty':False,'leaf':0}
        audit.check_signature(summary,wire,lambda raw:hashlib.sha256(raw).digest())
        for field,bad in [('family','BLS'),('bytes',2404),('leaf',None),('empty',True),('hash','wrong')]:
            changed=copy.deepcopy(summary);changed[field]=bad
            with self.assertRaises(ValueError):audit.check_signature(changed,wire,lambda raw:hashlib.sha256(raw).digest())
        empty=bytes(1556);summary.update(hash='0x'+hashlib.sha256(empty).hexdigest(),empty=True,leaf=None)
        audit.check_signature(summary,empty,lambda raw:hashlib.sha256(raw).digest())

    def test_native_gate_requires_actual_genuine_baseline_and_multi_artifacts(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);capture=root/'captures/native-workload-v1';capture.mkdir(parents=True)
            baseline={'profile':audit.PROFILE,'sdk':audit.SDK,'native_transaction_workload_passed':True,'cases':[{'case':'observed','slot':7,'block_hash':'actual'}]}
            multi={'profile':audit.PROFILE,'sdk':audit.SDK,'multi_dependency_functional_gate_passed':True,'cases':[{'blocks':[{'execution_block':'two-claim','real_sdk_proof_verified':True,'both_execution_clients_canonical':True,'consensus':{'slot':9}}]}]}
            block={'execution_block':'actual','independent_header_and_mpt':True,'actual_inline_sdk_verified':True,'consensus':{'real_sdk_xmss_verified':True}}
            for name,value in [('workload-report.json',baseline),('multi-dependency-report.json',multi),('observed-block-audit.json',block)]:
                (capture/name).write_text(json.dumps(value))
            self.assertEqual(audit.fixtures(root),[(7,'actual'),(9,'two-claim')])
            block['actual_inline_sdk_verified']=False;(capture/'observed-block-audit.json').write_text(json.dumps(block))
            with self.assertRaises(ValueError):audit.fixtures(root)
            block['actual_inline_sdk_verified']=True;(capture/'observed-block-audit.json').write_text(json.dumps(block))
            multi['sdk']='historical';(capture/'multi-dependency-report.json').write_text(json.dumps(multi))
            with self.assertRaises(ValueError):audit.fixtures(root)

    def test_current_transaction_facts_keep_uint64_nonce_and_reject_wrong_identity(self):
        import rlp
        vector=json.loads((Path(__file__).resolve().parents[1]/'pqc/testdata/eip8141-d44d2fd4.json').read_text())[0]
        fields=rlp.decode(bytes.fromhex(vector['rawTransaction'][2:])[1:])
        fields[2]=((1<<64)-1).to_bytes(8,'big')
        raw=b'\x06'+rlp.encode(fields)
        # Wire-only nonce precision control; never submitted or called SDK-verified.
        statement={'id':'wire-unit-identity','signature_hash':'wire-unit-signing-hash'}
        display={'hash':statement['id'],'signature_hash':statement['signature_hash'],
                 'wire_bytes':len(raw),'frame_count':len(fields[4]),'sender':'0x'+fields[3].hex(),
                 'nonce_seq':(1<<64)-1,'nonce_keys':[hex(int.from_bytes(key,'big')) for key in fields[1]],
                 'assert_count':0,'recent_root_count':0}
        audit.check_transaction(display,raw,statement,rlp)
        for field,bad in [('hash','different'),('nonce_seq',float((1<<64)-1)),('nonce_keys',['0xff']),('assert_count',1)]:
            changed=copy.deepcopy(display);changed[field]=bad
            with self.assertRaises(ValueError):audit.check_transaction(changed,raw,statement,rlp)


if __name__=='__main__':unittest.main()

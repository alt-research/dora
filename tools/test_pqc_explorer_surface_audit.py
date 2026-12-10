import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('surface', Path(__file__).with_name('pqc_explorer_surface_audit.py'))
surface = importlib.util.module_from_spec(spec)
spec.loader.exec_module(surface)


class SurfaceAuditTests(unittest.TestCase):
    def test_json_download_rejects_actual_html_suffix_shape(self):
        with self.assertRaises(ValueError):
            surface.decode_json(b'{"validator_count":128}\n\n<!DOCTYPE html><html>')
        self.assertEqual(surface.decode_json(b'{"validator_count":128}\n'), {'validator_count': 128})

    def test_html_preserves_cell_values_while_ignoring_script_text(self):
        view = surface.Document()
        view.feed('<table><tr><th>Key</th></tr><tr><td>0xc7 <b>XMSS</b></td></tr></table><script>fake failure</script><a href="/validator/0">0</a>')
        self.assertEqual(view.rows, [['Key'], ['0xc7 XMSS']])
        self.assertNotIn('fake failure', view.text)
        self.assertEqual(view.links, ['/validator/0'])

    def test_inventory_covers_real_public_gets_without_post_actions(self):
        routes = dict(surface.routes(Path(__file__).resolve().parents[1]))
        self.assertEqual(routes['/pqc'], 'PQC')
        self.assertEqual(routes['/api/v1/validator/{indexOrPubkey}'], 'ApiValidatorGetV1')
        self.assertNotIn('/api/v1/das-guardian/scan', routes)
        self.assertNotIn('/_rpc', routes)




class LiveHealthTests(unittest.TestCase):
    def test_cached_cl_health_cannot_hide_an_execution_failure(self):
        from pqc_devnet_health_audit import sample
        def read(url, payload=None):
            if payload:
                return {'error': {'code': -32000, 'message': 'read-only filesystem'}}
            if url.endswith('/syncing'):
                return {'data': {'head_slot': '10', 'is_syncing': False, 'is_optimistic': False, 'el_offline': False}}
            return {'data': {'finalized': {'epoch': '1', 'root': '0x01'}}}
        result = sample(['rpc'], ['cl'], read, 100)
        self.assertFalse(result['healthy'])
        self.assertEqual(result['errors'][0]['kind'], 'execution')

    def test_live_but_stalled_execution_is_unhealthy(self):
        from pqc_devnet_health_audit import sample
        def read(url, payload=None):
            if payload:
                return {'result': {'number': '0x1', 'hash': '0x01', 'timestamp': '0x1'}}
            if url.endswith('/syncing'):
                return {'data': {'head_slot': '10', 'is_syncing': False, 'is_optimistic': False, 'el_offline': False}}
            return {'data': {'finalized': {'epoch': '1', 'root': '0x01'}}}
        self.assertFalse(sample(['rpc'], ['cl'], read, 100)['healthy'])



class NativeSurfaceFixturesTests(unittest.TestCase):
    def test_native_uses_actual_bound_workload_without_legacy_bootstrap(self):
        import json
        import tempfile
        import copy
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);captures=root/'captures/native-workload-v1';captures.mkdir(parents=True)
            metadata={'profile':'eip8288-7188434f-pq780d3d1f-il-v1','sdk':'9d84a9bf3f07f812c6ad7b7126787defa8db61f4','genesis_validators_root':'0x'+'83'*32}
            report={**metadata,'native_transaction_workload_passed':True,'cases':[{'id':'0x'+'11'*32,'slot':310,'receipt':{'from':'0x'+'22'*20},'both_el_canonical_and_state_checked':True}]}
            (root/'native-campaign.json').write_text(json.dumps(metadata));(captures/'binding.json').write_text(json.dumps({'genesis_validators_root':metadata['genesis_validators_root']}))
            path=captures/'workload-report.json';path.write_text(json.dumps(report))
            rows,slot=surface.transaction_fixtures(root,True)
            self.assertEqual(slot,310);self.assertEqual(rows,[{'id':'0x'+'11'*32,'sender':'0x'+'22'*20}])
            for field,bad in [('native_transaction_workload_passed',False),('sdk','historical'),('profile','historical'),('cases',[])]:
                changed=copy.deepcopy(report);changed[field]=bad;path.write_text(json.dumps(changed))
                with self.assertRaises(ValueError):surface.transaction_fixtures(root,True)
            changed=copy.deepcopy(report);changed['cases'][0]['both_el_canonical_and_state_checked']=False;path.write_text(json.dumps(changed))
            with self.assertRaises(ValueError):surface.transaction_fixtures(root,True)
            path.write_text(json.dumps(report));(captures/'binding.json').write_text(json.dumps({'genesis_validators_root':'different'}))
            with self.assertRaises(ValueError):surface.transaction_fixtures(root,True)

    def test_historical_surface_inputs_remain_unchanged(self):
        import tempfile
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);(root/'bootstrap').mkdir()
            (root/'bootstrap/transactions.json').write_text('[{"id":"legacy","sender":"legacy-sender"}]')
            self.assertEqual(surface.transaction_fixtures(root),([{'id':'legacy','sender':'legacy-sender'}],363))


if __name__ == '__main__':
    unittest.main()

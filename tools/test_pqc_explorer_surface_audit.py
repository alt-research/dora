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


if __name__ == '__main__':
    unittest.main()

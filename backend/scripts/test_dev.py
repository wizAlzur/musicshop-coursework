import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import dev


class PaymentSettingsTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        self.root_patch = patch.object(dev, 'ROOT', self.root)
        self.root_patch.start()
        self.addCleanup(self.root_patch.stop)
        self.env_patch = patch.dict(os.environ, {}, clear=True)
        self.env_patch.start()
        self.addCleanup(self.env_patch.stop)
        self.values = {'YOOKASSA_API_URL': 'https://api.yookassa.ru/v3', 'YOOKASSA_SHOP_ID': '123456',
                       'YOOKASSA_SECRET_KEY': 'test_fixture_key',
                       'PAYMENT_RETURN_URL': 'http://127.0.0.1:5173/api/payment-return'}
        self.write_settings()

    def write_settings(self):
        (self.root / '.env').write_text(''.join(key + '=' + value + '\n' for key, value in self.values.items()))

    def test_payment_process_uses_saved_provider_settings(self):
        cfg = {'ports': dict(dev.PORTS), 'db_passwords': {'payment': 'fixture-db-password'}, 'ordering_key': 'fixture-rpc-key'}
        env = dev.service_env(cfg, 'payment')
        for key, value in self.values.items():
            self.assertEqual(env[key], value)
        self.assertEqual(env['REQUIRE_TEST_PAYMENTS'], 'true')
        self.assertEqual(dev.NAMES, ['identity', 'catalog', 'payment', 'ordering', 'gateway'])

    def test_provider_secret_is_not_inherited_by_other_services(self):
        os.environ['YOOKASSA_SECRET_KEY'] = 'test_shell_secret'
        cfg = {'ports': dict(dev.PORTS), 'db_passwords': {}, 'gateway_key': 'gateway', 'ordering_key': 'ordering'}
        self.assertNotIn('YOOKASSA_SECRET_KEY', dev.service_env(cfg, 'catalog'))

    def test_nonofficial_provider_and_live_keys_are_rejected(self):
        for key, invalid in [('YOOKASSA_API_URL', 'http://127.0.0.1:18091/v3'),
                             ('YOOKASSA_SECRET_KEY', 'live_fixture'),
                             ('PAYMENT_RETURN_URL', 'http://example.com/return')]:
            with self.subTest(key=key):
                with patch.dict(os.environ, {key: invalid}):
                    with self.assertRaises(RuntimeError):
                        dev.payment_settings()


if __name__ == '__main__':
    unittest.main()

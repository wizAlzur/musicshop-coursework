#!/usr/bin/env python3
"""Generate local-only configuration; never overwrite existing credentials."""
from pathlib import Path
import secrets
import subprocess

ROOT = Path(__file__).resolve().parents[1]

def main():
    path = ROOT / '.env'
    if not path.exists():
        values = {
            'POSTGRES_PASSWORD': secrets.token_hex(24),
            'IDENTITY_DB_PASSWORD': secrets.token_hex(24),
            'CATALOG_DB_PASSWORD': secrets.token_hex(24),
            'ORDERING_DB_PASSWORD': secrets.token_hex(24),
            'PAYMENT_DB_PASSWORD': secrets.token_hex(24),
            'GATEWAY_RPC_KEY': secrets.token_hex(32),
            'ORDERING_RPC_KEY': secrets.token_hex(32),
            'BOOTSTRAP_ADMIN_EMAIL': 'employee@musicshop.local',
            'BOOTSTRAP_ADMIN_PASSWORD': secrets.token_hex(16),
            'PAYMENT_RETURN_URL': 'https://localhost:18443/api/payment-return',
            'YOOKASSA_API_URL': 'https://api.yookassa.ru/v3',
            'YOOKASSA_SHOP_ID': 'configure-a-test-shop-for-real-provider',
            'YOOKASSA_SECRET_KEY': 'configure-a-test-key-for-real-provider',
        }
        path.write_text(''.join(k + '=' + v + '\n' for k, v in values.items()))
        path.chmod(0o600)
        print('Created backend/.env; generated credentials are not printed.')
    certs = ROOT / '.local/certs'
    certs.mkdir(parents=True, exist_ok=True)
    certs.chmod(0o700)
    if not (certs / 'localhost.crt').exists() or not (certs / 'localhost.key').exists():
        subprocess.run([str(ROOT / 'bin/devcert'), str(certs)], check=True)
    # The directory is private on the host. Individual files are mounted
    # read-only in the non-root gateway container, under its own /certs directory.
    (certs / 'localhost.key').chmod(0o644)
    print('Development TLS certificate ready. curl uses --cacert, not -k.')

if __name__ == '__main__':
    main()

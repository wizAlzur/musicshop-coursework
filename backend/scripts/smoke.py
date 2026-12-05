#!/usr/bin/env python3
"""Check the running shop and YooKassa using GET requests only."""
import base64
import json
import ssl
import sys
import time
import urllib.request

import dev


def get(url, context=None, headers=None):
    request = urllib.request.Request(url, headers=headers or {}, method='GET')
    with urllib.request.urlopen(request, context=context, timeout=15) as response:
        return json.load(response)


def main():
    cfg = dev.load_config()
    settings = dev.payment_settings()
    base = 'https://localhost:' + str(cfg['ports']['gateway'])
    tls = ssl.create_default_context(cafile=str(dev.ROOT / '.local/certs/localhost.crt'))
    if get(base + '/ready', context=tls).get('status') != 'ready':
        raise RuntimeError('Gateway dependencies are not ready')
    print('PASS Gateway and service readiness', flush=True)
    catalog = get(base + '/api/products?limit=2', context=tls)
    if not isinstance(catalog.get('items'), list):
        raise RuntimeError('Invalid catalog response')
    print('PASS catalog REST API', flush=True)
    credentials = settings['YOOKASSA_SHOP_ID'] + ':' + settings['YOOKASSA_SECRET_KEY']
    authorization = 'Basic ' + base64.b64encode(credentials.encode()).decode()
    payments = get(settings['YOOKASSA_API_URL'] + '/payments?limit=1', headers={'Authorization': authorization})
    if not isinstance(payments.get('items'), list) or any(not p.get('test') for p in payments['items']):
        raise RuntimeError('Expected the test shop payment list')
    print('PASS official YooKassa API authentication (GET only)', flush=True)
    result = {'result': 'passed', 'checks': ['readiness', 'catalog', 'yookassa_authentication'],
              'methods': ['GET'], 'creates_orders': False, 'creates_payments': False,
              'tested_at': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}
    (dev.ROOT / '.local/read-only-check.json').write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    try:
        main()
    except Exception as error:
        print('FAIL ' + str(error), file=sys.stderr)
        sys.exit(1)

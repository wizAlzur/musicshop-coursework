#!/usr/bin/env python3
"""Run isolated native development processes without requiring a Docker daemon.

Only the cluster in backend/.local/dev/postgres and PIDs created by this script
are controlled. Existing PostgreSQL installations/databases are never modified.
"""
from pathlib import Path
import json
import os
import secrets
import shlex
import shutil
import signal
import socket
import subprocess
import sys
import time
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
RUN = ROOT / '.local/dev'
STATE = RUN / 'config.json'
PIDFILE = RUN / 'pids.json'
NAMES = ['identity', 'catalog', 'payment', 'ordering', 'gateway']
PORTS = {'postgres': 15432, 'identity': 15101, 'catalog': 15102, 'ordering': 15103, 'payment': 15104, 'gateway': 18443}

def load_config():
    RUN.mkdir(parents=True, exist_ok=True)
    RUN.chmod(0o700)
    if STATE.exists():
        cfg = json.loads(STATE.read_text())
        cfg['ports'] = {name: port for name, port in cfg['ports'].items() if name in PORTS}
        cfg.pop('mock_shop', None)
        cfg.pop('mock_secret', None)
        STATE.write_text(json.dumps(cfg, indent=2))
        STATE.chmod(0o600)
        return cfg
    pg_bin = os.environ.get('PG_BIN')
    candidates = [pg_bin, '/Library/PostgreSQL/18/bin', '/opt/homebrew/opt/postgresql@18/bin', '/opt/homebrew/opt/postgresql@17/bin', '/usr/lib/postgresql/18/bin', '/usr/lib/postgresql/17/bin']
    if shutil.which('postgres'):
        candidates.append(str(Path(shutil.which('postgres')).parent))
    pg_bin = next((p for p in candidates if p and (Path(p) / 'postgres').is_file() and (Path(p) / 'initdb').is_file()), None)
    if not pg_bin:
        raise RuntimeError('PostgreSQL server tools not found. Set PG_BIN or use make compose-up.')
    cfg = {'pg_bin': pg_bin, 'ports': dict(PORTS), 'pg_password': secrets.token_hex(24),
           'gateway_key': secrets.token_hex(32), 'ordering_key': secrets.token_hex(32),
           'admin_email': 'employee@musicshop.local', 'admin_password': secrets.token_hex(16),
           'db_passwords': {s: secrets.token_hex(24) for s in ['identity', 'catalog', 'ordering', 'payment']}}
    for key in cfg['ports']:
        cfg['ports'][key] = int(os.environ.get('SHOP_' + key.replace('-', '_').upper() + '_PORT', cfg['ports'][key]))
    STATE.write_text(json.dumps(cfg, indent=2))
    STATE.chmod(0o600)
    return cfg

def payment_settings():
    keys = ('YOOKASSA_API_URL', 'YOOKASSA_SHOP_ID', 'YOOKASSA_SECRET_KEY', 'PAYMENT_RETURN_URL')
    values = {}
    path = ROOT / '.env'
    if path.exists():
        for line in path.read_text().splitlines():
            key, separator, raw = line.strip().partition('=')
            if separator and key in keys:
                parts = shlex.split(raw, comments=True)
                if len(parts) != 1:
                    raise RuntimeError('Invalid ' + key + ' in backend/.env')
                values[key] = parts[0]
    for key in keys:
        if key in os.environ:
            values[key] = os.environ[key]
    values.setdefault('YOOKASSA_API_URL', 'https://api.yookassa.ru/v3')
    values['YOOKASSA_API_URL'] = values['YOOKASSA_API_URL'].rstrip('/')
    if values['YOOKASSA_API_URL'] != 'https://api.yookassa.ru/v3':
        raise RuntimeError('YOOKASSA_API_URL must point to https://api.yookassa.ru/v3')
    if not values.get('YOOKASSA_SHOP_ID', '').isdigit() or not values.get('YOOKASSA_SECRET_KEY', '').startswith('test_'):
        raise RuntimeError('Configure the test shop ID and test_ secret key in backend/.env')
    target = urlsplit(values.get('PAYMENT_RETURN_URL', ''))
    local_http = target.scheme == 'http' and target.hostname in ('localhost', '127.0.0.1', '::1')
    if not target.hostname or target.username is not None or target.password is not None or not (target.scheme == 'https' or local_http):
        raise RuntimeError('PAYMENT_RETURN_URL must use HTTPS or HTTP on loopback for local Vite')
    values['REQUIRE_TEST_PAYMENTS'] = 'true'
    return values

def pg_env(cfg):
    env = os.environ.copy()
    env.update(PGPASSWORD=cfg['pg_password'], PGCONNECT_TIMEOUT='3')
    return env

def pg_command(cfg, tool, *args, **kwargs):
    return subprocess.run([str(Path(cfg['pg_bin']) / tool)] + list(args), env=pg_env(cfg), check=True, **kwargs)

def sql(cfg, statement, database='postgres'):
    return pg_command(cfg, 'psql', '-h', '127.0.0.1', '-p', str(cfg['ports']['postgres']), '-U', 'shop_dev_admin', '-d', database, '-v', 'ON_ERROR_STOP=1', '-At', input=statement, text=True, capture_output=True).stdout.strip()

def quote(value):
    return "'" + value.replace("'", "''") + "'"

def pids():
    return json.loads(PIDFILE.read_text()) if PIDFILE.exists() else {}

def save_pids(data):
    PIDFILE.write_text(json.dumps(data, indent=2))
    PIDFILE.chmod(0o600)

def alive(pid):
    result = subprocess.run(['ps', '-p', str(pid), '-o', 'stat='], capture_output=True, text=True)
    return result.returncode == 0 and result.stdout.strip() and not result.stdout.strip().startswith('Z')

def owned(pid, name):
    if not alive(pid):
        return False
    result = subprocess.run(['ps', '-p', str(pid), '-o', 'command='], capture_output=True, text=True)
    return str(ROOT / 'bin' / name) in result.stdout

def stop_service(name):
    data = pids()
    pid = data.get(name)
    if pid and owned(pid, name):
        os.kill(pid, signal.SIGTERM)
        for _ in range(100):
            if not alive(pid):
                break
            time.sleep(0.1)
        if alive(pid) and owned(pid, name):
            os.kill(pid, signal.SIGKILL)
    data.pop(name, None)
    save_pids(data)

def service_env(cfg, name):
    env = os.environ.copy()
    ports = cfg['ports']
    env.update(LISTEN_ADDR='127.0.0.1:' + str(ports[name]))
    # Each process receives only the credentials needed for its own RPCs.
    env.pop('GATEWAY_RPC_KEY', None)
    env.pop('ORDERING_RPC_KEY', None)
    for key in ('YOOKASSA_API_URL', 'YOOKASSA_SHOP_ID', 'YOOKASSA_SECRET_KEY', 'PAYMENT_RETURN_URL'):
        env.pop(key, None)
    if name in ['gateway', 'identity', 'catalog', 'ordering']:
        env['GATEWAY_RPC_KEY'] = cfg['gateway_key']
    if name in ['catalog', 'ordering', 'payment']:
        env['ORDERING_RPC_KEY'] = cfg['ordering_key']
    if name in cfg['db_passwords']:
        env['DATABASE_URL'] = 'postgres://shop_' + name + ':' + cfg['db_passwords'][name] + '@127.0.0.1:' + str(ports['postgres']) + '/' + name + '?sslmode=disable'
    if name == 'identity':
        env.update(BOOTSTRAP_ADMIN_EMAIL=cfg['admin_email'], BOOTSTRAP_ADMIN_PASSWORD=cfg['admin_password'])
    if name == 'payment':
        env.update(payment_settings())
    if name in ['ordering', 'gateway']:
        env.update(CATALOG_ADDR='127.0.0.1:' + str(ports['catalog']))
    if name == 'ordering':
        env.update(PAYMENT_ADDR='127.0.0.1:' + str(ports['payment']), PAYMENT_POLL_INTERVAL='1s')
    if name == 'gateway':
        env.update(IDENTITY_ADDR='127.0.0.1:' + str(ports['identity']), ORDERING_ADDR='127.0.0.1:' + str(ports['ordering']),
                   TLS_CERT_FILE=str(ROOT / '.local/certs/localhost.crt'), TLS_KEY_FILE=str(ROOT / '.local/certs/localhost.key'))
        dist = ROOT.parent / 'frontend/dist'
        if (dist / 'index.html').is_file():
            env.setdefault('WEB_ROOT', str(dist))
    return env

def wait_service(cfg, name):
    target = '127.0.0.1:' + str(cfg['ports'][name])
    for _ in range(120):
        pid = pids().get(name)
        if pid and not owned(pid, name):
            raise RuntimeError(name + ' exited; see .local/dev/' + name + '.log')
        try:
            args = [str(ROOT / 'bin/healthprobe')]
            if name == 'gateway':
                args += ['-url', 'https://localhost:' + str(cfg['ports'][name]) + '/ready', '-ca', str(ROOT / '.local/certs/localhost.crt')]
            else:
                args += ['-grpc', target]
            if subprocess.run(args, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
                return
        except Exception:
            pass
        time.sleep(0.25)
    raise RuntimeError(name + ' readiness timed out')

def start_service(cfg, name):
    data = pids()
    if data.get(name) and owned(data[name], name):
        wait_service(cfg, name)
        return
    with socket.socket() as sock:
        # Match Go/PostgreSQL listener semantics: TIME_WAIT after a clean stop
        # must not be mistaken for another live process owning this port.
        sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            sock.bind(('127.0.0.1', cfg['ports'][name]))
        except OSError:
            raise RuntimeError(name + ' port is already in use; no existing process was stopped')
    with (RUN / (name + '.log')).open('ab') as log:
        proc = subprocess.Popen([str(ROOT / 'bin' / name)], cwd=ROOT, env=service_env(cfg, name), stdout=log, stderr=log, start_new_session=True)
    data[name] = proc.pid
    save_pids(data)
    wait_service(cfg, name)
    print(name + ': ready', flush=True)

def pg_running(cfg):
    return subprocess.run([str(Path(cfg['pg_bin']) / 'pg_ctl'), '-D', str(RUN / 'postgres'), 'status'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0

def setup_postgres(cfg):
    data = RUN / 'postgres'
    if not (data / 'PG_VERSION').exists():
        pw = RUN / 'postgres.pw'
        pw.write_text(cfg['pg_password'])
        pw.chmod(0o600)
        try:
            pg_command(cfg, 'initdb', '-D', str(data), '-U', 'shop_dev_admin', '--auth-local=trust', '--auth-host=scram-sha-256', '--pwfile=' + str(pw), '--encoding=UTF8', '--locale=C', stdout=subprocess.DEVNULL)
        finally:
            pw.unlink(missing_ok=True)
    if not pg_running(cfg):
        with socket.socket() as sock:
            sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            try:
                sock.bind(('127.0.0.1', cfg['ports']['postgres']))
            except OSError:
                raise RuntimeError('PostgreSQL test port is in use; existing databases were not touched')
        pg_command(cfg, 'pg_ctl', '-D', str(data), '-l', str(RUN / 'postgres.log'), '-o', '-h 127.0.0.1 -p ' + str(cfg['ports']['postgres']) + ' -k ' + str(RUN), '-w', 'start', stdout=subprocess.DEVNULL)
    for name, password in cfg['db_passwords'].items():
        role = 'shop_' + name
        if sql(cfg, 'SELECT count(*) FROM pg_roles WHERE rolname=' + quote(role)) == '0':
            sql(cfg, 'CREATE ROLE ' + role + ' LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD ' + quote(password))
        if sql(cfg, 'SELECT count(*) FROM pg_database WHERE datname=' + quote(name)) == '0':
            sql(cfg, 'CREATE DATABASE ' + name + ' OWNER ' + role)
        sql(cfg, 'REVOKE ALL ON DATABASE ' + name + ' FROM PUBLIC; GRANT CONNECT ON DATABASE ' + name + ' TO ' + role)
        sql(cfg, 'REVOKE ALL ON SCHEMA public FROM PUBLIC; GRANT ALL ON SCHEMA public TO ' + role, database=name)
    print('isolated PostgreSQL and four databases: ready', flush=True)

def up(cfg):
    settings = payment_settings()
    for name in list(pids()):
        if name not in NAMES:
            stop_service(name)
    for name in NAMES + ['healthprobe', 'devcert']:
        if not (ROOT / 'bin' / name).is_file():
            raise RuntimeError('Run make build first')
    certs = ROOT / '.local/certs'
    if not (certs / 'localhost.crt').exists():
        subprocess.run([str(ROOT / 'bin/devcert'), str(certs)], check=True)
    setup_postgres(cfg)
    for name in NAMES:
        start_service(cfg, name)
    variables = {'BASE_URL': 'https://localhost:' + str(cfg['ports']['gateway']), 'CACERT': str(certs / 'localhost.crt'),
                 'ADMIN_EMAIL': cfg['admin_email'], 'ADMIN_PASSWORD': cfg['admin_password']}
    env_file = ROOT / '.local/dev.env'
    env_file.write_text(''.join('export ' + key + '=' + shlex.quote(val) + '\n' for key, val in variables.items()))
    env_file.chmod(0o600)
    print('API ready at ' + variables['BASE_URL'] + '. Credentials: backend/.local/dev.env (private file).')
    print('Payment provider: ' + settings['YOOKASSA_API_URL'] + ' (test shop).')

def down(cfg):
    for name in reversed(list(dict.fromkeys(NAMES + list(pids())))):
        stop_service(name)
    if pg_running(cfg):
        pg_command(cfg, 'pg_ctl', '-D', str(RUN / 'postgres'), '-m', 'fast', '-w', 'stop', stdout=subprocess.DEVNULL)
    print('Development processes stopped; data preserved.')

def main():
    cfg = load_config()
    command = sys.argv[1] if len(sys.argv) > 1 else 'status'
    if command == 'up':
        up(cfg)
    elif command == 'down':
        down(cfg)
    elif command == 'restart' and len(sys.argv) == 3 and sys.argv[2] in NAMES:
        stop_service(sys.argv[2])
        start_service(cfg, sys.argv[2])
    elif command == 'status':
        print('PostgreSQL:', 'running' if pg_running(cfg) else 'stopped')
        for name in NAMES:
            print(name + ':', 'running' if pids().get(name) and owned(pids()[name], name) else 'stopped')
    else:
        raise RuntimeError('Usage: dev.py up|down|status|restart SERVICE')

if __name__ == '__main__':
    try:
        main()
    except (RuntimeError, subprocess.CalledProcessError) as error:
        print(str(error), file=sys.stderr)
        sys.exit(1)

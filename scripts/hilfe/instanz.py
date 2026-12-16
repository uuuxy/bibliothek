# Wegwerf-Instanz für die Aufnahmen der Hilfe: Backend aus diesem Repository, frontend/dist als Kopie, Postgres im
# Container auf frischer Datenbank. Aufruf: instanz.py start <Ablage> [dist-Ordner] | stop <Ablage>.
# Vorher im Ordner frontend `npm run build`. Die Geheimnisse sind die Platzhalter aus docker-compose.local.yml.
import os, shutil, signal, subprocess, sys, time, urllib.request

# Arbeitsbaum, aus dem Backend, schema.sql und migrations stammen: INSTANZ_REPO, sonst dieses Repository.
R = os.environ.get('INSTANZ_REPO') or os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
# Die Ports lassen sich umstellen, wenn ein anderes Programm sie belegt.
NAME, PORT, DBPORT = 'hilfe-lauf', os.environ.get('INSTANZ_PORT', '8101'), os.environ.get('INSTANZ_DBPORT', '55483')


def stoppe(ziel):
    pid = os.path.join(ziel, 'backend.pid')
    if os.path.exists(pid):
        try:
            os.killpg(int(open(pid).read()), signal.SIGTERM)
        except ProcessLookupError:
            pass
        os.remove(pid)
    # -v nimmt das anonyme Volume des Postgres-Abbilds mit; ohne bliebe nach jedem Lauf eine Datenbank verwaist auf der Platte.
    subprocess.run(['docker', 'rm', '-f', '-v', NAME], capture_output=True)
    # Ein Backend aus einer anderen Ablage hält sonst den Port: Der neue Prozess endet still, und /health antwortet der alte.
    for p in subprocess.run(['lsof', '-ti', f'tcp:{PORT}', '-sTCP:LISTEN'], capture_output=True, text=True).stdout.split():
        os.kill(int(p), signal.SIGTERM)
    time.sleep(1)


def starte(ziel, dist):
    stoppe(ziel)
    lauf_d = os.path.join(ziel, 'lauf')
    os.makedirs(os.path.join(lauf_d, 'frontend'), exist_ok=True)
    ueber = [f"-overlay={os.environ['INSTANZ_OVERLAY']}"] if os.environ.get('INSTANZ_OVERLAY') else []
    subprocess.run(['go', 'build', *ueber, '-o', os.path.join(lauf_d, 'main'), './cmd/server'], cwd=R, check=True)
    ziel_dist = os.path.join(lauf_d, 'frontend', 'dist')
    shutil.rmtree(ziel_dist, ignore_errors=True)
    shutil.copytree(dist, ziel_dist)
    for n in ['migrations', 'schema.sql']:
        p = os.path.join(lauf_d, n)
        if not os.path.lexists(p):
            os.symlink(os.path.join(R, n), p)
    # /app/uploads des Containers ist der Ordner, aus dem das Backend ausliefert: Die Tests mit Cover
    # (seedCoverDatei, docker exec) legen dort ihr Bild ab.
    os.makedirs(os.path.join(lauf_d, 'uploads'), exist_ok=True)
    subprocess.run(['docker', 'run', '-d', '--name', NAME, '-v', f"{os.path.join(lauf_d, 'uploads')}:/app/uploads", '-p', f'127.0.0.1:{DBPORT}:5432', '-e', 'POSTGRES_PASSWORD=test', '-e', 'POSTGRES_DB=bibliothek', 'postgres:18-alpine'], check=True, capture_output=True)
    for _ in range(120):
        ok = subprocess.run(['docker', 'exec', NAME, 'psql', '-U', 'postgres', '-d', 'bibliothek', '-Atc', 'select 1'], capture_output=True, text=True)
        if ok.returncode == 0 and ok.stdout.strip() == '1':
            break
        time.sleep(0.5)
    time.sleep(2)
    env = dict(os.environ)
    env.update(JWT_SECRET='local-dev-jwt-secret-min-32-characters', APP_ENCRYPTION_KEY='super-secure-aes-key-32-chars-ok',
               PORT=PORT, RATE_LIMIT='100000', APP_ENV='local', DATABASE_URL=f'postgres://postgres:test@127.0.0.1:{DBPORT}/bibliothek?sslmode=disable',
               INITIAL_ADMIN_EMAIL='admin@schule.example', IMAP_HOST='mock', SELBSTANMELDUNG_DOMAIN='test.local', BACKUP_DIR=os.path.join(ziel, 'backup'))
    for k in ['SMTP_HOST', 'SMTP_PORT', 'TEST_DATABASE_URL', 'BACKUP_ENCRYPTION_KEY']:
        env.pop(k, None)
    env.update(json_zusatz())
    log = open(os.path.join(ziel, 'backend.log'), 'a')
    p = subprocess.Popen([os.path.join(lauf_d, 'main')], cwd=lauf_d, env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
    open(os.path.join(ziel, 'backend.pid'), 'w').write(str(p.pid))
    for _ in range(120):
        if p.poll() is not None:
            print('Backend beendet, siehe backend.log', flush=True)
            sys.exit(2)
        try:
            if urllib.request.urlopen(f'http://localhost:{PORT}/health', timeout=2).status == 200:
                print(f'Instanz läuft: http://localhost:{PORT}, Container {NAME}', flush=True)
                return
        except Exception:
            time.sleep(1)
    print('Backend nicht bereit', flush=True)
    sys.exit(2)


def json_zusatz():
    # Zusätzliche Umgebung für einen Lauf, etwa COOKIE_SECURE hinter TLS: INSTANZ_ENV="A=1 B=2".
    paare = (p.split('=', 1) for p in os.environ.get('INSTANZ_ENV', '').split())
    return dict(paare)


if __name__ == '__main__':
    aktion, ziel = sys.argv[1:3]
    os.makedirs(ziel, exist_ok=True)
    if aktion == 'stop':
        stoppe(ziel)
    else:
        starte(ziel, sys.argv[3] if len(sys.argv) > 3 else os.path.join(R, 'frontend', 'dist'))

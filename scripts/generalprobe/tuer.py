"""Der Weg zum Programm für die Proben (scripts/generalprobe/generalprobe.sh).

Läuft in einem Container am Netz „intern" und spricht mit dem Backend so, wie die Oberfläche es
tut: GET /api/csrf-token, POST /login, danach mit Cookie und CSRF-Token. Gibt nie ein Leserfeld aus.
"""
import http.cookiejar
import json
import time
import urllib.error
import urllib.request

BASE = "http://bibliothek-backend-probe:8086"
# Das Backend setzt jedes Cookie mit Secure, die Probe spricht im abgeschotteten Netz ohne TLS mit
# ihm. Ein Browser schickte die Cookies hier nicht zurück; die Probe muss es, um wie die Theke zu
# arbeiten.
cj = http.cookiejar.CookieJar(http.cookiejar.DefaultCookiePolicy(secure_protocols=("https", "http")))
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))
fehler = []


def sende(methode, pfad, daten=None, typ=None):
    """Schickt eine Anfrage; liefert Status, Inhalt und Dauer in Millisekunden."""
    r = urllib.request.Request(BASE + pfad, data=daten, method=methode)
    if typ:
        r.add_header("Content-Type", typ)
    if methode != "GET":
        r.add_header("X-CSRF-Token", next((c.value for c in cj if c.name == "csrf_token"), ""))
    t = time.time()
    try:
        antwort = op.open(r, timeout=300)
        code, inhalt = antwort.status, antwort.read()
    except urllib.error.HTTPError as e:
        code, inhalt = e.code, e.read()
    return code, inhalt, round((time.time() - t) * 1000)


def req(methode, pfad, body=None, roh=False):
    daten = json.dumps(body).encode() if body is not None else None
    code, inhalt, ms = sende(methode, pfad, daten, "application/json" if daten is not None else None)
    if roh:
        return code, inhalt, ms
    try:
        return code, json.loads(inhalt or b"null"), ms
    except ValueError:
        return code, None, ms


def pruefe(bedingung, text):
    print(f"  {'ok ' if bedingung else 'ABWEICHUNG'}  {text}")
    if not bedingung:
        fehler.append(text)


def melde_an():
    req("GET", "/api/csrf-token")
    code, _, _ = req("POST", "/login", {"email": "probe-admin@test.local", "password": "probe"})
    pruefe(code == 200, f"Anmeldung (IMAP-Attrappe): HTTP {code}")

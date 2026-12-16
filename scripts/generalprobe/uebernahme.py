"""Übernahme der Generalprobe (scripts/generalprobe/generalprobe.sh): spielt das Paket über die Türen
der Seite „Übernahme aus der bisherigen Bibliothekssoftware" ein — falsches Passwort, Übernahme ohne Probelauf, Probelauf,
Übernahme, zweiter Versuch.

Gibt nur Zahlen aus, nie einen Namen. Das Passwort steht in ALTSOFTWARE_PASSWORT. Das Ergebnis steht in
/probe/uebernahme.json, das Protokoll, das Namen nennen kann, in /probe/protokoll.txt. Rückgabe 1,
wenn eine Prüfung scheitert.
"""
import json
import os
import sys
import time
import uuid

from tuer import fehler, melde_an, pruefe, req, sende

PFAD = "/api/import/altsoftware-paket"
PASSWORT = os.environ["ALTSOFTWARE_PASSWORT"]
with open("/paket/Uebernahme.altsoftware", "rb") as f:
    DATEI = f.read()


def schicke(passwort, probelauf):
    grenze = uuid.uuid4().hex
    rumpf = b""
    for name, wert in (("passwort", passwort), ("probelauf", probelauf)):
        rumpf += f'--{grenze}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{wert}\r\n'.encode()
    rumpf += (f'--{grenze}\r\nContent-Disposition: form-data; name="file"; filename="Uebernahme.altsoftware"\r\n'
              "Content-Type: application/octet-stream\r\n\r\n").encode() + DATEI + f"\r\n--{grenze}--\r\n".encode()
    code, _, _ = sende("POST", PFAD, rumpf, f"multipart/form-data; boundary={grenze}")
    return code


def stand():
    code, s, _ = req("GET", PFAD)
    return s if code == 200 and isinstance(s, dict) else {}


def warte():
    start = time.time()
    while (s := stand()).get("laeuft"):
        time.sleep(1)
    return s, round(time.time() - start)


melde_an()
s = stand()
pruefe(s.get("leer") is True and not s.get("ergebnis"), "leeres Programm, die Seite zeigt die Übernahme")
pruefe(schicke("falsch", "true") == 400, "falsches Passwort abgewiesen")
pruefe(schicke(PASSWORT, "false") == 409, "Übernahme ohne Probelauf abgewiesen")

zahlen = {}
PROBELAUF, UEBERNAHME = "Probelauf", "Übernahme"
for lauf, artikel, probelauf in ((PROBELAUF, "dem", "true"), (UEBERNAHME, "der", "false")):
    code = schicke(PASSWORT, probelauf)
    s, sekunden = warte()
    e = s.get("ergebnis") or {}
    pruefe(code == 202 and e and not e["meldung"], f"{lauf}: HTTP {code}, {sekunden} s")
    zahlen[lauf] = {k: v for k, v in e.items() if isinstance(v, int) and not isinstance(v, bool)}
    pruefe(s.get("leer") is (probelauf == "true"), f"nach {artikel} {lauf} gilt das Programm als {'leer' if s.get('leer') else 'belegt'}")
pruefe(zahlen[PROBELAUF] == zahlen[UEBERNAHME], "der Probelauf nennt dieselben Zahlen wie die Übernahme")
for name, wert in zahlen[UEBERNAHME].items():
    print(f"  {wert:>8}  {name}")

code, protokoll, _ = req("GET", PFAD + "/protokoll", roh=True)
pruefe(code == 200 and protokoll, "Protokoll abrufbar")
with open("/probe/protokoll.txt", "wb") as f:
    f.write(protokoll or b"")
pruefe(schicke(PASSWORT, "true") == 409, "ein zweites Mal abgewiesen: Das Programm ist belegt")

with open("/probe/uebernahme.json", "w", encoding="utf-8") as f:
    json.dump(zahlen[UEBERNAHME], f)
sys.exit(1 if fehler else 0)

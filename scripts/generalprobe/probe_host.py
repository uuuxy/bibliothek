"""Helfer der Generalprobe auf dem Rechner (scripts/generalprobe/generalprobe.sh).

Gibt nie einen Namen aus: nur Nummern, Zählungen und Gruppenbezeichnungen.

  zeilen     VERZ TABELLE                 Zeilen einer Tabelle
  stichprobe VERZ VERLIEHEN AUS           Etikettenwerte je Stellenzahl, dazu ein verliehenes Buch
  protokoll  LOG                          Protokoll der Übernahme nach Schwere und Grund gezählt
  leerraum   VERZ                         Titel mit zwei Leerzeichen in Folge oder geschütztem Leerzeichen
  auflage    VERZ DBLISTE                 Titel, deren Auflage in der Datenbank anders steht als in Altsoftware
  anschrift  VERZ DBLISTE                 Schüler, deren Anschrift in der Datenbank anders steht als in Altsoftware
  exemplar   VERZ DBLISTE                 Exemplare, deren Hinweis oder Eigentum anders steht als in Altsoftware
"""
import csv
import json
import random
import re
import sys
from collections import Counter

csv.field_size_limit(10**9)

# Altsoftwares Spalte Barcode ist der EAN-13 in EAN-Schrift-Setzform (docs/SCRIPTS.md, Abschnitt 1):
# „7 *qjpöpö#-yxccv*" — die Tastaturreihen stehen für die Ziffern 1…9, 0. Hier unabhängig von
# altsoftware.etikettZiffern gelesen: Die Probe soll prüfen, ob der Wert vom Etikett an der Theke
# ein Buch findet, nicht ob der Code mit sich selbst übereinstimmt.
ZIFFER = {z: (i + 1) % 10 for reihe in ("qwertzuiop", "asdfghjklö", "yxcvbnm,.-") for i, z in enumerate(reihe)}
SETZFORM = re.compile(r"^(\d) \*(.{6})#(.{4})(.)(.)\*$")


def etikett(roh):
    m = SETZFORM.match((roh or "").strip())
    if not m:
        return None
    try:
        return m.group(1) + "".join(str(ZIFFER[z]) for z in "".join(m.groups()[1:]))
    except KeyError:
        return None


def zeilen(verz, tabelle):
    with open(f"{verz}/{tabelle}.csv", encoding="utf-8", newline="") as f:
        print(sum(1 for _ in csv.DictReader(f)))


def stichprobe(verz, verliehen_pfad, aus):
    verliehen = {z.strip() for z in open(verliehen_pfad, encoding="utf-8") if z.strip()}
    frei, offen = {}, []
    with open(verz + "/exemplar.csv", encoding="utf-8", newline="") as f:
        for r in csv.DictReader(f):
            nr, scan = (r.get("Exemplarnummer") or "").strip(), etikett(r.get("Barcode"))
            if not nr or not scan:
                continue
            if nr in verliehen:
                offen.append({"nummer": nr, "scan": scan})
            # Ein Exemplar mit besonderem Status (bestellt, nicht auffindbar …) kommt gesperrt oder im
            # Zulauf an; sein Scan holt es zurück, statt „nicht ausgeliehen“ zu melden.
            elif (r.get("Status") or "").strip() in ("", "1", "2"):
                frei.setdefault(len(nr), []).append({"nummer": nr, "scan": scan})
    zufall = random.Random(28092026)
    auswahl = [e for laenge in sorted(frei) for e in zufall.sample(frei[laenge], min(3, len(frei[laenge])))]
    ergebnis = {"frei": auswahl, "verliehen": zufall.choice(offen) if offen else None}
    json.dump(ergebnis, open(aus, "w", encoding="utf-8"))
    print(f"  Stichprobe: {len(auswahl)} freie Exemplare, Stellenzahlen {sorted(frei)}; "
          f"dazu {len(offen)} verliehene")


def kopf(grund):
    """Der Anfang eines Grundes, ohne Werte: Namen stehen nur hinter „ – " oder „: "."""
    grund = re.split(r" – |: ", grund, maxsplit=1)[0]
    grund = re.sub(r"[A-Za-z0-9._%+-]{1,64}@[A-Za-z0-9.-]{1,255}", "<mail>", grund)
    grund = re.sub(r"„[^“]*“", "„…“", grund)
    grund = re.sub(r'"[^"]*"', '"…"', grund)
    grund = re.sub(r"\([^)]*\)", "(…)", grund)
    return re.sub(r"\d+", "#", grund)[:110]


def protokoll(log):
    zeile = re.compile(r'^\[[^\]]*\] (\S+) \S+ kennung=".*?(?<!\\)" grund=(.*)$')
    zaehler, unlesbar = Counter(), 0
    for z in open(log, encoding="utf-8", errors="replace"):
        m = zeile.match(z.rstrip("\n"))
        if not m:
            unlesbar += 1
            continue
        zaehler[(m.group(1), kopf(m.group(2)))] += 1
    for (schwere, grund), n in sorted(zaehler.items(), key=lambda x: (x[0][0], -x[1])):
        print(f"  {n:>6}  {schwere:<8} {grund}")
    if unlesbar:
        print(f"  {unlesbar:>6}  Zeilen in anderer Form (nicht angezeigt)")


def leerraum(verz):
    """Zählt die Titel des Pakets, deren Haupttitel die Datenbank umschreibt (Migration 160)."""
    with open(verz + "/titel.csv", encoding="utf-8", newline="") as f:
        titel = [(z.get("Haupttitel") or "").replace("¬", "").strip() for z in csv.DictReader(f)]
    print(sum(1 for t in titel if "  " in t or chr(160) in t))


def auflage(verz, db_liste):
    """Vergleicht je Titel der Datenbank die Auflage mit Altsoftwares Spalte, hier unabhängig vom Code
    der Übernahme gelesen: ein Leerzeichen zwischen den Wörtern, höchstens 50 Zeichen. Gibt aus:
    Abweichungen, verglichene Titel, Titel mit Auflage im Paket."""
    with open(verz + "/titel.csv", encoding="utf-8", newline="") as f:
        soll = {(z.get("Buchungsnummer") or "").strip(): " ".join((z.get("Auflage") or "").split())[:50]
                for z in csv.DictReader(f)}
    in_db = [json.loads(z) for z in open(db_liste, encoding="utf-8") if z.strip()]
    abweichend = sum(1 for t in in_db if t["auflage"] != soll.get(t["id"], ""))
    print(abweichend, len(in_db), sum(1 for a in soll.values() if a))


def anschrift(verz, db_liste):
    """Vergleicht je Schüler der Datenbank Straße, PLZ und Ort mit Altsoftwares Spalten. Gibt aus:
    Abweichungen, verglichene Schüler, Schüler mit Straße in der Datenbank."""
    with open(verz + "/leser.csv", encoding="utf-8", newline="") as f:
        soll = {(z.get("Buchungsnummer") or "").strip(): [(z.get(s) or "").strip() for s in ("Adresse", "PLZ", "Ort")]
                for z in csv.DictReader(f)}
    in_db = [json.loads(z) for z in open(db_liste, encoding="utf-8") if z.strip()]
    abweichend = sum(1 for s in in_db if [s["strasse"], s["plz"], s["ort"]] != soll.get(s["id"]))
    print(abweichend, len(in_db), sum(1 for s in in_db if s["strasse"]))


def hinweis_aus(zeile, angaben):
    """Der Hinweis, den ein Exemplar tragen muss: Rückgabehinweis, Ausleihtext und Bemerkung, ohne die
    ausgenommenen und ohne das, was ganz in einem anderen steht."""
    if not angaben.get("hinweise"):
        return ""
    texte = [" ".join((zeile.get(s) or "").split()) for s in ("Rückgabehinweis", "AusleihText", "Bemerkung")]
    stellen = [s.lower() for s in angaben.get("kein_hinweis") or []]
    texte = [t for t in texte if t and not any(s in t.lower() for s in stellen)]
    bleibt = []
    for t in sorted(texte, key=len, reverse=True):
        if not any(t.lower() in b.lower() for b in bleibt):
            bleibt.append(t)
    return "; ".join(t for i, t in enumerate(texte) if t in bleibt and t not in texte[:i])


def exemplar(verz, db_liste):
    """Vergleicht je Exemplar der Datenbank den Hinweis mit Altsoftwares Spalten und, wo Altsoftware keinen
    Eigentumsvermerk führt, das Eigentum mit der Erwerbungsart. Vor dem Hinweis kann in der Notiz der
    Grund einer Sperre stehen („In Altsoftware: …; …“). Gibt aus: Abweichungen, verglichene Exemplare,
    Exemplare mit Hinweis, Exemplare, die die Erwerbungsart zur Spende macht."""
    angaben = json.load(open(verz + "/paket.json", encoding="utf-8"))
    spenden = set(angaben.get("spenden") or [])
    with open(verz + "/exemplar.csv", encoding="utf-8", newline="") as f:
        soll = {(z.get("Buchungsnummer") or "").strip(): z for z in csv.DictReader(f)}
    abweichend = verglichen = mit_hinweis = gespendet = 0
    for z in open(db_liste, encoding="utf-8"):
        if not z.strip():
            continue
        e, verglichen = json.loads(z), verglichen + 1
        quelle = soll[e["id"]]
        hinweis = hinweis_aus(quelle, angaben)
        notiz = e["notiz"]
        if notiz.startswith("In Altsoftware"):
            notiz = notiz.partition("; ")[2]
        spende = (quelle.get("Erwerbungsart") or "").strip() in spenden
        ohne_vermerk = not (quelle.get("Eigentumsvermerk") or "").strip()
        mit_hinweis += bool(hinweis)
        gespendet += spende and ohne_vermerk
        abweichend += notiz != hinweis or e["hinweis"] != hinweis or (
            ohne_vermerk and e["eigentum"] != ("spende" if spende else ""))
    print(abweichend, verglichen, mit_hinweis, gespendet)


if __name__ == "__main__":
    befehl, argumente = sys.argv[1], sys.argv[2:]
    {"zeilen": lambda: zeilen(*argumente),
     "stichprobe": lambda: stichprobe(*argumente),
     "protokoll": lambda: protokoll(*argumente),
     "leerraum": lambda: leerraum(*argumente),
     "auflage": lambda: auflage(*argumente),
     "anschrift": lambda: anschrift(*argumente),
     "exemplar": lambda: exemplar(*argumente)}[befehl]()

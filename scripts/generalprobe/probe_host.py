"""Helfer der Generalprobe auf dem Rechner (scripts/generalprobe/generalprobe.sh).

Gibt nie einen Namen aus: nur Nummern, Zählungen und Gruppenbezeichnungen.

  zeilen     VERZ TABELLE                 Zeilen einer Tabelle
  stichprobe VERZ VERLIEHEN AUS           Etikettenwerte je Stellenzahl, dazu ein verliehenes Buch
  protokoll  LOG                          Protokoll der Übernahme nach Schwere und Grund gezählt
  leerraum   VERZ                         Titel mit zwei Leerzeichen in Folge oder geschütztem Leerzeichen
  auflage    VERZ DBLISTE                 Titel, deren Auflage in der Datenbank anders steht als in der bisherigen Bibliothekssoftware
  leser      VERZ DBLISTE                 Leser, deren Anschrift, Telefon, E-Mail, Bemerkung oder Kürzel anders
                                          steht als in der bisherigen Bibliothekssoftware
  titel      VERZ DBLISTE                 Titel, deren weitere Angaben anders stehen als in der bisherigen Bibliothekssoftware
  exemplar   VERZ DBLISTE                 Exemplare, deren Hinweis oder Eigentum anders steht als in der bisherigen Bibliothekssoftware
"""
import csv
import json
import random
import re
import sys
from collections import Counter

csv.field_size_limit(10**9)
TITEL_CSV = "/titel.csv"

# Die Spalte Barcode der bisherigen Bibliothekssoftware ist der EAN-13 in EAN-Schrift-Setzform (docs/SCRIPTS.md, Abschnitt 1):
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
    with open(verz + TITEL_CSV, encoding="utf-8", newline="") as f:
        titel = [(z.get("Haupttitel") or "").replace("¬", "").strip() for z in csv.DictReader(f)]
    print(sum(1 for t in titel if "  " in t or chr(160) in t))


def auflage(verz, db_liste):
    """Vergleicht je Titel der Datenbank die Auflage mit der Spalte der bisherigen Bibliothekssoftware, hier unabhängig vom Code
    der Übernahme gelesen: ein Leerzeichen zwischen den Wörtern, höchstens 50 Zeichen. Gibt aus:
    Abweichungen, verglichene Titel, Titel mit Auflage im Paket."""
    with open(verz + TITEL_CSV, encoding="utf-8", newline="") as f:
        soll = {(z.get("Buchungsnummer") or "").strip(): " ".join((z.get("Auflage") or "").split())[:50]
                for z in csv.DictReader(f)}
    in_db = [json.loads(z) for z in open(db_liste, encoding="utf-8") if z.strip()]
    abweichend = sum(1 for t in in_db if t["auflage"] != soll.get(t["id"], ""))
    print(abweichend, len(in_db), sum(1 for a in soll.values() if a))


def saeubere(wert):
    return " ".join((wert or "").split())


def verbunden(texte):
    """Die Texte ohne die leeren und ohne das, was ganz in einem anderen steht, in ihrer Reihenfolge."""
    texte = [t for t in texte if t and t != "0"]
    bleibt = []
    for t in sorted(texte, key=len, reverse=True):
        if not any(t.lower() in b.lower() for b in bleibt):
            bleibt.append(t)
    return "; ".join(t for i, t in enumerate(texte) if t in bleibt and t not in texte[:i])


def kuerzel_aus(zeile):
    """Das Kürzel: der Titel des Lesers, ohne ihn der zweite; zwei bis vier Buchstaben."""
    for spalte in ("Titel", "Titel2"):
        wert = (zeile.get(spalte) or "").strip()
        if wert:
            return wert if re.fullmatch(r"[A-Za-zÄÖÜäöüß]{2,4}", wert) else ""
    return ""


def leser(verz, db_liste):
    """Vergleicht je Leser der Datenbank, was die bisherige Bibliothekssoftware über ihn führt; zugeordnet wird über die
    Buchungsnummer (Schüler) oder die Karte (Kollegium). Das Kollegium führt keine Anschrift. Gibt aus: Abweichungen, verglichene Leser, mit Straße, mit Telefon, mit E-Mail, mit
    Bemerkung, mit Kürzel."""
    quelle = {}
    with open(verz + "/leser.csv", encoding="utf-8", newline="") as f:
        for z in csv.DictReader(f):
            quelle[(z.get("Buchungsnummer") or "").strip()] = z
    with open(verz + "/fremdlesernummer.csv", encoding="utf-8", newline="") as f:
        karte = {z["FremdNummer"].strip(): z["Leser"].strip() for z in csv.DictReader(f)}
    haeufig = Counter(kuerzel_aus(z).lower() for z in quelle.values())
    zahlen = Counter()
    for zeile in open(db_liste, encoding="utf-8"):
        if not zeile.strip():
            continue
        ist = json.loads(zeile)
        z = quelle[ist["id"] or karte[ist["ausweis"]]]
        schueler = ist["art"] == "schueler"
        mail = (z.get("eMail") or "").strip().lower()
        kuerzel = kuerzel_aus(z)
        soll = {
            "strasse": saeubere(z.get("Adresse")) if schueler else "", "plz": (z.get("PLZ") or "").strip() if schueler else "",
            "ort": saeubere(z.get("Ort")) if schueler else "",
            "telefon": "; ".join(dict.fromkeys(
                t for t in (saeubere(z.get(s)) for s in ("Telefon", "Mobiltelefon")) if t and t != "0")),
            "email": mail if schueler else "",
            "bemerkung": verbunden([saeubere(z.get(s)) for s in ("Bemerkung", "Info", "Info2", "Info3")]),
            "kuerzel": kuerzel if not schueler and ist["konto"] and haeufig[kuerzel.lower()] == 1 else "",
        }
        zahlen["verglichen"] += 1
        zahlen["abweichend"] += any(saeubere(ist[k]) != saeubere(v) for k, v in soll.items())
        for feld in soll:
            zahlen[feld] += bool(ist[feld])
    print(*(zahlen[k] for k in ("abweichend", "verglichen", "strasse", "telefon", "email", "bemerkung", "kuerzel")))


TITELANGABEN = {
    "Annotation": "altsoftware_annotation", "Umfang": "altsoftware_umfang", "Beigaben": "altsoftware_beigaben",
    "Illustrationsangaben": "altsoftware_illustrationen", "Altersbeschraenkung": "altsoftware_altersfreigabe",
    "Reihenvermerk": "altsoftware_reihenvermerk", "Ort": "altsoftware_erscheinungsort", "Fussnote": "altsoftware_fussnote",
    "Bemerkung": "altsoftware_bemerkung", "Rueckgabehinweis": "altsoftware_hinweis", "DontWopac": "altsoftware_nicht_im_webkatalog",
}


def titel(verz, db_liste):
    """Vergleicht je Titel die Angaben, für die das Programm kein Feld hat, Reihe und Sprache als Wort.
    Gibt aus: Abweichungen, verglichene Titel, Titel mit mindestens einer Angabe, mit Reihe."""
    def namen(tabelle):
        try:
            with open(f"{verz}/{tabelle.lower()}.csv", encoding="utf-8", newline="") as f:
                return {z["Buchungsnummer"].strip(): z[tabelle] for z in csv.DictReader(f)}
        except FileNotFoundError:
            return {}
    nachschlagen = {"Reihe": namen("Reihe"), "Sprache": namen("Sprache")}
    soll = {}
    with open(verz + TITEL_CSV, encoding="utf-8", newline="") as f:
        for z in csv.DictReader(f):
            werte = {ziel: (z.get(spalte) or "") for spalte, ziel in TITELANGABEN.items()}
            for spalte, tabelle in nachschlagen.items():
                werte["altsoftware_" + spalte.lower()] = tabelle.get((z.get(spalte) or "").strip(), "")
            werte = {k: saeubere(v.replace("¬", "")) for k, v in werte.items()}
            soll[z["Buchungsnummer"].strip()] = {k: v for k, v in werte.items() if v and v != "0"}
    isbn = {}
    with open(verz + TITEL_CSV, encoding="utf-8", newline="") as f:
        for z in csv.DictReader(f):
            isbn[z["Buchungsnummer"].strip()] = (z.get("ISBN") or "").strip() or (z.get("ISBN10") or "").strip()
    abweichend = verglichen = mit = reihe = 0
    for zeile in open(db_liste, encoding="utf-8"):
        if not zeile.strip():
            continue
        eigen, verglichen = json.loads(zeile), verglichen + 1
        ist = {k: saeubere(v) for k, v in eigen.items() if k.startswith("altsoftware_") and k != "altsoftware_id"}
        # Eine ISBN, die doppelt ist oder falsch, steht hier statt am Titel.
        ohne_platz = ist.pop("altsoftware_isbn", "")
        abweichend += ist != soll.get(eigen["altsoftware_id"], {}) or (
            ohne_platz != ("" if eigen["isbn"] else saeubere(isbn.get(eigen["altsoftware_id"]))))
        mit += bool(ist)
        reihe += "altsoftware_reihe" in ist
    print(abweichend, verglichen, mit, reihe)


def hinweis_aus(zeile, titelhinweis):
    """Der Hinweis, den ein Exemplar tragen muss: Rückgabehinweis, Ausleihtext und Bemerkung, dahinter der
    Hinweis am Titel, ohne das, was ganz in einem anderen steht."""
    return verbunden([saeubere(zeile.get(s)) for s in ("Rückgabehinweis", "AusleihText", "Bemerkung")] + [titelhinweis])


def exemplar(verz, db_liste):
    """Vergleicht je Exemplar der Datenbank den Hinweis mit den Spalten der bisherigen Bibliothekssoftware und, wo die bisherige Bibliothekssoftware keinen
    Eigentumsvermerk führt, das Eigentum mit der Erwerbungsart. Vor dem Hinweis kann in der Notiz der
    Grund einer Sperre stehen („In der bisherigen Bibliothekssoftware: …; …“), der Lieferant steht mit Namen. Gibt aus: Abweichungen, verglichene Exemplare,
    Exemplare mit Hinweis, Exemplare, die die Erwerbungsart zur Spende macht."""
    angaben = json.load(open(verz + "/paket.json", encoding="utf-8"))
    spenden = set(angaben.get("spenden") or [])
    with open(verz + "/exemplar.csv", encoding="utf-8", newline="") as f:
        soll = {(z.get("Buchungsnummer") or "").strip(): z for z in csv.DictReader(f)}
    with open(verz + TITEL_CSV, encoding="utf-8", newline="") as f:
        titelhinweise = {z["Buchungsnummer"].strip(): saeubere(z.get("Rueckgabehinweis")) for z in csv.DictReader(f)}
    try:
        with open(verz + "/lieferant.csv", encoding="utf-8", newline="") as f:
            lieferanten = {z["Buchungsnummer"].strip(): saeubere(z["Name"]) for z in csv.DictReader(f)}
    except FileNotFoundError:
        lieferanten = {}
    abweichend = verglichen = mit_hinweis = gespendet = 0
    for z in open(db_liste, encoding="utf-8"):
        if not z.strip():
            continue
        e, verglichen = json.loads(z), verglichen + 1
        quelle = soll[e["id"]]
        hinweis = hinweis_aus(quelle, titelhinweise.get(quelle["Titel"].strip(), ""))
        notiz = e["notiz"]
        if notiz.startswith("In der bisherigen Bibliothekssoftware"):
            notiz = notiz.partition("; ")[2]
        spende = (quelle.get("Erwerbungsart") or "").strip() in spenden
        ohne_vermerk = not (quelle.get("Eigentumsvermerk") or "").strip()
        mit_hinweis += bool(hinweis)
        gespendet += spende and ohne_vermerk
        abweichend += notiz != hinweis or e["hinweis"] != hinweis or (
            saeubere(e["lieferant"]) != lieferanten.get((quelle.get("Lieferant") or "").strip(), "")) or (
            ohne_vermerk and e["eigentum"] != ("spende" if spende else ""))
    print(abweichend, verglichen, mit_hinweis, gespendet)


if __name__ == "__main__":
    befehl, argumente = sys.argv[1], sys.argv[2:]
    {"zeilen": lambda: zeilen(*argumente),
     "stichprobe": lambda: stichprobe(*argumente),
     "protokoll": lambda: protokoll(*argumente),
     "leerraum": lambda: leerraum(*argumente),
     "auflage": lambda: auflage(*argumente),
     "leser": lambda: leser(*argumente),
     "titel": lambda: titel(*argumente),
     "exemplar": lambda: exemplar(*argumente)}[befehl]()

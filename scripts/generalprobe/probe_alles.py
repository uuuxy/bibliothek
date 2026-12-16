"""Vergleiche der Generalprobe über alles, was nicht mehr läuft oder kein Feld hat (generalprobe.sh).

Liest die Tabellen des Pakets unabhängig vom Code der Übernahme und hält sie gegen die Datenbank. Gibt nie
einen Namen aus: nur Zählungen und Tabellennamen.

  fehlende   VERZ                         Titel, auf die Exemplare zeigen und die es nicht gibt
  frueher    VERZ DBLISTE                 frühere Ausleihen, die anders stehen als in der bisherigen Bibliothekssoftware
  abgang     VERZ DBLISTE                 ausgesonderte Bücher, die anders stehen als in der bisherigen Bibliothekssoftware
  bestellung VERZ DBLISTE                 Bestellungen, deren Datum, Wert, Exemplare oder Positionen anders stehen
  altdaten   VERZ DBLISTE LESERLISTE      jede Zeile und Spalte jeder Tabelle
"""
import csv
import html
import io
import json
import re
import sys
from collections import Counter, defaultdict
from datetime import date
from decimal import ROUND_HALF_UP, Decimal
from pathlib import Path

csv.field_size_limit(10**9)


def tabelle(verz, name):
    pfad = Path(verz) / f"{name.lower()}.csv"
    if not pfad.exists():
        return []
    with open(pfad, encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f))


def tag(wert):
    m = re.match(r"(\d\d)/(\d\d)/(\d\d)(?!\d)", wert or "")
    if not m:
        return ""
    monat, tag_, jahr = (int(g) for g in m.groups())
    return date(jahr + (1900 if jahr >= 69 else 2000), monat, tag_).isoformat()


def ean(nummer, bibliothek):
    """Die Nummer des Etiketts; aus einer Null am Anfang lässt sich keins bilden, die Nummer bleibt."""
    if not bibliothek or not nummer.isdigit() or nummer[0] == "0":
        return nummer
    rumpf = nummer.ljust(7, "0") + bibliothek.rjust(4, "0") + str(len(nummer))
    summe = sum(int(z) * (3 if i % 2 else 1) for i, z in enumerate(rumpf))
    return rumpf + str(-summe % 10)


def summe(zaehler):
    return sum(zaehler.values())


def unterschied(soll, ist):
    """Was nur auf einer der beiden Seiten steht."""
    return summe(soll - ist) + summe(ist - soll)


def fehlende(verz):
    vorhanden = {z["Buchungsnummer"].strip() for z in tabelle(verz, "Titel")}
    print(len({z["Titel"].strip() for z in tabelle(verz, "Exemplar")} - vorhanden))


def frueher(verz, db_liste):
    """Was in Verleih nicht steht, muss zurückgegeben da sein. Eine Zeile ohne Rückgabedatum, zu der es dasselbe
    Buch am selben Tag beim selben Leser noch einmal gibt, ist dieselbe Ausleihe; jede andere endet mit der
    nächsten Ausgabe desselben Buchs. Dazu die letzte Ausleihe, die nur am Exemplar steht. Gibt aus: Abweichungen,
    Zeilen, davon ohne Leser."""
    verleih = tabelle(verz, "Verleih")
    laufend = {z["Buchungsnummer"].strip() for z in verleih}
    personen = {z["Buchungsnummer"].strip() for z in tabelle(verz, "Leser") if (z["Nachname"] + z["Vorname"]).strip()}
    ausgaben = defaultdict(list)
    for z in verleih:
        ausgaben[z["Exemplar"].strip()].append(tag(z["Verleihdatum"]))
    def schluessel(z):
        return z["Exemplar"].strip(), z["Leser"].strip(), tag(z["Verleihdatum"])
    historie = [z for z in tabelle(verz, "ExemplarHistorie") if z["Verleih"].strip() not in laufend]
    gefuehrt = {schluessel(z) for z in verleih} | {schluessel(z) for z in historie if tag(z["Rueckgabedatum"])}
    zeilen = []
    for z in historie:
        if not tag(z["Rueckgabedatum"]) and schluessel(z) in gefuehrt:
            continue
        gefuehrt.add(schluessel(z))
        zeilen.append(z)
    for z in zeilen:
        ausgaben[z["Exemplar"].strip()].append(tag(z["Verleihdatum"]))
    soll, ohne = Counter(), 0
    for z in zeilen:
        exemplar, am, bis = z["Exemplar"].strip(), tag(z["Verleihdatum"]), tag(z["Rueckgabedatum"])
        if not bis:
            bis = min((d for d in ausgaben[exemplar] if d > am), default=am)
        person = z["Leser"].strip()
        ohne += person not in personen
        soll[(exemplar, am, bis, person if person in personen else "")] += 1
    offen = {z["Exemplar"].strip() for z in verleih if z["Zurückgegeben"].strip().lower() not in ("1", "true", "-1")}
    for z in tabelle(verz, "Exemplar"):
        exemplar, am = z["Buchungsnummer"].strip(), tag(z.get("LetztVerlVon"))
        if am and am > max(ausgaben[exemplar], default="") and (z["Status"].strip() != "10" or exemplar in offen):
            soll[(exemplar, am, max(am, tag(z.get("LetztVerlBis"))), "")] += 1
            ohne += 1
    ist = Counter(tuple(json.loads(z)) for z in open(db_liste, encoding="utf-8") if z.strip())
    # Die Datenbank erkennt eine frühere Ausleihe nur an Frist = Rückgabe. Das trägt auch eine Zeile aus Verleih,
    # die genau am Fristtag zurückkam; sie zählt nicht zu den früheren und fällt hier heraus.
    for z in verleih:
        frist, zurueck = tag(z["Rückgabedatum"]), tag(z["IstRückgabedatum"])
        if z["Zurückgegeben"].strip().lower() in ("1", "true", "-1") and zurueck and frist == zurueck:
            person = z["Leser"].strip()
            ist[(z["Exemplar"].strip(), tag(z["Verleihdatum"]), zurueck, person if person in personen else "")] -= 1
    print(unterschied(soll, +ist), summe(soll), ohne)


def abgang(verz, db_liste):
    """Gibt aus: Abweichungen, Bücher, nie eingetroffene."""
    bibliotheken = {z["Bibliotheksnummer"].strip() for z in tabelle(verz, "Exemplar")}
    bibliothek = bibliotheken.pop() if len(bibliotheken) == 1 else ""
    soll, nie = Counter(), 0
    for z in tabelle(verz, "Abgang"):
        if z["Status"].strip() in ("3", "7", "10"):
            nie += 1
            continue
        nummer = z["Exemplarnummer"].strip()
        titel = " ".join(z["Haupttitel"].replace("¬", "").split()) or f"[ohne Titel, die bisherige Bibliothekssoftware {z['Buchungsnummer'].strip()}]"
        signatur = z["Systematik"].strip()
        soll[(ean(nummer, bibliothek), titel, "" if signatur == "0" else signatur,
              tag(z["Zugangsdatum"]), tag(z["Abgangsdatum"]))] += 1
    ist = Counter(tuple(json.loads(z)) for z in open(db_liste, encoding="utf-8") if z.strip())
    print(unterschied(soll, ist), summe(soll), nie)


def betrag(text):
    """Ein Betrag oder ein Rabatt, genau gerechnet; deutsch mit Tausenderpunkt oder mit Punkt als Komma."""
    text = text.strip()
    text = text.replace(".", "").replace(",", ".") if "," in text else text
    return Decimal(text) if re.fullmatch(r"\d+(\.\d*)?", text) else Decimal(0)


def sauber(text):
    return " ".join(text.replace("¬", "").split())


def positionen(dokument, exemplare, titelnamen):
    """Die Zeilen einer Bestellung: Titel, ISBN, Menge, Preis nach Rabatt, Titelnummer in der bisherigen Bibliothekssoftware. Eine Nummer im
    Dokument meint nur ein Exemplar dieser Bestellung; was darin fehlt, füllt die Zeile seines Titels."""
    titel_der = {z["Exemplarnummer"].strip(): z["Titel"].strip() for z in exemplare}
    zeilen, genannt = [], set()
    for art, attribute in re.findall(r"<(Position|Ex)\b([^<>]*)>", dokument):
        a = {k: html.unescape(v).strip() for k, v in re.findall(r'(\w+)="([^"]*)"', attribute)}
        if art == "Position":
            preis = betrag(a.get("preis", "")) * (100 - betrag(a.get("rabatt", ""))) / 100
            zeilen.append({"titel": sauber(a.get("haupttitel", "")) or "[ohne Titel]", "isbn": a.get("isbn", ""),
                           "menge": int(a["menge"]) if a.get("menge", "").isdigit() else 0,
                           "preis": preis.quantize(Decimal("0.01"), ROUND_HALF_UP), "nummer": "", "ex": 0, "neu": False})
        elif zeilen and a.get("en"):
            genannt.add(a["en"])
            zeilen[-1]["ex"] += 1
            zeilen[-1]["nummer"] = zeilen[-1]["nummer"] or titel_der.get(a["en"], "")
    for z in zeilen:
        z["menge"] = z["menge"] or z["ex"]
    zeilen = [z for z in zeilen if z["menge"]]
    for e in exemplare:
        if e["Exemplarnummer"].strip() in genannt:
            continue
        nummer = e["Titel"].strip()
        z = next((z for z in zeilen if z["nummer"] == nummer and (z["neu"] or nummer and z["ex"] < z["menge"])), None)
        if z is None:
            z = {"titel": titelnamen.get(nummer) or f"[ohne Titel, die bisherige Bibliothekssoftware {nummer}]", "isbn": "", "menge": 0,
                 "preis": betrag(e["Preis"]).quantize(Decimal("0.01"), ROUND_HALF_UP), "nummer": nummer, "ex": 0, "neu": True}
            zeilen.append(z)
        z["ex"] += 1
        z["menge"] = max(z["menge"], z["ex"])
    return tuple(sorted((z["titel"], z["isbn"], z["menge"], str(z["preis"]), z["nummer"]) for z in zeilen))


def bestellung(verz, db_liste):
    """Gibt aus: Abweichungen, Bestellungen, Exemplare an einer Bestellung, Positionen."""
    je_bestellung, zeilen_je = defaultdict(set), defaultdict(list)
    for z in tabelle(verz, "Exemplar"):
        if z["Status"].strip() != "10":
            je_bestellung[z["BestellungenMetaDataId"].strip()].add(z["Buchungsnummer"].strip())
            zeilen_je[z["BestellungenMetaDataId"].strip()].append(z)
    titelnamen = {z["Buchungsnummer"].strip(): sauber(z["Haupttitel"]) for z in tabelle(verz, "Titel")}
    soll, exemplare, gesamt = Counter(), 0, 0
    for z in tabelle(verz, "BestellungenMetaData"):
        if not z["BestellDatum"].strip():
            continue
        dazu = je_bestellung[z["Buchungsnummer"].strip()]
        exemplare += len(dazu)
        wert = re.search(r'bestellwert="([^"]*)"', z["DirekterwerbOrderDocument"])
        zeilen = positionen(z["DirekterwerbOrderDocument"], zeilen_je[z["Buchungsnummer"].strip()], titelnamen)
        gesamt += len(zeilen)
        soll[(tag(z["BestellDatum"]), f"{betrag(wert.group(1) if wert else '0'):.2f}", " ".join(sorted(dazu)), zeilen)] += 1
    ist = Counter()
    for z in open(db_liste, encoding="utf-8"):
        if z.strip():
            am, wert, dazu, zeilen = json.loads(z)
            ist[(am, wert, dazu, tuple(sorted(tuple(p) for p in zeilen)))] += 1
    print(unterschied(soll, ist), summe(soll), exemplare, gesamt)


GEHEIM = {"Kennwort", "Passwort", "WorkstationKey", "DirekterwerbUsername", "DirekterwerbPassword", "Loginname",
          "Loginpass", "BVOEPasswort", "SignaturZertifikat", "AES256Schluessel", "AES256Pruefwert"}
BEDIENUNG = {"Zugriff_von", "Benutzer", "WinBenutzer", "GesperrtVon"}
OHNE = {"exemplar": {"LetztLeser", "Rückgabehinweis", "AusleihText", "Bemerkung"}, "verleih": {"Leser"}, "exemplarhistorie": {"Leser", "LeserAnzeige"},
        "beleg_exemplare": {"Beleg"}}
LESER = {"leser": "Buchungsnummer", "leserschueler": "Lesernummer", "leser_akt": "Leser", "beleg": "Leser",
         "verrechnung": "Leser", "mahnhistorie": "Leser", "leseretkdaten": "Buchungsnummer"}
FREITEXT = {"verrechnung": {"Text"}, "mahnhistorie": {"Text"},
            "leseretkdaten": {"Titel", "Vorname", "Nachname", "Adresse", "PLZ", "Ort", "Abs1", "Abs2"}}
VERKNUEPFT = {"fremdlesernummer", "fremdbarcode"}


def form(zeile, weg):
    """Die gefüllten Felder einer Zeile. Den Zeilenumbruch in einem Text schreibt die Übernahme als LF."""
    return tuple(sorted((k, v.replace("\r\n", "\n")) for k, v in zeile.items() if v and k not in weg))


def geboren(wert):
    """Ein Geburtstag liegt in der Vergangenheit; die bisherige Bibliothekssoftware nennt das Jahr mit zwei Ziffern."""
    t = tag(wert)
    return f"{int(t[:4]) - 100}{t[4:]}" if t > date.today().isoformat() else t


# Feld der Person → die Spalten, deren Werte darin zusammenkommen.
FELDER = {"vorname": ["Vorname"], "nachname": ["Nachname"], "telefon": ["Telefon", "Mobiltelefon"], "strasse": ["Adresse"],
          "bemerkung": ["Bemerkung", "Info", "Info2", "Info3"], "plz": ["PLZ"], "ort": ["Ort"], "mail": ["eMail"]}


def mit_feld(zeile, person):
    """Die Spalten eines Lesers, deren Wert an seiner Zeile oder an seinem Konto steht."""
    spalten = set()
    for feld, namen in FELDER.items():
        werte = [" ".join(zeile.get(n, "").split()) for n in namen]
        if feld == "mail":
            werte = [w.lower() for w in werte]
        if all(w in ("", "0") or w in " ".join(person[feld].split()) for w in werte):
            spalten.update(namen)
    if not zeile["Geburtsdatum"].strip() or person["geburtsdatum"] and geboren(zeile["Geburtsdatum"]) == person["geburtsdatum"]:
        spalten.add("Geburtsdatum")
    if person["art"] == "schueler" and zeile["GesperrtAm"].strip():
        spalten |= {"SperrenBegründung", "GesperrtAm"}
    return spalten


def altdaten(verz, db_liste, leser_liste):
    """Gibt je abweichender Tabelle eine Zeile aus, am Ende: Abweichungen, Tabellen, Zeilen."""
    ist, zuletzt = defaultdict(Counter), {}
    for z in open(db_liste, encoding="utf-8"):
        teil = json.loads(z)
        if teil["teil"] != zuletzt.get(teil["tabelle"], 0) + 1:
            print(f"  {teil['tabelle']}: Teil {teil['teil']} folgt auf {zuletzt.get(teil['tabelle'], 0)}", file=sys.stderr)
        zuletzt[teil["tabelle"]] = teil["teil"]
        zeilen = list(csv.DictReader(io.StringIO(teil["inhalt"], newline="")))
        if len(zeilen) != teil["zeilen"]:
            print(f"  {teil['tabelle']}: Teil {teil['teil']} zählt falsch", file=sys.stderr)
        for zeile in zeilen:
            ist[teil["tabelle"].lower()][form(zeile, set())] += 1
    personen, an_leser = {}, defaultdict(Counter)
    for z in open(leser_liste, encoding="utf-8"):
        eintrag = json.loads(z)
        for person in eintrag["altdaten"]:
            nummer = person["Leser"][0]["Buchungsnummer"]
            personen[nummer] = eintrag
            for name, zeilen in person.items():
                for zeile in zeilen:
                    an_leser[name.lower()][(nummer, form(zeile, set()))] += 1
    abweichend = tabellen = gesamt = 0
    for pfad in sorted(Path(verz).glob("*.csv")):
        name = pfad.stem
        if name in VERKNUEPFT:
            continue
        weg = GEHEIM | BEDIENUNG | OHNE.get(name, set())
        soll_tabelle, soll_leser = Counter(), Counter()
        for zeile in tabelle(verz, name):
            gesamt += 1
            person = zeile.get(LESER.get(name, ""), "").strip()
            if name == "protokoll":
                zeile["Taetigkeit"] = re.sub(r"((?:Leser|LNr|[Rr]eader|R-No|; No\.|Del-No\.)\s*:?\s*)\d+", r"\1", zeile["Taetigkeit"])
            if person in personen:
                felder = mit_feld(zeile, personen[person]) if name == "leser" else {LESER[name]}
                soll_leser[(person, form(zeile, weg | felder))] += 1
            elif name != "leser":
                soll_tabelle[form(zeile, weg | {LESER.get(name, "")} | FREITEXT.get(name, set()))] += 1
        tabellen += 1
        n = unterschied(soll_tabelle, ist[name]) + unterschied(soll_leser, an_leser[name])
        if n:
            print(f"  {name}: {n} Abweichungen", file=sys.stderr)
        abweichend += n
    print(abweichend, tabellen, gesamt)


if __name__ == "__main__":
    befehl, argumente = sys.argv[1], sys.argv[2:]
    {"fehlende": fehlende, "frueher": frueher, "abgang": abgang, "bestellung": bestellung,
     "altdaten": altdaten}[befehl](*argumente)

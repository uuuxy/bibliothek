# Landesmittel und Kreismittel — Konzept

Stand: 21.12.2026

**Teil A:** Schadensersatz für verlorene und beschädigte Bücher (Abschnitte 1–6).
**Teil B:** Getrennte Töpfe in der Beschaffung — Bestellung, Rechnung, Berichte (Abschnitt 7).
Beide Teile teilen EIN Vokabular für die Mittelherkunft: `land` (Lernmittelfreiheit) und
`schultraeger` (Schülerbücherei) — `internal/pkg/mitteltopf`, `bestellungen_verlauf.mittel`.

**Was gebaut ist:** Teil A im ersten Schnitt — der Bescheid als Brief, Datenmodell mit
Nummernkreis, Staffel, Einstellungen, Erstellen aus dem Mahnwesen, Nachdruck, Übergabe und
der Rückgabe-Hook; dazu die Bewertung: Listenpreis am Titel (Migration 127, aus der DNB
gefüllt), Beschädigungsgrad am Exemplar, der gerechnete Betragsvorschlag samt Herleitung in
jedem Weg — Melde-Dialog, Bescheid aus einer Forderung, Bescheid aus einer überfälligen
Ausleihe — und die wählbare Berechnungsgrundlage. Offen sind aus Abschnitt 4.7 das
Übergabe-PDF (Etappe 2), die Rechnung für den Schulträger (Etappe 3) und der Rest der
Etappe 4 (Altbriefe abräumen). Die ausgearbeiteten Bauschritte dazu stehen in einer
früheren Fassung von OFFEN.md (4.4, 5.3, 5.4): `git show c8049cf8:docs/OFFEN.md`.
Teil B ist im ersten Schnitt gebaut (Abschnitt 7.3).

**Wie der Bescheid eingebaut ist (drei Entscheidungen, abgesprochen am 10.09.2026):** Der
Bescheid entsteht in der bestehenden Auswahlleiste des Mahnwesens und nur bei GENAU EINEM
markierten Schüler — jeder Betrag ist Ermessen, jede Referenznummer unwiderruflich. Die
Briefe stehen im vierten Reiter derselben Reiterzeile (Alle → Akut fällig → Eskaliert →
Schadensersatz), zusammen mit den Kindern, die einen Verlust oder Schaden gemeldet haben und
noch keinen Brief; die Zahl am Reiter zählt, was bei der Schule liegt. Der Erstell-Schritt
ist EIN Basis-Dialog ohne Schritte (Material 3: Vollbild ist die Form für Telefone, einen
Stepper gibt es dort nicht) und zeigt genau das, was ein Mensch entscheidet: welche Bücher,
welcher Betrag, mit der Herleitung daneben.

**Am fertigen PDF prüfen:** Zwei Fehler zeigen erst die Seiten selbst, auch bei grünen
Gates: ein Zeichen, das der Zeichensatz des PDFs nicht kennt („Ayşe" würde zu „Ay.e"), und
ein Seitenumbruch, der die Kopfzeile der Tabelle trennt. Beide Klassen haben ein Gate; für
das zweite liest `internal/pdftest` die Seiten getrennt (`TexteJeSeite`).

**Grundlage** sind vier Unterlagen der Schule: die Verfahrensbeschreibung für den
Schadensersatz bei Lernmitteln (Stand 2014), die Arbeitshilfe dazu, das verbindliche
Musteranschreiben an die Erziehungsberechtigten und eine Anforderungsliste
„Mahnverfahren". Das Verfahren steht in der bestehenden Anwendung und nimmt so viel
Bestehendes wie möglich. Zwei Randbedingungen der Schule: **Den Brief schickt das
Sekretariat** (im System als Admin angemeldet), nicht die Lernmittel-Stelle. Und es
braucht **zwei Rechnungen**, weil zwei Töpfe: Lernmittel gehören dem Land, die
Schülerbücherei ist aus Mitteln des Schulträgers beschafft.

---

## 1. Was das Verfahren der Schule verlangt (aus den Unterlagen)

### 1.1 Lernmittel (Landesmittel)

- Lernmittel bleiben Eigentum des Landes und sind spätestens beim Verlassen der Schule
  zurückzugeben. Bestehen und Höhe eines Ersatzanspruchs setzt die Schule mit einem
  förmlichen Bescheid fest.
- Bücherei-Bestände sind keine Lernmittel. Zugangsbuch und Bestandskartei sind die
  Bestandsverzeichnisse; die Bestandskartei weist Ausleihe, Rücklauf **und
  Aussonderungen** nach — also nie löschen, immer aussondern. Zustand bei Ausgabe UND
  Rückgabe prüfen.
- Bei Verlust oder Beschädigung: Sacherstattung oder ein Geldbetrag „in angemessener
  Höhe", Maßstab ist der Wiederbeschaffungswert. **Das Geld gehört auf das Konto des
  Landes für Ersatzleistungen**, die Schule bekommt es von der Schulaufsicht erstattet.
  Bei Weigerung geht der Fall an die Schulaufsicht, die den Anspruch durchsetzt.
- Barzahlung darf nur ausnahmsweise vereinnahmt werden (Quittung, binnen 14 Tagen
  weiterleiten). Auf dem Konto des Landes dürfen keine Mittel des Schulträgers geführt
  werden.
- Musteranschreiben und Arbeitshilfe: Referenznummer = Bereichs-Nr. (4) · Kassenjahr (4)
  · Schulnummer (4) · laufende Nr. (4), **je Brief, nie doppelt**. Vierwochenfrist **mit
  Datum**. Staffel über Verleihjahre, bezogen auf den **Neupreis zum Zeitpunkt des
  Verlusts** (nur im ersten Jahr auf den Kaufpreis): 1→100 %, 2→80 %, 3→60 %, 4→40 %,
  5→20 %, 6+→10 %. Die Arbeitshilfe schreibt „Nach 5 Jahren und für jedes weitere Jahr …
  insgesamt 10 %" — also ab dem SECHSTEN Verleihjahr. Zwei Fallgruppen (nicht
  zurückgegeben / so stark beschädigt, dass unbenutzbar), Unterschrift der Schulleitung,
  vorgeschriebener Schlussabsatz mit Einspruchsfrist von einem Monat. Nach Fristablauf
  Original + Buchungsbeleg an die Schulaufsicht, Kopie bleibt; **spätere Rückgabe →
  Schulaufsicht unverzüglich informieren.**
- **Keine Sperre bei Lernmitteln:** Die Sperre weiterer Ausleihen bis zur Zahlung steht in
  keiner der vorliegenden Unterlagen des Landes. Die Schule hat am 22.09.2026 entschieden:
  Für Lernmittel gibt es keinerlei automatische Sperre, auch keine übergehbare; für die
  Schülerbücherei bleibt sie. Am 28.09.2026 entschieden: auch nicht die der Ehemaligen und
  auch nicht bei der Verlängerung. Gebaut in
  `internal/service/ausleih_sperren.go` (`pruefeAusleihSperren`, `PruefeSperreAmLeser`). „Nur Überweisung, keine Barzahlung" ist
  dagegen belegt (Arbeitshilfe, Abschnitt 1).

**Zwei Dinge, die die Schule wissen muss:**

1. Die vorliegenden Unterlagen sind von **2014**. Das Musteranschreiben nennt eine Stelle,
   die es seit 2015 nicht mehr gibt; die aktuell geltende Fassung des Verfahrens ist nicht
   öffentlich. Das Sekretariat sollte sie samt aktuellem Musterschreiben bei der
   Schulaufsicht anfordern. Die Bauweise unten hält den Brieftext an EINER Stelle
   austauschbar; Struktur, Nummer, Konto und Frist dürften unverändert sein.
2. Barzahlung „in der Bibliothek" ist für Landeseigentum die **Ausnahme, nicht der Weg**.
   Die Rechnung nennt für Lernmittel das Konto des Landes (`internal/pdf/zahlungsweg.go`); der
   Mahnbrief verlangt kein Geld. Bar angenommenes Geld bleibt möglich — als Einzelfall mit Quittung, nicht als
   Weg, den ein Brief vorsieht.

### 1.2 Schülerbücherei (Mittel des Schulträgers)

- Errichtung und Ausstattung der Schülerbücherei sind Sache des Schulträgers; ihr Bestand
  gehört ihm.
- Das Benutzungsverhältnis folgt der Benutzungsordnung der Schule: zuerst
  Ersatzbeschaffung, sonst Geld in Höhe des Neuwerts.
- „Neuwert" ist der LISTENPREIS, nicht der Einkaufspreis — was ein Ersatz heute kostet. Mit
  dem Kaufpreis würde ein 2015 für 8 € beschaffter Roman mit 8 € ersetzt, obwohl er heute
  14 € kostet (`ersatzwert.BerechneNeuwert`). Die Staffel des Landes gilt hier NICHT (kein
  Altersabschlag), ein erfasster Beschädigungsgrad dagegen schon. Zur Schülerbücherei sagt
  weder der Erlass vom 17.12.2014 noch die Arbeitshilfe etwas — beide sprechen
  ausschließlich von Lehrwerken der Lernmittelfreiheit.

Folge: Für den Bestand der Schülerbücherei gibt es **keinen förmlichen Bescheid, keine
Referenznummer im Landesformat** — sondern eine gewöhnliche Rechnung/Zahlungsaufforderung
der Schule, deren Geld an den Schulträger gehört. Wohin genau (Kasse des Trägers mit
Kassenzeichen, Budgetkonto der Schule, bar mit Quittung), ist mit dem Schulträger zu
klären. Sicher ist nur: nicht auf das Konto des Landes.

---

## 2. Was die Anwendung kann (am Code nachgesehen)

| Baustein                             | Fundstelle                                                                                                                                                    | Stand                                                                                                                                                              |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Forderung anlegen                    | `internal/repository/schaden.go` (`SchadensAbfragen.Melde` beendet Ausleihe + sondert aus `BESCHAEDIGUNG`), `SchadenMeldenDialog.svelte` | ✅ inkl. Idempotenz, Schuldner aus der Ausleihe, 409 bei Neuverleih. Der Betrag ist ein gerechneter VORSCHLAG mit Herleitung — überschreibbar, denn er liegt im Ermessen der Schule.               |
| Forderung erledigen                  | `internal/api/schaden/forderung_erledigen.go`, `internal/repository/forderung_erledigen.go` (Bezahlt / Storno mit Grund, Audit, 409 bei Doppelbuchung)                                              | ✅ „Bezahlt" bedeutet **Barzahlung an der Theke**.                                                                                                              |
| Brief 2: Rechnung je Schüler         | `internal/pdf/rechnung.go`, `internal/api/schaden/rechnung.go` (alle offenen Forderungen)                                                                                                  | DIN 5008, LEFT JOINs (Geräteschaden vorgesehen), Zahlungsweg je Topf (`internal/pdf/zahlungsweg.go`), ohne Nummer und ohne Frist im Landesformat.                  |
| Brief 3: Eltern-Mahnbrief            | `internal/pdf/mahnbrief.go`, Vorlage `MAHNUNG_ELTERN`                                                                                                                  | DIN-5008-Fensterkuvert, Falzmarken, Tabelle der überfälligen Bücher — **die Bauform, die der Bescheid braucht.**                                                   |
| Mahnwesen                            | `internal/api/mahnwesen/`, `internal/repository/mahnbriefe.go`, `Mahnwesen.svelte` + `components/mahnwesen/`                                                                | Überfällige nach Klasse, Auswahl → „Mahnbriefe drucken" (Mahnstufe steigt nur beim Druck), Klassenleitungs-Mail, Sperre ab `max_overdue_days` (nur Schülerbücherei). |
| Schulstammdaten                      | `SchuleKategorie.svelte`, `einstellungen*.go`                                                                                                                 | Name, Anschrift, Eigentumsvermerk; die Angaben des Bescheids (Bereichs-Nr., Schulnummer, Aufsicht, Schulleitung, Geschäftszeichen, Zahlstelle, Bankverbindung) in der Kategorie „Schadensersatz" (`internal/repository/einstellungen.go`). |
| Preise                               | `buecher_exemplare.einkaufspreis` (aus der bisherigen Bibliothekssoftware übernommen), `erworben_am` = Zugangsdatum aus der bisherigen Bibliothekssoftware (echt, nicht Importdatum), `buecher_titel.listenpreis` und `buecher_exemplare.zustand_abwertung_prozent` (Migration 127) | ✅ Der Listenpreis kommt beim Anlegen über die ISBN aus der DNB (MARC21 020 $c) und ist von Hand überschreibbar; fehlt er, ergänzt ihn eine Bestellung mit dem Ladenpreis ihrer Position; leer heißt „nicht erfasst", dann weicht die Staffel auf den Kaufpreis aus und sagt es. |
| Ausleihhistorie je Exemplar          | `ausleihen` (Zeilen bleiben nach der Anonymisierung ohne Person)                                                                                              | Zählbar. Aus der bisherigen Bibliothekssoftware kommen auch die früheren Ausleihen, soweit seine Historie reicht, und je Exemplar die letzte; die älteren fehlen, die Zahl ist für den Altbestand zu klein (4.2).                                             |
| Volljährigkeit                       | `leser.geburtsdatum` (NULL bei Altdaten)                                                                                                                   | Anrede „Erziehungsberechtigte" vs. volljährig ableitbar.                                                                                                           |
| Rollen                               | ADMIN / MITARBEITER / KOLLEGIUM / HELFER; Sekretariat = ADMIN                                                                                                 | `issue_notices` („Bescheide erstellen“): Erstellen, Übergeben; `manage_claims` („Forderungen verwalten“): bezahlt, storniert; Lesen `view_dunning` (`internal/api/routen_leser.go`; Grund in 4.7). |
| Nummernkreise                        | `barcode_seq`; Regel: EIN Generator, nie recyceln (Register 068)                                                                                              | Die Referenznummer zählt `schadensersatz_nummern` je Topf und Kassenjahr (Migration 110).                                                                                                      |

**Kern:** Die Forderung (`schadensfaelle`) ist die Wahrheit — Sperre (nur Schülerbücherei),
Löschblockade, DSGVO-Auskunft, Zusammenführen, Bezahlt/Storno hängen alle daran. Sie trägt
die **Art** (`schadensfaelle.art`: nicht zurückgegeben / beschädigt); den **Topf** liefert
das Eigentum des Exemplars (`repository.ExemplarTopfSQL`); der **Brief** ist ein eigener
Datensatz mit Nummer, Frist und Status (`schadensersatz_bescheide`), seine Positionen sind
die Forderungen (`schadensfaelle.bescheid_id`).

---

## 3. Anforderungsliste „Mahnverfahren" — Abgleich

| Nr. | Wunsch                                                                                                              | Bewertung                                                                                                                                                                                                                                                                                                                    |
| --- | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | Automatische Abwertung (10 %/Jahr oder je Ausleihe)                                                                 | ✅ Gebaut ist die Staffel des Erlasses selbst, sichtbar an jedem Exemplar („Ersatzwert heute" in der Buchakte): Man will vor dem Schadensfall wissen, was ein Buch noch wert ist. Ein ZWEITER, frei eingestellter Abwertungssatz wäre falsch (zwei Beträge für dasselbe Buch, einer davon im Bescheid). |
| 2   | Beschädigung mit Prozentwert bei Katalogisierung/Rückgabe                                                           | ✅ `zustand_abwertung_prozent` am Exemplar, Feld im Zustands-Dialog der Buchakte, wirkt auf jeden künftigen Ersatzbetrag (auch für den Bücherei-Bestand). Der Wert ist ein ZUSTAND, keine Forderung — er erzeugt von sich aus keinen Betrag. Nicht an der Theke: Die ist ein Scanfeld, kein Formular (entschieden am 17.09.2026); erfasst wird nach der Rückgabe in der Buchakte. |
| 3   | Einkaufspreis UND Listenpreis, wählbar                                                                              | ✅ Migration 127 und die Einstellung „Immer mit dem Einkaufspreis rechnen" in der Kategorie Schadensersatz. Aus = der heutige Listenpreis, wie es die Arbeitshilfe verlangt; an = immer der Einkaufspreis. Die Herleitung nennt, welcher Preis gegolten hat, und unterscheidet „kein Listenpreis hinterlegt" von „so eingestellt". |
| 4   | Übersicht Verluste/Beschädigungen                                                                                   | Gibt es (Mahnwesen, Fehlbestand, Gebühren in der Akte). Neu: Liste der Bescheide mit Fristablauf.                                                                                                                                                                                                                            |
| 5   | Versand per Post/E-Mail/App; Referenznummer, jährlich neu                                                           | **Nur Druck/Post.** Das Verfahren verlangt Schriftform; Datenschutz-Entscheidung A3 vom 22.08.2026 (keine Eltern-Mahnmail). Referenznummer ja; „Zurücksetzen zu Jahresbeginn" ergibt sich, weil das Kassenjahr Teil der Nummer ist.                                                                                          |
| 6   | Zahlung bestätigen; Rückgabe → Buch wieder verfügbar, Saldo null; Zahlung ohne Rückgabe → „verloren" + **gelöscht** | Bezahlt gibt es. Rückgabe → Forderung automatisch stornieren (neu). **Gelöscht wird nie**: Die Bestandskartei muss die Aussonderung nachweisen → `ist_ausgesondert`/`aussonderung_grund = 'VERLUST'`, genau wie heute.                                                                                                       |
| 7   | Nach Fristablauf: zweiter Ausdruck für die Schulaufsicht, Rest automatisch „verloren", Saldo bereinigt              | Liste „Frist abgelaufen" + Aktion **„An die Schulaufsicht übergeben"** (Mensch klickt, kein Cron): Original-Nachdruck + Sammelliste, Bücher werden ausgesondert. Automatik über Nacht wäre eine stille Aussonderung — genau die Bugklasse, die dieses Projekt meidet. Der Satz „Der Saldo der betroffenen Leser wird entsprechend bereinigt" beantwortet E6. |
| —   | Frist **sechs** Wochen                                                                                              | Verfahrensbeschreibung und Arbeitshilfe sagen **vier Wochen mit Datum** → Vorgabe 28 Tage, einstellbar (E3).                                                                                                                                                                                                                 |
| —   | Importfelder Ansprechpartner 2/3 (Eltern-Namen, zweite Anschrift getrennt lebender Eltern)                          | **Nicht bauen (E8).** Das Musteranschreiben adressiert „An die Erziehungsberechtigten des/der Schülers/in" — Elternnamen braucht es nicht; die LUSD liefert eine Anschrift; zusätzliche Daten widersprechen der Datensparsamkeit. Ein zweiter Brief an einen getrennt lebenden Elternteil ist ein Handfall des Sekretariats. |

---

## 4. Bauplan (bestehende Struktur, keine Parallelwelt)

### 4.2 Betrag: Vorschlag, kein Automat (`internal/pkg/ersatzwert`)

Reine Funktion `Berechne(verleihjahr, kaufpreis, neupreis, zustandAbschlag, quelle) Vorschlag`
nach der Staffel der Schule (mit dem Zustands-Abschlag des Exemplars und der eingestellten
Preisquelle; `BerechneNeuwert` ist derselbe Weg ohne Staffel). `verleihjahr = max(Anzahl Schuljahre mit Ausleihe des
Exemplars, Schuljahre seit erworben_am + 1)` — die zweite Größe fängt den Altbestand aus der bisherigen Bibliothekssoftware
ab, dessen Historie nicht bis zum Kauf reicht (ein 2019 gekauftes Buch ist nicht im
1. Verleihjahr, nur weil wir seine ersten Ausleihen nicht kennen). Der Dialog zeigt die Herleitung („3. Verleihjahr → 60 % von
24,90 €") und der Mensch bestätigt oder überschreibt — im Ermessen der Schule. Trägt eine Forderung
schon einen Betrag, weil die Meldung ihn eingetragen hat, schlägt der Bescheid diesen vor („Bei der
Meldung eingetragen“) und nicht die Staffel: Akte und Reiter „Schadensersatz“ nennen ihn, und beim
Erstellen schreibt der Bescheid seinen Betrag in die Forderung.

### 4.3 Schreibpfade

| Weg                                                                                                   | Was passiert                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ----------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /api/schueler/{id}/bescheide` `{topf, positionen:[{ausleihe_id \| schadensfall_id, betrag}]}` | Eine Transaktion: Schülerzeile sperren, Positionen prüfen (gehören zum Schüler, Eigentum passt zum Topf via `repository.ExemplarTopfSQL`), für überfällige Ausleihen den Verlust buchen (`bucheVerluste`: die Ausleihe endet, das Exemplar wird als `VERLUST` ausgesondert, die Forderung `art = nicht_zurueckgegeben` entsteht — so gibt es keinen Brief über ein Buch, dessen Ausleihe weiterläuft; kommt es zurück, storniert der Rückgabe-Hook die Forderung), Nummer ziehen, Frist rechnen, Snapshot schreiben, PDF erzeugen, **erst dann committen** (Muster `erzeugeMahnbriefe`: Papier == DB), Audit. |
| `GET /api/bescheide/{id}/pdf`                                                                         | Nachdruck aus dem Snapshot, dieselbe Nummer, `letzter_druck_am`. Nie eine neue Nummer.                                                                                                                                                                                                                                                                                                                                                                   |
| `POST /api/bescheide/{id}/uebergeben`                                                                 | Nach Fristablauf, von Hand: Status `uebergeben`, nur aus „offen", nur nach Fristablauf und nur, solange etwas zu zahlen ist (`Uebergebe`). Ausleihe und Exemplar sind da schon gebucht (beim Erstellen oder Melden). Offen: das Übergabe-PDF, Original + Sammelliste für die Schulaufsicht (Etappe 2).                                                                                                                                                                                                                                          |
| Rückgabe-Hook in `internal/repository/bescheid_rueckkehr.go` (`verbucheRueckkehr`), gerufen aus der Reaktivierung beim Scan (`versucheReaktivierung`) | Hat das Exemplar eine offene Forderung `nicht_zurueckgegeben`: Storno mit Grund „Rückgabe am …"; steht der Brief auf `uebergeben`, wird NICHTS storniert — der Bescheid bekommt `rueckgabe_nach_uebergabe` und die Theke den Satz, dass die Aufsicht unverzüglich zu informieren ist. **Nicht in `internal/repository/ausleihe.go`:** `SchadensAbfragen.Melde` beendet die Ausleihe schon beim Anlegen der Forderung und sondert das Exemplar aus — wenn das Buch zurückkommt, gibt es keine offene Ausleihe mehr, sondern ein ausgesondertes Exemplar am Scanner. Reaktivierung und Storno liegen in EINER Transaktion. |
| Bezahlt / Storno                                                                                      | unverändert (`/api/schadensfaelle/{id}/bezahlt`, `/storno`). Brief gilt als `erledigt`, wenn keine Position mehr offen ist (abgeleitet, nicht doppelt gespeichert).                                                                                                                                                                                                                                                                                      |
| `GET /api/bescheide?status=`                                                                          | Liste für das Sekretariat. Gebaut ist nur `status=offen` (nicht übergeben), ohne Parameter alle; Frist abgelaufen, übergeben und „Rückgabe nach Übergabe" zeigt die Liste als Zustand je Bescheid, nicht als Filter.                                                                                                                                                                                                                                     |

Recht: `issue_notices` („Bescheide erstellen“) zum Erstellen und Übergeben, `view_dunning` zum Lesen
der Liste, für den einzelnen Brief auch `view_students` (`internal/api/routen_leser.go`, 4.7). PII-Stufe 3 → PII-Matrix + Antwort-Gate.

### 4.4 Briefe: ein Renderer, zwei Varianten (`internal/pdf/bescheid.go`)

Gebaut aus den Bausteinen aller Briefe (`internal/pdf/brief.go`: Kopf, Fensterfeld, Falzmarken,
Betreff, Grußformel; `internal/pdf/brief_anschrift.go`: „Keine Adresse hinterlegt“). Schrift, Kopf
und Tabelle sind die der übrigen Blätter; verbindlich ist der Text, nicht sein Aussehen.

- **Land** (Musteranschreiben der Schule): Kopf mit Geschäftszeichen/Bearbeiter/Durchwahl,
  Betreff wörtlich, der verbindliche Text, ☒/☐ je Fallgruppe mit Tabelle (Name, Titel,
  ISBN, Preis), Frist als Datum, Gesamtbetrag, Konto des Landes, Referenz-Nr., Hinweis auf
  die Übergabe an die Schulaufsicht, Unterschrift Schulleitung, vorgeschriebener
  Schlussabsatz. Der verbindliche Text steht **fest im Code an einer Stelle** (kein frei
  editierbares Template — eine zerschossene Vorlage wäre ein fehlerhafter Bescheid);
  Austausch gegen die aktuelle Fassung ist eine Zeile je Absatz.
- **Schulträger**: Rechnung mit Rechnungsnummer, Frist, Tabelle, Hinweis auf
  Ersatzbeschaffung als Alternative, Zahlungsweg aus den Einstellungen — ohne Nummer im
  Landesformat, ohne den Schlussabsatz des Landesbescheids.
- Beide ersetzen `internal/pdf/rechnung.go` und `internal/api/schaden/rechnung.go`; der Elternbrief je
  Schadensfall ist entfernt, seine Spalten mit Migration 164.
  Der Eltern-**Mahnbrief** (überfällig, ohne Geld) bleibt, wie er ist.

### 4.6 Gates (jedes am Rückbau rot zu sehen)

Nummernkreis nie doppelt und nie rückwärts (PG, parallel) · Rückgabe storniert die
Forderung und markiert nach Übergabe (PG) · Topf ≡ Eigentum jeder Position nach
`ExemplarTopfSQL` (PG, `internal/api/schaden/eigentum_bescheid_pg_test.go`) · Brief-Inhaltsstrom trägt Referenznummer, Frist-Datum, Konto und Schlussabsatz
(Gate am fertigen PDF, wie `etikett-gate`) · Nachdruck ändert weder Nummer noch Betrag ·
Anonymisierung tilgt den Snapshot, lässt die Nummer (DSGVO-Paar-Gate) · Recht am Draht
(`permissions.spec.js`) · Staffel als Tabelle (1→100 % Kaufpreis, 2→80 %, 3→60 %,
4→40 %, 5→20 %, 6+→10 % Neupreis).

### 4.7 Etappen

1. Datenmodell + Nummernkreis + Landes-Bescheid + Einstellungen — **gebaut**
   (Migration 110, `internal/pkg/ersatzwert`, `internal/pdf/bescheid.go`, `internal/repository/bescheid.go`,
   `internal/api/schaden/bescheid.go`, Kategorie „Schadensersatz", Reiter und Dialog im Mahnwesen).
   Abweichungen vom ersten Plan, jeweils mit Grund: Der Bescheid entsteht im **Mahnwesen**
   statt in der Leserakte (dort steht, wer überfällig ist); `schadensfaelle.art` hat
   **zwei** Werte statt drei (genau die zwei Kästchen des Formulars — „Verlust" IST die
   erste Gruppe); `schueler_id` ist **SET NULL** statt RESTRICT (der Brief überlebt die
   DSGVO-Löschung als Beleg ohne Person, RESTRICT hätte die berechtigte Löschung
   blockiert); das Recht ist `issue_notices`, das seine Halter von `manage_claims` erbt
   (`internal/db/rechte_vorgabe.go`): ab Werk dieselben Rollen, getrennt vergebbar.
2. Mahnwesen-Anbindung (Auswahl → Bescheide) + Bescheid-Liste + Übergabe + Rückgabe-Hook.
   Gebaut sind Anbindung, Liste, Rückgabe-Hook und die Übergabe als Status. Das Exemplar
   steht schon beim Erstellen des Briefs oder beim Melden auf `VERLUST` (`bucheVerluste`,
   `SchadensAbfragen.Melde`), und ein Exemplar, das im Fehlbestandsbericht als gefunden
   markiert wird (`MarkiereVerlustAlsGefunden`), storniert die Forderung über denselben Weg wie die Theke
   (`verbucheRueckkehr`). Offen: das Übergabe-PDF.
3. Schulträger-Rechnung + Betriebsbereitschaft-Warnung. **Bis dahin nimmt der Server nur
   `mittel = land` an, und jede Position muss ein Buch des Landes sein** (409 an der Tür,
   `ExemplarTopfSQL`) — sonst bekämen Eltern für ein Bücherei-Buch den Landes-Wortlaut mit
   Landeskonto. Beim Bau
   zwingend: Der Topf muss in die Referenznummer oder in ein eigenes Format — der Zähler
   läuft je Topf, `referenznummer` ist aber global UNIQUE, und die heutige Nummer enthält
   keinen Topf. Der erste Brief des zweiten Topfs kollidiert sonst mit dem ersten des
   anderen (23505, Rollback, der Zähler bleibt stehen — der Topf wäre dauerhaft blockiert).
4. Altbriefe abräumen, Doku (FACHKONZEPT §3/§14, HANDBUCH, PII-Matrix, invarianten §7,
   SECURITY/VVT: neuer Zweck „Bescheid"). Der Elternbrief je Schadensfall ist entfernt
   (Migration 164), der Staffel-Vorschlag im Schaden-Dialog gebaut.

---

## 5. Was bewusst nicht gebaut wird

- E-Mail-/App-Versand der Bescheide (Schriftform; A3).
- Automatische Aussonderung per Cron nach Fristablauf (stille Bestandsänderung).
- Löschen ausgebuchter Exemplare (Bestandskartei-Nachweis).
- Eltern-Namen / zweite Anschrift (E8).
- Ein frei editierbares Template für den Bescheid.

---

## 6. Entscheidungen (Schule / Sekretariat / Schulträger)

| #      | Frage                                                                                                                                                                                          | Empfehlung                                                                                                                                |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| **E1** | Bereichs-Nr. (4-stellig) und Schulnummer (4-stellig) für die Referenznummer — beides kennt nur das Sekretariat bzw. die Schulaufsicht.                                                         | Sekretariat fragt nach; bis dahin Platzhalter, Betriebsbereitschaft warnt.                                                                |
| **E2** | Aktuelle Fassung des Verfahrens samt Musterschreiben bei der Schulaufsicht anfordern? Gebaut ist nach dem Muster von 2014; der Text ist an einer Stelle austauschbar.                              | Ja, anfordern — parallel bauen.                                                                                                           |
| **E3** | Frist 28 Tage (Verfahren) oder 6 Wochen (Anforderungsliste)?                                                                                                                                   | 28 Tage, einstellbar.                                                                                                                     |
| **E4** | Preisbasis ab dem 2. Verleihjahr: neues Feld „Listenpreis" am Titel (von Hand gepflegt) oder Einkaufspreis als Näherung?                                                                       | ✅ **Entschieden am 17.09.2026, gebaut.** Feld `listenpreis` am Titel, optional — aber NICHT von Hand gepflegt: Die DNB liefert den Ladenpreis in jeder ISBN-Abfrage mit, er stand dort ungenutzt. Der Vorschlag nimmt den Listenpreis, sonst den Einkaufspreis, und sagt welchen; welcher gilt, ist zusätzlich einstellbar. |
| **E5** | Zahlungsweg für die Schülerbücherei (Kasse des Trägers + Kassenzeichen? Budgetkonto? bar mit Quittung?) — mit dem Schulträger klären.                                                          | Bis zur Antwort: Schulträger-Rechnung druckt sichtbar „Bankverbindung des Schulträgers nicht hinterlegt" — nie ein erfundenes Konto.      |
| **E6** | Nach Übergabe an die Schulaufsicht: bleibt der Schüler gesperrt und die Forderung offen, bis das Sekretariat „bezahlt laut Finanzbericht" bucht — oder gilt Übergabe schulseitig als erledigt? | Übergabe = für die Schule erledigt, auch für die Sperre: Arbeitshilfe Abschnitt 2 („Weitere Schritte sind durch die Schule nicht zu veranlassen") und Anforderungsliste Punkt 7 („Saldo … bereinigt"). |
| **E7** | Kein E-Mail-/App-Versand der Bescheide — bestätigen?                                                                                                                                           | Ja.                                                                                                                                       |
| **E8** | Keine Eltern-Namen / zweite Anschrift im Datenbestand — bestätigen?                                                                                                                            | Ja.                                                                                                                                       |

---

## 7. Teil B — Beschaffung: getrennte Töpfe im Bestellwesen

**Ziel:** Bestellungen und Rechnungen weisen getrennt aus, was aus Landesmitteln (Lernmittelfreiheit) und was aus Mitteln
des Schulträgers (Schülerbücherei) beschafft wird.

### 7.1 Was das Verfahren verlangt

- Die Schule **vermerkt schon auf der Bestellung**, ob die Bücher im Rahmen der
  Lernmittelfreiheit beschafft werden oder für die Schülerbücherei. Der Vermerk gehört auf
  die Bestellung, nicht erst auf die Rechnung: Der Händler gewährt auf
  Lernmittel-Sammelbestellungen einen anderen Nachlass als auf Bibliotheksbestand, und
  eine Bestellung, die beides mischt, kann er nicht richtig rabattieren.
- Der Nachlass auf Lernmittel setzt voraus, dass die Bücher Eigentum des Landes bleiben.
  Bücherei-Bücher als Sammelbestellung zu deklarieren ist nicht zulässig.
- Die Rechnungen der beiden Töpfe werden getrennt geführt: Auf der Lernmittel-Rechnung
  bestätigt die Schule Inventarisierung, sachliche und rechnerische Richtigkeit und
  Verwendungszweck, das Original geht nach Prüfung weiter; die Rechnung des Schulträgers
  bleibt bei der Schule (Auskunft der EDV-Servicestelle für Schulbibliotheken, 10.09.2026).
- Rechnungsunterlagen zehn Jahre, Lieferunterlagen sechs Jahre aufbewahren.
- Zugangsbuch: jede Lieferung mit Eingangsdatum, Titel, Anzahl, Lieferant,
  Inventarnummer; bei EDV-Führung je Schulhalbjahr ein Ausdruck der Neuanschaffungen,
  Bestandskartei zum 15.3. und 15.9.
- Der Topf ist eine **Entscheidung je Bestellung**, die der Titel nur vorschlägt — ein
  falsch gekennzeichneter Titel darf im Warenkorb umgehängt werden.

### 7.2 Warum die Schritte nötig sind

- **Ohne Topf an der Bestellung** können Berichte, Historie, Übersicht und Detail nicht
  trennen.
- **Ein Anschreiben ohne Topf nennt einen Zweck für alle Bestellungen.** Ein Händler, der den
  Brief ernst nimmt, gewährt dann auf Lernmittel oder auf Bücherei-Bestand den falschen
  Nachlass. Das Anschreiben erzeugt `internal/pdf/bestellanschreiben.go`.
- **Händler führen für Lernmittel und Bibliothek oft getrennte Kundenkonten** (anderer
  Nachlass, andere Rechnungsstelle); deshalb kann ein Lieferant zwei Kundennummern tragen.
- **Der Bestellbedarf ist Lernmittel** (`internal/repository/bestellbedarf.go` liest nur `ist_lernmittel`), die Titelsuche
  liefert alles. Ein über die DNB-Suche neu angelegter Titel (`schreibeTitelAusMetadaten`)
  bekäme ohne Frage kein `ist_lernmittel` — ein neues Schulbuch entstünde als Bücherei-Titel
  und bliebe es (Frist, Katalog, Löschfrist, Bestellbedarf lesen die Spalte).
- Der Wareneingang hängt an `buecher_exemplare.bestellung_id` (Migration 063); daraus
  entsteht das Zugangsbuch (Menüpunkt „Berichte“, Reiter Zugangsbuch und
  Abgangsbuch, je Halbjahr und Topf; FACHKONZEPT.md Abschnitt 13).

### 7.3 Was gebaut ist

**Gebaut** im ersten Schnitt: Migration 109, Warenkorb in zwei
Gruppen mit Verschieben, je Gruppe eine Bestellung, Vermerk auf Anschreiben und Mail,
Art des Buchs im Fenster der Bestellsuche, Topf-Chip in Historie und Detail, Topf nachträglich mit
Grund korrigierbar, Bericht in Blöcken je Topf mit eigener Summe, Topf-Filter für alle drei
Berichtsarten, Filter und Aufteilung der Kennzahlen in der Historie. Eine eigene
Rechnungsanschrift je Topf gibt es nicht, beide Rechnungen gehen an die Schule (D3). Der Vermerk nennt weder Träger noch
Behörde, nur den Topf (Vorgabe: kein Rechts- oder Regionalbezug außerhalb der
Formulare an Schüler). Der Nachlass steht je Topf am Lieferanten (Migration 212): ein Satz für
die Lernmittelfreiheit, einer für Schülerbücherei und Spende. Die Bestellung rechnet ihn vom
Ladenpreis ab und hält ihn fest; mit dem Topf wechseln Satz, Summe und Kundennummer (FACHKONZEPT.md
„Eine Bestellung = ein Topf“). Die Mail an den Händler beginnt mit einem Kasten aus Topf, Nachlass,
Anzahl und Kundennummer und nennt den Nachlass im Betreff; beim Topfwechsel bekommt der Händler auf
Wunsch eine kurze Mail dazu, mit den neuen Etiketten, wenn sich ihr Eigentumsvermerk ändert. Gates: `internal/api/bestellung/bestellung_mittel_pg_test.go`,
`internal/api/bestellung/bestellung_topfmail_pg_test.go`, `internal/service/bestellmail_nachlass_test.go`,
`internal/service/bestellung_nachlass_pg_test.go`, `internal/api/bestellung/lieferant_nachlass_pg_test.go`,
`internal/db/bestellung_mittel_nachtrag_pg_test.go`, `internal/api/bestellung/bestellanschreiben_test.go`,
`internal/service/bestellmail_mittel_test.go`, `internal/api/katalog/titel_lernmittel_pg_test.go`,
`internal/api/bestellung/bestellung_mittel_korrektur_pg_test.go`, `internal/api/bestellung/lieferant_zweitnummer_pg_test.go`,
`internal/pkg/mitteltopf/paritaet_test.go`, `frontend/src/lib/stores/bestellStore.test.js`,
`internal/api/bestellung/bestellbericht_mittel_test.go`, `internal/repository/bestellbericht_mittel_pg_test.go`,
`internal/api/bestellung/bestellhistorie_mittel_pg_test.go`, `bestellberichte.test.js`,
`BestellHistorieKopf.test.js`, `TrefferPruefung.test.js`.

### 7.4 Entscheidungen (Teil B)

| #      | Frage                                                                                                                                                                                | Antwort / Empfehlung                                                                                                                                                                                                                             |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **D1** | Eine Bestellung = ein Topf; ein gemischter Warenkorb wird beim Auslösen in zwei Bestellungen geteilt (zwei Mails an denselben Händler).                                              | **Bestätigt (EDV-Servicestelle für Schulbibliotheken, 10.09.2026):** „optimal" — über die bisherige Bibliothekssoftware wird ebenfalls getrennt bestellt; die Trennung trägt den getrennten Finanzen von Schulträger und Land Rechnung. Gebaut.                            |
| **D2** | Hat der Händler getrennte Kundenkonten für Lernmittel und Bibliothek? (Sekretariat fragen.)                                                                                          | Gebaut als optionales Feld „Kundennummer Schülerbücherei" am Lieferanten (Migration 109); leer = dieselbe. Ob der Händler ein zweites Konto führt, trägt das Sekretariat ein, wenn es so ist.                                                    |
| **D3** | Rechnungsanschrift und Wortlaut je Topf: Land = an die Schule. Schulträger = an die Schule oder direkt an den Träger? (dieselbe Frage wie E5)                                        | **Beantwortet (10.09.2026):** Die Rechnung für Mittel des Schulträgers geht direkt an die Schule. Beide Bestellungen tragen dieselbe Anschrift; der Unterschied ist allein der Vermerk (`internal/pkg/mitteltopf/mitteltopf.go`). Keine eigene Träger-Anschrift. |
| **D4** | Alt-Bestellungen rückwirkend zuordnen, wo es eindeutig ist; gemischte bleiben „ohne Zuordnung"?                                                                                      | Ja — Backfill in Migration 109, belegt in `internal/db/bestellung_mittel_nachtrag_pg_test.go`; der Rest über den Rückweg (7.3 Nr. 6) von Hand.                                                                                                           |
| **D5** | Gibt es eine Vereinbarung, nach der ein Anteil der Lernmittel-Mittel für Lehrmittel verwendet werden darf und umgekehrt? Dann müsste das Verschieben einer Position vermerkt werden. | **Beantwortet (10.09.2026):** Nein, im Zuständigkeitsbereich der Schule gibt es keine solche Regelung. Kein Vermerk gebaut; das Verschieben bleibt als Korrektur falsch gekennzeichneter Titel.                                                  |

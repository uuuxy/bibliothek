# Abnahme-Checkliste: Admin-Flows mit echten Daten

> Stand: 2026-12-30. Für die Abnahme mit dem Sekretariat.
> Alle vier Flows sind technisch fertig und durch automatische Tests (Go, Vitest, E2E)
> abgesichert — die Abnahme prüft nur noch, ob die **echten Daten** (Spaltenformat der
> LUSD-Exportdatei, reale Klassenbezeichnungen, gewachsener Buchbestand) so aussehen wie
> erwartet.
>
> **Sicherheitsnetz für alle Abnahmen:** Vorher ein Backup ziehen
> (siehe [resilience_and_recovery.md](resilience_and_recovery.md)). Die Flows 1 und 2 haben
> zusätzlich eine unverbindliche Vorschau-Stufe, die **nichts verändert**; Flow 3 zeigt vor dem
> Abschluss eine Bestätigungszeile mit einer Notiz für die Bereit-Mail. Erst der jeweils letzte,
> deutlich beschriftete Button schreibt in die Datenbank. Flow 4 hat keine Vorschau:
> Dort entscheidet ein Mensch über eine einzelne Person, und die Freischaltung ist
> zurücknehmbar.

---

## 1. LUSD-Import (Schuljahreswechsel-Datenabgleich)

**Vorbereitung:** Individuellen Bericht der LUSD als **XLSX** (oder CSV) bereitlegen —
Pflichtspalten Vorname, Nachname, Klasse; **Geburtsdatum**, **Schuleintritt**
(`Schueler_Eintritt_AktuelleSchule`) und **Klassenleitung** (`Klassen_Klassenleitung`) mit
exportieren (Spaltenliste: [LUSD.md](LUSD.md) §1). Einstellungen → Betriebsbereitschaft ansehen: Steht
bei „Selbstanmeldung Kollegium“ eine Warnung, trägt der Import keine Klassenleitung ein.
Eine Schüler-ID enthält kein LUSD-Bericht — das ist bekannt und vorgesehen.

**Zuordnungsstufe zuerst lesen.** Der Import erkennt aus der Datei selbst, worüber er
zuordnen kann, und sagt es im Banner über der Vorschau:

| Stufe               | Wann                      | Was das bedeutet                                                                                            |
| ------------------- | ------------------------- | ----------------------------------------------------------------------------------------------------------- |
| LUSD-ID             | Datei hat eine Schüler-ID | sicherste Zuordnung                                                                                         |
| Name + Geburtsdatum | keine ID, aber ein Datum  | sicher genug                                                                                                |
| **nur Name**        | weder ID noch Datum       | Namensgleiche werden **nicht** zugeordnet, sondern als „mehrdeutig" gemeldet — Banner erscheint als Warnung |

**Ablauf** (System → Einstellungen → LUSD & Versetzung):

1. [ ] Datei auswählen → **„Vorschau laden"**. Es wird noch nichts geändert.
2. [ ] **Banner lesen:** Welche Zuordnungsstufe gilt? Bei „nur Name" ist mit
       Mehrdeutigkeiten zu rechnen — das ist kein Fehler, sondern die Schutzmaßnahme.
3. [ ] Vorschau prüfen, drei Gruppen von oben nach unten. Was leer ist, fehlt. Bei „Nicht im
       Export", „Nicht abgleichbar" und „Mehrdeutig" tut das System bewusst NICHTS.

   **Zu klären**:
   - **Vermutlich dieselbe Person** → ein Schüler aus dem Bestand und eine Zeile der Datei, die
     dieselbe Person sein könnten; den Grund nennt das Paar. „sicher" ist vorangekreuzt,
     „vermutlich" nicht — jedes Paar lesen und entscheiden; angekreuzt behält der Schüler seinen
     Datensatz
   - **Nicht abgleichbar** → im Bestand fehlt das Geburtsdatum, und der Name allein
     entscheidet nicht; bleibt unverändert. Abhilfe: Geburtsdatum im Profil nachtragen, dann beim
     nächsten Import erneut prüfen
   - **Doppelt in der Datei** → dieselbe Person mit zwei Klassen; die spätere Zeile gilt
   - **Mehrdeutig** → Name kommt mehrfach vor; bleibt unverändert
   - **Klassenleitungen ohne Konto** → kein Konto passt eindeutig zum Namen; unter Einstellungen →
     Klassenleitungen von Hand eintragen

   **Ändert sich**:
   - **Neue Schüler** → Stichprobe: echte Neuzugänge? In der ersten Datei nach der Übernahme sind es
     einzelne ([LUSD.md](LUSD.md) §9). Hunderte heißen, dass Datei und Bestand nicht zusammenpassen:
     nicht importieren
   - **Zusammengeführt** (Bestandsschüler, den der Export eindeutig trifft) → bekommt
     fehlende LUSD-ID bzw. fehlendes Geburtsdatum nachgetragen, **kein** Duplikat
   - **Klassenwechsel** → Stichprobe: stimmen alte und neue Klasse?
   - **Rückkehrer** → ein Ehemaliger steht wieder in der Datei; prüfen, ob das
     dieselbe Person ist
   - **Ehemalige** → Stichprobe: sind die wirklich weg? Stehen dort alle aus einer Klasse, fehlt
     sie in der Datei: nicht importieren, den Bericht über alle Klassen holen. (Ohne offene Vorgänge
     bleiben sie für die Karenzzeit gesperrt erhalten, Vorgabe 90 Tage ab dem letzten Vorgang — erst
     danach anonymisiert und erst danach endgültig gelöscht.)
   - **Klassenleitungen** (nur wenn die Datei sie nennt) → Stichprobe: An diese Lehrkraft geht
     künftig die Mahnliste der Klasse

   **Bleibt**:
   - **Nicht im Export** → von Hand angelegt und noch nie in einem Export; bleibt unverändert

4. [ ] **„Import finalisieren"** → Erfolgsmeldung „Import abgeschlossen".
5. [ ] Gegenprobe: 2–3 Schüler aus jeder Zeile in der Leserdatei suchen und prüfen.
6. [ ] Bei „Mehrdeutig" oder „Nicht abgleichbar": stichprobenartig einen Fall im Profil
       nachpflegen und den Import wiederholen — die Zahl muss kleiner werden.
7. [ ] **Umbenennungs-Probe:** In einer Testdatei einen bestehenden Schüler umbenennen
       (gleiches Geburtsdatum, gleicher Schuleintritt). Vorschau muss ihn unter „Vermutlich
       dieselbe Person" als _sicher_ zeigen; nach dem Import derselbe Datensatz (Barcode
       unverändert) mit neuem Namen, keine zweite Zeile.
8. [ ] **Zusammenführen-Probe:** Zwei Datensätze derselben Testperson anlegen, in der Akte
       _Stammdaten & Adresse → „Doppelter Datensatz?"_ zusammenführen. Danach: ein Datensatz,
       Ausleihen beider daran, der andere weg (Audit-Eintrag `SCHUELER_ZUSAMMENGEFUEHRT`).

**Eingebaute Bremsen:**

- Falsche Datei (fehlende Pflichtspalten, Binärmüll) → verständliche deutsche Fehlermeldung, kein Import.
- Mehr als 30 % der aktiven Schüler würden zu Ehemaligen → Warnung; der Import verlangt dann
  die zusätzliche rote Bestätigung **„Massenabgang bestätigen & endgültig importieren"**.
  Diese Bremse schützt vor einem versehentlichen Teilexport (z. B. nur eine Jahrgangsstufe exportiert).

**Bestanden, wenn:** Vorschau-Zahlen plausibel, Import läuft durch, Stichproben stimmen.

---

## 2. Notweg ins neue Schuljahr: „Klassen von Hand hochzählen“

⏰ **Deadline: vor dem Schuljahreswechsel.** Abgenommen wird zuerst der LUSD-Import (§1). Welcher
der beiden Wege den Wechsel macht, entscheidet die Datei der LUSD:

- **Sie trägt schon die neuen Klassen:** nur der Import. Er trägt die Klassenleitungen ein und
  sperrt die Versetzung für ein halbes Jahr; von Hand einzutragen sind danach die Lehrkräfte, die
  die Vorschau „Klassenleitungen ohne Konto“ nennt ([LUSD.md](LUSD.md) §6).
- **Es gibt noch keine Datei mit den neuen Klassen:** die Versetzung, und der Import, sobald die
  Datei da ist. Er berichtigt Sitzenbleiber, Wiederholer und neu gebildete Klassen.

**Ablauf** (System → Einstellungen → LUSD & Versetzung):

1. [ ] **„Vorschau berechnen"** — der Server rechnet die komplette Versetzung durch und
       verwirft sie wieder (echter Dry-Run). Es wird nichts geändert.
2. [ ] Vorschau prüfen: Anzahl versetzte Schüler plausibel? Werden Klassen korrekt
       hochgezählt (z. B. `05a` → `06a`)? Höchste Jahrgangsstufe → Ehemalige?
3. [ ] Ausführen (rote Bestätigungsstufe) → Erfolgsmeldung.
4. [ ] Gegenprobe: je einen Schüler aus niedrigster und höchster Stufe prüfen.

**Eingebaute Bremsen:** Doppellauf-Schutz (ein zweiter Lauf geht erst ein halbes Jahr nach dem
letzten; schon die Vorschau nennt dann Tag und Uhrzeit des letzten), Vorschau und Ausführung
rechnen identisches SQL.

**Bestanden, wenn:** Vorschau-Zahlen stimmen mit der realen Klassenstruktur überein, Gegenproben korrekt.

---

## 3. Klassensatz-Reservierungen bereitstellen

**Vorbereitung:** Eine echte Klassensatz-Anfrage einer Lehrkraft (oder testweise selbst eine anlegen).

**Ablauf** (Bestellungen → Klassensatz-Reservierungen; Warteschlangen-Modell — reservieren
sperrt keinen Bestand):

1. [ ] Offene Reservierung erscheint in der Liste (Cover, Titel, Klasse, Anzahl, Anforderer **mit Namen**, „N verfügbar“).
2. [ ] Gegenprobe Warteschlange: eine zweite Reservierung desselben Titels anlegen — sie
       reiht sich **hinter** der ersten ein, und das Portal zeigt der zweiten Lehrkraft
       schon am Suchtreffer den Chip „… reserviert für …“ sowie „… vorgemerkt ·
       … rechnerisch frei“; reicht die Wunschanzahl nicht, steht die Warnung
       „Reicht aktuell nicht …“ im Formular **vor** dem Absenden.
3. [ ] Bücher physisch bereitstellen und übergeben, dann **„Bereitstellen“**.
4. [ ] Reservierung verschwindet aus der offenen Liste; die zweite rückt nach vorn.
5. [ ] Gegenprobe: die Ausleihe der Exemplare war die ganze Zeit möglich — es gab nie
       einen geblockten Bestand.

**Bestanden, wenn:** Ablauf für das Sekretariat ohne Rückfragen verständlich ist und der
Bestand nach dem Bereitstellen stimmt.

---

## 4. Selbstanmeldung einer Lehrkraft

**Vorbereitung:** `SELBSTANMELDUNG_DOMAIN` ist auf dem Server gesetzt
([DEPLOYMENT.md §2.5](DEPLOYMENT.md)); die Betriebsbereitschaft zeigt „Selbstanmeldung
Kollegium“ grün. Eine Lehrkraft mit Schulpostfach, die **kein** Konto hat.

**Ablauf:**

1. [ ] Die Lehrkraft meldet sich mit Schul-E-Mail und Mailpasswort an. Sie kommt **nicht**
       hinein, liest „Zugang beantragt. Die Bibliothek muss ihn noch freischalten.“, und die
       Meldung bleibt stehen (verschwindet nicht nach Sekunden).
2. [ ] System → Benutzer & Rechte: Über der Tabelle steht „1 Zugangsanfrage aus der
       Selbstanmeldung wartet auf Freischaltung: <Name>“; die Zeile trägt „Zugang beantragt“
       (nicht „Inaktiv“), als Rolle steht dort „Kollegium“ — das ist der Grundzustand und
       keine Erhebung; im Bearbeiten-Dialog steht der Eintrag „Kollegium“ mit dem Zusatz
       „keine Rolle, nur Portal“ deshalb ganz oben. Name aus der Adresse geraten.
3. [ ] Person prüfen (ist das wirklich eine Lehrkraft?), „Bearbeiten“ → „Benutzerkonto ist
       aktiv“ → Speichern. Die Zeile über der Tabelle verschwindet.
4. [ ] Die Lehrkraft meldet sich erneut an — jetzt kommt sie hinein und sieht **genau zwei**
       Menüpunkte: „Mein Portal“ und „Hilfe“. Keine Theke, keine Leserdatei.
5. [ ] Gegenprobe: Ein Postfach einer **fremden** Domain landet nicht in der Benutzerliste
       (normale „Anmeldung fehlgeschlagen“).

**Bestanden, wenn:** Die Lehrkraft ohne Zutun der Bibliothek einen Antrag erzeugt, die
Bibliothek ihn ohne Suchen findet, und nach der Freischaltung nur das Portal
und die Hilfe sichtbar sind.

---

## Nach der Abnahme

- [ ] Jede Auffälligkeit als eigenen Punkt in [OFFEN.md](OFFEN.md) eintragen.
- [ ] Bei Parser-Auffälligkeiten mit der echten LUSD-Datei: die Datei (anonymisiert!)
      als Testfixture sichern, damit die automatischen Tests das echte Format abdecken.

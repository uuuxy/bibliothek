# Offene Arbeit

Stand: 02.01.2027

Oben der Fahrplan, je Punkt eine Zeile mit Kästchen, das Wichtigste zuerst. Die Nummer bleibt fest,
andere Dokumente nennen sie; Einzelheiten stehen darunter nur, wo die Zeile nicht reicht, Handgriffe im
zuständigen Dokument. Einen zweiten Ort für Offenes gibt es nicht.

---

## Fahrplan

- [ ] Eine Sicherung außer Haus: ein Speicher in der EU ([DEPLOYMENT.md](DEPLOYMENT.md), Abschnitt 1),
  ein zweiter Rechner oder eine getauschte Platte. (7.3)
- [ ] Die Platte des Servers verschlüsseln; die Datenbank liegt darauf im Klartext. Danach den
  [Datenschutz-Nachweis](datenschutz/nachweis.md), Abschnitt 5, ergänzen. (7.13)
- [ ] Ein Signal von außen, wenn der Server ganz ausfällt ([DEPLOYMENT.md](DEPLOYMENT.md) 7.0). (7.5)
- [ ] Die Vertretung holt eine Sicherung an einem fremden Ziel zurück, allein mit dem
  [PFLEGEKONZEPT.md](PFLEGEKONZEPT.md). (7.4)
- [ ] Den vorbereiteten Text an den Support von GitHub schicken.
- [ ] In Handybreite (360 bis 412 px) verdeckt ein Knopf den Text: „Speichern“ die Überschrift samt Namen in
  „Schüler bearbeiten“ und „Schüler anlegen“ (`LeserBearbeiten.svelte`), „Nicht doppelt“ einen Namen unter
  Leserdatei › „Vielleicht doppelt“; in der Auswahl „Gesamt / Bibliothek / Lernmittel“ der Statistiken liegen
  bei 360 px die Wörter übereinander. Ab 480 px stimmt es.
- [ ] Ab dem 20. Oktober 2027: Node 27, nach der Regel „immer die aktive LTS“
  ([PFLEGEKONZEPT.md](PFLEGEKONZEPT.md), Abschnitt 4).

---

## So wird die Liste geführt

- **Abgehakt** wird im Commit, der den Schritt erledigt; bei der nächsten Durchsicht fällt die Zeile weg.
  Erledigte Einzelheiten werden gleich gelöscht, die Geschichte steht in der Commit-Nachricht. Eine
  Nummer wird nicht wieder vergeben, auch keine gelöschte: Kommentare im Code nennen sie als Herkunft.
- **Nur, was einer von uns beiden tun kann,** am Programm, an den Servern, auf GitHub. Keine
  Einstellungen und Proben, die in der Schule gemacht werden, keine Fragen an Dritte, kein Warten auf sie
  oder auf eine neue Fassung einer Bibliothek (die schlägt Dependabot vor). Was eine Entscheidung trägt
  oder erst mit einem Anlass zur Arbeit wird, steht in [ARCHITEKTUR.md](ARCHITEKTUR.md) 11.5.
- **Eine Frage** steht hier, bis sie beantwortet und umgesetzt ist. „So lassen“ ist eine Antwort.
- **Ein Fund** kommt nur hierher, in kein Issue und kein anderes Dokument. Kann er still jemandem schaden
  (doppelte Mahnung, Daten beim falschen Empfänger, verlorene Eingabe, ein Gate, das nicht rot werden
  kann)? Dann sofort beheben, mit eigenem Commit und einem Test, der am alten Code rot wird; bis dahin
  heißt er „Verdacht“. Meldet er sich laut, gesammelt abarbeiten. Umbenennungen und Stilfragen nur mit
  Anlass. Ein Fund, ein Commit; was dabei zusätzlich auffällt, kommt hierher.

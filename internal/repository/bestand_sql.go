package repository

// Der Bestand eines Titels: eine Definition für alle Abfragen, die ihn nennen. Ohne die Zahlen
// stünde ein Titel ohne Exemplar in der Trefferliste wie jeder andere.
//
// Die beiden Prädikate sind wörtlich die der Klassenbuch-Abfrage
// (internal/repository/klassensaetze.go), und das ist der Zweck dieser Datei: Zwei Auslegungen von
// „verfügbar" ergäben zwei Zahlen über denselben Titel, und an der Theke entscheidet diese
// Zahl, ob jemand losläuft und im Regal sucht.
//
//   - gesamt:     im Bestand, nicht ausgesondert, nicht mehr im Zulauf
//     (bestellstatus IS NULL — ein bestelltes Buch steht noch nicht im Regal).
//   - verfuegbar: davon die ausleihbaren, die gerade niemand hat und die für niemanden
//     zurückgelegt sind.
//   - im Zulauf:  bestellt, noch nicht eingetroffen. Ohne diese dritte Zahl sagte die
//     Trefferliste über einen Titel, dessen Exemplare alle unterwegs sind, „Keine
//     Exemplare" — und schickte den Kollegen ins Regal.
const (
	// SQLExemplarImBestand ist die Grenze von „gesamt" selbst, für Abfragen über die
	// Exemplare als `e`. Die Buchmaske zeigt diese Zahl im Feld „Aktueller Bestand", und die
	// Bestandskorrektur dahinter (TitelAbfragen.gleicheBestandAb) zählt und sondert mit derselben
	// Grenze aus: Zählte sie die bestellten Exemplare mit, hielte sie die Zahl der Maske für
	// eine Verringerung.
	SQLExemplarImBestand = `e.ist_ausgesondert = false AND e.bestellstatus IS NULL`

	// SQLBestandGesamt zählt die Exemplare eines Titels, die im Bestand stehen.
	// Einzusetzen in eine SELECT-Liste; der Titel muss als `b` gebunden sein.
	SQLBestandGesamt = `(SELECT count(*) FROM buecher_exemplare e
		WHERE e.titel_id = b.id AND ` + SQLExemplarImBestand + `)`

	// SQLBestandVerfuegbar zählt davon die, die jemand sofort mitnehmen könnte.
	SQLBestandVerfuegbar = `(SELECT count(*) FROM buecher_exemplare e
		WHERE e.titel_id = b.id AND ` + sqlExemplarVerfuegbar + `)`

	// sqlExemplarVerfuegbar gilt für ein Exemplar, das jeder mitnehmen könnte: Es steht im Regal und ist
	// für niemanden zurückgelegt. Das Exemplar ist als `e` gebunden.
	sqlExemplarVerfuegbar = sqlExemplarImRegal + ` AND ` + sqlExemplarNichtVorgemerkt

	// sqlExemplarImRegal gilt für ein Exemplar, das im Regal steht und verliehen werden darf, auch wenn
	// eine Vormerkung darauf wartet. Das Exemplar ist als `e` gebunden.
	sqlExemplarImRegal = `e.ist_ausgesondert = false AND e.ist_ausleihbar = true
		AND NOT EXISTS (SELECT 1 FROM ausleihen a WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL)
		AND ` + sqlExemplarNichtImAbholfach

	// sqlExemplarNichtImAbholfach schließt ein Exemplar aus, das für eine Vormerkung im Abholfach
	// liegt, solange die Abholfrist läuft: dieselbe Bedingung, mit der die Theke es einem anderen
	// Leser verweigert (FindeVormerkungAmExemplar). Das Exemplar ist als `e` gebunden. NOT IN mit
	// einer Liste ohne Bezug auf `e` wertet die Datenbank einmal aus statt je Exemplar.
	sqlExemplarNichtImAbholfach = `e.id NOT IN (SELECT v.bereitgestellt_exemplar_id FROM vormerkungen v
		WHERE v.status = 'abholbereit' AND v.bereitgestellt_bis > CURRENT_TIMESTAMP
		  AND v.bereitgestellt_exemplar_id IS NOT NULL)`

	// sqlExemplarNichtVorgemerkt schließt die Exemplare aus, die im Regal auf einen wartenden Schüler
	// warten (sqlVorgemerktImRegal); NOT IN aus demselben Grund wie beim Abholfach.
	sqlExemplarNichtVorgemerkt = `e.id NOT IN (SELECT vm.exemplar_id FROM (` + sqlVorgemerktImRegal + `) vm)`

	// sqlFreigabeUnbewegt gilt für ein Exemplar, das im Abholfach frei wurde (stempleFreigabe) und sich
	// seither nicht bewegt hat: Jede Bewegung trägt einen neueren Stempel. Das Exemplar ist als `e` gebunden.
	sqlFreigabeUnbewegt = `e.abholfach_freigegeben_am = e.letzte_bewegung_am`

	// sqlExemplarNochImAbholfach gilt für ein Exemplar, das niemand abgeholt hat: Jeder kann es bekommen,
	// also zählt es als verfügbar, aber es liegt noch im Abholfach und muss zurück ins Regal.
	sqlExemplarNochImAbholfach = sqlFreigabeUnbewegt + ` AND ` + sqlExemplarImRegal

	// sqlFilterVerfuegbar zählt wie SQLBestandVerfuegbar in Abfragen, die die Exemplare als `e`
	// und die offene Ausleihe als `a` joinen (Katalogliste, Suche, Klassensätze, Lernmittel).
	sqlFilterVerfuegbar = `COUNT(e.id) FILTER (WHERE e.ist_ausleihbar = true AND e.ist_ausgesondert = false
		AND a.id IS NULL AND ` + sqlExemplarNichtImAbholfach + ` AND ` + sqlExemplarNichtVorgemerkt + `)`

	// sqlFilterVerliehen zählt in denselben Abfragen die verliehenen. Kein freies Exemplar heißt
	// nicht verliehen: Die übrigen können gesperrt, vorgemerkt oder im Abholfach sein.
	sqlFilterVerliehen = `COUNT(e.id) FILTER (WHERE e.ist_ausgesondert = false AND a.id IS NOT NULL)`

	// sqlExemplarErwartbar gilt für ein Exemplar, auf das sich warten lässt: ausleihbar, auch wenn es
	// gerade verliehen ist oder im Abholfach liegt, oder bestellt. Ein gesperrtes kommt nicht von
	// selbst zurück. Das Exemplar ist als `e` gebunden.
	sqlExemplarErwartbar = `e.ist_ausgesondert = false AND (e.ist_ausleihbar = true OR e.bestellstatus IS NOT NULL)`

	// sqlFilterZurueckBis ist in denselben Abfragen der nächste Tag, an dem ein verliehenes Exemplar
	// zurück sein soll; NULL, wenn keiner bevorsteht. Eine Dauerleihe hat keinen solchen Tag, ein
	// gesuchtes oder gesperrtes Exemplar steht danach nicht im Regal.
	sqlFilterZurueckBis = `MIN(a.rueckgabe_frist) FILTER (WHERE e.ist_ausleihbar = true AND e.ist_ausgesondert = false
		AND NOT a.ist_handapparat AND ` + sqlAusleiheNichtGesucht + ` AND a.rueckgabe_frist > CURRENT_TIMESTAMP)`

	// SQLBestandImZulauf zählt die bestellten, noch nicht eingetroffenen Exemplare.
	// Dieselbe Grenze wie SQLBestandGesamt, nur die andere Seite von bestellstatus: Beide
	// zusammen sind alle nicht ausgesonderten Exemplare (sqlTitelHatExemplar).
	SQLBestandImZulauf = `(SELECT count(*) FROM buecher_exemplare e
		WHERE e.titel_id = b.id AND e.ist_ausgesondert = false AND e.bestellstatus IS NOT NULL)`
)

// sqlFilterImZulauf ist dieselbe Grenze als COUNT-FILTER für Abfragen, die die Exemplare
// als `e` joinen (Katalogliste, Klassenbücher) statt je Titel zu zählen.
const sqlFilterImZulauf = `COUNT(e.id) FILTER (WHERE e.ist_ausgesondert = false AND e.bestellstatus IS NOT NULL)`

// sqlLetzteAusleihe ist die jüngste Ausleihe eines Titels, NULL für einen nie ausgeliehenen: über seine
// Exemplare im Bestand und die ausgesonderten, dazu über die endgültig gelöschten, deren Ausleihen mit
// ihnen gefallen sind (LoescheVerlusteEndgueltig). Einzusetzen in eine Abfrage, die den Titel als `t` und
// die Ausleihen seiner Exemplare als `a` bindet und nach t.id gruppiert.
const sqlLetzteAusleihe = `greatest(max(a.ausgeliehen_am), t.letzte_ausleihe_geloeschter)`

// sqlTitelHatExemplar sagt, ob ein Titel überhaupt ein Exemplar hat, das nicht ausgesondert
// ist: im Regal, verliehen oder im Zulauf. Ein Titel ohne ein solches Exemplar erscheint in
// keinem Katalog. Der Zulauf zählt als vorhanden: Die Bücher kommen, und wer die Bestellung
// sieht, soll den Titel finden.
//
// Der Titel bleibt in der Tabelle: Er verschwindet aus der Sicht, nicht aus dem Bestand, sonst
// legt ihn jemand ein zweites Mal an. Die Verwaltung erreicht ihn über die Sicht „Ohne
// Exemplare" derselben Liste (TitelAbfragen.LadeTitelListe) und die Bestellliste.
//
// titelAlias ist der Alias der Titeltabelle in der umgebenden Abfrage (`b`, `bt`).
func sqlTitelHatExemplar(titelAlias string) string {
	return `EXISTS (SELECT 1 FROM buecher_exemplare hx
		WHERE hx.titel_id = ` + titelAlias + `.id AND hx.ist_ausgesondert = false)`
}

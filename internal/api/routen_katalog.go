package api

import (
	"net/http"

	"bibliothek/internal/repository"
)

func (s *Server) registriereKatalogRouten(mux *http.ServeMux, katalogAbfragen *repository.KatalogAbfragen, protokollAbfragen *repository.ProtokollAbfragen) {
	// ── Medienkatalog: Titelliste, Buchmaske, Import, Export, Cover, Klassensätze ──
	// Lesend view_books, die Angaben zum Titel edit_books; was an einzelnen Exemplaren, Geräten und
	// Klassensätzen geschieht, hat je ein eigenes Recht (internal/db/rechte_vererbung.go). Die Kennung des Titels steht als Platzhalter in
	// der Adresse statt in einer Sammelroute mit selbst zerlegtem Pfad: Nur einen Platzhalter
	// sieht uuidPfadMiddleware in verlangeRecht, und eine falsche Kennung wird so 400 statt 500.
	mux.Handle("GET /api/books", s.verlangeRecht("view_books")(s.katalog().TitelListe()))
	mux.Handle("GET /api/books/{id}", s.verlangeRecht("view_books")(s.katalog().Titel()))
	mux.Handle("GET /api/books/vorhanden", s.verlangeRecht("view_books")(s.katalog().TitelVorhanden()))
	mux.Handle("GET /api/lookup/{isbn}", s.verlangeRecht("view_books")(s.katalog().ISBNSuche()))
	mux.Handle("POST /api/books", s.verlangeRecht("edit_books")(s.katalog().TitelAnlegen()))
	mux.Handle("PUT /api/books/{id}", s.verlangeRecht("edit_books")(s.katalog().TitelAendern()))
	// Löschen vieler Titel mit delete_books, nicht edit_books: Hinge es an edit_books, während das
	// Löschen eines einzelnen Titels delete_books verlangt, stünde die größere Handlung unter dem
	// kleineren Recht.
	mux.Handle("DELETE /api/books", s.verlangeRecht("delete_books")(s.katalog().MarkierteTitelLoeschen()))
	// Listenimport und Export des ganzen Katalogs: je ein eigenes Recht. Der Import legt viele Titel
	// auf einmal an, der Export gibt nur eine Datei hinaus; import_export_books heißt weiter so, weil
	// der Schlüssel in jeder Anlage steht.
	mux.Handle("POST /api/books/import", s.verlangeRecht("import_export_books")(s.katalog().ExcelImport()))
	mux.Handle("GET /api/admin/books/export", s.verlangeRecht("export_books")(s.katalog().CSVExport()))
	mux.Handle("POST /api/books/{id}/refresh-cover", s.verlangeRecht("edit_books")(s.katalog().CoverAktualisieren()))
	mux.Handle("POST /api/books/{id}/cover-upload", s.verlangeRecht("edit_books")(s.katalog().CoverHochladen()))
	mux.Handle("GET /api/admin/books/external-covers", s.verlangeRecht("edit_books")(s.katalog().FremdeCoverListe()))
	mux.Handle("POST /api/admin/books/retry-covers", s.verlangeRecht("edit_books")(s.katalog().FremdeCoverNeuLaden()))
	mux.Handle("GET /api/class-books", s.verlangeRecht("view_books")(s.katalog().Klassensaetze()))
	mux.Handle("GET /api/admin/class-books", s.verlangeRecht("edit_class_sets")(s.katalog().Klassensaetze()))
	mux.Handle("POST /api/admin/class-books", s.verlangeRecht("edit_class_sets")(s.katalog().KlassensaetzeAendern()))
	mux.Handle("POST /api/admin/class-books/add", s.verlangeRecht("edit_class_sets")(s.katalog().KlassensaetzeZuordnen()))
	mux.Handle("DELETE /api/admin/class-books", s.verlangeRecht("edit_class_sets")(s.katalog().KlassensatzGruppeLoeschen()))
	// Lehrerportal: Das Kollegium sieht Bestand und Mengen der Lernmittel und die Zuordnung der
	// Klassensätze hinter der Anmeldung, aber ohne view_books: Das Recht öffnete der Rolle auch den
	// ganzen Medienkatalog im Menü. Die Antworten tragen nur Buch- und Zähldaten, keine Ausleih-
	// oder Personendaten; die Klassensätze kommen aus derselben Tür wie /api/class-books.
	mux.Handle("GET /api/portal/klassensaetze", s.VerlangeAnmeldung()(s.katalog().Klassensaetze()))
	mux.Handle("GET /api/portal/lernmittel", s.VerlangeAnmeldung()(s.portal().Schulbuecher()))
	mux.Handle("GET /api/portal/lernmittel/export", s.VerlangeAnmeldung()(s.portal().SchulbuecherExport()))

	// ── Titel und Exemplare ──
	mux.Handle("GET /api/buecher/titel/loeschfolgen", s.verlangeRecht("delete_books")(s.katalog().TitelLoeschfolgen()))
	// Zwei Titel desselben Buchs zu einem: ein eigenes Recht neben dem Löschen. Beides nimmt einen
	// Titel weg, hier bleiben aber Exemplare, Ausleihen und Vormerkungen am anderen. Die Vorschau läuft durch denselben Weg und nimmt ihn am Ende zurück.
	mux.Handle("GET /api/buecher/titel/{id}/zusammenfuehren", s.verlangeRecht("merge_books")(s.katalog().TitelZusammenfuehrungVorschau()))
	mux.Handle("POST /api/buecher/titel/{id}/zusammenfuehren", s.verlangeRecht("merge_books")(s.katalog().FuehreTitelZusammen()))
	// Die Signatur aus dem Bestellkorb korrigieren: create_orders, nicht edit_books, dasselbe
	// Recht wie das Anlegen des Titels über /aus-isbn (internal/api/katalog/isbn_zu_titel.go).
	mux.Handle("PUT /api/buecher/titel/{id}/signatur", s.verlangeRecht("create_orders")(s.katalog().TitelSignaturSetzen()))
	// Dasselbe Recht für das Kennzeichen „Lernmittel" eines eben aus der DNB angelegten Titels;
	// es entscheidet über den Topf der Bestellung.
	mux.Handle("PUT /api/buecher/titel/{id}/lernmittel", s.verlangeRecht("create_orders")(s.katalog().TitelLernmittelSetzen()))
	// Schlagworte: Der Bestellkorb liest die vorhandenen, bevor er die Menge ersetzt. Schreiben
	// mit create_orders wie Signatur und Lernmittel daneben; das Buchformular schreibt über
	// PUT /api/books/{id} (edit_books), die Auswahl in „Suche & Filter“ ein Wort an viele Titel mit
	// demselben Recht, alle über repository.SetzeSchlagworte.
	mux.Handle("GET /api/buecher/titel/{id}/schlagworte", s.verlangeRecht("view_books")(s.katalog().TitelSchlagworte()))
	mux.Handle("PUT /api/buecher/titel/{id}/schlagworte", s.verlangeRecht("create_orders")(s.katalog().TitelSchlagworteSetzen()))
	mux.Handle("PUT /api/buecher/titel/schlagwort", s.verlangeRecht("edit_books")(s.katalog().SchlagwortAnTitelnSetzen()))
	// Auflagen eines Schulbuchs: Zusammenfassen und Lösen aus der Titelmaske mit edit_books,
	// „Neue Auflage bestellen" im Bestellbedarf mit create_orders. Alle rufen
	// internal/repository/auflagen.go; dieselbe Tür wie für die Titelmaske, andere Route, anderes Recht,
	// wie bei den Schlagworten.
	mux.Handle("GET /api/buecher/titel/{id}/auflagen", s.verlangeRecht("view_books")(s.katalog().TitelAuflagen()))
	mux.Handle("POST /api/buecher/titel/{id}/auflagen", s.verlangeRecht("edit_books")(s.katalog().AuflagenZusammenfassen()))
	mux.Handle("DELETE /api/buecher/titel/{id}/auflagen", s.verlangeRecht("edit_books")(s.katalog().AuflageLoesen()))
	mux.Handle("POST /api/buecher/titel/{id}/neue-auflage", s.verlangeRecht("create_orders")(s.katalog().AuflagenZusammenfassen()))

	// Exemplare
	// Titel-Tür für Bildschirme außerhalb der Theke (Etiketten-Titelsuche im Druck-Center):
	// dieselbe Suche wie GET /api/search, aber nur Titel und hinter view_books statt
	// perform_actions.
	mux.Handle("GET /api/buecher/titel/suche", s.verlangeRecht("view_books")(s.druck().TitelSuche(katalogAbfragen)))
	// Das Exemplar zu einer Nummer für die Suche im Medienkatalog: dieselbe Erkennung wie an der
	// Theke, auch über das Etikett von der bisherigen Bibliothekssoftware, ohne Buchung und ohne Ausweise.
	mux.Handle("GET /api/buecher/exemplare/erkennen", s.verlangeRecht("view_books")(s.katalog().ExemplarErkennen(katalogAbfragen)))
	// Die Exemplarliste trägt den heutigen Ersatzwert je Exemplar. Das Recht bleibt view_books:
	// Was ein Ersatz kostet, ist eine Angabe über das Buch, kein Datum eines Schülers. Gerechnet
	// wird mit derselben Funktion wie im Dialog zum Melden eines Schadens, gelesen über die
	// BescheidAbfragen, denen die Größen der Staffel gehören.
	mux.Handle("GET /api/buecher/titel/{id}/exemplare", s.verlangeRecht("view_books")(s.katalog().TitelExemplare(repository.NewBescheidAbfragen(s.DB.Pool))))
	// Ausleiher und Historie hinter view_students, nicht view_books: Beide verknüpfen Namen von
	// Schülern mit Titeln, die Historie über Jahre, wie die Vormerkungen. Ohne das Recht zeigt die
	// Buchakte die Liste leer und nennt sie als fehlend (useBuchakte.svelte.js); Exemplare und
	// Verfügbarkeit bleiben view_books.
	mux.Handle("GET /api/buecher/titel/{id}/ausleiher", s.verlangeRecht("view_students")(s.katalog().TitelAusleiher()))
	mux.Handle("GET /api/buecher/titel/{id}/historie", s.verlangeRecht("view_students")(s.katalog().TitelHistorie()))
	mux.Handle("POST /api/print/labels", s.verlangeRecht("view_books")(s.druck().Etikettenbogen()))
	// Den angefangenen Bogen teilen Buch- und Schüler-Etiketten; wer eines von beiden druckt, liest ihn.
	mux.Handle("GET /api/print/etikettenboegen", s.verlangeRecht("view_books", "view_students")(s.druck().Etikettenboegen()))
	// Ein ganzes Fach oder ein Nummernbereich für den Druck; lesen wie die Exemplare eines Titels.
	mux.Handle("GET /api/exemplare/etiketten-auswahl", s.verlangeRecht("view_books")(s.druck().EtikettenAuswahl()))

	// Nachdruck: Welche Exemplare haben noch kein Etikett, und Gegenbuchung nach dem Druck.
	// edit_copies statt view_books, weil die Gegenbuchung das Exemplar ändert.
	mux.Handle("GET /api/exemplare/etiketten-offen", s.verlangeRecht("edit_copies")(s.druck().EtikettenOffen()))
	mux.Handle("GET /api/exemplare/etiketten-offen/anzahl", s.verlangeRecht("edit_copies")(s.druck().EtikettenOffenAnzahl()))
	mux.Handle("POST /api/exemplare/etiketten-gedruckt", s.verlangeRecht("edit_copies")(s.druck().EtikettenGedrucktVermerken()))
	// Der Weg zurück nach einem Papierstau.
	mux.Handle("POST /api/exemplare/etiketten-zuruecksetzen", s.verlangeRecht("edit_copies")(s.druck().EtikettenZuruecksetzen()))
	// Eigentum markierter Exemplare: edit_copies wie Barcode und Status, Grund
	// Pflicht, jede Änderung im Protokoll.
	mux.Handle("PUT /api/exemplare/eigentum", s.verlangeRecht("edit_copies")(s.katalog().ExemplarEigentumSetzen()))
	// Standort markierter Exemplare: edit_copies wie das Eigentum daneben, jede Änderung im
	// Protokoll. Die Vorschläge liest auch das Feld „Standort“ der Titelmaske (edit_books).
	mux.Handle("PUT /api/exemplare/standort", s.verlangeRecht("edit_copies")(s.katalog().ExemplarStandortSetzen()))
	mux.Handle("GET /api/exemplare/standorte", s.verlangeRecht("edit_copies", "edit_books")(s.katalog().ExemplarStandorte()))
	// Signatur markierter Exemplare: edit_copies wie der Standort, jede Änderung im Protokoll.
	mux.Handle("PUT /api/exemplare/signatur", s.verlangeRecht("edit_copies")(s.katalog().ExemplarSignaturSetzen()))

	// Abgangs- und Zugangsbuch: welche Exemplare in einem Zeitraum aus dem Bestand gingen oder
	// hineinkamen; dazu der Bestand der Schulbücher zum Stichtag. Ein eigenes Recht neben view_books:
	// Die Nachweise nennen Lieferanten, Mittelherkunft und Abgangsgrund, und wer ein Buch sucht,
	// braucht sie nicht.
	mux.Handle("GET /api/bestand/abgangsbuch", s.verlangeRecht("view_stock_books")(s.katalog().Abgangsbuch()))
	mux.Handle("GET /api/bestand/abgangsbuch/pdf", s.verlangeRecht("view_stock_books")(s.katalog().AbgangsbuchPDF()))
	mux.Handle("GET /api/bestand/schulbuecher", s.verlangeRecht("view_stock_books")(s.katalog().Schulbuchbestand()))
	mux.Handle("GET /api/bestand/schulbuecher/pdf", s.verlangeRecht("view_stock_books")(s.katalog().SchulbuchbestandPDF()))
	mux.Handle("GET /api/bestand/zugangsbuch", s.verlangeRecht("view_stock_books")(s.katalog().Zugangsbuch()))
	mux.Handle("GET /api/bestand/zugangsbuch/pdf", s.verlangeRecht("view_stock_books")(s.katalog().ZugangsbuchPDF()))

	mux.Handle("DELETE /api/buecher/exemplare/{id}", s.verlangeRecht("delete_copies")(s.katalog().ExemplarAussondern(katalogAbfragen)))

	// Einzelne Felder eines Exemplars ändern
	mux.Handle("PUT /api/buecher/exemplare/{id}/barcode", s.verlangeRecht("edit_copies")(s.katalog().ExemplarBarcodeSetzen(katalogAbfragen)))
	mux.Handle("PUT /api/buecher/exemplare/{id}/status", s.verlangeRecht("edit_copies")(s.katalog().ExemplarStatusAendern(katalogAbfragen, repository.NewBescheidAbfragen(s.DB.Pool))))

	// ── Ausleihen ──
	// Verlängern und Fristen setzen haben ein eigenes Recht (extend_loans), getrennt vom Pflegen
	// des Katalogs; es erbt seine Halter von edit_books (internal/db/rechte_vererbung.go). Die
	// Lernmittel einer ganzen Klasse verlängert, wer den LMF-Plan bearbeitet (edit_lmf_plan).
	einstellungsAbfragen := repository.NewEinstellungsAbfragen(s.DB.Pool)
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", s.verlangeRecht("extend_loans")(s.theke().AusleiheVerlaengern(einstellungsAbfragen)))
	mux.Handle("POST /api/ausleihen/global-extend-lmf", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LernmittelDerKlasseVerlaengern()))

	// ── LMF-Plan (Termine für Rückgabe und Ausgabe je Klasse) ──
	// Lesen: jede Sitzung (das Kollegium liest den Plan im Portal; PII-Stufe 0, Daten und
	// Klassennamen). Schreiben: edit_lmf_plan, ein eigenes Recht neben edit_books, weil das
	// Veröffentlichen eines Rückgabe-Plans die Fristen vieler Ausleihen setzt.
	mux.Handle("GET /api/lmf-termine", s.VerlangeAnmeldung()(s.lernmittel().LMFTermine()))
	mux.Handle("GET /api/lmf-termine/pdf", s.VerlangeAnmeldung()(s.lernmittel().LMFPlanPDF(false)))
	// Der Entwurf als PDF zur Abnahme durch die Schulleitung, bevor er veröffentlicht ist. Nur
	// der Planer; das Kollegium sieht Entwürfe nirgends.
	mux.Handle("GET /api/lmf-termine/entwurf/pdf", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LMFPlanPDF(true)))
	// Geschrieben wird der Plan als Reihenfolge (internal/api/lernmittel/lmf_plan.go): ein Aufruf je Art,
	// die Vorschau über denselben Aufruf. Routen für einzelne Termine gibt es nicht; eine zweite
	// Tür je Zeile gäbe zwei Wahrheiten.
	mux.Handle("GET /api/lmf-plan/{art}", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LMFPlan()))
	mux.Handle("PUT /api/lmf-plan/{art}", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LMFPlanSchreiben()))
	mux.Handle("DELETE /api/lmf-plan/{art}", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LMFPlanVerwerfen()))
	// Veröffentlichen: Speichern legt einen Entwurf an, erst dieser Aufruf macht ihn für
	// Portal und PDF sichtbar und setzt bei einem Rückgabe-Plan die Fristen.
	mux.Handle("POST /api/lmf-plan/{art}/veroeffentlichen", s.verlangeRecht("edit_lmf_plan")(s.lernmittel().LMFPlanVeroeffentlichen()))
	mux.Handle("PATCH /api/admin/ausleihen/{id}/faelligkeit", s.verlangeRecht("extend_loans")(s.theke().AusleihFristSetzen(protokollAbfragen)))

	// Der Titel zu einer ISBN, notfalls aus den Katalogdiensten
	mux.Handle("POST /api/buecher/aus-isbn", s.verlangeRecht("create_orders")(s.katalog().ISBNZuTitel()))

	// Vormerkungen
	vormerkungsAbfragen := repository.NewVormerkungsAbfragen(s.DB.Pool)
	// Eigenes enges Recht manage_vormerkungen, nicht view_books:
	// Die Liste verknüpft Namen von
	// Schülern mit ihrem Leseinteresse und erlaubt Anlegen und Löschen für jeden Leser. Sie zeigt
	// aber nur die Felder der Theke (Name, Klasse); dafür das volle view_students zu verlangen
	// (Leserakte, Adressen, Mahnwesen), wäre zu grob, Helfer verlören die Warteliste ganz. Admin,
	// Leitung und Mitarbeiter haben das Recht ab Werk, Helfer über die Rechte-Matrix (Vorgabe aus,
	// internal/db/rechte_vorgabe.go). Der Einzelfall am Rückgabe-Scan („reserviert für X") bleibt: Den Namen braucht
	// die Theke, um das Buch für die richtige Person beiseitezulegen.
	mux.Handle("GET /api/vormerkungen", s.verlangeRecht("manage_vormerkungen")(s.theke().Vormerkungen(vormerkungsAbfragen)))
	mux.Handle("GET /api/vormerkungen/zuruecklegen", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungenZuruecklegen(vormerkungsAbfragen)))
	mux.Handle("GET /api/vormerkungen/zuruecklegen/anzahl", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungenZuruecklegenAnzahl(vormerkungsAbfragen)))
	mux.Handle("GET /api/vormerkungen/nicht-abgeholt", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungenNichtAbgeholt(vormerkungsAbfragen)))
	mux.Handle("GET /api/vormerkungen/nicht-abgeholt/anzahl", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungenNichtAbgeholtAnzahl(vormerkungsAbfragen)))
	mux.Handle("POST /api/vormerkungen/nicht-abgeholt/{id}/zurueckgestellt", s.verlangeRecht("manage_vormerkungen")(s.theke().NichtAbgeholtesZurueckstellen(vormerkungsAbfragen)))
	mux.Handle("POST /api/vormerkungen", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungAnlegen(vormerkungsAbfragen)))
	mux.Handle("DELETE /api/vormerkungen/{id}", s.verlangeRecht("manage_vormerkungen")(s.theke().VormerkungLoeschen(vormerkungsAbfragen)))

	// Reservierungen von Klassensätzen
	//
	// create_reservations statt view_students: Die Tür fasst keine Daten von Schülern an, sie nimmt
	// Titel, Klasse als Freitext und Anzahl entgegen. Hinge sie an view_students, bräuchte, wer im
	// Portal des Kollegiums reservieren darf, dasselbe Recht wie Schülerdatei und Druck-Center; die
	// eine Funktion des Portals zöge die ganze Schülerdatei mit auf.
	mux.Handle("POST /api/reservierungen/klassensatz", s.verlangeRecht("create_reservations")(s.portal().KlassensatzReservierungAnlegen()))
	// Die Liste der Bibliothek und ihre Zahl hängen am Recht, das sie abarbeitet, nicht an
	// view_orders: Wer bereitstellt, muss dafür keine Bestellungen mit Preisen und Lieferanten sehen.
	mux.Handle("GET /api/reservierungen/klassensatz", s.verlangeRecht("handle_requests")(s.portal().KlassensatzReservierungen()))
	mux.Handle("GET /api/reservierungen/klassensatz/anzahl", s.verlangeRecht("handle_requests")(s.portal().KlassensatzReservierungenAnzahl()))
	// Warteschlange für das Kollegium: dasselbe Recht wie das Anlegen; wer
	// reservieren darf, darf sehen, wer vor ihm dran ist.
	mux.Handle("GET /api/reservierungen/klassensatz/offen", s.verlangeRecht("create_reservations")(s.portal().OffeneKlassensatzReservierungen()))
	mux.Handle("GET /api/reservierungen/klassensatz/eigene", s.verlangeRecht("create_reservations")(s.portal().EigeneKlassensatzReservierungen()))
	// Der Katalog, in dem das Kollegium sucht und reserviert, und die Schlagworte, die
	// darunter als Filter stehen: wie der öffentliche Katalog, dazu Lernmittel und bestellte
	// Titel (internal/api/portal/katalog_kollegium.go). Dasselbe Recht wie das Reservieren.
	mux.Handle("GET /api/reservierungen/klassensatz/katalog", s.verlangeRecht("create_reservations")(s.portal().KollegiumKatalogSuche()))
	mux.Handle("GET /api/reservierungen/klassensatz/katalog/filter", s.verlangeRecht("create_reservations")(s.portal().KollegiumKatalogFilter()))

	// Geräte (ein Bereich im Medienkatalog): Geräte sind Bestand, gelesen wird mit
	// view_books. Anlegen und Ändern haben ein eigenes Recht: Geräte betreut oft jemand anderes.
	geraeteAbfragen := repository.NewGeraeteAbfragen(s.DB.Pool)
	mux.Handle("GET /api/geraete", s.verlangeRecht("view_books")(s.katalog().Geraete(geraeteAbfragen)))
	mux.Handle("POST /api/geraete", s.verlangeRecht("manage_devices")(s.katalog().GeraetAnlegen(geraeteAbfragen)))
	mux.Handle("PUT /api/geraete/{id}", s.verlangeRecht("manage_devices")(s.katalog().GeraetAendern(geraeteAbfragen)))
	// Abschließen schickt der Lehrkraft die Bereit-Mail; das eigene Recht trennt es vom Bestellen
	// bei Händlern (create_orders), das die Bücherei nicht braucht.
	mux.Handle("PUT /api/reservierungen/klassensatz/{id}/erledigen", s.verlangeRecht("handle_requests")(s.portal().KlassensatzReservierungErledigen()))

	// Anliegen der Lehrkräfte (Wunsch oder Meldung): Anlegen und die eigene Statusliste laufen
	// wie die Reservierung eines Klassensatzes über create_reservations, das Recht des Kollegiums
	// im Portal, nicht über view_students (siehe die Route der Klassensätze). Die Arbeitsliste, ihre
	// Zahl und das Abhaken gehören der Bibliothek und hängen an handle_reports, getrennt vom
	// Bereitstellen der Klassensätze (handle_requests).
	mux.Handle("POST /api/anliegen", s.verlangeRecht("create_reservations")(s.portal().AnliegenAnlegen()))
	mux.Handle("GET /api/anliegen/eigene", s.verlangeRecht("create_reservations")(s.portal().EigeneAnliegen()))
	mux.Handle("GET /api/anliegen/offen", s.verlangeRecht("handle_reports")(s.portal().OffeneAnliegen()))
	mux.Handle("GET /api/anliegen/anzahl", s.verlangeRecht("handle_reports")(s.portal().OffeneAnliegenAnzahl()))
	mux.Handle("PUT /api/anliegen/{id}/erledigen", s.verlangeRecht("handle_reports")(s.portal().AnliegenErledigen()))

	// „Deine Ausleihen“ im Portal: Die Tür zeigt nur, was auf die angemeldete Person ausgeliehen
	// ist. Deshalb genügt das Recht des Portals; fremde Ausleihen zeigt die Leserakte (view_students).
	mux.Handle("GET /api/ausleihen/eigene", s.verlangeRecht("create_reservations")(s.portal().EigeneAusleihen()))
}

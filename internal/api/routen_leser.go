package api

import (
	"bibliothek/internal/repository"
	"net/http"
)

func (s *Server) registriereLeserRouten(mux *http.ServeMux, leserAbfragen *repository.LeserAbfragen, mahnAbfragen *repository.MahnwesenAbfragen, protokollAbfragen *repository.ProtokollAbfragen) {
	// ── Leser ──
	// Die Klassenliste hinter Jahrgangsfilter und Jahrgangs-Auswahlfeld.
	lmfAbfragen := repository.NewLMFAbfragen(s.DB.Pool)
	mux.Handle("GET /api/schueler", s.verlangeRecht("view_students")(s.leser().Leserliste(leserAbfragen, lmfAbfragen)))
	mux.Handle("GET /api/schueler/{id}", s.verlangeRecht("view_students")(s.leser().Leserakte(leserAbfragen)))
	mux.Handle("POST /api/schueler", s.verlangeRecht("create_students")(s.leser().LeserAnlegen()))

	// Klebeetiketten der markierten Schüler (Name, Klasse, Barcode). view_students wie
	// der Ausweis-Stapeldruck: Es ist derselbe Vorgang mit anderem Papier, und die
	// Angaben darauf stehen ohnehin schon in der Liste, aus der markiert wurde.
	mux.Handle("POST /api/print/schueler-etiketten", s.verlangeRecht("view_students")(s.druck().SchuelerEtiketten(leserAbfragen)))
	// Ändern hängt an edit_students, nicht an create_students: Stammdaten pflegen ist nicht dasselbe
	// wie jemanden neu anlegen. Sperren und Aufheben hängen an lock_students, das aus edit_students
	// hervorging: Wer eine Adresse korrigieren darf, hebt damit keine Sperre auf. Ab Werk haben alle
	// drei Rechte dieselben Rollen (Admin, Leitung und Mitarbeiter ja, Kollegium und Helfer nein;
	// internal/db/rechte_vorgabe.go).
	mux.Handle("PATCH /api/schueler/{id}", s.verlangeRecht("edit_students")(s.leser().LeserAendern(protokollAbfragen)))
	mux.Handle("PATCH /api/admin/students/{id}/lock", s.verlangeRecht("lock_students")(s.leser().LeserSperren(protokollAbfragen)))
	mux.Handle("DELETE /api/schueler/{id}", s.verlangeRecht("delete_students")(s.leser().LeserLoeschen(leserAbfragen)))
	// Die angekreuzten Ehemaligen auf einmal, mit denselben Regeln; ihre Bücher als Verlust nur
	// mit „Leser endgültig löschen“ (die Tür prüft es selbst, wenn der Auftrag es verlangt).
	mux.Handle("DELETE /api/schueler", s.verlangeRecht("delete_students")(s.leser().MarkierteLeserLoeschen(leserAbfragen)))

	// Die Auskunft nach Art. 15 DSGVO hat ein eigenes Recht: Sie bündelt alle personenbezogenen
	// Daten eines Lesers. Zeigt auf ihn ein Zugangskonto, verlangt die Tür zusätzlich manage_users
	// (dsgvoKontoRecht).
	mux.Handle("GET /api/schueler/{id}/dsgvo-auskunft", s.verlangeRecht("disclose_student_data")(s.leser().DSGVOAuskunft()))
	mux.Handle("GET /api/schueler/{id}/dsgvo-auskunft/pdf", s.verlangeRecht("disclose_student_data")(s.leser().DSGVOAuskunftPDF()))

	// Zusammenführen zweier Datensätze (umbenannt ohne Schüler-ID, Dublette aus Handanlage und
	// Import): das Recht der Verwaltung wie beim endgültigen Löschen, weil es nicht umkehrbar ist
	// und in die Identität eingreift.
	mux.Handle("POST /api/schueler/{id}/zusammenfuehren", s.verlangeRecht("merge_students")(s.leser().LeserZusammenfuehren()))
	mux.Handle("GET /api/schueler/{id}/zusammenfuehren-kandidaten", s.verlangeRecht("merge_students")(s.leser().Zusammenfuehrungskandidaten()))
	// „Vielleicht doppelt“ in der Leserdatei: die Vorschläge und das Nein dazu, mit dem Recht des
	// Zusammenführens, zu dem sie führen.
	mux.Handle("GET /api/schueler/vielleicht-doppelt", s.verlangeRecht("merge_students")(s.leser().VielleichtDoppelt()))
	mux.Handle("POST /api/schueler/nicht-doppelt", s.verlangeRecht("merge_students")(s.leser().NichtDoppelt()))

	// Papierkorb
	mux.Handle("GET /api/schueler/deleted", s.verlangeRecht("delete_students")(s.leser().Papierkorb()))
	mux.Handle("POST /api/schueler/{id}/restore", s.verlangeRecht("delete_students")(s.leser().LeserWiederherstellen()))
	// Endgültig löschen: ein eigenes, stärkeres Recht als das Löschen in den Papierkorb.
	mux.Handle("DELETE /api/schueler/deleted/{id}", s.verlangeRecht("manage_students_admin")(s.leser().LeserEndgueltigLoeschen(leserAbfragen)))

	// Fotos: Die beiden Richtungen sprechen verschiedene Kennungen an. Hochgeladen wird über die
	// UUID des Lesers (der Aufrufer kennt den Datensatz), ausgeliefert über den Barcode:
	// leseFotoURL (internal/api/leser/leserakte.go) baut die Adresse als /api/schueler/<barcode>/photo, und
	// die Oberfläche setzt sie unverändert als <img src>.
	//
	// Deshalb heißt der Platzhalter im GET {barcode_id} und nicht {id}: uuidPfadMiddleware prüft
	// die Parameter in uuidPfadParameter, darunter "id", und wiese jeden echten Barcode (etwa
	// "S-abg1-ms3p7309e19de436") mit 400 ab; kein Foto käme an.
	mux.Handle("POST /api/schueler/{id}/photo", s.verlangeRecht("upload_photos")(s.leser().FotoHochladen()))
	mux.Handle("GET /api/schueler/{barcode_id}/photo", s.verlangeRecht("view_students")(s.leser().Foto()))

	// Klassen. Die Namen sind keine Schülerdaten, und gewählt wird die Klasse mit verschiedenen
	// Rechten: Leserdatei (view_students), Klassensätze (edit_class_sets), LMF-Verlängerung
	// (edit_lmf_plan), Klassenleitungen (assign_class_teachers). Hinge die Liste an einem davon,
	// sähen die anderen „Klassen nicht geladen".
	mux.Handle("GET /api/klassen", s.VerlangeAnmeldung()(s.leser().Klassen(leserAbfragen)))
	// Die besetzten Jahrgänge für das Auswahlfeld des Filters in der Leserdatei.
	mux.Handle("GET /api/jahrgaenge", s.verlangeRecht("view_students")(s.leser().Jahrgaenge(lmfAbfragen)))
	mux.Handle("GET /api/klassen-mapping", s.verlangeRecht("assign_class_teachers")(s.mahnwesen().Klassenleitungen()))
	mux.Handle("POST /api/klassen-mapping", s.verlangeRecht("assign_class_teachers")(s.mahnwesen().KlassenleitungSetzen()))
	mux.Handle("DELETE /api/klassen-mapping/{klasse}", s.verlangeRecht("assign_class_teachers")(s.mahnwesen().KlassenleitungLoeschen()))

	// Import aus der LUSD: import_students statt manage_users, das Recht, das die Rechte-Oberfläche
	// als „LUSD-Import" zeigt. Ein Schalter, der nichts schaltet, wäre schlimmer als keiner:
	// Er behauptete eine Einstellung, die es nicht gibt. Ab Werk haben es Admin, Leitung und
	// Mitarbeiter (internal/db/rechte_vorgabe.go).
	mux.Handle("POST /api/lusd/preview", s.verlangeRecht("import_students")(s.leser().LUSDVorschau()))
	mux.Handle("POST /api/lusd/import", s.verlangeRecht("import_students")(s.leser().LUSDImport()))

	// Schuljahreswechsel
	mux.Handle("POST /api/students/promote", s.verlangeRecht("promote_students")(s.leser().Schuljahreswechsel()))

	// Abgänger
	mux.Handle("GET /api/abgaenger", s.verlangeRecht("view_graduates")(s.mahnwesen().Abgaenger()))
	mux.Handle("GET /api/abgaenger/pdf", s.verlangeRecht("view_graduates")(s.mahnwesen().AbgaengerKontoauszuegePDF()))
	// Versand ist mehr als Lesen: dasselbe Recht wie der Mahnlauf (send_dunning),
	// nicht das reine view_graduates der Liste.
	mux.Handle("POST /api/abgaenger/mail", s.verlangeRecht("send_dunning")(s.mahnwesen().AbgaengerKontoauszuegeVersenden()))

	// Schäden
	schadensAbfragen := repository.NewSchadensAbfragen(s.DB.Pool)
	// Einen Schaden melden legt eine Forderung an; das Recht ging aus edit_students hervor.
	mux.Handle("POST /api/damage/report", s.verlangeRecht("report_damage")(s.schaden().SchadenMelden(schadensAbfragen)))
	// Gesucht: laut Leser zurückgegeben, nicht gefunden. Kein Schadensfall, derselbe Dialog (Migration 205).
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/gesucht", s.verlangeRecht("report_damage")(s.schaden().AusleiheGesucht()))
	// Gebühren-Erledigung: Lesen wie die Akte (view_students), Erledigen mit manage_claims; die
	// Begründung steht im Kopf von internal/api/schaden/forderung_erledigen.go.
	mux.Handle("GET /api/schueler/{id}/schadensfaelle", s.verlangeRecht("view_students")(s.schaden().SchadensfaelleDesSchuelers(schadensAbfragen)))

	// ── Bescheide über Schadensersatz ──
	//
	// Die Briefe eines Schülers liest, wer seine Akte sieht (view_students); die Arbeitsliste aller
	// Schüler steht im Mahnwesen und folgt dessen Recht (view_dunning). Den Brief selbst druckt beides
	// nach. Schreiben und Übergeben haben ein eigenes Recht: Der Bescheid ist ein Verwaltungsakt,
	// eine Zahlung buchen (manage_claims) ist Kasse.
	bescheidAbfragen := repository.NewBescheidAbfragen(s.DB.Pool)
	mux.Handle("GET /api/schueler/{id}/bescheid-vorschlag", s.verlangeRecht("issue_notices")(s.schaden().BescheidVorschlag(bescheidAbfragen)))
	// Der Vorschlag für den Betrag im Dialog zum Melden: dasselbe Recht wie das Melden selbst;
	// wer die Forderung anlegen darf, darf auch den Vorschlag dafür sehen.
	mux.Handle("GET /api/buecher/exemplare/{id}/ersatzwert-vorschlag", s.verlangeRecht("report_damage")(s.schaden().ErsatzwertVorschlag(bescheidAbfragen)))
	mux.Handle("GET /api/schueler/{id}/bescheide", s.verlangeRecht("view_students")(s.schaden().BescheideDesSchuelers(bescheidAbfragen)))
	mux.Handle("POST /api/schueler/{id}/bescheide", s.verlangeRecht("issue_notices")(s.schaden().BescheidErstellen(bescheidAbfragen)))
	mux.Handle("GET /api/bescheide", s.verlangeRecht("view_dunning")(s.schaden().Bescheide(bescheidAbfragen)))
	mux.Handle("GET /api/bescheide/ausstehend", s.verlangeRecht("view_dunning")(s.schaden().BescheideAusstehend(bescheidAbfragen)))
	mux.Handle("GET /api/bescheide/{id}/pdf", s.verlangeRecht("view_students", "view_dunning")(s.schaden().BescheidPDF(bescheidAbfragen)))
	mux.Handle("POST /api/bescheide/{id}/uebergeben", s.verlangeRecht("issue_notices")(s.schaden().BescheidUebergeben(bescheidAbfragen)))
	mux.Handle("POST /api/schadensfaelle/{id}/bezahlt", s.verlangeRecht("manage_claims")(s.schaden().ZahlungVerbuchen(schadensAbfragen)))
	mux.Handle("POST /api/schadensfaelle/{id}/storno", s.verlangeRecht("manage_claims")(s.schaden().ForderungStornieren(schadensAbfragen)))

	// Mahnwesen
	mux.Handle("GET /api/mahnwesen", s.verlangeRecht("view_dunning")(s.mahnwesen().UeberfaelligeAusleihen(mahnAbfragen)))
	// Massenversand: je überfällige Klasse eine Mahnliste an die Klassenleitung
	// (nie direkt an Schüler, Datenschutz durch Gestaltung; internal/api/mahnwesen/mahnlisten_versand.go).
	mux.Handle("POST /api/mail/send-bulk-overdue", s.verlangeRecht("send_dunning")(s.mahnwesen().MahnlistenVersenden(mahnAbfragen)))
}

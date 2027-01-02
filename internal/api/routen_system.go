package api

import (
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"net/http"
)

func (s *Server) registriereSystemRouten(mux *http.ServeMux, protokollAbfragen *repository.ProtokollAbfragen, kontoAbfragen *repository.KontoAbfragen, pool db.Pool) {
	// ── Benutzer und Rechte ──
	mux.Handle("GET /api/benutzer", s.verlangeRecht("manage_users")(s.benutzer().Konten(kontoAbfragen)))
	mux.Handle("POST /api/benutzer", s.verlangeRecht("manage_users")(s.benutzer().KontoAnlegen(kontoAbfragen)))
	mux.Handle("PUT /api/benutzer/{id}", s.verlangeRecht("manage_users")(s.benutzer().KontoAendern(kontoAbfragen)))
	mux.Handle("DELETE /api/benutzer/{id}", s.verlangeRecht("manage_users")(s.benutzer().KontoLoeschen(kontoAbfragen)))

	// ── Einstellungen ──
	einstellungsAbfragen := repository.NewEinstellungsAbfragen(pool)
	mux.Handle("GET /api/einstellungen", s.verlangeRecht("manage_school_settings", "manage_settings")(s.system().Einstellungen(einstellungsAbfragen)))
	mux.Handle("PUT /api/einstellungen", s.verlangeRecht("manage_school_settings", "manage_settings")(s.system().EinstellungenSchreiben(einstellungsAbfragen)))
	// Die Fristen der Sitzung (Theke leeren, Sperrbildschirm) braucht jede angemeldete Oberfläche,
	// auch Helfer und Kollegium, die /api/einstellungen nicht lesen dürfen. Nur die zwei
	// Zahlen, keine Schul- oder Betriebsdaten.
	mux.Handle("GET /api/einstellungen/sitzung", s.VerlangeAnmeldung()(s.system().SitzungsEinstellungen(einstellungsAbfragen)))

	// Ausweis-Design (zentral, für alle vernetzten Arbeitsplätze). Lesen breit (jeder,
	// der Ausweise druckt), Speichern mit eigenem Recht: Wer die Karte gestaltet, stellt deshalb
	// nicht Fristen und Beträge ein.
	mux.Handle("GET /api/ausweis-layout", s.verlangeRecht("view_students")(s.druck().AusweisLayout()))
	mux.Handle("PUT /api/ausweis-layout", s.verlangeRecht("edit_card_layout")(s.druck().AusweisLayoutSchreiben()))

	mailEinstellungsAbfragen := repository.NewMailEinstellungsAbfragen(pool)
	mux.Handle("GET /api/admin/settings/mail", s.verlangeRecht("manage_settings")(s.system().MailEinstellungen(mailEinstellungsAbfragen)))
	mux.Handle("PUT /api/admin/settings/mail", s.verlangeRecht("manage_settings")(s.system().MailEinstellungenSchreiben(mailEinstellungsAbfragen)))
	mux.Handle("POST /api/admin/settings/mail/test", s.verlangeRecht("manage_settings")(s.system().TestmailSenden()))
	// Abgleich der Adressen mit dem globalen Adressbuch des Webmails (internal/api/system/adressabgleich.go).
	mux.Handle("GET /api/admin/settings/adressabgleich", s.verlangeRecht("manage_settings")(s.system().AdressabgleichZugang(mailEinstellungsAbfragen)))
	mux.Handle("PUT /api/admin/settings/adressabgleich", s.verlangeRecht("manage_settings")(s.system().AdressabgleichZugangSchreiben(mailEinstellungsAbfragen)))
	mux.Handle("POST /api/admin/settings/adressabgleich/lauf", s.verlangeRecht("manage_settings")(s.system().AdressabgleichLauf()))

	// Rechte
	mux.Handle("GET /api/admin/permissions", s.verlangeRecht("manage_users")(s.benutzer().RechteMatrix()))
	mux.Handle("GET /api/admin/system/backup-status", s.verlangeRecht("view_system_status")(s.system().BackupStand()))
	// Die Verallgemeinerung des Wächters über das Backup: Was ist eingerichtet, aber nicht in
	// Betrieb? Siehe internal/bereitschaft/bereitschaft.go. Ansehen ist ein eigenes Recht: Wer den
	// Betrieb überwacht, ändert dafür keine Einstellung.
	//
	// Bewusst eine Zeile: pii_matrix_test.go liest die Registrierungen zeilenweise und sähe bei
	// einem Umbruch das Recht nicht. Lieber eine lange Zeile als eine Prüfung, die man entschärfen
	// muss.
	mux.Handle("GET /api/admin/system/betriebsbereitschaft", s.verlangeRecht("view_system_status")(s.system().Betriebsbereitschaft(einstellungsAbfragen, mailEinstellungsAbfragen, repository.NewBetriebszustandAbfragen(pool))))
	// Einen Punkt ignorieren verlangt das Recht, mit dem man auch die Alarm-Empfänger einstellt: Er
	// löst danach keine Alarm-Mail mehr aus.
	mux.Handle("PUT /api/admin/system/betriebsbereitschaft/ignoriert", s.verlangeRecht("manage_settings")(s.system().BetriebsbereitschaftIgnorieren(repository.NewBetriebszustandAbfragen(pool))))
	// Die Fehler im Log stehen neben der Betriebsbereitschaft, nicht in ihr: Sie nennen Ereignisse,
	// keine Zustände (internal/api/system/fehler_im_log.go).
	mux.Handle("GET /api/admin/system/fehler-im-log", s.verlangeRecht("view_system_status")(s.system().FehlerImLog()))
	mux.Handle("PUT /api/admin/permissions", s.verlangeRecht("manage_users")(s.benutzer().RollenRechtSetzen()))

	// Protokoll
	mux.Handle("GET /api/audit", s.verlangeRecht("audit_logs")(s.system().Protokoll()))
	// Der eine zweckgebundene Weg, audit_log.details zu lesen (der Fall an der Theke): eigenes Recht,
	// jeder Abruf schreibt sich selbst ins Protokoll (internal/api/system/theken_auskunft.go).
	mux.Handle("GET /api/audit/tresen-auskunft", s.verlangeRecht("audit_details")(s.system().ThekenAuskunft(protokollAbfragen)))

	// Vorlagen der Mails: Texte an Eltern und Händler, getrennt vom Postausgang (manage_settings).
	mux.Handle("GET /api/mail-templates", s.verlangeRecht("edit_mail_templates")(s.system().MailVorlagen()))
	mux.Handle("PUT /api/mail-templates/{id}", s.verlangeRecht("edit_mail_templates")(s.system().MailVorlageAendern()))

	// Druck und Berichte
	mux.Handle("GET /api/print/rechnung/{schueler_id}", s.verlangeRecht("view_students")(s.schaden().RechnungPDF()))
	// Der Druck zählt die Mahnung: dasselbe Recht wie der Mahnversand (send_dunning), nicht
	// das Leserecht der Seite.
	mux.Handle("POST /api/admin/mahnungen/bulk-print", s.verlangeRecht("send_dunning")(s.mahnwesen().MahnbriefeDrucken()))
	mux.Handle("GET /api/print/kontoauszug/{schueler_id}", s.verlangeRecht("view_students")(s.leser().KontoauszugPDF()))
	// Eine Liste, wie eine Seite sie zeigt: Medienkatalog (view_books), Ausleiher eines Titels
	// (view_students), Mahnwesen, Statistik, Fehlbestand der Inventur, Reservierungen der Schüler,
	// Klassensätze und Meldungen. Das Recht der Seite genügt; aus der Datenbank kommt nur der Kopf der
	// Schule. Zettel für zurückgelegte Stapel drucken nur die beiden letzten.
	mux.Handle("POST /api/print/liste", s.verlangeRecht("view_books", "view_students", "view_dunning", "view_stats", "manage_inventory", "manage_vormerkungen", "handle_requests", "handle_reports")(s.druck().Liste()))
	mux.Handle("GET /api/print/jahresstatistik", s.verlangeRecht("view_stats")(s.system().JahresstatistikPDF()))
	mux.Handle("POST /api/print/zettel", s.verlangeRecht("handle_requests", "handle_reports")(s.druck().Zettel()))

	// Übersicht und Statistik
	// view_stats, nicht view_students: Der Schalter, den ein Admin in der Rechte-Oberfläche
	// umlegt, heißt „Statistiken anzeigen", und das Menü blendet den Punkt genau danach ein
	// (frontend/src/lib/menue.js). Verlangte eine der Routen view_students, gewänne still der
	// Server, sobald ein Admin die beiden trennt: Die Statistik antwortete trotz entzogenem Recht
	// weiter, oder der Menüpunkt lieferte jedes Mal 403. Die Antworten tragen keine Personendaten
	// (PII-Stufe 0), view_students wäre also auch fachlich die falsche Schranke.
	mux.Handle("GET /api/dashboard/summary", s.verlangeRecht("view_stats")(s.system().MahnUebersicht()))
	mux.Handle("GET /api/statistiken", s.verlangeRecht("view_stats")(s.system().Statistik()))

	// Nachschlagelisten
	mux.Handle("GET /api/systematics", s.verlangeRecht("view_books")(s.katalog().Systematik()))
	// Das Vokabular, aus dem das Buchformular die Signatur vorschlägt; die Türen darunter füllen
	// es.
	mux.Handle("POST /api/systematics", s.verlangeRecht("edit_systematik")(s.katalog().SachgruppeAnlegen()))
	mux.Handle("PUT /api/systematics/{id}", s.verlangeRecht("edit_systematik")(s.katalog().SachgruppeAendern()))
	mux.Handle("DELETE /api/systematics/{id}", s.verlangeRecht("edit_systematik")(s.katalog().SachgruppeLoeschen()))
	// Die Auswahl der Fächer beim Start einer Inventur, ihr einziger Leser.
	mux.Handle("GET /api/faecher", s.verlangeRecht("manage_inventory")(s.katalog().Faecher()))

	// Protokoll der Verwaltung: Wer es prüft, braucht dafür nicht die Rechte aller Konten.
	mux.Handle("GET /api/admin/auditlog", s.verlangeRecht("view_admin_log")(s.system().VerwaltungsProtokoll()))

	// Barcodes & Etiketten
	// edit_copies statt view_books: Der Endpunkt zeigt keine Nummer an, er vergibt eine aus
	// barcode_seq, und die gezogene Nummer ist danach verbraucht. Wer sie nicht
	// speichern darf (das Barcode-PUT verlangt edit_copies), soll sie auch nicht ziehen.
	mux.Handle("GET /api/barcode/next", s.verlangeRecht("edit_copies")(s.katalog().ExemplarBarcodeZiehen()))
	// view_students: Das Bild holen nur der Ausweis und sein Designer, und beide hängen an diesem
	// Recht. Buch-Etiketten zeichnet der Server selbst (POST /api/print/labels).
	mux.Handle("GET /api/barcode", s.verlangeRecht("view_students")(s.druck().BarcodeBild()))

	// Signaturen, abgeleitet aus den Signaturen der Titel und Exemplare, dazu ihre Namen. Die Liste trägt keine
	// Schülerdaten, und gewählt wird die Signatur mit verschiedenen Rechten: in der Buchmaske und
	// unter „Systematik & Schlagworte“ (edit_systematik), bei der Bestellung (create_orders) und beim
	// Start einer Inventur (manage_inventory). Hinge sie an einem davon, blieben die anderen leer.
	mux.Handle("GET /api/signaturen", s.VerlangeAnmeldung()(s.katalog().Signaturen()))
	mux.Handle("GET /api/signaturen/buecher", s.verlangeRecht("view_books")(s.katalog().TitelUnterSignatur()))
	// Eine Signatur anlegen gehört zum Buch (edit_books), sie entsteht auch im Buchformular;
	// benennen und löschen ist Pflege der Liste wie bei den Fächern (edit_systematik).
	mux.Handle("POST /api/signaturen", s.verlangeRecht("edit_books")(s.katalog().SignaturAnlegen()))
	mux.Handle("PUT /api/signaturen", s.verlangeRecht("edit_systematik")(s.katalog().SignaturBenennen()))
	mux.Handle("DELETE /api/signaturen", s.verlangeRecht("edit_systematik")(s.katalog().SignaturLoeschen()))
	// Schlagworte: die Vorschlagsliste der Eingabefelder, aus dem Bestand.
	mux.Handle("GET /api/schlagworte", s.verlangeRecht("view_books")(s.katalog().SchlagwortVorschlaege()))
	// Der Vorschlag aus der DNB zu einer ISBN: für das Buchformular
	// und das Nachbestellen. Recht wie die Liste darüber und wie GET /api/lookup/{isbn}, das
	// dieselbe DNB fragt; der Vorschlag liest nur, eingetragen wird über die Türen des Titels.
	mux.Handle("GET /api/schlagworte/dnb-vorschlag", s.verlangeRecht("view_books")(s.katalog().DNBSchlagwortVorschlag()))
	// Pflege der Schlagworte: ein eigenes Recht neben Signaturen und Fächern (edit_systematik). Die
	// Systematik ordnet die Regale, die Schlagworte dienen der Suche.
	mux.Handle("GET /api/schlagworte/pflege", s.verlangeRecht("edit_keywords")(s.katalog().SchlagworteZurPflege()))
	mux.Handle("PUT /api/schlagworte/{id}/wort", s.verlangeRecht("edit_keywords")(s.katalog().SchlagwortUmbenennen()))
	mux.Handle("PUT /api/schlagworte/{id}/filter", s.verlangeRecht("edit_keywords")(s.katalog().SchlagwortFilterSetzen()))
	mux.Handle("POST /api/schlagworte/{id}/zusammenfuehren", s.verlangeRecht("edit_keywords")(s.katalog().SchlagworteZusammenfuehren()))
	mux.Handle("POST /api/schlagworte/verweise", s.verlangeRecht("edit_keywords")(s.katalog().SchlagwortVerweisSetzen()))
	mux.Handle("POST /api/schlagworte/loeschen", s.verlangeRecht("edit_keywords")(s.katalog().SchlagworteLoeschen()))

	// Der Live-Strom: nur Sitzung, kein Fachrecht. Jede angemeldete Oberfläche öffnet ihn
	// (authStore und die Omnibox der Theke), und an ihm hängt der Herzschlag für die Anzeige
	// „offline". Hinge er an einem Fachrecht, liefe jede Rolle ohne dieses Recht in eine Schleife
	// aus 403 und neuem Verbindungsaufbau. Der Strom trägt nur Ereignisse der Abläufe (Typ und
	// Zeitstempel), keinen Namen und kein Buch; die Kennung des Lesers bekommt nur, wer an der
	// Theke bucht oder Leser einsehen darf (thekenEreignis in internal/api/tuer/tuer.go, SiehtLeserKennung
	// in internal/api/tuer/rechte.go, VerlangeAnmeldung in internal/api/tuer/sitzung.go). Die Anmeldung prüft er beim
	// Aufbau und vor jedem Lebenszeichen (IstSitzungGueltig).
	liveLeitung := s.Broker.Tuer(s.IstSitzungGueltig, kontoDerAnfrage, s.SiehtLeserKennung)
	mux.Handle("GET /events", s.VerlangeAnmeldung()(liveLeitung))
}

// kontoDerAnfrage nennt das Konto der Anmeldung, die VerlangeAnmeldung in den Kontext gelegt hat;
// die Live-Leitung zählt ihre Ströme je Konto.
func kontoDerAnfrage(r *http.Request) string {
	if claims, ok := auth.ClaimsAusKontext(r.Context()); ok {
		return claims.KontoID
	}
	return ""
}

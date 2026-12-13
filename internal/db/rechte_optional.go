package db

// RechteOptional nennt die Paare aus Rolle und Recht, deren Wert der Admin entscheidet: Die
// Vorgabe ist nur der Startwert, der Haken in der Matrix der vorgesehene Gebrauch. Die
// Selbstprüfung (pruefeRechteVorgabe) verlangt die Zeile, vergleicht aber ihren Wert nicht;
// sonst stünde jede Anlage, die das Recht nutzt, dauerhaft mit einer Warnung da, und an
// Dauerwarnungen gewöhnt man sich.
var RechteOptional = mitLeitungAlsStartwert(map[string]bool{
	"HELFER/manage_vormerkungen": true,
	// Diese Rechte sind dafür da, ans Sekretariat (Rolle MITARBEITER) abgegeben zu werden;
	// stünden sie nicht hier, wäre jede Abgabe eine Dauerwarnung.
	"MITARBEITER/manage_settings":        true,
	"MITARBEITER/manage_school_settings": true,
	"MITARBEITER/assign_class_teachers":  true,
	"MITARBEITER/manage_students_admin":  true,
	"MITARBEITER/promote_students":       true,
	"MITARBEITER/disclose_student_data":  true,
	// Das Zusammenführen zweier Datensätze ebenso.
	"MITARBEITER/merge_students": true,
	// Die abgespaltenen Rechte, die Mitarbeiter ab Werk haben, gibt es, damit der Admin sie ihnen
	// nehmen kann; tut er es, ist das eine Entscheidung und keine Abweichung.
	"MITARBEITER/send_dunning":       true,
	"MITARBEITER/manage_claims":      true,
	"MITARBEITER/lock_students":      true,
	"MITARBEITER/report_damage":      true,
	"MITARBEITER/receive_deliveries": true,
	"MITARBEITER/extend_loans":       true,
	"MITARBEITER/handle_requests":    true,
	// LMF-Plan, Systematik, Listenimport und „Mein Portal“ sind ab Werk zu; gibt der Admin sie
	// einem Mitarbeiter, der etwa die Termine plant oder selbst eine Klasse hat, ist das eine
	// Entscheidung und keine Abweichung.
	"MITARBEITER/edit_lmf_plan":       true,
	"MITARBEITER/edit_systematik":     true,
	"MITARBEITER/import_export_books": true,
	"MITARBEITER/create_reservations": true,
	// Die Rechte für je eine Aufgabe (sqlVererbeEinzelrechte) ebenso: Es gibt sie, damit der Admin
	// einem Mitarbeiter eine Aufgabe gibt oder nimmt, ohne die benachbarte mitzugeben.
	"MITARBEITER/view_dunning":        true,
	"MITARBEITER/issue_notices":       true,
	"MITARBEITER/override_warnings":   true,
	"MITARBEITER/view_stock_books":    true,
	"MITARBEITER/edit_copies":         true,
	"MITARBEITER/edit_class_sets":     true,
	"MITARBEITER/manage_devices":      true,
	"MITARBEITER/delete_copies":       true,
	"MITARBEITER/merge_books":         true,
	"MITARBEITER/export_books":        true,
	"MITARBEITER/edit_keywords":       true,
	"MITARBEITER/delete_losses":       true,
	"MITARBEITER/manage_suppliers":    true,
	"MITARBEITER/handle_reports":      true,
	"MITARBEITER/edit_mail_templates": true,
	"MITARBEITER/view_system_status":  true,
	"MITARBEITER/import_altsoftware":      true,
	"MITARBEITER/edit_card_layout":    true,
	"MITARBEITER/view_admin_log":      true,
	// Die Bestandsbücher nennen Lieferanten und Mittelherkunft; ein Helfer sieht sie, solange der
	// Admin sie ihm nicht nimmt.
	"HELFER/view_stock_books": true,
})

// mitLeitungAlsStartwert nimmt jedes Paar der Leitung dazu. Bei den anderen Rollen ist ein
// abweichender Wert die Ausnahme und steht einzeln oben; bei der Leitung ist er die Regel: Sie
// beginnt mit allen Rechten außer denen der Konten und der Einstellungen, und was nicht passt,
// nimmt der Admin in der Matrix weg.
//
// Die Paare kommen aus RechteVorgabe statt aus einer zweiten Liste, die beim nächsten neuen
// Recht auseinanderliefe (Prüfung: rolle_leitung_test.go). Dass jede Zeile da ist, prüft die
// Selbstprüfung weiter.
func mitLeitungAlsStartwert(m map[string]bool) map[string]bool {
	for _, e := range RechteVorgabe {
		if e.Rolle == "LEITUNG" {
			m[e.Rolle+"/"+e.Recht] = true
		}
	}
	return m
}

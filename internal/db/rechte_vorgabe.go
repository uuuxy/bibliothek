package db

// RechteEintrag ist eine Zeile der Rechte-Vorgabe.
type RechteEintrag struct {
	Rolle   string
	Recht   string
	Erlaubt bool
}

// RechteVorgabe ist die eine Quelle der Rechte, mit denen eine Anlage beginnt:
// SchreibeRechteVorgabe schreibt fehlende Zeilen, und die Selbstprüfung
// (internal/bereitschaft/rechte.go) gleicht die Tabelle damit ab. Den Abgleich braucht es, weil
// ON CONFLICT DO NOTHING Bestehendes nie anfasst: Eine geänderte Vorgabe erreicht eine
// bestehende Anlage nicht von selbst.
//
// Ein Recht trägt eine Aufgabe. Löst eines eine Aufgabe aus einem breiteren (sqlVererbeEinzelrechte),
// steht seine Zeile direkt darunter und beginnt je Rolle mit dessen Wert.
//
// Die Rolle eines Kontos steht klein in benutzer.rolle (ENUM); die Prüfung der Rechte verbindet
// beide Schreibweisen mit UPPER() (internal/repository/rechte.go). role_permissions sagt also, was eine
// Rolle darf, nicht, wer sie hat.
var RechteVorgabe = []RechteEintrag{
	// Admin
	{"ADMIN", "perform_actions", true},
	{"ADMIN", "view_students", true},
	{"ADMIN", "view_dunning", true},
	// „Leser bearbeiten“ ändert Stammdaten und Abgangsjahr. Sperre und Schadensmeldung gingen daraus
	// hervor (sqlVererbeAbgespalteneRechte): Wer eine Adresse korrigieren darf, hebt damit keine Sperre
	// auf und stellt keinem Schüler einen Schaden in Rechnung.
	{"ADMIN", "edit_students", true},
	{"ADMIN", "lock_students", true},
	{"ADMIN", "override_warnings", true},
	{"ADMIN", "report_damage", true},
	{"ADMIN", "create_students", true},
	{"ADMIN", "delete_students", true},
	{"ADMIN", "import_students", true},
	{"ADMIN", "upload_photos", true},
	{"ADMIN", "view_books", true},
	{"ADMIN", "view_stock_books", true},
	{"ADMIN", "edit_books", true},
	{"ADMIN", "edit_copies", true},
	{"ADMIN", "edit_class_sets", true},
	{"ADMIN", "manage_devices", true},
	{"ADMIN", "delete_books", true},
	{"ADMIN", "delete_copies", true},
	{"ADMIN", "merge_books", true},
	{"ADMIN", "inventory_scan", true},
	{"ADMIN", "manage_inventory", true},
	{"ADMIN", "delete_losses", true},
	{"ADMIN", "view_orders", true},
	// „Bestellungen verwalten“ legt Bestellungen an. Das Einbuchen der Lieferungen ging daraus hervor
	// (sqlVererbeAbgespalteneRechte): Wer das Bestellen abgibt, kann das Einbuchen behalten.
	{"ADMIN", "create_orders", true},
	{"ADMIN", "manage_suppliers", true},
	{"ADMIN", "receive_deliveries", true},
	{"ADMIN", "create_reservations", true},
	{"ADMIN", "manage_vormerkungen", true},
	{"ADMIN", "view_graduates", true},
	{"ADMIN", "view_stats", true},
	{"ADMIN", "audit_logs", true},
	// audit_details öffnet die Auskunft an der Theke (internal/api/system/theken_auskunft.go), den einen
	// Leseweg in audit_log.details. Es ist ein eigenes Recht neben audit_logs, weil das
	// Protokoll keine Namen zeigt (Stufe 0) und die Auskunft schon (Stufe 2). Ein neues Recht
	// erreicht eine bestehende Anlage über SchreibeRechteVorgabe: Die fehlende Zeile kommt dazu.
	{"ADMIN", "audit_details", true},
	{"ADMIN", "manage_users", true},
	{"ADMIN", "view_admin_log", true},
	// „Technik einstellen“. Schule und Ausleihregeln und die Klassenleitungen gingen daraus hervor
	// (sqlVererbeAbgespalteneRechte): Wer dem Sekretariat die Klassenleitungen gibt, gibt ihm damit
	// nicht Mailserver, Löschfristen und Sicherung.
	{"ADMIN", "manage_settings", true},
	{"ADMIN", "edit_mail_templates", true},
	{"ADMIN", "view_system_status", true},
	{"ADMIN", "import_altsoftware", true},
	{"ADMIN", "manage_school_settings", true},
	{"ADMIN", "edit_card_layout", true},
	{"ADMIN", "assign_class_teachers", true},
	// „Leser endgültig löschen“. Versetzung und DSGVO-Auskunft gingen daraus hervor
	// (sqlVererbeAbgespalteneRechte): Wer dem Sekretariat die Versetzung gibt, gibt ihm damit
	// nicht das endgültige Löschen und nicht die Auskunft über jeden Leser.
	{"ADMIN", "manage_students_admin", true},
	{"ADMIN", "promote_students", true},
	{"ADMIN", "disclose_student_data", true},
	{"ADMIN", "merge_students", true},
	// Drei Rechte, die aus breiteren hervorgingen (sqlVererbeAbgespalteneRechte): Mahnen aus
	// „Bestellungen verwalten“, Forderungen aus „Leser bearbeiten“, Verlängern und Fristen aus „Titel
	// bearbeiten“. Ab Werk hat sie, wer das Ursprungsrecht hat.
	{"ADMIN", "send_dunning", true},
	{"ADMIN", "manage_claims", true},
	{"ADMIN", "issue_notices", true},
	{"ADMIN", "extend_loans", true},
	// Den LMF-Plan pflegen und veröffentlichen, aus „Titel bearbeiten“ hervorgegangen
	// (sqlVererbeOhneMitarbeiter). Das Veröffentlichen eines Rückgabe-Plans setzt die Fristen vieler
	// Ausleihen; wer Bücher pflegt, plant deshalb nicht von selbst die Termine der Schule.
	{"ADMIN", "edit_lmf_plan", true},
	// Die Listen unter „Systematik & Schlagworte“ pflegen und Bücherlisten importieren, beide aus
	// „Titel bearbeiten“ hervorgegangen: Wer Bücher pflegt, ändert nicht von selbst die Ordnung des
	// ganzen Bestands oder viele Titel auf einmal.
	{"ADMIN", "edit_systematik", true},
	{"ADMIN", "edit_keywords", true},
	{"ADMIN", "import_export_books", true},
	{"ADMIN", "export_books", true},
	// Klassensatz-Reservierungen bereitstellen und Meldungen der Lehrkräfte abhaken, aus
	// „Bestellungen verwalten“ hervorgegangen (sqlVererbeOhneMitarbeiter): Wer der Lehrkraft die
	// Bereit-Mail schickt, bestellt deshalb nicht bei Händlern.
	{"ADMIN", "handle_requests", true},
	{"ADMIN", "handle_reports", true},

	// Leitung: alle Rechte außer denen der Konten und der Einstellungen.
	//
	// Die Liste ist die des Admins ohne diese Türen, in derselben Reihenfolge, damit ein neues
	// Recht beim Nachtragen nicht nur bei einer der beiden Rollen landet. Die Prüfung dafür steht
	// in rolle_leitung_test.go: Sie leitet das Soll aus den Zeilen des Admins ab und meldet jede
	// fehlende oder überzählige Zeile.
	//
	// Warum die Leitung kein manage_users bekommt, obwohl sie die Bibliothek führt: Mit
	// diesem Recht kann man die E-Mail-Adresse eines Kontos ändern, und die Anmeldung
	// erkennt eine Person allein an ihrer E-Mail. Die Rechtevergabe ist damit der Weg zu
	// jedem Konto der Anlage — das bleibt beim Admin. Der Admin kann es ihr erteilen.
	{"LEITUNG", "perform_actions", true},
	{"LEITUNG", "view_students", true},
	{"LEITUNG", "view_dunning", true},
	{"LEITUNG", "edit_students", true},
	{"LEITUNG", "lock_students", true},
	{"LEITUNG", "override_warnings", true},
	{"LEITUNG", "report_damage", true},
	{"LEITUNG", "create_students", true},
	{"LEITUNG", "delete_students", true},
	{"LEITUNG", "import_students", true},
	{"LEITUNG", "upload_photos", true},
	{"LEITUNG", "view_books", true},
	{"LEITUNG", "view_stock_books", true},
	{"LEITUNG", "edit_books", true},
	{"LEITUNG", "edit_copies", true},
	{"LEITUNG", "edit_class_sets", true},
	{"LEITUNG", "manage_devices", true},
	{"LEITUNG", "delete_books", true},
	{"LEITUNG", "delete_copies", true},
	{"LEITUNG", "merge_books", true},
	{"LEITUNG", "inventory_scan", true},
	{"LEITUNG", "manage_inventory", true},
	{"LEITUNG", "delete_losses", true},
	{"LEITUNG", "view_orders", true},
	{"LEITUNG", "create_orders", true},
	{"LEITUNG", "manage_suppliers", true},
	{"LEITUNG", "receive_deliveries", true},
	{"LEITUNG", "create_reservations", true},
	{"LEITUNG", "manage_vormerkungen", true},
	{"LEITUNG", "view_graduates", true},
	{"LEITUNG", "view_stats", true},
	{"LEITUNG", "audit_logs", true},
	{"LEITUNG", "audit_details", true},
	{"LEITUNG", "manage_users", false},
	{"LEITUNG", "view_admin_log", false},
	{"LEITUNG", "manage_settings", false},
	{"LEITUNG", "edit_mail_templates", false},
	{"LEITUNG", "view_system_status", false},
	{"LEITUNG", "import_altsoftware", false},
	{"LEITUNG", "manage_school_settings", false},
	{"LEITUNG", "edit_card_layout", false},
	{"LEITUNG", "assign_class_teachers", false},
	{"LEITUNG", "manage_students_admin", true},
	{"LEITUNG", "promote_students", true},
	{"LEITUNG", "disclose_student_data", true},
	{"LEITUNG", "merge_students", true},
	{"LEITUNG", "send_dunning", true},
	{"LEITUNG", "manage_claims", true},
	{"LEITUNG", "issue_notices", true},
	{"LEITUNG", "extend_loans", true},
	{"LEITUNG", "edit_lmf_plan", true},
	{"LEITUNG", "edit_systematik", true},
	{"LEITUNG", "edit_keywords", true},
	{"LEITUNG", "import_export_books", true},
	{"LEITUNG", "export_books", true},
	{"LEITUNG", "handle_requests", true},
	{"LEITUNG", "handle_reports", true},

	// Mitarbeiter
	{"MITARBEITER", "perform_actions", true},
	{"MITARBEITER", "view_students", true},
	{"MITARBEITER", "view_dunning", true},
	{"MITARBEITER", "edit_students", true},
	{"MITARBEITER", "lock_students", true},
	{"MITARBEITER", "override_warnings", true},
	{"MITARBEITER", "report_damage", true},
	{"MITARBEITER", "create_students", true},
	{"MITARBEITER", "delete_students", true},
	{"MITARBEITER", "import_students", true},
	{"MITARBEITER", "upload_photos", true},
	{"MITARBEITER", "view_books", true},
	{"MITARBEITER", "view_stock_books", true},
	{"MITARBEITER", "edit_books", true},
	{"MITARBEITER", "edit_copies", true},
	{"MITARBEITER", "edit_class_sets", true},
	{"MITARBEITER", "manage_devices", true},
	{"MITARBEITER", "delete_books", true},
	{"MITARBEITER", "delete_copies", true},
	{"MITARBEITER", "merge_books", true},
	{"MITARBEITER", "inventory_scan", true},
	{"MITARBEITER", "manage_inventory", true},
	{"MITARBEITER", "delete_losses", true},
	{"MITARBEITER", "view_orders", true},
	{"MITARBEITER", "create_orders", true},
	{"MITARBEITER", "manage_suppliers", true},
	{"MITARBEITER", "receive_deliveries", true},
	{"MITARBEITER", "create_reservations", false},
	{"MITARBEITER", "manage_vormerkungen", true},
	{"MITARBEITER", "view_graduates", true},
	{"MITARBEITER", "view_stats", true},
	{"MITARBEITER", "audit_logs", false},
	{"MITARBEITER", "audit_details", false},
	{"MITARBEITER", "manage_users", false},
	{"MITARBEITER", "view_admin_log", false},
	{"MITARBEITER", "manage_settings", false},
	{"MITARBEITER", "edit_mail_templates", false},
	{"MITARBEITER", "view_system_status", false},
	{"MITARBEITER", "import_altsoftware", false},
	{"MITARBEITER", "manage_school_settings", false},
	{"MITARBEITER", "edit_card_layout", false},
	{"MITARBEITER", "assign_class_teachers", false},
	{"MITARBEITER", "manage_students_admin", false},
	{"MITARBEITER", "promote_students", false},
	{"MITARBEITER", "disclose_student_data", false},
	{"MITARBEITER", "merge_students", false},
	{"MITARBEITER", "send_dunning", true},
	{"MITARBEITER", "manage_claims", true},
	{"MITARBEITER", "issue_notices", true},
	{"MITARBEITER", "extend_loans", true},
	// Ab Werk ohne LMF-Plan, Systematik, Listenimport und „Mein Portal“ (create_reservations
	// oben); das schaltet der Admin in der Matrix zu (RechteOptional).
	{"MITARBEITER", "edit_lmf_plan", false},
	{"MITARBEITER", "edit_systematik", false},
	{"MITARBEITER", "edit_keywords", false},
	{"MITARBEITER", "import_export_books", false},
	{"MITARBEITER", "export_books", false},
	// Klassensätze und Meldungen erledigen gehört zum Tagesgeschäft, auch wo der Admin den
	// Mitarbeitern „Bestellungen verwalten“ genommen hat (sqlVererbeOhneMitarbeiter).
	{"MITARBEITER", "handle_requests", true},
	{"MITARBEITER", "handle_reports", true},

	// Kollegium: Eine Lehrkraft meldet sich an, um im Portal einen Klassensatz zu reservieren;
	// dafür reicht create_reservations, das keine Personendaten öffnet. Jedes weitere Recht
	// öffnete über das Menü (frontend/src/lib/menue.js) Seiten wie Medienkatalog, Druck-Center
	// oder Schülerdatei, perform_actions dazu Ausleihe und Rückgabe (/api/action).
	{"KOLLEGIUM", "create_reservations", true},
	{"KOLLEGIUM", "perform_actions", false},
	{"KOLLEGIUM", "view_students", false},
	{"KOLLEGIUM", "view_dunning", false},
	{"KOLLEGIUM", "edit_students", false},
	{"KOLLEGIUM", "lock_students", false},
	{"KOLLEGIUM", "override_warnings", false},
	{"KOLLEGIUM", "report_damage", false},
	{"KOLLEGIUM", "create_students", false},
	{"KOLLEGIUM", "delete_students", false},
	{"KOLLEGIUM", "import_students", false},
	{"KOLLEGIUM", "upload_photos", false},
	{"KOLLEGIUM", "view_books", false},
	{"KOLLEGIUM", "view_stock_books", false},
	{"KOLLEGIUM", "edit_books", false},
	{"KOLLEGIUM", "edit_copies", false},
	{"KOLLEGIUM", "edit_class_sets", false},
	{"KOLLEGIUM", "manage_devices", false},
	{"KOLLEGIUM", "delete_books", false},
	{"KOLLEGIUM", "delete_copies", false},
	{"KOLLEGIUM", "merge_books", false},
	{"KOLLEGIUM", "inventory_scan", false},
	{"KOLLEGIUM", "manage_inventory", false},
	{"KOLLEGIUM", "delete_losses", false},
	{"KOLLEGIUM", "view_orders", false},
	{"KOLLEGIUM", "create_orders", false},
	{"KOLLEGIUM", "manage_suppliers", false},
	{"KOLLEGIUM", "receive_deliveries", false},
	{"KOLLEGIUM", "manage_vormerkungen", false},
	{"KOLLEGIUM", "view_graduates", false},
	{"KOLLEGIUM", "view_stats", false},
	{"KOLLEGIUM", "audit_logs", false},
	{"KOLLEGIUM", "audit_details", false},
	{"KOLLEGIUM", "manage_users", false},
	{"KOLLEGIUM", "view_admin_log", false},
	{"KOLLEGIUM", "manage_settings", false},
	{"KOLLEGIUM", "edit_mail_templates", false},
	{"KOLLEGIUM", "view_system_status", false},
	{"KOLLEGIUM", "import_altsoftware", false},
	{"KOLLEGIUM", "manage_school_settings", false},
	{"KOLLEGIUM", "edit_card_layout", false},
	{"KOLLEGIUM", "assign_class_teachers", false},
	{"KOLLEGIUM", "manage_students_admin", false},
	{"KOLLEGIUM", "promote_students", false},
	{"KOLLEGIUM", "disclose_student_data", false},
	{"KOLLEGIUM", "merge_students", false},
	{"KOLLEGIUM", "send_dunning", false},
	{"KOLLEGIUM", "manage_claims", false},
	{"KOLLEGIUM", "issue_notices", false},
	{"KOLLEGIUM", "extend_loans", false},
	{"KOLLEGIUM", "edit_lmf_plan", false},
	{"KOLLEGIUM", "edit_systematik", false},
	{"KOLLEGIUM", "edit_keywords", false},
	{"KOLLEGIUM", "import_export_books", false},
	{"KOLLEGIUM", "export_books", false},
	{"KOLLEGIUM", "handle_requests", false},
	{"KOLLEGIUM", "handle_reports", false},

	// Helfer: leiht an der Theke aus und nimmt zurück (perform_actions: /api/action, /scan,
	// /search, /events). view_students bleibt zu: Es öffnete Schülerlisten, Profile, das
	// Mahnwesen und den Druck vieler Mahnungen auf einmal, der die Mahnstufe erhöht.
	{"HELFER", "perform_actions", true},
	{"HELFER", "view_students", false},
	{"HELFER", "view_dunning", false},
	{"HELFER", "edit_students", false},
	{"HELFER", "lock_students", false},
	{"HELFER", "override_warnings", false},
	{"HELFER", "report_damage", false},
	{"HELFER", "create_students", false},
	{"HELFER", "delete_students", false},
	{"HELFER", "import_students", false},
	{"HELFER", "upload_photos", false},
	// Den Katalog sieht der Helfer: An der Theke ist er die erste Anlaufstelle für „Habt ihr
	// Band 3 von Gregs Tagebuch noch da?" und müsste sonst jedes Mal an die Leitung abgeben. Das
	// Recht liest nur und öffnet keine Personendaten; die stecken hinter view_students.
	{"HELFER", "view_books", true},
	{"HELFER", "view_stock_books", true},
	{"HELFER", "edit_books", false},
	{"HELFER", "edit_copies", false},
	{"HELFER", "edit_class_sets", false},
	{"HELFER", "manage_devices", false},
	{"HELFER", "delete_books", false},
	{"HELFER", "delete_copies", false},
	{"HELFER", "merge_books", false},
	{"HELFER", "inventory_scan", false},
	{"HELFER", "manage_inventory", false},
	{"HELFER", "delete_losses", false},
	{"HELFER", "view_orders", false},
	{"HELFER", "create_orders", false},
	{"HELFER", "manage_suppliers", false},
	{"HELFER", "receive_deliveries", false},
	{"HELFER", "create_reservations", false},
	// Die Vormerkungen kann der Admin dem Helfer in der Matrix öffnen; ab Werk sind sie zu. Die
	// Warteliste nennt Name und Klasse, dieselben Felder, die der Helfer beim Scan des Ausweises
	// sieht, aber verknüpft mit dem, was jemand lesen will.
	// Das Paar steht in RechteOptional; die
	// Selbstprüfung meldet den Haken nicht als Abweichung.
	{"HELFER", "manage_vormerkungen", false},
	{"HELFER", "view_graduates", false},
	{"HELFER", "view_stats", false},
	{"HELFER", "audit_logs", false},
	{"HELFER", "audit_details", false},
	{"HELFER", "manage_users", false},
	{"HELFER", "view_admin_log", false},
	{"HELFER", "manage_settings", false},
	{"HELFER", "edit_mail_templates", false},
	{"HELFER", "view_system_status", false},
	{"HELFER", "import_altsoftware", false},
	{"HELFER", "manage_school_settings", false},
	{"HELFER", "edit_card_layout", false},
	{"HELFER", "assign_class_teachers", false},
	{"HELFER", "manage_students_admin", false},
	{"HELFER", "promote_students", false},
	{"HELFER", "disclose_student_data", false},
	{"HELFER", "merge_students", false},
	{"HELFER", "send_dunning", false},
	{"HELFER", "manage_claims", false},
	{"HELFER", "issue_notices", false},
	{"HELFER", "extend_loans", false},
	{"HELFER", "edit_lmf_plan", false},
	{"HELFER", "edit_systematik", false},
	{"HELFER", "edit_keywords", false},
	{"HELFER", "import_export_books", false},
	{"HELFER", "export_books", false},
	{"HELFER", "handle_requests", false},
	{"HELFER", "handle_reports", false},
}

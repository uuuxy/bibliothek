package db

// sqlVererbeAufgeteilteRechte gibt manage_settings und manage_students_admin den Wert, den die
// Rolle für manage_users hat, bevor die Vorgabe fehlende Zeilen auffüllt. Beide gingen aus
// manage_users hervor; ohne das Erbe verlöre eine Rolle, die es hatte, beim Update still
// Einstellungen, Versetzung, Auskunft und Papierkorb. Steht die Zeile schon, geschieht nichts.
const sqlVererbeAufgeteilteRechte = `
	INSERT INTO role_permissions (role, permission, allowed)
	SELECT rp.role, neu.permission, rp.allowed
	FROM role_permissions rp
	CROSS JOIN (VALUES ('manage_settings'), ('manage_students_admin')) AS neu(permission)
	WHERE rp.permission = 'manage_users'
	ON CONFLICT (role, permission) DO NOTHING
`

// sqlVererbeZusammenfuehren gibt merge_students den Wert von manage_students_admin, aus dem das
// Recht hervorging: Eine Anlage, die das Sonderrecht ans Sekretariat abgegeben hat, behält so
// den Knopf zum Zusammenführen zweier Datensätze.
const sqlVererbeZusammenfuehren = `
	INSERT INTO role_permissions (role, permission, allowed)
	SELECT rp.role, 'merge_students', rp.allowed
	FROM role_permissions rp
	WHERE rp.permission = 'manage_students_admin'
	ON CONFLICT (role, permission) DO NOTHING
`

// sqlVererbeAbgespalteneRechte gibt den Rechten, die aus breiteren hervorgingen, je Rolle den
// Wert ihres Ursprungs. So behält eine Rolle beim Update, was sie konnte, und bekommt nichts
// dazu, was der Admin ihr genommen hatte.
const sqlVererbeAbgespalteneRechte = `
	INSERT INTO role_permissions (role, permission, allowed)
	SELECT rp.role, neu.permission, rp.allowed
	FROM role_permissions rp
	JOIN (VALUES ('send_dunning', 'create_orders'), ('manage_claims', 'edit_students'),
		('extend_loans', 'edit_books'), ('promote_students', 'manage_students_admin'),
		('disclose_student_data', 'manage_students_admin'), ('manage_school_settings', 'manage_settings'),
		('assign_class_teachers', 'manage_settings'), ('lock_students', 'edit_students'),
		('report_damage', 'edit_students'), ('receive_deliveries', 'create_orders'))
		AS neu(permission, ursprung) ON rp.permission = neu.ursprung
	ON CONFLICT (role, permission) DO NOTHING
`

// sqlVererbeOhneMitarbeiter gibt den Rechten, die aus edit_books oder create_orders hervorgingen,
// je Rolle den Wert ihres Ursprungs, außer den Mitarbeitern: Ihre Zeile kommt aus RechteVorgabe,
// bei den drei aus edit_books mit false (der Admin gibt sie), bei handle_requests mit true.
const sqlVererbeOhneMitarbeiter = `
	INSERT INTO role_permissions (role, permission, allowed)
	SELECT rp.role, neu.permission, rp.allowed
	FROM role_permissions rp
	JOIN (VALUES ('edit_lmf_plan', 'edit_books'), ('edit_systematik', 'edit_books'),
		('import_export_books', 'edit_books'), ('handle_requests', 'create_orders'))
		AS neu(permission, ursprung) ON rp.permission = neu.ursprung
	WHERE rp.role <> 'MITARBEITER'
	ON CONFLICT (role, permission) DO NOTHING
`

package db

import (
	"context"
	"fmt"
)

const sqlFehlendesRecht = `
		INSERT INTO role_permissions (role, permission, allowed)
		VALUES ($1, $2, $3)
		ON CONFLICT (role, permission) DO NOTHING
	`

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

// sqlVererbeEinzelrechte gibt den Rechten, die je eine Aufgabe aus einem breiteren herauslösen, je
// Rolle den Wert dieses Rechts. Es läuft nach den übrigen: Ein Teil der Quellen (etwa
// manage_claims) ist selbst abgespalten und hat bei einem Sprung über mehrere Fassungen seine Zeile
// erst dann.
const sqlVererbeEinzelrechte = `
	INSERT INTO role_permissions (role, permission, allowed)
	SELECT rp.role, neu.permission, rp.allowed
	FROM role_permissions rp
	JOIN (VALUES ('view_dunning', 'view_students'), ('issue_notices', 'manage_claims'),
		('override_warnings', 'lock_students'), ('view_stock_books', 'view_books'),
		('edit_copies', 'edit_books'), ('edit_class_sets', 'edit_books'), ('manage_devices', 'edit_books'),
		('delete_copies', 'delete_books'), ('merge_books', 'delete_books'),
		('export_books', 'import_export_books'), ('edit_keywords', 'edit_systematik'),
		('delete_losses', 'manage_inventory'), ('manage_suppliers', 'create_orders'),
		('handle_reports', 'handle_requests'), ('edit_mail_templates', 'manage_settings'),
		('view_system_status', 'manage_settings'), ('import_altsoftware', 'manage_settings'),
		('edit_card_layout', 'manage_school_settings'), ('view_admin_log', 'manage_users'))
		AS neu(permission, ursprung) ON rp.permission = neu.ursprung
	ON CONFLICT (role, permission) DO NOTHING
`

// SchreibeRechteVorgabe schreibt die Zeilen aus RechteVorgabe, die in role_permissions fehlen;
// bestehende fasst sie nicht an. Vorher erben die abgespaltenen Rechte den Wert des Rechts, aus
// dem sie hervorgingen. Der Start schreibt nur Daten, das Schema kommt aus den Migrationen
// (kein_ddl_im_schreibpfad_test.go).
func (v *Verbindung) SchreibeRechteVorgabe(ctx context.Context) error {
	if _, err := v.Pool.Exec(ctx, sqlVererbeAufgeteilteRechte); err != nil {
		return fmt.Errorf("vererbung manage_users → manage_settings/manage_students_admin: %w", err)
	}
	if _, err := v.Pool.Exec(ctx, sqlVererbeZusammenfuehren); err != nil {
		return fmt.Errorf("vererbung manage_students_admin → merge_students: %w", err)
	}
	if _, err := v.Pool.Exec(ctx, sqlVererbeAbgespalteneRechte); err != nil {
		return fmt.Errorf("vererbung der abgespaltenen Rechte: %w", err)
	}
	if _, err := v.Pool.Exec(ctx, sqlVererbeOhneMitarbeiter); err != nil {
		return fmt.Errorf("vererbung edit_lmf_plan, edit_systematik, import_export_books aus edit_books, handle_requests aus create_orders: %w", err)
	}
	if _, err := v.Pool.Exec(ctx, sqlVererbeEinzelrechte); err != nil {
		return fmt.Errorf("vererbung der Rechte für je eine Aufgabe: %w", err)
	}
	for _, e := range RechteVorgabe {
		_, err := v.Pool.Exec(ctx, sqlFehlendesRecht, e.Rolle, e.Recht, e.Erlaubt)
		if err != nil {
			return fmt.Errorf("failed to seed permission default (%s, %s): %w", e.Rolle, e.Recht, err)
		}
	}
	return nil
}

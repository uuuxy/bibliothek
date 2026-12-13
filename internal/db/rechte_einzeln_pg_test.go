package db

import (
	"context"
	"maps"
	"slices"
	"testing"
)

// einzelrechte nennt je Recht, das eine Aufgabe aus einem breiteren löst, dieses breitere.
var einzelrechte = map[string]string{
	"view_dunning":        "view_students",
	"issue_notices":       "manage_claims",
	"override_warnings":   "lock_students",
	"view_stock_books":    "view_books",
	"edit_copies":         "edit_books",
	"edit_class_sets":     "edit_books",
	"manage_devices":      "edit_books",
	"delete_copies":       "delete_books",
	"merge_books":         "delete_books",
	"export_books":        "import_export_books",
	"edit_keywords":       "edit_systematik",
	"delete_losses":       "manage_inventory",
	"manage_suppliers":    "create_orders",
	"handle_reports":      "handle_requests",
	"edit_mail_templates": "manage_settings",
	"view_system_status":  "manage_settings",
	"import_altsoftware":      "manage_settings",
	"edit_card_layout":    "manage_school_settings",
	"view_admin_log":      "manage_users",
}

// abgespalteneQuellen sind die Quellen oben, die selbst aus einem breiteren Recht hervorgingen. Eine
// Anlage, die mehrere Fassungen überspringt, hat ihre Zeilen beim Start noch nicht.
var abgespalteneQuellen = []string{"manage_claims", "lock_students", "import_export_books",
	"edit_systematik", "handle_requests", "manage_school_settings", "manage_settings"}

// rechteStand liest die ganze Tabelle, Schlüssel „ROLLE/recht“.
func rechteStand(t *testing.T, d *Verbindung) map[string]bool {
	t.Helper()
	rows, err := d.Pool.Query(context.Background(), `SELECT role || '/' || permission, allowed FROM role_permissions`)
	if err != nil {
		t.Fatalf("Rechte lesen: %v", err)
	}
	defer rows.Close()
	stand := map[string]bool{}
	for rows.Next() {
		var schluessel string
		var erlaubt bool
		if err := rows.Scan(&schluessel, &erlaubt); err != nil {
			t.Fatalf("Recht lesen: %v", err)
		}
		stand[schluessel] = erlaubt
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Rechte lesen: %v", err)
	}
	return stand
}

// pruefeWieQuelle prüft für jede Rolle: Das einzelne Recht hat, wer seine Quelle hat, sonst niemand.
func pruefeWieQuelle(t *testing.T, stand map[string]bool, wann string) {
	t.Helper()
	geprueft := 0
	for neu, quelle := range einzelrechte {
		for _, rolle := range []string{"ADMIN", "LEITUNG", "MITARBEITER", "KOLLEGIUM", "HELFER"} {
			soll, ok := stand[rolle+"/"+quelle]
			ist, da := stand[rolle+"/"+neu]
			if !ok || !da || ist != soll {
				t.Errorf("%s: %s/%s = %v (Zeile da: %v), aber %s = %v", wann, rolle, neu, ist, da, quelle, soll)
			}
			geprueft++
		}
	}
	if geprueft != 5*len(einzelrechte) {
		t.Errorf("%s: %d Paare geprüft, erwartet %d", wann, geprueft, 5*len(einzelrechte))
	}
}

// Niemand verliert beim Update etwas, und niemand bekommt etwas dazu: Jedes Recht, das eine Aufgabe
// aus einem breiteren löst, beginnt je Rolle mit dessen Wert. Das gilt für die frische Anlage, für
// eine, in der der Admin jeden Haken der Quellen umgelegt hat, und für eine, die mehrere Fassungen
// überspringt und einen Teil der Quellen erst in diesem Start bekommt.
func TestRechteVererbung_JeAufgabeEinRecht(t *testing.T) {
	ctx := context.Background()
	d := &Verbindung{Pool: pgTestPool(t)}
	neue := slices.Collect(maps.Keys(einzelrechte))
	start := func() {
		if err := d.SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	fuehreAus := func(sql string, rechte []string) {
		if _, err := d.Pool.Exec(ctx, sql, rechte); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	frisch := func() {
		if _, err := d.Pool.Exec(ctx, `DELETE FROM role_permissions`); err != nil {
			t.Fatalf("Rechte leeren: %v", err)
		}
		start()
	}
	frisch()
	t.Cleanup(frisch)
	pruefeWieQuelle(t, rechteStand(t, d), "frische Anlage")

	const umlegen = `UPDATE role_permissions SET allowed = NOT allowed WHERE permission = ANY($1)`
	const entfernen = `DELETE FROM role_permissions WHERE permission = ANY($1)`
	quellen := slices.Compact(slices.Sorted(maps.Values(einzelrechte)))
	fuehreAus(umlegen, quellen)
	fuehreAus(entfernen, neue)
	start()
	pruefeWieQuelle(t, rechteStand(t, d), "Update, alle Haken der Quellen umgelegt")

	// Ein Haken, den der Admin danach setzt, bleibt beim nächsten Start stehen.
	fuehreAus(umlegen, neue)
	vorher := rechteStand(t, d)
	start()
	if nachher := rechteStand(t, d); !maps.Equal(vorher, nachher) {
		t.Error("ein weiterer Start ändert Haken, die der Admin gesetzt hat")
	}

	frisch()
	fuehreAus(umlegen, []string{"edit_students", "edit_books", "create_orders", "manage_users"})
	fuehreAus(entfernen, slices.Concat(neue, abgespalteneQuellen))
	start()
	pruefeWieQuelle(t, rechteStand(t, d), "Sprung über mehrere Fassungen")
}

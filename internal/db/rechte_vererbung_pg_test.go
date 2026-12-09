package db

import (
	"context"
	"testing"
)

// beginneMitFrischenRechten stellt die Rechte, um die es geht, auf die frische Anlage, vor dem Test und
// nach ihm: Die Tests ändern sie, und ein anderer Test läse sonst diesen Stand als Vorgabe.
func beginneMitFrischenRechten(t *testing.T, d *Verbindung) {
	t.Helper()
	ctx := context.Background()
	setze := func() {
		if _, err := d.Pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = ANY($1)`,
			[]string{"manage_users", "manage_settings", "manage_students_admin", "merge_students",
				"promote_students", "disclose_student_data", "manage_school_settings",
				"assign_class_teachers"}); err != nil {
			t.Fatalf("Rechte entfernen: %v", err)
		}
		if err := d.SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	setze()
	t.Cleanup(setze)
}

// Eine gewachsene Anlage, die einer Rolle manage_users erteilt hat, behält Einstellungen,
// Versetzung, Auskunft und Papierkorb: Die beiden Rechte, die daraus hervorgingen, erben den
// Wert. Ohne das Erbe legte SchreibeRechteVorgabe sie mit der Vorgabe false an, und die Rolle
// verlöre sie still.
func TestRechteVererbung_AufteilungDesRechtsBenutzerVerwalten(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	beginneMitFrischenRechten(t, d)

	allowed := func(role, perm string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`, role, perm).Scan(&v); err != nil {
			t.Fatalf("%s/%s fehlt: %v", role, perm, err)
		}
		return v
	}

	// Frische Anlage: Die Vorgabe gilt, MITARBEITER bekommt die beiden Rechte nicht.
	if allowed("MITARBEITER", "manage_settings") || allowed("MITARBEITER", "manage_students_admin") {
		t.Fatal("frische Anlage: MITARBEITER darf die neuen Rechte nicht ab Werk haben")
	}

	// Eine Anlage vor der Aufteilung: manage_users erteilt, die beiden Zeilen fehlen noch.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = true WHERE role = 'MITARBEITER' AND permission = 'manage_users'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE role = 'MITARBEITER' AND permission IN ('manage_settings', 'manage_students_admin')`); err != nil {
		t.Fatal(err)
	}

	// Das Update ist der zweite Start.
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	if !allowed("MITARBEITER", "manage_settings") {
		t.Error("MITARBEITER hatte manage_users und verliert nach dem Update still die Einstellungen (manage_settings=false)")
	}
	if !allowed("MITARBEITER", "manage_students_admin") {
		t.Error("MITARBEITER hatte manage_users und verliert nach dem Update still Versetzung/DSGVO (manage_students_admin=false)")
	}
	// Ein weiterer Start ändert nichts und fasst Bestehendes nicht an.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = false WHERE role = 'MITARBEITER' AND permission = 'manage_settings'`); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatal(err)
	}
	if allowed("MITARBEITER", "manage_settings") {
		t.Error("Vererbung darf eine bewusst gesetzte Zeile nicht überschreiben")
	}
}

// Das Zusammenführen zweier Datensätze hat ein eigenes Recht (merge_students), das den Wert von
// manage_students_admin erbt: Eine Anlage, die dieses Sonderrecht ans Sekretariat abgegeben hat,
// behält den Knopf nach dem Update.
func TestRechteVererbung_Zusammenfuehren(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	beginneMitFrischenRechten(t, d)
	allowed := func(role, perm string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`, role, perm).Scan(&v); err != nil {
			t.Fatalf("%s/%s fehlt: %v", role, perm, err)
		}
		return v
	}
	if !allowed("ADMIN", "merge_students") || allowed("MITARBEITER", "merge_students") || allowed("HELFER", "merge_students") {
		t.Fatal("frische Anlage: merge_students ab Werk nur für ADMIN")
	}
	// Eine Anlage, die das Sonderrecht abgegeben hat; die Zeile für merge_students fehlt noch.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = true WHERE role = 'MITARBEITER' AND permission = 'manage_students_admin'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = 'merge_students'`); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	if !allowed("MITARBEITER", "merge_students") {
		t.Error("MITARBEITER hatte manage_students_admin und verliert nach dem Update still das Zusammenführen")
	}
	if !allowed("ADMIN", "merge_students") || allowed("HELFER", "merge_students") {
		t.Error("Vererbung: ADMIN behält, HELFER bekommt nichts")
	}
}

// Mahnen, Forderungen und Verlängern haben eigene Rechte, die je Rolle den Wert ihres Ursprungs
// erben, in beide Richtungen: Eine Rolle, der der Admin den Ursprung genommen hat, bekommt die
// Aktion beim Update nicht dazu, und eine, der er ihn gegeben hat, verliert sie nicht.
func TestRechteVererbung_AbgespalteneRechte(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	ursprungVon := map[string]string{"send_dunning": "create_orders", "manage_claims": "edit_students", "extend_loans": "edit_books"}
	betroffen := []string{"send_dunning", "manage_claims", "extend_loans", "create_orders", "edit_students", "edit_books"}
	setze := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = ANY($1)`, betroffen); err != nil {
			t.Fatalf("Rechte entfernen: %v", err)
		}
		if err := d.SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	setze()
	t.Cleanup(setze)
	allowed := func(role, perm string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`, role, perm).Scan(&v); err != nil {
			t.Fatalf("%s/%s fehlt: %v", role, perm, err)
		}
		return v
	}

	// Frische Anlage: Das neue Recht hat, wer das Ursprungsrecht hat.
	for neu, ursprung := range ursprungVon {
		for _, rolle := range []string{"ADMIN", "LEITUNG", "MITARBEITER", "KOLLEGIUM", "HELFER"} {
			if allowed(rolle, neu) != allowed(rolle, ursprung) {
				t.Errorf("frische Anlage: %s/%s = %v, aber %s = %v", rolle, neu, allowed(rolle, neu), ursprung, allowed(rolle, ursprung))
			}
		}
	}

	// Eine Anlage vor der Aufteilung: Den Mitarbeitern sind die Ursprungsrechte genommen, dem
	// Helfer gegeben; die Zeilen der neuen Rechte fehlen noch.
	for _, ursprung := range ursprungVon {
		if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = (role = 'HELFER')
			WHERE role IN ('MITARBEITER', 'HELFER') AND permission = $1`, ursprung); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission IN ('send_dunning', 'manage_claims', 'extend_loans')`); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	for neu, ursprung := range ursprungVon {
		if allowed("MITARBEITER", neu) {
			t.Errorf("MITARBEITER hatte %s nicht und bekommt nach dem Update %s dazu", ursprung, neu)
		}
		if !allowed("HELFER", neu) {
			t.Errorf("HELFER hatte %s und verliert nach dem Update %s", ursprung, neu)
		}
	}
}

// Die drei Rechte, die aus edit_books hervorgingen und die Mitarbeiter ab Werk nicht haben, erben
// beim Update dessen Wert, nur die Mitarbeiter nicht: Sie bekommen sie erst, wenn der Admin sie gibt,
// und ein Haken, den er danach setzt, bleibt beim nächsten Start stehen.
func TestRechteVererbung_OhneMitarbeiter(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	neue := []string{"edit_lmf_plan", "edit_systematik", "import_export_books"}
	setze := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = ANY($1)`,
			append([]string{"edit_books"}, neue...)); err != nil {
			t.Fatalf("Rechte entfernen: %v", err)
		}
		if err := d.SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	setze()
	t.Cleanup(setze)
	allowed := func(role, perm string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`, role, perm).Scan(&v); err != nil {
			t.Fatalf("%s/%s fehlt: %v", role, perm, err)
		}
		return v
	}

	// Frische Anlage: Admin und Leitung haben sie, die übrigen Rollen nicht.
	for _, recht := range neue {
		for rolle, soll := range map[string]bool{"ADMIN": true, "LEITUNG": true, "MITARBEITER": false, "KOLLEGIUM": false, "HELFER": false} {
			if allowed(rolle, recht) != soll {
				t.Errorf("frische Anlage: %s/%s = %v, Vorgabe %v", rolle, recht, allowed(rolle, recht), soll)
			}
		}
	}

	// Eine Anlage vor der Aufteilung: Der Leitung ist edit_books genommen, dem Helfer gegeben, die
	// Mitarbeiter haben es wie ab Werk; die Zeilen der neuen Rechte fehlen noch.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = (role <> 'LEITUNG')
		WHERE role IN ('LEITUNG', 'HELFER', 'MITARBEITER') AND permission = 'edit_books'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = ANY($1)`, neue); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	for _, recht := range neue {
		if allowed("LEITUNG", recht) {
			t.Errorf("LEITUNG hatte edit_books nicht und bekommt nach dem Update %s dazu", recht)
		}
		if !allowed("HELFER", recht) {
			t.Errorf("HELFER hatte edit_books und verliert nach dem Update %s", recht)
		}
		if allowed("MITARBEITER", recht) {
			t.Errorf("MITARBEITER bekommt %s beim Update über edit_books, ohne dass der Admin es gab", recht)
		}
	}

	// Gibt der Admin den Mitarbeitern die Rechte, nimmt sie der nächste Start nicht wieder weg.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = true WHERE role = 'MITARBEITER' AND permission = ANY($1)`, neue); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatal(err)
	}
	for _, recht := range neue {
		if !allowed("MITARBEITER", recht) {
			t.Errorf("ein Start nimmt den Mitarbeitern %s, das der Admin ihnen gegeben hat", recht)
		}
	}
}

// handle_requests erbt beim Update den Wert von create_orders, aus dem es hervorging. Nur die
// Mitarbeiter bekommen es aus der Vorgabe, auch wo der Admin ihnen create_orders genommen hat, und
// nimmt er es ihnen danach, gibt es der nächste Start nicht zurück.
func TestRechteVererbung_Erledigen(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	setze := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission IN ('handle_requests', 'create_orders')`); err != nil {
			t.Fatalf("Rechte entfernen: %v", err)
		}
		if err := d.SchreibeRechteVorgabe(ctx); err != nil {
			t.Fatalf("SchreibeRechteVorgabe: %v", err)
		}
	}
	setze()
	t.Cleanup(setze)
	allowed := func(role string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = 'handle_requests'`, role).Scan(&v); err != nil {
			t.Fatalf("%s/handle_requests fehlt: %v", role, err)
		}
		return v
	}

	// Frische Anlage: alle außer Kollegium und Helfer.
	for rolle, soll := range map[string]bool{"ADMIN": true, "LEITUNG": true, "MITARBEITER": true, "KOLLEGIUM": false, "HELFER": false} {
		if allowed(rolle) != soll {
			t.Errorf("frische Anlage: %s/handle_requests = %v, Vorgabe %v", rolle, allowed(rolle), soll)
		}
	}

	// Eine Anlage vor der Aufteilung: Leitung und Mitarbeitern ist create_orders genommen, dem
	// Helfer gegeben; die Zeilen des neuen Rechts fehlen noch.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = (role = 'HELFER')
		WHERE role IN ('LEITUNG', 'HELFER', 'MITARBEITER') AND permission = 'create_orders'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = 'handle_requests'`); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	if allowed("LEITUNG") {
		t.Error("LEITUNG hatte create_orders nicht und darf nach dem Update Klassensätze und Meldungen erledigen")
	}
	if !allowed("HELFER") {
		t.Error("HELFER hatte create_orders und verliert nach dem Update das Erledigen")
	}
	if !allowed("MITARBEITER") {
		t.Error("MITARBEITER ohne create_orders bekommt das Erledigen nicht aus der Vorgabe")
	}

	// Nimmt der Admin es den Mitarbeitern, gibt es der nächste Start nicht zurück.
	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = false WHERE role = 'MITARBEITER' AND permission = 'handle_requests'`); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatal(err)
	}
	if allowed("MITARBEITER") {
		t.Error("ein Start gibt den Mitarbeitern das Erledigen zurück, das der Admin ihnen genommen hat")
	}
}

// Versetzung und DSGVO-Auskunft gingen aus manage_students_admin hervor, das nur noch das
// endgültige Löschen trägt. Beim Update erben beide je Rolle dessen Wert: Ein Sekretariat, dem der
// Admin das alte Sonderrecht gegeben hatte, behält Versetzung und Auskunft, und eine Rolle, der er
// es genommen hatte, bekommt keines von beiden dazu.
func TestRechteVererbung_Sonderrechte(t *testing.T) {
	pruefeErbeDerAufteilung(t, "manage_students_admin", []string{"promote_students", "disclose_student_data"},
		map[string]bool{"ADMIN": true, "LEITUNG": true, "MITARBEITER": false, "KOLLEGIUM": false, "HELFER": false})
}

// Schule und Ausleihregeln und die Klassenleitungen gingen aus manage_settings hervor, das nur noch
// die Technik trägt. Beim Update erben beide je Rolle dessen Wert: Ein Sekretariat, dem der Admin
// die Einstellungen gegeben hatte, behält Schule, Ausleihregeln und Klassenleitungen.
func TestRechteVererbung_Einstellungen(t *testing.T) {
	pruefeErbeDerAufteilung(t, "manage_settings", []string{"manage_school_settings", "assign_class_teachers"},
		map[string]bool{"ADMIN": true, "LEITUNG": false, "MITARBEITER": false, "KOLLEGIUM": false, "HELFER": false})
}

// Sperre und Schadensmeldung gingen aus edit_students hervor, das nur noch Stammdaten und
// Abgangsjahr trägt. Beim Update erben beide je Rolle dessen Wert: Ein Sekretariat, das Leser
// bearbeiten durfte, sperrt und meldet Schäden weiter.
func TestRechteVererbung_LeserBearbeiten(t *testing.T) {
	pruefeErbeDerAufteilung(t, "edit_students", []string{"lock_students", "report_damage"},
		map[string]bool{"ADMIN": true, "LEITUNG": true, "MITARBEITER": true, "KOLLEGIUM": false, "HELFER": false})
}

// Das Einbuchen der Lieferungen ging aus create_orders hervor, das das Bestellen weiter trägt. Beim
// Update erbt es je Rolle dessen Wert: Ein Sekretariat, das bestellen durfte, bucht weiter ein.
func TestRechteVererbung_Lieferungen(t *testing.T) {
	pruefeErbeDerAufteilung(t, "create_orders", []string{"receive_deliveries"},
		map[string]bool{"ADMIN": true, "LEITUNG": true, "MITARBEITER": true, "KOLLEGIUM": false, "HELFER": false})
}

// pruefeErbeDerAufteilung prüft zwei Wege zu den Rechten, die aus ursprung hervorgingen: Die
// frische Anlage gibt sie wie frisch vorgegeben. Eine Anlage vor der Aufteilung, in der der Admin
// ursprung dem Sekretariat gegeben und der Leitung genommen hat, gibt sie nach dem Update dem
// Sekretariat und nicht der Leitung.
func pruefeErbeDerAufteilung(t *testing.T, ursprung string, neue []string, frisch map[string]bool) {
	t.Helper()
	pool := pgTestPool(t)
	ctx := context.Background()
	d := &Verbindung{Pool: pool}
	beginneMitFrischenRechten(t, d)
	allowed := func(role, perm string) bool {
		var v bool
		if err := pool.QueryRow(ctx,
			`SELECT allowed FROM role_permissions WHERE role = $1 AND permission = $2`, role, perm).Scan(&v); err != nil {
			t.Fatalf("%s/%s fehlt: %v", role, perm, err)
		}
		return v
	}

	for _, neu := range neue {
		for rolle, soll := range frisch {
			if allowed(rolle, neu) != soll {
				t.Errorf("frische Anlage: %s/%s = %v, Vorgabe %v", rolle, neu, allowed(rolle, neu), soll)
			}
		}
	}

	if _, err := pool.Exec(ctx, `UPDATE role_permissions SET allowed = (role = 'MITARBEITER')
		WHERE role IN ('MITARBEITER', 'LEITUNG') AND permission = $1`, ursprung); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission = ANY($1)`, neue); err != nil {
		t.Fatal(err)
	}
	if err := d.SchreibeRechteVorgabe(ctx); err != nil {
		t.Fatalf("SchreibeRechteVorgabe (Update): %v", err)
	}
	for _, neu := range neue {
		if !allowed("MITARBEITER", neu) {
			t.Errorf("MITARBEITER hatte %s und verliert nach dem Update %s", ursprung, neu)
		}
		if allowed("LEITUNG", neu) {
			t.Errorf("LEITUNG hatte %s nicht und bekommt nach dem Update %s dazu", ursprung, neu)
		}
	}
}

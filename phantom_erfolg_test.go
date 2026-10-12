package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Gate gegen Phantom-Erfolg.
//
// Anlass (31.08.2026): Ein Exec (UPDATE/DELETE per ID) läuft fehlerfrei, trifft 0 Zeilen,
// und der Aufrufer meldet trotzdem Erfolg — teils samt Audit-Eintrag über eine Änderung,
// die nie stattfand. Der Sweep über alle 163 Exec-Stellen fand 10 solcher Pfade (u. a.
// Mail-Vorlage, UpdateUser, DeleteTitle, DeleteUser, Vormerkung löschen) plus einen
// Grenzfall; alle sind behoben (RowsAffected → Sentinel → 404/409, Hausform wie
// book_inventory.go).
//
// Regel: Wer den pgconn.CommandTag eines Exec verwirft (`_, err := x.Exec(...)` oder
// bare Aufruf), steht in diesem Bestand — mit der Zahl der Stellen je Funktion. Eine
// NEUE verwerfende Stelle macht das Gate rot, bis sie entweder RowsAffected prüft oder
// hier begründet eingefroren wird. Der Bestand ist die Liste bewusster Ausnahmen:
// INSERT/Upsert (0 Zeilen unmöglich oder legitim), Bulk-/FK-Aufräumen (0 = Normalfall),
// vorgelagerte Existenz-Checks/FOR-UPDATE-Locks, DDL/Seed/Migrationen. Die Einordnung
// je Stelle steht im Sweep-Bericht (docs/sweeps.md, Zeile Phantom-Erfolg).
//
// Reparatur bei Rot: Entweder ist die neue Stelle ein Einzelzeilen-Schreibpfad, dessen
// Erfolg jemand meldet — dann RowsAffected prüfen (Muster: book_inventory.go,
// ErrExemplarNichtGefunden). Oder 0 Zeilen ist dort legitim — dann den Zähler hier
// anheben und im Commit begründen. Sinkt ein Zähler (Stelle behoben/entfernt), wird
// er hier ABGESENKT — die Ratsche dreht nur zu.
var phantomBestand = map[string]int{
	"repository/ausweis_layout.go:SpeichereAusweisLayout":         1,
	"repository/dsgvo_auskunft.go:SchreibeDsgvoAuskunftProtokoll": 1,
	// Die Anweisungen des LUSD-Imports: die Sperre des Laufs (kein Schreibvorgang), Adoption
	// und Aktualisierung (null Zeilen heißt, der Schutz der Bedingung hat gegriffen, der Lauf
	// geht weiter), Neuanlage (INSERT), wartende Vormerkungen (null ist der Normalfall),
	// Sperre und Anonymisierung eines Abgängers aus dem eben gelesenen Bestand.
	"repository/lusd_import.go:SperreLusdImport":            1,
	"repository/lusd_import.go:AdoptiereLusdWaise":          1,
	"repository/lusd_import.go:AktualisiereLusdBestand":     1,
	"repository/lusd_import.go:AnonymisiereAbgaenger":       2,
	"repository/lusd_import.go:LoescheWartendeVormerkungen": 1,
	"repository/lusd_import.go:LegeLusdSchuelerAn":          1,
	"repository/lusd_import.go:SperreAbgaenger":             1,
	"repository/schadensbrief.go:MerkeElternbriefErzeugt":   1,
	// Schuljahreswechsel: die Sperre des Laufs (kein Schreibvorgang) und das Umhängen einer
	// Klassenleitung, deren Zeile die Transaktion unmittelbar davor gelesen hat.
	"repository/schuljahreswechsel.go:SperreSchuljahreswechsel": 1,
	"repository/klassenleitung.go:BenenneKlassenleitungUm":      1,
	// Räumt den bisherigen Hauptlieferanten; null Zeilen heißt, es gab keinen.
	"repository/lieferanten_pflege.go:SetzeHauptlieferant": 1,
	// Sachgruppe ändern und löschen: Die Tür liest die Zeile unmittelbar davor und antwortet
	// 404, wenn es sie nicht gibt. Laufende Inventuren umstellen: null Zeilen ist der Normalfall.
	"repository/systematik.go:AendereSachgruppe":              1,
	"repository/systematik.go:BenenneFachOffenerInventurenUm": 1,
	"repository/systematik.go:LoescheSachgruppe":              1,
	// Sperrliste der Token: Null Zeilen beim Widerruf heißt, dasselbe Token ist schon
	// widerrufen; beim Aufräumen, dass nichts abgelaufen ist.
	"repository/widerrufene_token.go:WiderrufeToken":              1,
	"repository/widerrufene_token.go:LoescheAbgelaufeneWiderrufe": 1,
	// sitzungen (Migration 155): 0 Zeilen heißt jedes Mal „die Zeile der Anmeldung gibt es
	// nicht (mehr)" — dann ist nichts gesperrt, kein Prüfwert zu halten, nichts zu löschen.
	// Wo die Zahl etwas entscheidet (SperreSitzung, VerlaengereSitzung), wird sie gelesen.
	"repository/sitzungen.go:LoescheSitzung":              1,
	"repository/sitzungen.go:EntsperreSitzung":            1,
	"repository/sitzungen.go:SetzeSitzungsPruefwert":      1,
	"repository/sitzungen.go:LoescheAbgelaufeneSitzungen": 1,
	"cmd/migrate-fotos/main.go:migriereFoto":              1,
	"cmd/migrate/pg_writer.go:insertExemplare":            1,
	"db/migrations.go:applyMigration":                     2,
	"db/migrations.go:ensureBaselineSchema":               1,
	"db/migrations.go:ensureMigrationsTable":              1,
	// 3 seit 03.09.2026: zweite Vererbung (manage_students_admin → merge_students), ebenfalls
	// INSERT … ON CONFLICT DO NOTHING — 0 Zeilen beim zweiten Start sind der Normalfall.
	"db/seed.go:seedRolePermissions":                           3,
	"internal/altsoftware/schreiber_ausleihen.go:schreibeAusleihe": 1,
	// Test-Harness (nur von *_test.go importiert): advisory_lock, DROP SCHEMA und
	// schema.sql-Load sind DDL/Setup — 0 Zeilen ist dort kein meldbarer Erfolg.
	// Vorher stand derselbe Code fünffach in _test.go-Dateien, die die Ratsche
	// per Konstruktion nicht sieht.
	"internal/pgtest/pgtest.go:baueTestDB": 3,
	// Cover-Abgleich: Null Zeilen heißt, der Titel trägt inzwischen ein lokales Cover oder
	// ist gelöscht; der Abgleich geht zum nächsten Titel.
	"repository/titel_cover.go:SetzeGefundenesCover": 1,
	"repository/titel_cover.go:SetzeCoverStatus":     1,
	// Zeilensperre am Leser, bevor Scan und Nachbuchen buchen (Reihenfolge Leser, Ausleihe,
	// Exemplar). Die Anweisung sperrt und schreibt nicht; dass es den Leser gibt, steht beim
	// Aufrufer vorher fest. Null Zeilen meldet hier niemand als Erfolg.
	"repository/ausleihe_zeilensperren.go:SperreLeserzeile": 1,
	// Signaturen aus dem Bestands-Import: Null Zeilen heißt, der Titel wurde seit dem Laden des
	// Bestands gelöscht. Der Import meldet nur angelegte Titel und Exemplare.
	"repository/bestandsimport.go:SetzeImportSignaturen": 1,
	// Legt das Passbild an oder ersetzt es: Die Anweisung trifft immer genau eine Zeile.
	"repository/leser_foto.go:SpeichereFoto":                            1,
	"inventur/datenbank_klassen.go:AddBooksToClasses":                   1,
	"inventur/datenbank_klassen.go:DeleteClassGroup":                    1,
	"inventur/datenbank_klassen.go:NormalizeAllClasses":                 4,
	"inventur/datenbank_klassen.go:UpdateClassBooks":                    2,
	"inventur/datenbank_klassen.go:insertClassBookBindings":             1,
	"inventur/db_books_create.go:legeImportExemplareAn":                 1,
	"inventur/db_books_delete_spur.go:protokolliereGeloeschteExemplare": 1,
	"inventur/db_books_delete_spur.go:protokolliereOffeneAusleihen":     1,
	// Dieselbe Bauart wie die Zeile darüber (Rasterdurchgang 06.09.2026): ein INSERT ins
	// Protokoll je gelesener Zeile. Ein CommandTag zu prüfen hieße, einen INSERT ohne
	// ON CONFLICT auf 1 zu vergleichen — die Fehlerrückgabe deckt den Fall schon ab.
	"inventur/db_books_delete_spur.go:protokolliereOffeneSchaeden":       1,
	"repository/audit_books_forderung.go:protokolliereOffeneForderungen": 1,
	// Dritte Zeile derselben Bauart (Frage 12 „Gegenrichtung Schema", 06.09.2026):
	// ein INSERT ins Protokoll je Zeile, die der CASCADE gleich nimmt.
	"repository/titel_loeschen_wartende.go:ProtokolliereWartendeBezuege": 1,
	"inventur/db_books_update.go:gleicheExemplareAn":                     1,
	"repository/systematik_sicherung.go:registriereFach":                 2,
	// Räumt die Fotos aller anonymisierten Schüler; null Zeilen ist der Normalfall.
	"repository/nachtlauf.go:LoescheFotosAnonymisierterSchueler": 1,
	"jobs/restore_probe.go:fuehreRestoreProbeAus":                3,
	// Legt das Ergebnis der Restore-Probe an oder ersetzt es: Die Anweisung trifft immer
	// genau eine Zeile.
	"repository/betriebszustand.go:SpeichereEinstellungswert": 1,
	// Ersetzt Zeilen und Auslassungen eines Plans vollständig: DELETE + INSERT. Null
	// gelöschte Zeilen sind der Normalfall beim Anlegen — RowsAffected sagt hier nichts.
	// Seit 07.09.2026 heißt der Rumpf SaveLmfPlanIn (Transaktion des Aufrufers);
	// SaveLmfPlan ist nur noch die Hülle mit eigener kurzer Transaktion.
	"repository/lmf_plan.go:SaveLmfPlanIn": 3,
	// Schlagworte eines Titels (Migration 138), dieselbe Bauart: Wörter anlegen mit
	// ON CONFLICT DO NOTHING (0 heißt „gibt es schon in anderer Schreibweise"), dann die
	// Verbindungen ersetzen (DELETE + INSERT, 0 ist der Normalfall). Dass es den Titel gibt,
	// sichert der FOR-UPDATE-Lock davor (ErrTitelNichtGefunden → 404); das Ergebnis misst
	// repository/schlagworte_pg_test.go.
	"repository/schlagworte.go:SetzeSchlagworte": 3,
	// Zusammenführen zweier Schlagworte (Migration 143): fünf Schritte in einer Schleife —
	// Titel umhängen, lösen, Verweise umhängen, Filter übernehmen, zum Verweis machen. Null
	// Zeilen ist bei den ersten vier der Normalfall (ein Wort ohne Titel, ohne Verweise); dass
	// es beide Wörter gibt, sichern die FOR-UPDATE-Sperren davor (ErrSchlagwortNichtGefunden).
	// Das Ergebnis misst repository/schlagworte_pflege_pg_test.go.
	"repository/schlagworte_pflege.go:fuehreZusammenIn": 1,
	// Auflagen eines Schulbuchs (Migration 148): nimmAuflagenSperre nimmt nur die Sperre
	// (pg_advisory_xact_lock) — kein Schreibvorgang, dessen Erfolg jemand meldet.
	// raeumeWerkAuf löst den letzten Titel eines Werks; 0 Zeilen sind richtig, wenn nur der
	// eben gelöste daran hing (gezählt direkt davor). Die übrigen Stellen der Datei prüfen
	// RowsAffected; das Ergebnis misst repository/auflagen_pg_test.go.
	"repository/auflagen.go:nimmAuflagenSperre":               1,
	"repository/auflagen.go:raeumeWerkAuf":                    1,
	"repository/audit.go:SchreibeAdminProtokoll":              1,
	"repository/audit.go:insertAuditLog":                      1,
	"repository/audit_books.go:DeleteTitle":                   3,
	"repository/audit_system.go:BezahltGebuehr":               1,
	"repository/audit_users.go:entferneSchuelerPIIUndLoesche": 2,
	"repository/barcode_vergabe.go:hebeSequenzUeberBestand":   1,
	// Umschlüsselung der Protokollspuren beim Zusammenführen (02.09.2026): audit_log/
	// audit_logs dürfen 0 Zeilen zur Quelle haben — 0 ist kein Phantom, das Ergebnis
	// (jede Tabelle wandert) misst TestZusammenfuehren_JedeTabelleWandert am Postgres.
	"repository/schueler_zusammenfuehren.go:verschiebeVorgaenge": 1,
	"repository/book_inventory.go:BulkUpsertBookTitles":          1,
	// Seit 15.09.2026 heißt der Rumpf meldeSchaden (Transaktion des Aufrufers, damit
	// der Bescheid Verlust und Brief in EINER Transaktion bucht); ReportDamage ist nur
	// noch die Hülle. Die drei Tags sind dieselben wie vorher (Exemplar aussondern,
	// Vormerkung lösen, Ausleihe beenden) — die Ausleihe ist per FOR UPDATE gelesen.
	"repository/schaden_melden.go:meldeSchaden": 3,
	// INSERT … ON CONFLICT DO NOTHING: 0 Zeilen ist die Wiederholung desselben Schlüssels
	// vom Theken-Rechner — kein Phantom, sondern gewollte Idempotenz (Migration 117).
	"repository/nachbuch_meldungen.go:SchreibeNachbuchMeldung":                  1,
	"repository/inventur_session_finish.go:FinishInventurSession":               1,
	"repository/inventur_session_finish.go:RecordInventurScan":                  1,
	"repository/inventur_session_repo.go:CreateInventurSession":                 1,
	"repository/inventur_verlust_aktionen.go:EndgueltigLoescheVerlustExemplare": 3,
	"repository/inventur_verlust_aktionen.go:MarkiereVerlustAlsGefunden":        1,
	"repository/inventur_verlust_aktionen.go:schreibeAuditLog":                  1,
	"repository/mail_settings.go:UpdateConfig":                                  2,
	"repository/system_settings.go:SaveSettings":                                1,
	// Prüfhilfen der Tests: Sie legen Zeilen an, leeren Tabellen oder räumen auf. Eine Anweisung,
	// die dort keine Zeile trifft, meldet niemandem einen Erfolg.
	"internal/pgtest/anweisungen.go:Aufraeumen":                   1,
	"internal/testdaten/ausleihe.go:SeedLeserAusleihe":            1,
	"internal/testdaten/ausleihe.go:SeedOffeneAusleihe":           1,
	"internal/testdaten/bestellung.go:AltBestellung":              1,
	"internal/testdaten/bestellung.go:Haendler":                   1,
	"internal/testdaten/bestellung.go:SetzeOeffentlicheAdresse":   2,
	"internal/testdaten/etikett.go:SetzeVermerkSchuelerbuecherei": 2,
	"internal/testdaten/leser.go:Klassenleitung":                  1,
	"internal/testdaten/rechte.go:GenauEinRecht":                  2,
	"internal/testdaten/schaden.go:BescheidAngabenSetzen":         2,
	"internal/testdaten/schaden.go:BescheidLernmittel":            1,
	"internal/testdaten/schaden.go:BescheidReset":                 1,
	"internal/testdaten/schaden.go:SeedOffenerSchaden":            1,
	"internal/testdaten/testdaten.go:ResetBestandsdaten":          1,
}

func TestPhantomErfolg_KeineNeuenVerworfenenCommandTags(t *testing.T) {
	fset := token.NewFileSet()
	gefunden := map[string]int{}

	err := filepath.WalkDir(".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".git", "frontend", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		datei, err := parser.ParseFile(fset, pfad, nil, 0)
		if err != nil {
			return fmt.Errorf("%s parsen: %w", pfad, err)
		}
		for _, decl := range datei.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Body != nil {
				zaehleVerworfeneTags(fn.Body, filepath.ToSlash(pfad)+":"+fn.Name.Name, gefunden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Liveness: Der Detektor muss den Bestand sehen. Findet er fast nichts mehr, misst
	// er vermutlich nichts mehr (Parser-/Muster-Drift) — dann laut scheitern.
	gesamt := 0
	for _, n := range gefunden {
		gesamt += n
	}
	if gesamt < 60 {
		t.Fatalf("nur %d verworfene CommandTags im ganzen Baum — der Detektor misst offenbar "+
			"nichts mehr (erwartet >= 60)", gesamt)
	}

	var schluessel []string
	for k := range gefunden {
		schluessel = append(schluessel, k)
	}
	for k := range phantomBestand {
		if _, ok := gefunden[k]; !ok {
			schluessel = append(schluessel, k)
		}
	}
	sort.Strings(schluessel)

	for _, k := range schluessel {
		ist, soll := gefunden[k], phantomBestand[k]
		switch {
		case ist > soll:
			t.Errorf("%s verwirft %d CommandTag(s), eingefroren sind %d — neue Stelle: "+
				"RowsAffected prüfen (Muster book_inventory.go) oder hier begründet einfrieren", k, ist, soll)
		case ist < soll:
			t.Errorf("%s verwirft nur noch %d CommandTag(s), eingefroren sind %d — Ratsche "+
				"zudrehen: Zähler absenken", k, ist, soll)
		}
	}
}

// zaehleVerworfeneTags zählt in einem Funktionsrumpf die Exec-Aufrufe, deren CommandTag
// verworfen wird: `_, err := x.Exec(...)` und der bare Aufruf als eigenes Statement.
// Ein Exec, dessen Ergebnis irgendwohin fließt (tag-Variable, Argument eines Aufrufs),
// zählt nicht.
func zaehleVerworfeneTags(body *ast.BlockStmt, schluessel string, gefunden map[string]int) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			if len(stmt.Lhs) == 2 && len(stmt.Rhs) == 1 &&
				istBlank(stmt.Lhs[0]) && istExecAufruf(stmt.Rhs[0]) {
				gefunden[schluessel]++
			}
		case *ast.ExprStmt:
			if istExecAufruf(stmt.X) {
				gefunden[schluessel]++
			}
		}
		return true
	})
}

func istBlank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}

func istExecAufruf(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && (sel.Sel.Name == "Exec" || sel.Sel.Name == "ExecContext")
}

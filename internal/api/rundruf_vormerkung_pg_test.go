package api

import (
	"net/http"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Eine Vormerkung anlegen oder löschen geht an alle Arbeitsplätze, mit dem Leser: Seine offene Akte zeigt
// die Warteliste, die Theke den Hinweis aufs Abholfach. Rückt beim Löschen ein Zweiter nach, ändern sich
// zwei Akten, und die Meldung nennt keinen. Wo nichts geschrieben wurde, kommt nichts.
func TestVormerkung_AnlegenUndLoeschenGehenAnAlleArbeitsplaetze(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, sitzung, anmeldung := tuertest.AdminSitzung(t, pool, "vormerkung-rundruf@example.org", "Vera", "Vormerk")
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	t.Chdir(t.TempDir()) // Routes legt das Verzeichnis uploads an.
	rufe := tuertest.RouterAufruf(NewServer(&db.Verbindung{Pool: pool}, anmeldung, broker, ServerKonfig{}).Routes(), sitzung)

	anna := testdaten.LegeSchuelerAn(t, pool, "VR-ANNA", "Anna", "8G2")
	ben := testdaten.LegeSchuelerAn(t, pool, "VR-BEN", "Ben", "8G2")
	cleo := testdaten.LegeSchuelerAn(t, pool, "VR-CLEO", "Cleo", "8G2")
	// Vormerken lässt sich nur, solange kein Exemplar frei im Regal steht: Cleo hat das einzige.
	verliehen := testdaten.LegeTitelAn(t, pool, "Deutsch")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		VALUES ($1, $2, now() - interval '3 days', now() + interval '10 days')`,
		testdaten.LegeExemplarAn(t, pool, verliehen, "VR-VERLIEHEN", true, ""), cleo); err != nil {
		t.Fatal(err)
	}
	// Für Anna liegt Mathe im Abholfach, Ben wartet darauf.
	imFach := testdaten.LegeTitelAn(t, pool, "Mathe")
	fach := testdaten.LegeExemplarAn(t, pool, imFach, "VR-FACH", true, "")
	var annasFach string
	if err := pool.QueryRow(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '3 days', now() - interval '2 days') RETURNING id`,
		imFach, anna, fach).Scan(&annasFach); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am)
		VALUES ($1, $2, 'wartend', now() - interval '1 day')`, imFach, ben); err != nil {
		t.Fatal(err)
	}

	vormerken := `{"titel_id":"` + verliehen + `","schueler_id":"` + anna + `"}`
	nurAnna, alle, keine := []string{"aenderung " + anna}, []string{"aenderung alle"}, []string{}
	for _, f := range []rundrufFall{
		{"vormerken", "POST", "/api/vormerkungen", vormerken, http.StatusCreated, nurAnna},
		{"noch einmal vormerken", "POST", "/api/vormerkungen", vormerken, http.StatusConflict, keine},
		{"abholbereite löschen, Ben rückt nach", "DELETE", "/api/vormerkungen/" + annasFach, "", http.StatusOK, alle},
		{"gelöschte noch einmal löschen", "DELETE", "/api/vormerkungen/" + annasFach, "", http.StatusNotFound, keine},
	} {
		pruefeRundruf(t, rufe, rundrufeNach, f)
	}

	var annasNeue string
	if err := pool.QueryRow(t.Context(), `SELECT id FROM vormerkungen WHERE titel_id = $1 AND schueler_id = $2`,
		verliehen, anna).Scan(&annasNeue); err != nil {
		t.Fatal(err)
	}
	pruefeRundruf(t, rufe, rundrufeNach, rundrufFall{"wartende löschen", "DELETE", "/api/vormerkungen/" + annasNeue, "",
		http.StatusOK, nurAnna})
}

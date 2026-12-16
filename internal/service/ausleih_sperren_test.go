package service

// Der eine Prüfweg für Buch und Gerät (pruefeAusleihSperren).
// Die Mocks erwarten jede Abfrage einzeln: Läuft eine Regel, die nicht laufen dürfte, meldet
// pgxmock die unerwartete Query als Fehler; fehlt eine, meldet es ExpectationsWereMet.
// Den Live-Pfad der Theke gegen echtes Postgres hält internal/service/ausleih_sperren_pg_test.go; die
// Rückbau-Proben stehen dort je Test.

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/repository"

	"github.com/pashagolub/pgxmock/v6"
)

// pruefeMitAttrappe ruft den Prüfweg mit einem Mock-Pool, auf dem vorbereiten die erwarteten
// Abfragen einträgt, und prüft danach, dass genau diese liefen.
func pruefeMitAttrappe(t *testing.T, leser *repository.Leser, lernmittel, uebergehen bool, vorbereiten func(pgxmock.PgxPoolIface)) (sperrLage, error) {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock init: %v", err)
	}
	defer mock.Close()
	vorbereiten(mock)
	lage, err := pruefeAusleihSperren(context.Background(), mock, leser, lernmittel, uebergehen)
	if merr := mock.ExpectationsWereMet(); merr != nil {
		t.Errorf("Abfragen: %v", merr)
	}
	return lage, err
}

func keineAbfrage(pgxmock.PgxPoolIface) {}

func schueler(mod func(*repository.Leser)) *repository.Leser {
	s := &repository.Leser{ID: "s1", Art: "schueler", Klasse: "5a"}
	if mod != nil {
		mod(s)
	}
	return s
}

// Eine Sperre am Leser lässt nur die Rückgabe zu — auch mit override_block. Sie trägt das
// Merkmal „leser" (die Theke bietet an, sie aufzuheben), nicht „uebergehbar". Wie die bisherige Bibliothekssoftware:
// „Für eine Ausleihe muss jedoch die Sperre zunächst in den Leserstammdaten aufgehoben
// werden!"
func TestAusleihSperren_SperreAmLeserLaesstSichNichtUebergehen(t *testing.T) {
	faelle := map[string]*repository.Leser{
		"von Hand": schueler(func(s *repository.Leser) {
			s.IstVonHandGesperrt, s.Sperrgrund = true, strPtr("Ausweis verloren")
		}),
		"vom Programm (Ehemalige)": schueler(func(s *repository.Leser) {
			s.IstGesperrt, s.Sperrgrund = true, strPtr("Automatisierte Ehemaligen-Sperre wegen offener Vorgänge")
		}),
	}
	for name, leser := range faelle {
		t.Run(name, func(t *testing.T) {
			for _, uebergehen := range []bool{false, true} {
				_, err := pruefeMitAttrappe(t, leser, false, uebergehen, keineAbfrage)
				if !errors.Is(err, ErrGesperrt) {
					t.Fatalf("uebergehen=%v: Fehler = %v, erwartet ErrGesperrt", uebergehen, err)
				}
				if !IstSperreAmLeser(err) || IstUebergehbareSperre(err) {
					t.Errorf("uebergehen=%v: IstSperreAmLeser = %v, IstUebergehbareSperre = %v, erwartet true, false", uebergehen, IstSperreAmLeser(err), IstUebergehbareSperre(err))
				}
				var sg *SperrgrundFehler
				if !errors.As(err, &sg) || sg.Grund != *leser.Sperrgrund {
					t.Errorf("der Grund fehlt in der Meldung: %v", err)
				}
			}
		})
	}
}

// Beim Lernmittel gilt nur die Sperre von Hand (Antwort der Schule: keine
// automatische Sperrung, „auch nicht eine Sperrung, die bestimmte Personen aufheben
// können"). Die Sperre der Ehemaligen setzt das Programm — sie zählt dort nicht, und keine
// der zwei Automatiken fragt die Datenbank.
func TestAusleihSperren_LernmittelNurSperreVonHand(t *testing.T) {
	t.Run("Ehemalige, offene Forderung, überfällig: keine Abfrage, keine Sperre", func(t *testing.T) {
		leser := schueler(func(s *repository.Leser) {
			s.IstGesperrt, s.Sperrgrund = true, strPtr("Automatisierte Ehemaligen-Sperre")
		})
		lage, err := pruefeMitAttrappe(t, leser, true, false, keineAbfrage)
		if err != nil {
			t.Fatalf("Lernmittel an einen Ehemaligen abgewiesen: %v", err)
		}
		if len(lage.uebergangen) != 0 {
			t.Errorf("nichts wurde übergangen, trotzdem %v", lage.uebergangen)
		}
	})
	t.Run("Gegenprobe: die Sperre von Hand hält auch das Lernmittel auf", func(t *testing.T) {
		leser := schueler(func(s *repository.Leser) {
			s.IstVonHandGesperrt, s.Sperrgrund = true, strPtr("Hausverbot")
		})
		if _, err := pruefeMitAttrappe(t, leser, true, false, keineAbfrage); !IstSperreAmLeser(err) {
			t.Errorf("Sperre von Hand beim Lernmittel = %v, erwartet Sperre am Leser", err)
		}
	})
}

// Ein Kollege wird nie gesperrt — auch nicht, wenn an seinem Konto noch eine Sperre von Hand
// steht. Keine Abfrage: Forderung und Überfällig zählen bei ihm nicht.
func TestAusleihSperren_KollegeWirdNieGesperrt(t *testing.T) {
	for _, art := range []string{"lehrkraft", "liv"} {
		leser := &repository.Leser{ID: "k1", Art: art, IstVonHandGesperrt: true, IstGesperrt: true, Sperrgrund: strPtr("alt")}
		if _, err := pruefeMitAttrappe(t, leser, false, false, keineAbfrage); err != nil {
			t.Errorf("%s abgewiesen: %v", art, err)
		}
	}
	t.Run("leere Art heißt Schüler (Sicht schueler) — die Sperre gilt", func(t *testing.T) {
		leser := &repository.Leser{ID: "s1", IstVonHandGesperrt: true, Sperrgrund: strPtr("Test")}
		if _, err := pruefeMitAttrappe(t, leser, false, false, keineAbfrage); !IstSperreAmLeser(err) {
			t.Errorf("pruefeMitAttrappe(…) = %v, erwartet Sperre am Leser", err)
		}
	})
}

// Ein anonymisierter Datensatz ist keine Person mehr: nichts, auch kein Lernmittel. Ohne
// Merkmal — aufheben lässt sich diese Sperre nicht (internal/api/leser/leser_sperre.go lehnt ab).
func TestAusleihSperren_AnonymisiertBekommtNichts(t *testing.T) {
	leser := schueler(func(s *repository.Leser) {
		s.IstAnonymisiert, s.IstGesperrt, s.Sperrgrund = true, true, strPtr("Anonymisiert (DSGVO)")
	})
	for _, lernmittel := range []bool{false, true} {
		_, err := pruefeMitAttrappe(t, leser, lernmittel, true, keineAbfrage)
		if !errors.Is(err, ErrGesperrt) || IstSperreAmLeser(err) || IstUebergehbareSperre(err) {
			t.Errorf("lernmittel=%v: Fehler = %v, erwartet ErrGesperrt ohne Merkmal", lernmittel, err)
		}
	}
}

// Offene Forderung und Überfällig-Automatik sind Hinweise: ohne override_block gesperrt, mit
// ihm durch — und in sperrLage.uebergangen fürs Protokoll. Die Theke entscheidet am Merkmal,
// nicht am Wortlaut der Meldung; sonst bekäme die Sperre wegen eines Schadens keinen Dialog.
func TestAusleihSperren_HinweiseSindUebergehbar(t *testing.T) {
	forderung := func(mock pgxmock.PgxPoolIface) {
		mock.ExpectQuery("SELECT COUNT\\(\\*\\), COUNT\\(\\*\\) FILTER \\(WHERE bescheid_id IS NULL\\), COALESCE\\(SUM\\(betrag\\), 0\\) FROM schadensfaelle").
			WithArgs("s1").WillReturnRows(pgxmock.NewRows([]string{"count", "ohne_bescheid", "summe"}).AddRow(1, 1, "12.00"))
	}
	ueberfaellig := func(mock pgxmock.PgxPoolIface) { erwarteEinstellungenUndUeberfaellige(mock, 2) }

	t.Run("offene Forderung ohne override_block", func(t *testing.T) {
		_, err := pruefeMitAttrappe(t, schueler(nil), false, false, forderung)
		if !errors.Is(err, ErrGesperrt) || !IstUebergehbareSperre(err) {
			t.Errorf("pruefeMitAttrappe(…) = %v, erwartet übergehbare Sperre", err)
		}
	})
	t.Run("überfällig ohne override_block", func(t *testing.T) {
		_, err := pruefeMitAttrappe(t, schueler(nil), false, false, ueberfaellig)
		if !errors.Is(err, ErrGesperrt) || !IstUebergehbareSperre(err) {
			t.Errorf("pruefeMitAttrappe(…) = %v, erwartet übergehbare Sperre", err)
		}
	})
	t.Run("beide übergangen", func(t *testing.T) {
		lage, err := pruefeMitAttrappe(t, schueler(nil), false, true, func(mock pgxmock.PgxPoolIface) {
			forderung(mock)
			mock.ExpectQuery("SELECT schluessel, wert FROM system_einstellungen").
				WillReturnRows(pgxmock.NewRows([]string{"schluessel", "wert"}).
					AddRow("max_overdue_items", strPtr("1")).AddRow("max_overdue_days", strPtr("14")))
			mock.ExpectQuery("SELECT COUNT").
				WithArgs("s1", 14).WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(3))
		})
		if err != nil {
			t.Fatalf("override_block soll beide Hinweise übergehen: %v", err)
		}
		if len(lage.uebergangen) != 2 || lage.einst == nil {
			t.Errorf("pruefeMitAttrappe(…) = übergangen %v, Einstellungen %v, erwartet zwei Einträge fürs Protokoll und die Einstellungen", lage.uebergangen, lage.einst)
		}
	})
	t.Run("ohne Hinweis: nichts übergangen", func(t *testing.T) {
		lage, err := pruefeMitAttrappe(t, schueler(nil), false, true, func(mock pgxmock.PgxPoolIface) {
			erwarteEinstellungenUndUeberfaellige(mock, 0)
		})
		if err != nil || len(lage.uebergangen) != 0 {
			t.Errorf("pruefeMitAttrappe(…) = Fehler %v, übergangen %v, erwartet die freie Ausleihe ohne Protokolleintrag", err, lage.uebergangen)
		}
	})
}

// Die Grenze „gesperrt ab n überfälligen Medien" schließt n ein. Die Attrappe stellt n auf 1.
func TestAusleihSperren_GrenzeDerUeberfaelligen(t *testing.T) {
	_, err := pruefeMitAttrappe(t, schueler(nil), false, false, func(mock pgxmock.PgxPoolIface) {
		erwarteEinstellungenUndUeberfaellige(mock, 1)
	})
	if !IstUebergehbareSperre(err) {
		t.Errorf("genau so viele überfällige wie die Grenze: %v, erwartet die Sperre", err)
	}
}

// Das Protokoll schreibt je übergangenen Hinweis einen Eintrag — und keinen, wenn nichts
// übergangen wurde.
func TestAusleihSperren_ProtokollJeHinweis(t *testing.T) {
	audit := &protokollAttrappe{}
	protokolliereUebergangen(context.Background(), audit, "staff1", "s1", nil)
	if audit.adminAktionen != 0 {
		t.Fatalf("ohne Übergehen %d Einträge", audit.adminAktionen)
	}
	protokolliereUebergangen(context.Background(), audit, "staff1", "s1", []string{"a", "b"})
	if audit.adminAktionen != 2 {
		t.Errorf("audit.adminAktionen = %d, erwartet 2 Einträge", audit.adminAktionen)
	}
}

// Gegenprobe zum Merkmal: Ein defektes Gerät ist keine Sperre am Leser und kein Hinweis —
// die Theke meldet es nur.
func TestAusleihSperren_GesperrtesGeraetOhneMerkmal(t *testing.T) {
	err := pruefeGeraetAusleihbar(repository.Geraet{IstAusleihbar: false})
	if !errors.Is(err, ErrGesperrt) || IstUebergehbareSperre(err) || IstSperreAmLeser(err) {
		t.Errorf("Geräte-Sperre = %v, erwartet ErrGesperrt ohne Merkmal", err)
	}
}

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v6"
)

// erwarteEinstellungen bedient die system_einstellungen-Abfrage aus ladeEinstellungen.
func erwarteEinstellungen(mock pgxmock.PgxPoolIface, maxAusleihen string) {
	mock.ExpectQuery("SELECT schluessel, wert FROM system_einstellungen").
		WillReturnRows(pgxmock.NewRows([]string{"schluessel", "wert"}).
			AddRow("max_ausleihen_schueler", strPtr(maxAusleihen)))
}

func schuelerVorgang(id string) *ausleihVorgang {
	return &ausleihVorgang{leserID: id, leser: &repository.Leser{ID: id, Art: "schueler"}}
}

// lehrkraftVorgang ist der Gegenpart: ein Leser, der kein Schüler ist. Die Schülerregeln
// (Limit, Vormerkung, Zählung) hängen an der Art des Lesers.
func lehrkraftVorgang(id string) *ausleihVorgang {
	return &ausleihVorgang{leserID: id, leser: &repository.Leser{ID: id, Art: "lehrkraft"}}
}

func buchMitTitel(titel string) *repository.Exemplar {
	return &repository.Exemplar{Titel: titel, Medientyp: "Buch", IstAusleihbar: true}
}

// lernmittel bildet ein Schulbuch ab: Es zählt allein das Feld IstLernmittel, Titel und
// Signatur sind freier Text.
func lernmittel(titel string) *repository.Exemplar {
	return &repository.Exemplar{Titel: titel, IstLernmittel: true, Medientyp: "Buch", IstAusleihbar: true}
}

// --- Ausleihlimit (max_ausleihen_schueler) ---

func TestPruefeAusleihlimit_ErreichtesLimitBlockiert(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	erwarteEinstellungen(mock, "5")

	err := svc.pruefeSchuelerAusleihlimit(context.Background(), schuelerVorgang("s1"), buchMitTitel("Der Hobbit"), 5, true)

	if !errors.Is(err, ErrGesperrt) {
		t.Errorf("erreichtes Limit (5 von 5) soll ErrGesperrt liefern, bekam: %v", err)
	}
}

func TestPruefeAusleihlimit_UnterLimitErlaubt(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	erwarteEinstellungen(mock, "5")

	err := svc.pruefeSchuelerAusleihlimit(context.Background(), schuelerVorgang("s1"), buchMitTitel("Der Hobbit"), 4, true)

	if err != nil {
		t.Errorf("4 von 5 Ausleihen soll erlaubt sein, bekam: %v", err)
	}
}

func TestPruefeAusleihlimit_LMFBuchIstAusgenommen(t *testing.T) {
	// Lernmittelfreiheit-Bücher zählen nicht gegen das Limit — sonst könnte ein
	// Schüler mit vollem Klassensatz keine regulären Bücher mehr leihen.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	erwarteEinstellungen(mock, "5")

	err := svc.pruefeSchuelerAusleihlimit(context.Background(), schuelerVorgang("s1"), lernmittel("Mathematik 7"), 10, true)

	if err != nil {
		t.Errorf("LMF-Buch soll trotz überschrittenem Limit durchgehen, bekam: %v", err)
	}
}

func TestPruefeAusleihlimit_LMFNurInSignaturIstAusgenommen(t *testing.T) {
	// Von Hand über die Admin-Oberfläche angelegte Schulbücher tragen das LMF-Kennzeichen nur
	// in der Signatur, nicht im Titel; auch sie zählen nicht zum Ausleihlimit.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	erwarteEinstellungen(mock, "5")

	err := svc.pruefeSchuelerAusleihlimit(
		context.Background(), schuelerVorgang("s1"), lernmittel("Mathematik Neue Wege 9"), 10, true,
	)

	if err != nil {
		t.Errorf("LMF-Buch (Kennzeichen nur in Signatur) soll trotz überschrittenem Limit durchgehen, bekam: %v", err)
	}
}

func TestPruefeAusleihlimit_RueckgabeIstAusgenommen(t *testing.T) {
	// Bei einer Rückgabe entsteht keine Ausleihe — weder bei der eigenen noch bei der fremden
	// (das Buch eines Mitschülers, abgegeben während jemand an der Theke steht). Das Limit darf
	// keine davon blockieren, auch nicht das Limit des Kindes in der Sitzung.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()

	err := svc.pruefeSchuelerAusleihlimit(context.Background(), schuelerVorgang("s1"), buchMitTitel("Der Hobbit"), 10, false)

	if err != nil {
		t.Errorf("Rückgabe soll trotz Limit durchgehen, bekam: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("bei einer Rückgabe darf keine Einstellungs-Abfrage laufen: %v", err)
	}
}

func TestPruefeAusleihlimit_LehrkraftOhneLimit(t *testing.T) {
	// Für Lehrkräfte (Handapparat) gilt kein Limit — die Regel greift vor jeder Abfrage der
	// Einstellungen, daher erwartet pgxmock hier keine.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()

	lehrerCtx := lehrkraftVorgang("l1")
	err := svc.pruefeSchuelerAusleihlimit(context.Background(), lehrerCtx, buchMitTitel("Der Hobbit"), 99, true)

	if err != nil {
		t.Errorf("Lehrkraft soll kein Ausleihlimit haben, bekam: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("für Lehrkräfte darf keine Settings-Abfrage laufen: %v", err)
	}
}

// --- Race-Condition-Übersetzung (Unique-Index aus Migration 033) ---

func TestDeuteAnlegeFehler(t *testing.T) {
	// Der partielle Unique-Index verhindert zwei aktive Ausleihen desselben
	// Exemplars. Greifen zwei Terminals gleichzeitig zu, muss daraus ein sauberer
	// Konflikt werden (409) statt eines 500ers.
	uniqueViolation := &pgconn.PgError{Code: "23505"}
	fkViolation := &pgconn.PgError{Code: "23503"}
	generic := errors.New("connection reset")

	tests := []struct {
		name       string
		in         error
		wantConfl  bool
		wantSameAs error
	}{
		{"Unique-Verletzung wird Konflikt", uniqueViolation, true, nil},
		{"andere PG-Fehler bleiben unveraendert", fkViolation, false, fkViolation},
		{"generische Fehler bleiben unveraendert", generic, false, generic},
		{"nil bleibt nil", nil, false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := deuteAnlegeFehler(tt.in)

			if tt.wantConfl {
				if !errors.Is(got, ErrKonflikt) {
					t.Fatalf("erwartete ErrKonflikt, bekam: %v", got)
				}
				return
			}
			if got != tt.wantSameAs {
				t.Errorf("Fehler soll unveraendert durchgereicht werden = %v, erwartet %v", got, tt.wantSameAs)
			}
		})
	}
}

// --- Der Nicht-Schüler als Entleiher (Dauerleihe) ---

// Ein Leser, der kein Schüler ist, bekommt die Jahresfrist statt der Schuljahresfrist —
// auf das Tagesende der Schul-Zeitzone normalisiert wie jede andere Frist. Vor Migration
// 125 entschied das die Tabelle, aus der er kam; jetzt seine Art.
func TestLadeVorgang_NichtSchuelerBekommtJahresfrist(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, &repository.Leser{
		ID: "l1", Vorname: "Anna", Nachname: "Lehrerin", Art: "lehrkraft",
	})
	defer mock.Close()

	chkCtx, err := svc.ladeVorgang(context.Background(), buchMitTitel("Der Hobbit"), aktiverSchueler("l1"))

	if err != nil {
		t.Fatalf("eine aktive Lehrkraft soll aufgelöst werden, bekam: %v", err)
	}
	if chkCtx.istSchueler() || chkCtx.leserID != "l1" {
		t.Errorf("ladeVorgang(…) = Art %q, Leser %q, erwartet den Nicht-Schüler l1", chkCtx.leser.Art, chkCtx.leserID)
	}
	erwarteterTag := time.Now().In(schulzeit.Zone()).AddDate(1, 0, 0)
	if !istGleicherTag(chkCtx.frist, erwarteterTag) {
		t.Errorf("Leihfrist soll ~1 Jahr betragen, bekam %v (erwarteter Tag ~%v)", chkCtx.frist, erwarteterTag)
	}
	if h, m, sec := chkCtx.frist.In(schulzeit.Zone()).Clock(); h != 23 || m != 59 || sec != 59 {
		t.Errorf("Frist soll auf das Tagesende (23:59:59) fallen, bekam %02d:%02d:%02d", h, m, sec)
	}
	// Die Frist eines Nicht-Schülers steht fest: Es darf keine Settings-Abfrage laufen.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("für einen Nicht-Schüler darf keine Frist-Abfrage laufen: %v", err)
	}
}

// Eine Kennung ohne Leserzeile ist ein Bedienfehler (404), kein Serverfehler.
func TestLadeVorgang_UnbekannterLeser(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()

	_, err := svc.ladeVorgang(context.Background(), buchMitTitel("Der Hobbit"), aktiverSchueler("l9"))

	if !errors.Is(err, ErrNichtGefunden) {
		t.Errorf("unbekannter Leser soll ErrNichtGefunden liefern, bekam: %v", err)
	}
}

// Ein Datenbank-Aussetzer ist kein „nicht gefunden": Als ErrNichtGefunden (404) meldete die
// Theke einen Verbindungsabbruch als Bedienfehler. Für den Betrieb ohne Netz muss der Aussetzer
// als solcher durchkommen.
func TestLadeVorgang_DatenbankfehlerBleibtFehler(t *testing.T) {
	stoerung := errors.New("connection reset by peer")
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	svc.leserAbfragen = &leserAttrappe{err: stoerung}

	_, err := svc.ladeVorgang(context.Background(), buchMitTitel("Der Hobbit"), aktiverSchueler("l1"))

	if errors.Is(err, ErrNichtGefunden) {
		t.Fatalf("Datenbankfehler wurde als ErrNichtGefunden (404) gemeldet: %v", err)
	}
	if !errors.Is(err, stoerung) {
		t.Errorf("der Datenbankfehler soll unverändert durchkommen, bekam: %v", err)
	}
}

// --- Aktive Ausleihen zählen (Basis fürs Limit) ---

func TestZaehleAktiveAusleihen_NichtSchuelerZaehltNull(t *testing.T) {
	// Für Lehrkräfte gilt kein Limit: Ihre Zeile wird gesperrt, gezählt wird nicht.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)
	mock.ExpectQuery("FROM leser WHERE id = \\$1 FOR UPDATE").WithArgs("l1").
		WillReturnRows(pgxmock.NewRows([]string{"art", "geloescht", "anonymisiert", "gesperrt", "von_hand", "grund"}).AddRow("lehrkraft", false, false, false, false, ""))

	count, err := svc.zaehleAktiveSchuelerAusleihen(context.Background(), tx,
		lehrkraftVorgang("l1"))

	if err != nil || count != 0 {
		t.Errorf("Nicht-Schüler soll 0 ohne Fehler liefern, bekam %d / %v", count, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("für Lehrkräfte darf keine Zähl-Abfrage laufen: %v", err)
	}
}

func TestZaehleAktiveAusleihen_SchuelerWirdGesperrtUndGezaehlt(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)

	// Row-Level-Lock gegen parallele Scans, dann Zählung ohne LMF-Titel.
	mock.ExpectQuery("FROM leser WHERE id = \\$1 FOR UPDATE").WithArgs("s1").
		WillReturnRows(pgxmock.NewRows([]string{"art", "geloescht", "anonymisiert", "gesperrt", "von_hand", "grund"}).AddRow("schueler", false, false, false, false, ""))
	mock.ExpectQuery("SELECT COUNT").WithArgs("s1").
		WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(3))

	count, err := svc.zaehleAktiveSchuelerAusleihen(context.Background(), tx, schuelerVorgang("s1"))

	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if count != 3 {
		t.Errorf("erwartete 3 aktive Ausleihen, bekam %d", count)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Lock + Zählung müssen laufen: %v", err)
	}
}

// --- Vormerkungs-Konflikt (abholbereit reserviertes Exemplar) ---

// beginneTx startet eine gemockte Transaktion für die Konflikt-Prüfung.
func beginneTx(t *testing.T, mock pgxmock.PgxPoolIface) pgx.Tx {
	t.Helper()
	mock.ExpectBegin()
	tx, err := mock.Begin(context.Background())
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	return tx
}

const vormerkungAbfrage = "SELECT v.schueler_id, s.vorname, s.nachname"

func TestVormerkungKonflikt_FremdeReservierungBlockiert(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)

	mock.ExpectQuery(vormerkungAbfrage).WithArgs("copy1").
		WillReturnRows(pgxmock.NewRows([]string{"schueler_id", "vorname", "nachname", "klasse"}).
			AddRow("s2", "Erika", "Musterfrau", "7a"))

	err := svc.pruefeVormerkungKonflikt(context.Background(), tx, "copy1", schuelerVorgang("s1"), true)

	if !errors.Is(err, ErrKonflikt) {
		t.Errorf("für s2 reserviertes Exemplar darf nicht an s1 gehen, bekam: %v", err)
	}
}

func TestVormerkungKonflikt_EigeneReservierungErlaubt(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)

	mock.ExpectQuery(vormerkungAbfrage).WithArgs("copy1").
		WillReturnRows(pgxmock.NewRows([]string{"schueler_id", "vorname", "nachname", "klasse"}).
			AddRow("s1", "Max", "Mustermann", "7a"))

	err := svc.pruefeVormerkungKonflikt(context.Background(), tx, "copy1", schuelerVorgang("s1"), true)

	if err != nil {
		t.Errorf("eigene Reservierung soll abholbar sein, bekam: %v", err)
	}
}

func TestVormerkungKonflikt_OhneReservierungErlaubt(t *testing.T) {
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)

	mock.ExpectQuery(vormerkungAbfrage).WithArgs("copy1").WillReturnError(pgx.ErrNoRows)

	err := svc.pruefeVormerkungKonflikt(context.Background(), tx, "copy1", schuelerVorgang("s1"), true)

	if err != nil {
		t.Errorf("ohne Reservierung soll die Ausleihe durchgehen, bekam: %v", err)
	}
}

func TestVormerkungKonflikt_BeiRueckgabeKeinePruefung(t *testing.T) {
	// Eine Rückgabe darf nie an einer Reservierung scheitern — es wird bewusst
	// gar keine Abfrage erwartet. Das gilt für die eigene wie für die fremde: Beide
	// nehmen nur zurück, die Vormerkung bedient danach bedieneVormerkung.
	svc, _, mock := newVorgangDienst(t, nil)
	defer mock.Close()
	tx := beginneTx(t, mock)

	err := svc.pruefeVormerkungKonflikt(context.Background(), tx, "copy1", schuelerVorgang("s1"), false)

	if err != nil {
		t.Errorf("Rückgabe soll nicht geprüft werden, bekam: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("bei Rückgabe darf keine Vormerkungs-Abfrage laufen: %v", err)
	}
}

// --- Eigene Rückgabe vs. Fremdrückgabe ---

func TestIstEigeneRueckgabe(t *testing.T) {
	tests := []struct {
		name     string
		chkCtx   *ausleihVorgang
		loan     *repository.Ausleihe
		expected bool
	}{
		{"keine aktive Ausleihe", schuelerVorgang("s1"), nil, false},
		{
			"Schüler scannt eigenes Buch",
			schuelerVorgang("s1"),
			&repository.Ausleihe{SchuelerID: strPtr("s1")},
			true,
		},
		{
			"Schüler scannt fremdes Buch",
			schuelerVorgang("s1"),
			&repository.Ausleihe{SchuelerID: strPtr("s2")},
			false,
		},
		{
			"Lehrkraft scannt eigenes Buch",
			lehrkraftVorgang("l1"),
			&repository.Ausleihe{SchuelerID: strPtr("l1")},
			true,
		},
		{
			"Lehrkraft scannt fremdes Buch",
			lehrkraftVorgang("l1"),
			&repository.Ausleihe{SchuelerID: strPtr("l2")},
			false,
		},
		{
			"Schüler scannt Buch einer Lehrkraft",
			schuelerVorgang("s1"),
			&repository.Ausleihe{SchuelerID: strPtr("l1")},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := istEigeneRueckgabe(tt.chkCtx, tt.loan); got != tt.expected {
				t.Errorf("istEigeneRueckgabe() = %v; erwartet %v", got, tt.expected)
			}
		})
	}
}

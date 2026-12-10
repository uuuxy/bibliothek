package leser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/db"
	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// meldungSchuelerDuplikat nennt die Regel, an der die Anlage scheitert — auch die
// Schreibweise, denn genau die ist der Fall, den man vor sich hat, wenn man den Namen
// in der Liste nicht findet.
const meldungSchuelerDuplikat = "Achtung: Ein Schüler mit diesem Namen und Geburtsdatum existiert bereits im System. Eine andere Schreibweise wie Mueller statt Müller oder eine andere Groß- und Kleinschreibung zählt dabei als gleich."

// leserAnlegenAnfrage ist ein neuer Leser, gleich welcher Art. „Neuen Leser anlegen" fragt
// zuerst nach der Art; Klasse und Geburtsdatum sind deshalb nicht am Feld als Pflicht
// markiert, sondern in der Tür an die Art gepaart (pruefeLeserAngaben), so wie es die
// Datenbank tut (chk_leser_schueler_pflichtfelder). Zwei Pflichten, die für alle gelten,
// wären hier dasselbe wie gar keine: Ein Kollege hat keine Klasse.
type leserAnlegenAnfrage struct {
	Vorname  string `json:"vorname" validate:"required"`
	Nachname string `json:"nachname" validate:"required"`
	// Art: eine aus internal/pkg/leserart. Leer heißt „schueler", die Vorgabe der Spalte; ein
	// Aufrufer, der die Art nicht kennt, legt so weiter Schüler an.
	Art string `json:"art"`
	// Email ist die Schuladresse und Pflicht, wo ein Zugang zu „Mein Portal" dazugehört:
	// Lehrkraft, LiV, Sekretariat, U-plus (leserart.HatKonto). Bei einem Schüler, einem
	// Praktikum und einem Fachbereich bleibt sie leer; sie bekommen kein Konto.
	//
	// Sie ist nicht Kontaktangabe, sondern Schlüssel: An ihr erkennt die Anmeldung eine
	// Person (IMAP), und über sie greift `benutzer_email_unique`. Genau das verhindert den
	// Doppeleintrag, um den es hier geht — meldet sich die Lehrkraft später über „Mein
	// Portal" selbst an, findet die Selbstanmeldung ihr Konto und legt keine zweite
	// Leserzeile an.
	Email string `json:"email"`
	// LDAPKennung ist der Name, mit dem sich die Person über den Verzeichnisdienst anmeldet, etwa
	// ihr Kürzel; mit ihr entsteht das Konto als LDAP-Konto (ARCHITEKTUR A30). Nur wo ein Zugang
	// dazugehört, wie die Schul-E-Mail; leer meldet sich das Konto am Mailserver an.
	LDAPKennung string `json:"ldap_kennung"`
	Klasse      string `json:"klasse"`
	BarcodeID   string `json:"barcode_id"`
	// Geburtsdatum (JJJJ-MM-TT) ist Pflicht für einen Schüler, geprüft in der Tür mit
	// eigener Meldung, weil der Grund erklärt werden muss (LUSD-Wiedererkennung), siehe
	// meldungGeburtsdatumPflicht.
	Geburtsdatum *string `json:"geburtsdatum"`
	// Anschrift, Elternkontakt, Telefon und Bemerkung: dieselben Felder wie beim Ändern
	// (leserAendernAnfrage), geschrieben über denselben Weg (repository.AendereLeser) in der
	// Transaktion der Anlage. So steht die Adresse gleich beim Anlegen da, und wer Leser nur
	// anlegen, aber nicht bearbeiten darf, braucht dafür keine zweite Anfrage. Anschrift und
	// Eltern-E-Mail gehören dem Schüler (pruefeLeserAngaben).
	Strasse     *string `json:"strasse"`
	Hausnummer  *string `json:"hausnummer"`
	Plz         *string `json:"plz"`
	Ort         *string `json:"ort"`
	ElternEmail *string `json:"eltern_email"`
	Telefon     *string `json:"telefon"`
	Bemerkung   *string `json:"bemerkung"`
}

// anschriftFeld nennt das erste mitgeschickte Feld der Anschrift oder des Elternkontakts, leer,
// wenn keines kam. Es zählt wie beim Ändern jedes genannte Feld, auch ein leeres.
func (req *leserAnlegenAnfrage) anschriftFeld() string {
	for _, f := range []struct {
		name string
		wert *string
	}{
		{"strasse", req.Strasse}, {"hausnummer", req.Hausnummer}, {"plz", req.Plz},
		{"ort", req.Ort}, {"eltern_email", req.ElternEmail},
	} {
		if f.wert != nil {
			return f.name
		}
	}
	return ""
}

// kontaktAenderung sind die Kontaktfelder der Anfrage als Änderung der neuen Leserzeile, nil,
// wenn keines kam.
func (req *leserAnlegenAnfrage) kontaktAenderung() *repository.LeserAenderung {
	if req.anschriftFeld() == "" && req.Telefon == nil && req.Bemerkung == nil {
		return nil
	}
	return &repository.LeserAenderung{
		Strasse: req.Strasse, Hausnummer: req.Hausnummer, Plz: req.Plz, Ort: req.Ort,
		ElternEmail: req.ElternEmail, Telefon: req.Telefon, Bemerkung: req.Bemerkung,
	}
}

// meldungLeserNamensdublette warnt vor dem häufigsten Fall: Der Kollege hat sich längst
// selbst angemeldet und steht deshalb schon in der Leserdatei. Ein zweiter Eintrag teilt
// seine Ausleihen auf zwei Akten, ohne dass es jemand merkt — und anders als bei einem
// Schüler gibt es kein Geburtsdatum, an dem die Doppelprüfung greifen könnte.
const meldungLeserNamensdublette = "Achtung: Unter diesem Namen steht bereits ein Leser in der Leserdatei. Hat sich die Person über Mein Portal schon selbst angemeldet? Ein zweiter Eintrag teilt ihre Ausleihen auf zwei Akten."

// LeserAnlegen legt einen Leser an, mit Konto, wo seine Art eines hat.
func (t *Tueren) LeserAnlegen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req leserAnlegenAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return
		}

		req.Vorname = strings.TrimSpace(req.Vorname)
		req.Nachname = strings.TrimSpace(req.Nachname)
		req.Klasse = strings.TrimSpace(req.Klasse)
		req.BarcodeID = strings.TrimSpace(req.BarcodeID)
		req.LDAPKennung = strings.TrimSpace(req.LDAPKennung)
		req.Art = strings.TrimSpace(req.Art)
		if req.Art == "" {
			req.Art = leserart.Schueler
		}

		ctx := r.Context()
		if !t.pruefeAnlageAngaben(ctx, w, &req) {
			return
		}

		// Geburtsdatum ist Pflicht für einen Schüler — nicht als Stammdatum, sondern als
		// Schlüssel: Der LUSD-Export der Schule hat keine Schüler-ID; der Import erkennt
		// einen von Hand angelegten Schüler ausschließlich über Name + Geburtsdatum wieder
		// (Adoption bzw. Namensmodus). Ohne Datum entsteht beim nächsten Import zwangsläufig
		// ein Duplikat.
		//
		// Ein Kollege kommt nie aus der LUSD. Von ihm ein Geburtsdatum zu verlangen, wäre
		// eine Angabe ohne Zweck — und damit eine, die nicht erhoben gehört.
		if leserart.IstSchueler(req.Art) && (req.Geburtsdatum == nil || strings.TrimSpace(*req.Geburtsdatum) == "") {
			apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "geburtsdatum", meldungGeburtsdatumPflicht, nil)
			return
		}
		geburtsdatum, ok := leseAnlageGeburtsdatum(w, req.Geburtsdatum)
		if !ok {
			return
		}

		// Freischalten ist eine Entscheidung, kein technischer Schritt: Angemeldet wird über
		// IMAP, ein Passwort gibt es bei uns nicht. Wer ein Konto freischalten darf, sagt
		// `manage_users` — und nur wer das Recht hat, legt hier ein aktives Konto an.
		//
		// Das Konto entsteht in beiden Fällen. Es muss auch entstehen: Seine eindeutige
		// E-Mail-Adresse ist das, was den zweiten Eintrag bei der Selbstanmeldung
		// verhindert. Ob es aktiv ist, ändert daran nichts — wer nicht freischalten darf,
		// erzeugt eine Zugangsanfrage, wie sie die Selbstanmeldung auch erzeugt.
		leserID, barcodeID, ok := t.legeLeserAn(ctx, w, req, geburtsdatum, t.HatRecht(r, "manage_users"))
		if !ok {
			return
		}

		tuer.AntworteJSON(w, http.StatusCreated, map[string]any{
			"status":     "success",
			"id":         leserID,
			"barcode_id": barcodeID,
		})
	}
}

// pruefeAnlageAngaben prüft die Angaben an der Art und eine LDAP-Kennung so wie Benutzer & Rechte:
// Eine Kennung, die ein anderes Konto als Kennung oder E-Mail trägt, öffnete zwei Konten.
// false: die Fehlerantwort wurde bereits geschrieben.
func (t *Tueren) pruefeAnlageAngaben(ctx context.Context, w http.ResponseWriter, req *leserAnlegenAnfrage) bool {
	if feld, err := pruefeLeserAngaben(req); err != nil {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, feld, "", err)
		return false
	}
	return req.LDAPKennung == "" ||
		tuer.PruefeLDAPKennungFrei(ctx, w, repository.NewKontoAbfragen(t.DB.Pool), req.LDAPKennung, "")
}

// legeLeserAn wickelt die Neuanlage in einer Transaktion ab (Duplikatsprüfung,
// Barcode-Auflösung/-Erzeugung, Einfügen, Commit) und liefert die neue Schüler- und
// Barcode-ID. ok=false: die Fehlerantwort wurde bereits geschrieben.
func (t *Tueren) legeLeserAn(ctx context.Context, w http.ResponseWriter, req leserAnlegenAnfrage, geburtsdatum *time.Time, darfFreischalten bool) (leserID, barcodeID string, ok bool) {
	tx, err := t.DB.Pool.Begin(ctx)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return "", "", false
	}
	defer db.Verwerfe(ctx, tx)

	// 1. Doppelprüfung, bevor irgendetwas geschrieben wird.
	if !antworteAufLeserDublette(ctx, tx, w, req, geburtsdatum) {
		return "", "", false
	}

	// 2. Die Ausweisnummer: die gewünschte oder eine neue aus dem Generator.
	barcodeID, ok = bestimmeNeueBarcodeID(ctx, tx, w, req.BarcodeID)
	if !ok {
		return "", "", false
	}

	// 3. Die Leserzeile anlegen.
	//
	// Geschrieben wird die Tabelle `leser` und nicht die Sicht `schueler`: Durch die Sicht
	// könnte ein Kollege gar nicht entstehen (WITH CHECK OPTION). Die Schüler-Pflichten
	// hält weiter die Datenbank — chk_leser_schueler_pflichtfelder prüft die Paarung von
	// Art und Klasse/Abgangsjahr/Ausweis, nicht die einzelnen Werte.
	//
	// Klasse und Abgangsjahr sind bei einem Kollegen NULL, nicht '': Ein leerer String wäre
	// eine Klasse namens „nichts", und die Klassenlisten fragen auf NULL.
	var klasse *string
	var abgaengerJahr *int
	if leserart.IstSchueler(req.Art) {
		jahr := repository.AbgaengerJahr(req.Klasse)
		klasse, abgaengerJahr = &req.Klasse, &jahr
	}
	leserID, err = repository.LegeLeserAn(ctx, tx, repository.LeserNeu{
		Barcode:       barcodeID,
		Vorname:       req.Vorname,
		Nachname:      req.Nachname,
		Klasse:        klasse,
		Geburtsdatum:  geburtsdatum,
		AbgaengerJahr: abgaengerJahr,
		Art:           req.Art,
	})
	if err != nil {
		antworteAufAnlegeFehler(w, err, barcodeID)
		return "", "", false
	}
	if k := req.kontaktAenderung(); k != nil {
		if _, err := repository.AendereLeser(ctx, tx, leserID, *k); err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("kontaktdaten des neuen lesers: %w", err))
			return "", "", false
		}
	}

	// 4. Das Konto einer Lehrkraft — in derselben Transaktion. Praktikum und Fachbereich
	// bekommen keines (leserart.HatKonto), ein Schüler ohnehin nicht.
	//
	// `leser_id` wird ausdrücklich mitgegeben, damit der Wächter trg_benutzer_hat_leserzeile
	// nicht anspringt: Er legt zu jedem Konto ohne Leserzeile eine frische an, und das wäre
	// hier die zweite — genau der Doppeleintrag, den diese Änderung abschafft.
	var kontoID string
	if leserart.HatKonto(req.Art) {
		// Das Konto entsteht in derselben Transaktion wie die Leserzeile — scheitert es,
		// darf auch die Zeile nicht stehen bleiben (die belegte Adresse ist der häufige
		// Fall und heißt: Die Person steht schon da).
		params := repository.KollegiumskontoNeu{
			Vorname:     req.Vorname,
			Nachname:    req.Nachname,
			Email:       req.Email,
			LeserID:     leserID,
			Aktiv:       darfFreischalten,
			LDAPKennung: req.LDAPKennung,
		}
		if kontoID, err = repository.LegeKollegiumskontoAn(ctx, tx, params); err != nil {
			antworteAufKontoFehler(w, err, strings.ToLower(strings.TrimSpace(req.Email)))
			return "", "", false
		}
	}

	if err := tx.Commit(ctx); err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return "", "", false
	}
	// Dieselbe Spur wie über Benutzer & Rechte: Auch ein Konto, das über die Leserdatei
	// entsteht, hinterlässt einen Eintrag im Protokoll.
	if kontoID != "" {
		verfahren := repository.AnmeldeverfahrenIMAP
		if req.LDAPKennung != "" {
			verfahren = repository.AnmeldeverfahrenLDAP
		}
		t.ProtokolliereKontoAnlage(ctx, tuer.KontoAnlage{
			KontoID: kontoID, Email: strings.ToLower(strings.TrimSpace(req.Email)), Rolle: "kollegium",
			Vorname: req.Vorname, Nachname: req.Nachname, Anmeldeverfahren: verfahren, LDAPKennung: req.LDAPKennung,
		})
	}
	return leserID, barcodeID, true
}

// antworteAufLeserDublette lehnt einen Leser ab, den es schon gibt: einen Schüler über Name
// und Geburtsdatum (dieselbe Regel wie der LUSD-Schlüssel), einen Kollegen über den Namen
// allein. Er hat kein Geburtsdatum, und der häufigste Fall ist der Kollege, der sich über
// „Mein Portal" längst selbst angemeldet hat. false heißt: Die Antwort ist geschrieben.
func antworteAufLeserDublette(ctx context.Context, tx pgx.Tx, w http.ResponseWriter, req leserAnlegenAnfrage, geburtsdatum *time.Time) bool {
	if leserart.IstSchueler(req.Art) {
		istDublette, err := repository.IstSchuelerDubletteVorhanden(ctx, tx, req.Vorname, req.Nachname, geburtsdatum)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return false
		}
		if istDublette {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungSchuelerDuplikat, nil)
			return false
		}
		return true
	}
	belegt, err := repository.IstLeserNamensdubletteVorhanden(ctx, tx, req.Vorname, req.Nachname)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return false
	}
	if belegt {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungLeserNamensdublette, nil)
		return false
	}
	return true
}

// antworteAufAnlegeFehler ordnet den Fehler beim Anlegen der Leserzeile ein. Die
// Indizes sind die letzte Instanz bei zwei Arbeitsplätzen gleichzeitig; ihre Verletzung ist
// ein Bedienfall mit Erklärung, kein 500.
func antworteAufAnlegeFehler(w http.ResponseWriter, err error, barcodeID string) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "unique_schueler_name_gebdatum" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungSchuelerDuplikat, err)
		return
	}
	if repository.IstAusweisKollision(err) {
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "barcode_id", fmt.Sprintf("Die Ausweisnummer %s trägt bereits eine andere Person", barcodeID), nil)
		return
	}
	if repository.IstNummerBuchOderAusweisKollision(err) {
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "barcode_id", fmt.Sprintf("Die Nummer %s ist der Barcode eines Buchs und kann kein Ausweis sein", barcodeID), nil)
		return
	}
	apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
}

// leseAnlageGeburtsdatum liest das Geburtsdatum (JJJJ-MM-TT) aus der Anfrage. Der nil- und
// Leer-Zweig ist wegen der Pflicht (meldungGeburtsdatumPflicht) nur Absicherung.
// ok=false bedeutet: die Fehlerantwort wurde bereits geschrieben.
func leseAnlageGeburtsdatum(w http.ResponseWriter, roh *string) (*time.Time, bool) {
	if roh == nil || *roh == "" {
		return nil, true
	}
	t, err := time.Parse(tuer.DatumsformatISO, *roh)
	if err != nil {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "geburtsdatum", "Das Geburtsdatum muss die Form JJJJ-MM-TT haben", nil)
		return nil, false
	}
	return &t, true
}

// bestimmeNeueBarcodeID liefert die zu verwendende Barcode-ID: entweder die von der Oberfläche
// gewünschte (nach Eindeutigkeitsprüfung) oder eine neu generierte S-Nummer aus der
// zentralen Sequenz. ok=false bedeutet: die Fehlerantwort wurde bereits geschrieben.
func bestimmeNeueBarcodeID(ctx context.Context, tx pgx.Tx, w http.ResponseWriter, gewuenscht string) (string, bool) {
	if gewuenscht == "" {
		// Die Nummer zieht der Generator der Datenbank.
		nummernAbfragen := repository.NewAusweisnummernAbfragen(tx)
		// `leser`, nicht die Sicht `schueler`: Die Sicht zeigt nur Schüler, und die
		// höchste Nummer kann seit Migration 125 an einem Kollegen hängen. Über die Sicht
		// gerechnet gäbe der Generator sie ein zweites Mal aus — und der eindeutige Index
		// quittierte das als 500 statt mit einer Auskunft. Ein Nummernkreis, zwei
		// Generatoren: genau der Fehler aus Migration 068, nur eine Tabelle weiter.
		startNummer, err := nummernAbfragen.ZieheNaechste(ctx)
		if err != nil {
			db.Verwerfe(ctx, tx)
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return "", false
		}
		return repository.AusweisNummer(startNummer), true
	}

	// Die Ausweisnummer gehört genau einer Person — Schüler wie Kollegium. Gefragt wird die
	// Tabelle `leser` und nicht die Sicht `schueler`: Sonst sähe die Prüfung einen Kollegen
	// nicht, ließe die Nummer durch, und der eindeutige Index quittierte es als 500 statt
	// mit einer Auskunft an die Bibliothek (Migration 125).
	//
	// Gelöschte Leser geben ihre Nummer frei — dieselbe Bedingung wie
	// uniq_schueler_barcode_active, sonst wiese die Prüfung eine Nummer ab, die die
	// Datenbank vergeben würde.
	vorhanden, err := repository.IstAusweisnummerVergeben(ctx, tx, gewuenscht)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return "", false
	}
	if vorhanden {
		// Derselbe Status und Satz wie bei der Kollision im selben Augenblick (IstAusweisKollision).
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "barcode_id", fmt.Sprintf("Die Ausweisnummer %s trägt bereits eine andere Person", gewuenscht), nil)
		return "", false
	}
	return gewuenscht, true
}

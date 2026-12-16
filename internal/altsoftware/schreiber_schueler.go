package altsoftware

import (
	"context"
	"fmt"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/jackc/pgx/v5"
)

// Der DSGVO-Rahmen dieses Imports, bewusst eng gefasst:
//
// Übernommen werden Name, Klasse, Ausweisnummer, Geburtsdatum und Anschrift. Das Geburtsdatum ist
// nicht Beiwerk, sondern der Schlüssel gegen Doppelanlage: unique_schueler_name_gebdatum
// greift nur, wenn es gesetzt ist — ohne es legt der spätere LUSD-Import dieselben
// Schüler ein zweites Mal an.
//
// Die Anschrift steht auf Mahnung und Rechnung. Bis zum ersten LUSD-Import ist die bisherige Bibliothekssoftware ihre einzige
// Quelle, für Ehemalige bleibt sie es. Die bisherige Bibliothekssoftware führt Straße und Hausnummer in einem Feld; sie
// kommen so in die Straße, wie aus dem Bericht All_Inklusiv der LUSD, der sie später ersetzt.
// Das Kollegium führt keine (chk_leser_anschrift_nur_schueler); was die bisherige Bibliothekssoftware davon führt, steht in den
// Altdaten der Person (altdaten.go).
//
// Das Telefon hat jeder Leser. Für die E-Mail des Schülers führt das Programm die der Eltern; wem die
// in der bisherigen Bibliothekssoftware gehört, steht dort nicht.
//
// ist_abgaenger fehlt mit Absicht: Ehemalig wird ein Leser nur über repository.SperreAbgaenger
// (schreibeSchueler).
const sqlSchuelerEinfuegen = `
	INSERT INTO schueler
		(barcode_id, vorname, nachname, klasse, geburtsdatum,
		 abgaenger_jahr, lusd_id, erstellt_am, strasse, plz, ort,
		 telefon, eltern_email, bemerkung)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	RETURNING id`

// sperre sperrt einen Schüler, den die bisherige Bibliothekssoftware sperrt, über die Tür der Akte
// (repository.SetzeSperreVonHand), im Savepoint der Person: Scheitert die Sperre, fehlt die
// Person, statt ungesperrt anzukommen. Kollegen sperrt das Programm nicht (Tür der Akte).
func (p *personenlauf) sperre(ctx context.Context, tx pgx.Tx, l Leser, neu Zielleser) error {
	if l.Sperrgrund == "" || !neu.IstSchueler {
		return nil
	}
	if _, err := repository.SetzeSperreVonHand(ctx, tx, neu.LeserID, true, l.Sperrgrund); err != nil {
		return fmt.Errorf("beim Sperren des Lesers %s: %w", l.ID, err)
	}
	return nil
}

func (p *personenlauf) schreibeSchueler(ctx context.Context, tx pgx.Tx, l Leser) (Zielleser, error) {
	jahr, rueckfall := p.abgangsjahr(l)
	// Das Kürzel der Gruppe aus der bisherigen Bibliothekssoftware („Ab") ist keine Klasse.
	klasse := l.Klasse
	if l.Art == ArtAbgegangen {
		klasse = repository.KlasseEhemalige
	}

	var geburtsdatum *time.Time
	if g, ok := geburtsdatumAus(l.Geburtsdatum, p.s.opt.Jetzt); ok {
		geburtsdatum = &g
	}

	// lusd_id trägt die Herkunft: Ohne eine wiedererkennbare Marke wäre nach dem Import nicht mehr
	// feststellbar, welche Zeilen aus der bisherigen Bibliothekssoftware stammen — die Wiederholungssperre in PruefeZielbestand
	// hängt daran.
	herkunft := "altsoftware:" + l.ID

	var id string
	err := tx.QueryRow(ctx, sqlSchuelerEinfuegen,
		p.ausweis(l), p.kuerze(l, "vorname", l.Vorname, uebernahme.MaxMedientyp),
		p.kuerze(l, "nachname", l.Nachname, uebernahme.MaxMedientyp),
		p.kuerze(l, "klasse", klasse, uebernahme.MaxKlasse),
		geburtsdatum, jahr, herkunft, p.s.opt.Jetzt,
		p.kuerzeNullbar(l, "strasse", l.Strasse, uebernahme.MaxFreitext),
		p.kuerzeNullbar(l, "plz", l.PLZ, uebernahme.MaxPLZ),
		p.kuerzeNullbar(l, "ort", l.Ort, uebernahme.MaxFreitext),
		p.telefon(l), p.elternMail(l), uebernahme.Nullbar(l.Bemerkung),
	).Scan(&id)
	if err != nil {
		return Zielleser{}, fmt.Errorf("beim Schüler %s: %w", l.ID, err)
	}
	// Ehemalig wird er auf demselben Weg wie beim Abgang im LUSD-Abgleich: gesperrt, an der Theke nur
	// Rückgabe, mit der Uhr der Karenz. Ohne die Sperre stünde er in der Akte als aktiv da.
	if l.Art == ArtAbgegangen {
		if err := repository.SperreAbgaenger(ctx, tx, id, repository.AbgaengerSperrgrund); err != nil {
			return Zielleser{}, fmt.Errorf("beim Ehemaligen %s: %w", l.ID, err)
		}
	}
	if rueckfall {
		p.s.prot.Warnung(l.ID, l.Lesernummer, fmt.Sprintf(
			"Klasse „%s“ nennt keinen Jahrgang, Abgangsjahr %d eingesetzt wie bei der Handanlage; "+
				"das richtige setzt der Abgang bei Versetzung oder LUSD-Import", l.Klasse, jahr))
	}
	return Zielleser{LeserID: id, IstSchueler: true}, nil
}

// abgangsjahr rechnet das Abgangsjahr aus der Klasse, wie das ganze Programm
// (repository.AbgaengerJahrAm).
//
// Für die Gruppe „Abgegangen" gilt das Jahr der Übernahme am Kalendertag der Schule, wie beim Abgang
// im LUSD-Abgleich; repository.SperreAbgaenger setzt es gleich nach dem Anlegen noch einmal. Ihre Klasse
// nennt keinen Jahrgang, eine Warnung wäre nur Lärm.
//
// Eine Klasse ohne Jahrgang („AUS" der Gruppe „Im Ausland") bekommt, was das Programm dafür überall
// einsetzt (repository.AbgangsjahrOhneKlasse), und rueckfall=true für die Warnung. Ausgelassen fehlten
// der Schüler und seine Ausleihen; ein Archivieren nach dem Abgangsjahr, das ein geschätztes Jahr
// gefährlich machte, gibt es nicht.
func (p *personenlauf) abgangsjahr(l Leser) (jahr int, rueckfall bool) {
	if l.Art == ArtAbgegangen {
		return p.s.opt.Jetzt.In(schulzeit.Zone()).Year(), false
	}
	_, _, ok := repository.AbschlussJahrgang(l.Klasse)
	return repository.AbgaengerJahrAm(l.Klasse, p.s.opt.Jetzt), !ok
}

// elternMail ist die E-Mail des Schülers; was keine Adresse ist, steht nur in seinen Altdaten.
func (p *personenlauf) elternMail(l Leser) *string {
	adresse := kleinOhneRand(l.EMail)
	if adresse == "" {
		return nil
	}
	if !istMailadresse(adresse) {
		p.s.prot.Warnung(l.ID, l.Lesernummer, "die E-Mail ist keine Adresse; sie steht bei den Altdaten der Person")
		return nil
	}
	return &adresse
}

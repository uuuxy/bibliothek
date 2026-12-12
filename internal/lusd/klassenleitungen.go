package lusd

import (
	"context"
	"fmt"
	"strings"

	"bibliothek/internal/adressabgleich"
	"bibliothek/internal/pkg/ordnung"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Die Klassenleitungen aus der Datei: Die LUSD nennt zu jeder Klasse den Namen der Lehrkraft, aber
// keine Adresse. Der Import sucht das Konto mit diesem Namen und trägt dessen Adresse ein; an sie
// gehen die Mahnlisten der Klasse.

// VorschauKlassenleitungen sind die Klassenleitungen aus der Datei, nach Klassen geordnet. Geaendert
// nennt die Klassen, die eine andere Adresse bekommen, als heute eingetragen ist, oder ihre erste;
// OhneKonto die, zu deren Lehrkraft kein Konto sicher passt.
type VorschauKlassenleitungen struct {
	Geaendert []VorschauKlassenleitung `json:"geaendert"`
	OhneKonto []VorschauKlassenleitung `json:"ohne_konto"`
}

// VorschauKlassenleitung ist die Lehrkraft einer Klasse, mit dem Namen ihres Kontos oder, ohne
// Konto, mit dem aus der Datei.
type VorschauKlassenleitung struct {
	Klasse   string `json:"klasse"`
	Vorname  string `json:"vorname"`
	Nachname string `json:"nachname"`
}

// genannteKlassenleitung ist die Lehrkraft, die die Datei zu einer Klasse nennt, mit ihrem Konto;
// ohne sicheren Treffer ist es nil.
type genannteKlassenleitung struct {
	klasse string
	name   adressabgleich.Name
	konto  *adressabgleich.Konto
}

// leseKlassenleitungen liest je Klasse die Lehrkraft aus der Datei („Nachname, Vorname“) und sucht
// ihr Konto. Die Spalte trägt in jeder Zeile der Klasse denselben Namen; der erste gefüllte gilt.
func leseKlassenleitungen(datei Datei, konten []adressabgleich.Konto, schulDomain string) []genannteKlassenleitung {
	var genannt []genannteKlassenleitung
	var namen []adressabgleich.Name
	gelesen := map[string]bool{}
	for _, z := range datei.Zeilen {
		schluessel := KlassenSchluessel(z.Klasse)
		if z.Klassenleitung == "" || gelesen[schluessel] {
			continue
		}
		gelesen[schluessel] = true
		nachname, vorname, _ := strings.Cut(z.Klassenleitung, ",")
		name := adressabgleich.Name{Nachname: strings.TrimSpace(nachname), Vorname: strings.TrimSpace(vorname)}
		genannt = append(genannt, genannteKlassenleitung{klasse: z.Klasse, name: name})
		namen = append(namen, name)
	}

	treffer := adressabgleich.FindeKonten(namen, konten, schulDomain)
	for i := range genannt {
		if konto, ok := treffer[genannt[i].name]; ok {
			genannt[i].konto = &konto
		}
	}
	ordnung.Sortiere(genannt, func(k genannteKlassenleitung) string { return k.klasse })
	return genannt
}

// ergaenzeKlassenleitungen nimmt in die Vorschau auf, was die Datei an den Klassenleitungen ändert;
// nennt sie keine, bleibt das Feld leer.
func ergaenzeKlassenleitungen(ctx context.Context, tx pgx.Tx, vorschau *Vorschau, genannt []genannteKlassenleitung) error {
	if len(genannt) == 0 {
		return nil
	}
	eingetragen, err := ladeKlassenleitungen(ctx, tx)
	if err != nil {
		return err
	}
	vorschau.Klassenleitungen = vergleicheKlassenleitungen(genannt, eingetragen)
	return nil
}

// vergleicheKlassenleitungen baut den Teil der Vorschau. eingetragen ist der Stand, bevor die
// Klassenleitungen zum neuen Schuljahr aufrücken: Sonst nennten Vorschau und Import verschiedene
// Klassen.
func vergleicheKlassenleitungen(genannt []genannteKlassenleitung, eingetragen map[string]string) *VorschauKlassenleitungen {
	vorschau := &VorschauKlassenleitungen{Geaendert: []VorschauKlassenleitung{}, OhneKonto: []VorschauKlassenleitung{}}
	for _, k := range genannt {
		switch {
		case k.konto == nil:
			vorschau.OhneKonto = append(vorschau.OhneKonto, VorschauKlassenleitung{Klasse: k.klasse, Vorname: k.name.Vorname, Nachname: k.name.Nachname})
		case !strings.EqualFold(eingetragen[KlassenSchluessel(k.klasse)], k.konto.Email):
			vorschau.Geaendert = append(vorschau.Geaendert, VorschauKlassenleitung{Klasse: k.klasse, Vorname: k.konto.Vorname, Nachname: k.konto.Nachname})
		}
	}
	return vorschau
}

// trageKlassenleitungenEin schreibt, was die Datei nennt, und liefert die Zahl der entfernten
// Zuordnungen. Was in der LUSD steht, ersetzt den Eintrag von Hand. Ohne Konto bleibt der Eintrag,
// den es gibt, außer er gehört sicher einer anderen Lehrkraft: Dann steht dort lieber keine, und die
// Selbstprüfung nennt die Klasse, statt dass die Mahnliste an die falsche geht.
func trageKlassenleitungenEin(ctx context.Context, tx pgx.Tx, genannt []genannteKlassenleitung, konten []adressabgleich.Konto) (entfernt int, err error) {
	eingetragen, err := ladeKlassenleitungen(ctx, tx)
	if err != nil {
		return 0, err
	}
	for _, k := range genannt {
		bisher := eingetragen[KlassenSchluessel(k.klasse)]
		switch {
		case k.konto != nil && !strings.EqualFold(bisher, k.konto.Email):
			if _, _, err := repository.SetzeKlassenleitung(ctx, tx, k.klasse, k.konto.Email); err != nil {
				return entfernt, fmt.Errorf("klassenleitung der %s eintragen: %w", k.klasse, err)
			}
		case k.konto == nil && gehoertAnderem(bisher, k.name, konten):
			if _, err := repository.LoescheKlassenleitung(ctx, tx, k.klasse); err != nil {
				return entfernt, fmt.Errorf("klassenleitung der %s entfernen: %w", k.klasse, err)
			}
			entfernt++
		}
	}
	return entfernt, nil
}

// gehoertAnderem sagt, ob die eingetragene Adresse zu einem Konto gehört, das sicher nicht das der
// genannten Lehrkraft ist. Eine Adresse ohne Konto kann ihre sein.
func gehoertAnderem(adresse string, name adressabgleich.Name, konten []adressabgleich.Konto) bool {
	for _, konto := range konten {
		if adresse != "" && strings.EqualFold(konto.Email, adresse) {
			return adressabgleich.IstAnderePerson(name, konto)
		}
	}
	return false
}

// ladeKlassenleitungen liest die eingetragenen Adressen, nachschlagbar über KlassenSchluessel: Die
// Schule kann „5a“ führen, wo die Datei „05A“ schreibt.
func ladeKlassenleitungen(ctx context.Context, tx pgx.Tx) (map[string]string, error) {
	zeilen, err := repository.LadeKlassenleitungen(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("klassenleitungen lesen: %w", err)
	}
	adressen := make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		adressen[KlassenSchluessel(z.Klasse)] = z.LehrerEmail
	}
	return adressen, nil
}

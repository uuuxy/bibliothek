package altsoftware

import (
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"
)

// maxSprache lässt Platz für die Form, in die die Datenbank Sprachen bringt (sprachen_normalform): Aus
// jedem Bindestrich werden Komma und Leerzeichen, und die Spalte fasst 255 Zeichen.
const maxSprache = 120

// titelfelder sind die auf Spaltenbreite gebrachten Textfelder eines Titels.
type titelfelder struct {
	titel      string
	untertitel *string
	autor      *string
	verlag     *string
	signatur   *string
	auflage    *string
	reihe      *string
	sprache    *string
	medientyp  string
}

func (l *bestandslauf) felder(t Titel) titelfelder {
	k := func(feld, wert string, grenze int) string {
		return uebernahme.Kuerze(uebernahme.Kuerzung{Protokoll: l.s.prot, QuellID: t.ID, Kennung: t.ISBN, Feld: feld, Wert: wert, Max: grenze})
	}
	kn := func(feld, wert string, grenze int) *string {
		return uebernahme.KuerzeNullbar(uebernahme.Kuerzung{Protokoll: l.s.prot, QuellID: t.ID, Kennung: t.ISBN, Feld: feld, Wert: wert, Max: grenze})
	}

	f := titelfelder{
		titel:      k("titel", t.Haupttitel, uebernahme.MaxFreitext),
		untertitel: kn("untertitel", t.Untertitel, uebernahme.MaxFreitext),
		autor:      kn("autor", t.Autor, uebernahme.MaxFreitext),
		verlag:     kn("verlag", l.ab.Verlage[t.VerlagID], uebernahme.MaxFreitext),
		signatur:   kn("signatur", l.ab.Signaturen[t.ID], uebernahme.MaxFreitext),
		// Die Datenbank bringt nur Titel, Untertitel, Autor und Verlag selbst in die Form der
		// Titeltexte; die Auflage vergleicht die Dublettenkontrolle im Wortlaut.
		auflage: kn("auflage", repository.TiteltextNormalform(t.Auflage), uebernahme.MaxAuflage),
		// Reihe und Sprache stehen auch bei den Angaben zur Herkunft, dort im Wortlaut (titelangaben.go).
		reihe:     kn("reihe", t.Angaben["altsoftware_reihe"], uebernahme.MaxFreitext),
		sprache:   kn("sprache", t.Angaben["altsoftware_sprache"], maxSprache),
		medientyp: "Buch",
	}
	// buecher_titel.titel ist NOT NULL; ein Katalogeintrag ohne Aufschrift wäre in der
	// Oberfläche eine leere Zeile, die niemand zuordnen kann.
	if f.titel == "" {
		f.titel = "[ohne Titel, die bisherige Bibliothekssoftware " + t.ID + "]"
		l.s.prot.Warnung(t.ID, t.ISBN, "Haupttitel ist leer, Platzhalter eingesetzt")
	}
	if name := l.ab.Medienarten[t.MedienartID]; name != "" {
		f.medientyp = k("medientyp", name, uebernahme.MaxMedientyp)
	}
	return f
}

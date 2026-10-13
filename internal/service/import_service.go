package service

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"bibliothek/db"
	"bibliothek/internal/altsoftware"
	"bibliothek/pkg/isbnutil"
	"bibliothek/pkg/lmf"
	"bibliothek/repository"

	"golang.org/x/net/html/charset"
)

// ErrKeinKatalogisat kennzeichnet eine hochgeladene XML-Datei, die kein
// Altsoftware-MAB2-Katalogisat ist (z. B. eine Schlagwort- oder Systematikliste).
// Der Handler übersetzt diesen Fehler in ein 400 — es ist ein Datei-, kein
// Serverproblem.
var ErrKeinKatalogisat = errors.New("die Datei ist kein Altsoftware-Katalogisat-Export (erwartet wird MAB2-XML mit <Katalogisate>-Wurzel)")

// Katalogisate repräsentiert die Wurzel des MAB2 XML-Exports
type Katalogisate struct {
	XMLName xml.Name      `xml:"Katalogisate"`
	Items   []Katalogisat `xml:"Katalogisat"`
}

// Katalogisat bündelt die Felder für einen Datensatz (ein Buch/Medium).
type Katalogisat struct {
	Felder []Feld `xml:"Feld"`
}

// Feld repräsentiert ein einzelnes XML-Feld aus Altsoftware mit MAB-Code und Wert.
type Feld struct {
	MAB     string `xml:"MAB,attr"`
	Reihung string `xml:"Reihung,attr"`
	Value   string `xml:",chardata"`
}

// ImportService stellt Geschäftslogik für Datenimporte bereit.
type ImportService struct {
	bookRepo repository.BookRepository
	db       db.PgxPoolIface
}

// NewImportService erstellt einen neuen ImportService.
func NewImportService(bookRepo repository.BookRepository, dbPool db.PgxPoolIface) *ImportService {
	return &ImportService{bookRepo: bookRepo, db: dbPool}
}

// ParseAltsoftwareXML liest die MAB2-XML-Datei ein und speichert die Bücher in der Datenbank.
// Ist die Datei kein Katalogisat (falsche Wurzel, kaputtes XML, keine Datensätze),
// kommt ein ErrKeinKatalogisat zurück.
func (s *ImportService) ParseAltsoftwareXML(ctx context.Context, xmlData io.Reader) (int, error) {
	decoder := xml.NewDecoder(xmlData)
	// Altsoftware exportiert je nach Version auch ISO-8859-1/Windows-1252 —
	// ohne CharsetReader bricht der Decoder bei deklarierten Nicht-UTF-8-Encodings ab.
	decoder.CharsetReader = charset.NewReaderLabel
	var root Katalogisate

	// Komplette XML-Struktur einlesen
	if err := decoder.Decode(&root); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrKeinKatalogisat, err)
	}
	if len(root.Items) == 0 {
		return 0, ErrKeinKatalogisat
	}

	// Titel sammeln und in EINEM gepipelineten Batch schreiben (statt je Titel
	// eine eigene DB-Rundreise) — der frühere N+1 ließ den Import mit ~15.000
	// Titeln gegen eine nicht-lokale DB in Client-Timeouts laufen.
	books := make([]repository.BookTitle, 0, len(root.Items))

	for _, kat := range root.Items {
		book, ok := bookTitleAusFelder(parseKatalogisat(kat))
		if !ok {
			continue
		}
		books = append(books, book)
	}

	importedCount, err := s.bookRepo.BulkUpsertBookTitles(ctx, books)
	if err != nil {
		return 0, err
	}

	return importedCount, nil
}

// altsoftwareFelder bündelt die aus einem Katalogisat extrahierten MAB-Rohfelder.
type altsoftwareFelder struct {
	autor, titel, ort, verlag, isbn, jahrStr, signatur, standort string
	// zielgruppen (MAB 070b: „Sekundarstufe 1", „Lehrer") und schlagwoerter (MAB 710:
	// „Physik", „Schulbuch", …) — bis zum 02.09.2026 vom Import weggeworfen, obwohl
	// zwei Drittel der Titel Schlagwörter tragen und sie das Fach nennen. Seit dem
	// 30.09.2026 kommen die Schlagwörter selbst mit (repository.BookTitle.Schlagworte).
	// 070b trägt Altsoftwares Interessenkreise, bis zu fünf je Titel; entschieden am 30.09.2026:
	// Sie kommen als Schlagworte mit (docs/OFFEN.md 4.20), und die Jahrgangsspanne entsteht aus
	// allen. Bis dahin gewann der letzte Wert, und „Lehrer" oder „Referendare" gingen verloren.
	zielgruppen   []string
	schlagwoerter []string
}

// parseKatalogisat extrahiert die relevanten MAB-Felder eines Datensatzes.
func parseKatalogisat(kat Katalogisat) altsoftwareFelder {
	var f altsoftwareFelder
	for _, feld := range kat.Felder {
		mab := strings.TrimSpace(feld.MAB)
		// Erst die Zeichen, dann der Rand, wie in der Übernahme: Ein Titel nur aus
		// Nichtsortierzeichen ist leer und fällt weg.
		val := strings.TrimSpace(altsoftware.OhneNichtsortierzeichen(feld.Value))

		switch mab {
		case "100":
			f.autor = val
		case "108a":
			f.standort = val
		case "310":
			f.titel = val
		case "410":
			f.ort = val
		case "412":
			f.verlag = val
		case "425":
			f.jahrStr = val
		case "540":
			f.isbn = isbnutil.OhneTrenner(val)
		case "700":
			if feld.Reihung == "1" {
				f.signatur = val
			}
		case "710":
			f.schlagwoerter = append(f.schlagwoerter, val)
		case "070b":
			f.zielgruppen = append(f.zielgruppen, val)
		}
	}
	return f
}

// bookTitleAusFelder wandelt die Rohfelder in einen BookTitle um. ok=false bedeutet:
// der Datensatz hat keinen Titel und wird übersprungen.
func bookTitleAusFelder(f altsoftwareFelder) (repository.BookTitle, bool) {
	if f.titel == "" {
		return repository.BookTitle{}, false // Ein Titel ist zwingend erforderlich
	}

	// Lernmittelfreiheit: Altsoftwares Kennung steht in der Signatur („LMF Bio 7") oder im
	// Standortfeld 108a („LMF", „LMF/Bibliothek"). Daraus wird das Feld (Migration
	// 093); Titel und Signatur bleiben, wie Altsoftware sie liefert.
	lernmittel := lmf.HatKennung(f.signatur) || hatLMFKennung(f.standort)
	fach, von, bis := kategorisiere(f, lernmittel)

	erscheinungsjahr := 0
	if len(f.jahrStr) >= 4 {
		// Versuche die ersten 4 Zeichen als Jahr zu parsen
		if y, err := strconv.Atoi(f.jahrStr[:4]); err == nil {
			erscheinungsjahr = y
		}
	}

	// Optional: Wenn Ort vorhanden ist, diesen mit dem Verlag kombinieren
	verlag := f.verlag
	if f.ort != "" && verlag != "" {
		verlag = f.ort + " : " + verlag
	} else if f.ort != "" {
		verlag = f.ort
	}

	return repository.BookTitle{
		Titel:            f.titel,
		Autor:            f.autor,
		ISBN:             f.isbn,
		Verlag:           verlag,
		Erscheinungsjahr: erscheinungsjahr,
		Signatur:         f.signatur,
		IstLernmittel:    lernmittel,
		Fach:             fach,
		JahrgangVon:      von,
		JahrgangBis:      bis,
		// Die Interessenkreise hinter den Schlagwörtern, wie in der Übernahme aus der Sicherung;
		// ein gleichlautendes Wort („U plus") zählt einmal (repository.SchlagworteAusFremddaten).
		Schlagworte: append(slices.Clone(f.schlagwoerter), f.zielgruppen...),
	}, true
}

// kategorisiere leitet Fach und Jahrgangsspanne ab — in der Reihenfolge der
// Verlässlichkeit: (1) die Lernmittelsignatur „LMF Bio 7", von Hand vergeben und
// eindeutig; (2) Altsoftwares Schlagwörter, wenn sie genau ein Fach nennen; (3) nur bei
// Lernmitteln der Titeltext („Biologie heute 7") — bei Romanen und Sachbüchern
// wäre das Raten; (4) die Zielgruppen für die Spanne, wo die Signatur keine nennt
// (lmf.JahrgangAusZielgruppen, alle Werte). Das Fach kommt nie aus den Zielgruppen,
// auch wenn sie als Schlagworte mitkommen — dieselbe Regel wie in der Übernahme.
// 0 bzw. "" heißt „unbekannt" und lässt im Bestand alles, wie es ist.
func kategorisiere(f altsoftwareFelder, lernmittel bool) (fach string, von, bis int) {
	if z, ok := lmf.Zerlege(f.signatur); ok {
		fach, von, bis = z.Fach, z.JahrgangVon, z.JahrgangBis
	}
	if fach == "" {
		fach = lmf.FachAusSchlagworten(f.schlagwoerter)
	}
	if fach == "" && lernmittel {
		fach = lmf.FachAusText(f.titel)
	}
	if von == 0 {
		von, bis = lmf.JahrgangAusZielgruppen(f.zielgruppen)
	}
	return fach, von, bis
}

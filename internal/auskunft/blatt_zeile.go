package auskunft

import (
	"strings"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/altetikett"
)

// dsgvoZeile setzt eine Bezeichnung und ihren Wert; ein fehlender steht als Strich da.
func dsgvoZeile(b *pdf.AuskunftBlatt, bezeichnung, wert string) {
	b.ZeichneAngabe(bezeichnung, dsgvoWertOderStrich(wert))
}

// dsgvoEintrag setzt einen Eintrag einer Liste mit seinen Angaben darunter.
func dsgvoEintrag(b *pdf.AuskunftBlatt, titel string, zeilen ...string) {
	b.ZeichneEintrag(dsgvoWertOderStrich(titel), zeilen...)
}

func dsgvoLeer(b *pdf.AuskunftBlatt) {
	b.ZeichneHinweis("Keine Einträge vorhanden.")
}

func dsgvoTextOderStrich(s *string) string {
	if s == nil {
		return "–"
	}
	return dsgvoWertOderStrich(*s)
}

func dsgvoWertOderStrich(s string) string {
	if strings.TrimSpace(s) == "" {
		return "–"
	}
	return s
}

// dsgvoNummer nennt die Nummer, die auf dem Buch gedruckt ist (altetikett.Aufdruck); den ganzen Barcode
// trägt die Auskunft als Datei.
func dsgvoNummer(barcode string) string {
	return dsgvoWertOderStrich(altetikett.Aufdruck(barcode))
}

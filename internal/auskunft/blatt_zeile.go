package auskunft

import (
	"strings"

	"bibliothek/internal/pdf"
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

package service

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"bibliothek/internal/pkg/mitteltopf"
)

// Der Kasten über der Bestellmail: Topf, Nachlass, Menge und Kundennummer auf einen Blick, bevor
// der Händler den Text liest. Je Topf geht eine eigene Mail hinaus, der Kasten nennt also genau
// einen. Im HTML steht er als farbiger Kasten, im Text als die ersten Zeilen: Ein Mailprogramm
// ohne HTML zeigt dasselbe.

// bestellMailKasten sind die Zeilen des Kastens.
type bestellMailKasten struct {
	// Topf ist die Kurzform mit dem Geld des Topfs, etwa „Lernmittelfreiheit · Landesmittel“.
	Topf string
	// Nachlass ist „12 % Nachlass“, leer bei einer Bestellung von vor dem Nachlass.
	Nachlass string
	// Menge ist „2 Titel · 3 Exemplare“.
	Menge string
	// Rechnung nennt die Kundennummer und die Bitte, mit der die Rechnung ausgestellt wird.
	Rechnung string
}

// text ist der Kasten als Anfang des Mailtexts: seine Zeilen und eine leere.
func (k bestellMailKasten) text() string {
	zeilen := []string{k.Topf}
	if k.Nachlass != "" {
		zeilen = append(zeilen, k.Nachlass)
	}
	return strings.Join(append(zeilen, k.Menge, k.Rechnung), "\n") + "\n\n"
}

func kastenFuer(werte BestellMailWerte, texte mitteltopf.Texte) bestellMailKasten {
	rechnung := "Bitte die Rechnung mit diesem Vermerk ausstellen"
	if werte.Kundennummer != "" {
		rechnung = "Kundennummer " + werte.Kundennummer + " · " + rechnung
	}
	return bestellMailKasten{
		Topf:     texte.Kurz + " · " + texte.Geld,
		Nachlass: NachlassText(werte.Nachlass),
		Menge:    anzahl(werte.AnzahlTitel, "Titel", "Titel") + " · " + anzahl(werte.AnzahlExemplare, "Exemplar", "Exemplare"),
		Rechnung: rechnung,
	}
}

// anzahl schreibt eine Zahl mit dem Wort in Einzahl oder Mehrzahl.
func anzahl(n int, einzahl, mehrzahl string) string {
	if n == 1 {
		return "1 " + einzahl
	}
	return fmt.Sprintf("%d %s", n, mehrzahl)
}

// textStueck ist ein Stück des Mailtexts im HTML; der Bestätigungs-Link wird dort anklickbar.
type textStueck struct {
	Text string
	Link bool
}

// stueckeMitLink teilt den Text am Link, damit das HTML ihn als Verweis setzen kann.
func stueckeMitLink(text, link string) []textStueck {
	if link == "" {
		return []textStueck{{Text: text}}
	}
	var stuecke []textStueck
	for i, teil := range strings.Split(text, link) {
		if i > 0 {
			stuecke = append(stuecke, textStueck{Text: link, Link: true})
		}
		if teil != "" {
			stuecke = append(stuecke, textStueck{Text: teil})
		}
	}
	return stuecke
}

// bestellMailHTML ist die Mail als HTML. Die Farben sind primary-container und
// on-primary-container der hellen Rollen der Oberfläche (frontend/src/styles/rollen.css), als
// feste Werte, weil ein Mailprogramm keine Variablen kennt. bgcolor und die Tabelle tragen den
// Kasten auch in Mailprogrammen, die Stile an div nicht kennen. Der Text steht ohne Umbruch im
// Quelltext, weil white-space:pre-wrap jeden Umbruch zeigt.
var bestellMailHTML = template.Must(template.New("bestellmail").Parse(`<!DOCTYPE html>
<html lang="de"><head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;">
<div style="font-family:Roboto,Arial,sans-serif;font-size:14px;line-height:1.5;color:#1a1c1e;max-width:640px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border-collapse:separate;margin-bottom:20px;">
<tr><td bgcolor="#d0e4ff" style="background:#d0e4ff;border-radius:12px;padding:16px 20px;color:#004880;">
<div style="font-size:14px;">{{.Kasten.Topf}}</div>
{{if .Kasten.Nachlass}}<div style="font-size:26px;font-weight:700;line-height:1.3;">{{.Kasten.Nachlass}}</div>
{{end}}<div style="font-size:16px;font-weight:500;margin-top:4px;">{{.Kasten.Menge}}</div>
<div style="font-size:13px;margin-top:4px;">{{.Kasten.Rechnung}}</div>
</td></tr>
</table>
<div style="white-space:pre-wrap;">{{range .Text}}{{if .Link}}<a href="{{.Text}}" style="color:#004880;">{{.Text}}</a>{{else}}{{.Text}}{{end}}{{end}}</div>
</div>
</body>
</html>
`))

// SetzeKasten stellt den Kasten vor den aufgelösten Text und baut daraus das HTML der Mail. Ein
// unbekannter Topf ist ein Fehler wie beim Anschreiben: Ohne Topf geht keine Bestellung hinaus.
func SetzeKasten(text string, werte BestellMailWerte) (textMitKasten, html string, err error) {
	texte, err := mitteltopf.TexteFuer(werte.Mittel)
	if err != nil {
		return "", "", err
	}
	kasten := kastenFuer(werte, texte)
	html, err = baueHTML(kasten, text, werte.Link)
	if err != nil {
		return "", "", err
	}
	return kasten.text() + text, html, nil
}

// baueHTML setzt Kasten und Text in das HTML der Mail; der Link wird darin anklickbar.
func baueHTML(kasten bestellMailKasten, text, link string) (string, error) {
	var puffer bytes.Buffer
	if err := bestellMailHTML.Execute(&puffer, struct {
		Kasten bestellMailKasten
		Text   []textStueck
	}{kasten, stueckeMitLink(text, link)}); err != nil {
		return "", fmt.Errorf("HTML der Mail an den Händler: %w", err)
	}
	return puffer.String(), nil
}

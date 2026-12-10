package pruefung_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// liveSignal: Wer eine der Tabellen beschreibt, meldet es den übrigen Arbeitsplätzen.
type liveSignal struct {
	name     string
	schreibt *regexp.Regexp
	// sender sind die Funktionen, die das Signal schicken.
	sender []string
	// mindestens so viele Routen schreiben heute; findet der Detektor weniger, greift er ins Leere.
	mindestens int
	// ausgenommen sind Schreibstellen, nach denen kein Arbeitsplatz etwas anderes zeigt, mit Grund.
	ausgenommen map[string]string
	// ohneSignal sind Routen, die schreiben und nicht melden, mit Grund.
	ohneSignal map[string]string
}

var liveSignale = []liveSignal{
	{
		name:       "Änderung an einer laufenden Ausleihe (action)",
		schreibt:   schreibtIn("ausleihen"),
		sender:     []string{"(*bibliothek/internal/api/tuer.Basis).SendeThekenEreignis"},
		mindestens: 15,
		ausgenommen: map[string]string{
			"(*bibliothek/internal/repository.InventurAbfragen).LoescheVerlusteEndgueltig": "löscht nur zurückgegebene Ausleihen",
			"bibliothek/internal/repository.tilgeSpurenUndLoescheLeser":                    "nimmt nur zurückgegebenen Ausleihen den Leser",
		},
		ohneSignal: map[string]string{
			"POST /api/import/altsoftware-paket": "läuft nur in ein leeres Programm, in dem noch niemand arbeitet",
		},
	},
	{
		// Forderungen und Bescheide zeigen Akte, Mahnliste und Theke; sie laden auf dasselbe Signal neu
		// wie bei einer Ausleihe.
		name:       "Änderung an einer Forderung oder einem Bescheid (action)",
		schreibt:   schreibtIn("schadensfaelle", "schadensersatz_bescheide"),
		sender:     []string{"(*bibliothek/internal/api/tuer.Basis).SendeThekenEreignis"},
		mindestens: 18,
		ausgenommen: map[string]string{
			"(*bibliothek/internal/repository.BescheidAbfragen).VermerkeDruck": "die Oberfläche zeigt den Druckvermerk nirgends",
		},
	},
	{
		// Die Warteliste zeigt die Akte des Lesers, das Abholfach der Hinweis an der Theke; beide laden
		// auf dasselbe Signal neu wie bei einer Ausleihe.
		name:       "Änderung an einer Vormerkung (action)",
		schreibt:   schreibtIn("vormerkungen"),
		sender:     []string{"(*bibliothek/internal/api/tuer.Basis).SendeThekenEreignis"},
		mindestens: 19,
		ohneSignal: map[string]string{
			"GET /api/buecher/titel/{id}/zusammenfuehren": "Vorschau: rechnet in einer Transaktion und nimmt sie zurück",
		},
	},
	{
		name:       "Änderung an einer Bestellung (bestellstand)",
		schreibt:   schreibtIn("bestellungen_verlauf", "bestellungen_positionen"),
		sender:     []string{"(*bibliothek/internal/api/tuer.Basis).MeldeBestellstand"},
		mindestens: 8,
		ohneSignal: map[string]string{
			"POST /api/import/altsoftware-paket":              "läuft nur in ein leeres Programm, in dem noch niemand arbeitet",
			"GET /api/buecher/titel/{id}/zusammenfuehren": "Vorschau: rechnet in einer Transaktion und nimmt sie zurück",
		},
	},
	{
		// Ein bestelltes Exemplar steht im Wareneingang, bis es eingebucht ist. Freigeben, Aussondern,
		// ein Scan und das Löschen nehmen es auch dort heraus, die Position der Bestellung über ihren
		// Fremdschlüssel.
		name:       "Ein bestelltes Exemplar verlässt den Zulauf (bestellstand)",
		schreibt:   regexp.MustCompile(`(?i)\bbestellstatus\s*=\s*(NULL|CASE)|\bDELETE\s+FROM\s+buecher_(titel|exemplare)\b`),
		sender:     []string{"(*bibliothek/internal/api/tuer.Basis).MeldeBestellstand"},
		mindestens: 10,
		ohneSignal: map[string]string{
			"GET /api/buecher/titel/{id}/zusammenfuehren": "Vorschau: rechnet in einer Transaktion und nimmt sie zurück",
			"POST /api/books":     "die Bestandskorrektur nimmt nur Exemplare im Bestand (SQLExemplarImBestand)",
			"PUT /api/books/{id}": "die Bestandskorrektur nimmt nur Exemplare im Bestand (SQLExemplarImBestand)",
			"POST /api/buecher/exemplare/verlust-endgueltig-loeschen": "nur Verluste einer Inventur, sie waren im Bestand",
			"POST /api/buecher/exemplare/{id}/gefunden":               "nur Verluste einer Inventur, sie waren im Bestand",
		},
	},
	{
		// Ein Warenkorb für alle Fenster des Bestellwesens; sie laden auf beide Signale neu. Eine
		// Bestellung nimmt ihre Titel heraus, ein gelöschter Titel seine Zeile über den Fremdschlüssel.
		name:     "Änderung am Warenkorb der Bücherei (warenkorb, bestellstand)",
		schreibt: regexp.MustCompile(`(?i)\b(UPDATE|INSERT\s+INTO|DELETE\s+FROM)\s+warenkorb\b|\bDELETE\s+FROM\s+buecher_titel\b`),
		sender: []string{"(*bibliothek/internal/api/tuer.Basis).MeldeWarenkorb",
			"(*bibliothek/internal/api/tuer.Basis).MeldeBestellstand"},
		mindestens: 6,
		ohneSignal: map[string]string{
			"GET /api/buecher/titel/{id}/zusammenfuehren": "Vorschau: rechnet in einer Transaktion und nimmt sie zurück",
		},
	},
}

// schreibtIn trifft eine Anweisung, die in eine der Tabellen schreibt.
func schreibtIn(tabellen ...string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b(UPDATE|INSERT\s+INTO|DELETE\s+FROM)\s+(` + strings.Join(tabellen, "|") + `)\b`)
}

// Jede Route, über die eine der Tabellen beschrieben wird, meldet es den übrigen Arbeitsplätzen. Wer eine
// Tür baut und das Signal vergisst, sieht es an seinem eigenen Bildschirm nicht: Der lädt selbst neu.
//
// Gemessen am Aufrufgraphen mit go/types: Eine Route schreibt, wenn sie eine Funktion erreicht, in deren
// SQL die Tabelle steht, und sie meldet, wenn sie einen Sender erreicht. Ein Aufruf über eine Schnittstelle
// zählt für jeden Typ des Moduls, der sie erfüllt. Blind ist die Prüfung für einen Zweig einer Tür, der
// schreibt und nicht meldet, während ein anderer meldet, für SQL, das erst zur Laufzeit die Tabelle nennt,
// für Schreibwege außerhalb der Routen (Nachtläufe, cmd/) und für das, was ein Trigger schreibt: Nimmt
// eine Tür ein Buch aus dem Umlauf, setzt trg_exemplar_aus_dem_umlauf die Vormerkung im Abholfach
// zurück, ohne dass ihr SQL die Tabelle nennt. Solche Türen zählen nach ihrer Sperre und vor dem
// Schreiben (zaehleAbholbereite, ARCHITEKTUR 8.8).
func TestLiveSignale_JedeSchreibendeRouteMeldet(t *testing.T) {
	wechsleInDieWurzel(t)
	graph := newAufrufgraph()
	besuche(ladePaketeMitTests(t), func(p *packages.Package) {
		// Die Fassung ohne Tests: In der mit Tests sind dieselben Typen andere Objekte.
		if istModul(p) && p.ID == p.PkgPath {
			graph.nimmAuf(p.Types, p.TypesInfo, p.Syntax)
		}
	})
	graph.verbindeSchnittstellen()
	if len(graph.kanten) < 3000 || len(graph.routen) < 200 {
		t.Fatalf("nur %d Funktionen und %d Routen gefunden: Der Detektor greift ins Leere", len(graph.kanten), len(graph.routen))
	}
	for _, s := range liveSignale {
		for _, fund := range graph.pruefe(s) {
			t.Errorf("%s: %s", s.name, fund)
		}
	}
}

// Die Prüfung sieht einen Schreibweg über eine Schnittstelle, eine Konstante und eine Methode als Wert, sie
// sieht den Sender hinter einem Helfer, und sie meldet eine Ausnahme, die nichts mehr ausnimmt.
func TestLiveSignale_Selbstprobe(t *testing.T) {
	const quelle = `package p
type Mux struct{}
func (Mux) Handle(pfad string, tuer any) {}
type Basis struct{}
func (*Basis) Sende() {}
func (b *Basis) melde() { b.Sende() }
type Tueren struct{ *Basis }
const sqlSchreibe = "UPDATE zettel SET x = 1"
type speicher interface{ Schreibe() }
type datenbank struct{}
func (datenbank) Schreibe() { fuehreAus("INSERT INTO zettel VALUES (1)") }
func (datenbank) Lies() { fuehreAus("SELECT * FROM zettel") }
func fuehreAus(string) {}
func raeumeAuf() { fuehreAus("DELETE FROM zettel") }
func (t *Tueren) Meldet(s speicher) func() { return func() { s.Schreibe(); t.melde() } }
func (t *Tueren) Schweigt(s speicher) func() { return t.schweige }
func (t *Tueren) schweige() { fuehreAus(sqlSchreibe) }
func (t *Tueren) UeberSchnittstelle(s speicher) func() { return func() { s.Schreibe() } }
func (t *Tueren) Liest(d datenbank) func() { return d.Lies }
func (t *Tueren) RaeumtAuf() func() { return raeumeAuf }
func melde(m Mux, t *Tueren) {
	m.Handle("POST /meldet", t.Meldet(datenbank{}))
	m.Handle("POST /schweigt", t.Schweigt(datenbank{}))
	m.Handle("POST /schnittstelle", t.UeberSchnittstelle(nil))
	m.Handle("GET /liest", t.Liest(datenbank{}))
	m.Handle("POST /raeumt", t.RaeumtAuf())
	tuer := t.Schweigt(datenbank{})
	m.Handle("PUT /ueber-variable", tuer)
}`
	dateisatz := token.NewFileSet()
	datei, err := parser.ParseFile(dateisatz, "p.go", quelle, 0)
	if err != nil {
		t.Fatal(err)
	}
	angaben := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	paket, err := (&types.Config{Importer: importer.Default()}).Check("p", dateisatz, []*ast.File{datei}, angaben)
	if err != nil {
		t.Fatal(err)
	}
	graph := newAufrufgraph()
	graph.nimmAuf(paket, angaben, []*ast.File{datei})
	graph.verbindeSchnittstellen()

	s := liveSignal{
		name: "Zettel", schreibt: schreibtIn("zettel"), sender: []string{"(*p.Basis).Sende"}, mindestens: 4,
		ausgenommen: map[string]string{"p.raeumeAuf": "Probe"},
	}
	erwartet := []string{
		"POST /schnittstelle schreibt ((p.datenbank).Schreibe) und meldet es nicht",
		"POST /schweigt schreibt (p.sqlSchreibe) und meldet es nicht",
		"PUT /ueber-variable schreibt (p.sqlSchreibe) und meldet es nicht",
	}
	if got := graph.pruefe(s); !slices.Equal(got, erwartet) {
		t.Errorf("Funde:\n%s\nerwartet:\n%s", strings.Join(got, "\n"), strings.Join(erwartet, "\n"))
	}

	s.mindestens = 5
	s.ausgenommen = map[string]string{"p.raeumeAuf": "Probe", "(p.datenbank).Lies": "liest nur"}
	s.ohneSignal = map[string]string{
		"POST /schnittstelle": "Probe", "POST /schweigt": "Probe", "PUT /ueber-variable": "Probe", "POST /meldet": "Probe",
	}
	erwartet = []string{
		"nur 4 schreibende Routen gefunden, erwartet mindestens 5: Das Muster trifft das SQL nicht mehr",
		"(p.datenbank).Lies schreibt nichts mehr, die Ausnahme streichen",
		"POST /meldet meldet (oder schreibt nicht mehr), die Ausnahme streichen",
	}
	if got := graph.pruefe(s); !slices.Equal(got, erwartet) {
		t.Errorf("Funde mit Ausnahmen:\n%s\nerwartet:\n%s", strings.Join(got, "\n"), strings.Join(erwartet, "\n"))
	}
}

// aufrufgraph hält je Funktion und je Paketvariable, was sie nennt und welche Texte in ihr stehen. Der
// Schlüssel ist der volle Name, bei Methoden mit dem Typ.
type aufrufgraph struct {
	kanten         map[string]map[string]bool
	texte          map[string][]string
	routen         map[string]map[string]bool // Methode und Pfad → was die Anmeldung nennt
	schnittstellen []*types.Named
	typen          []*types.Named
}

func newAufrufgraph() *aufrufgraph {
	return &aufrufgraph{
		kanten: map[string]map[string]bool{},
		texte:  map[string][]string{},
		routen: map[string]map[string]bool{},
	}
}

// nimmAuf trägt die Erklärungen eines Pakets ein.
func (g *aufrufgraph) nimmAuf(paket *types.Package, angaben *types.Info, dateien []*ast.File) {
	for _, name := range paket.Scope().Names() {
		typname, ok := paket.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		benannt, ok := typname.Type().(*types.Named)
		if !ok {
			continue
		}
		if types.IsInterface(benannt) {
			g.schnittstellen = append(g.schnittstellen, benannt)
		} else {
			g.typen = append(g.typen, benannt)
		}
	}
	for _, datei := range dateien {
		for _, erklaerung := range datei.Decls {
			switch e := erklaerung.(type) {
			case *ast.FuncDecl:
				if f, ok := angaben.Defs[e.Name].(*types.Func); ok && e.Body != nil {
					g.lies(angaben, f.FullName(), e.Body)
					g.liesRouten(angaben, e.Body)
				}
			case *ast.GenDecl:
				g.liesPaketwerte(angaben, e)
			}
		}
	}
}

// liesPaketwerte trägt die Variablen und Konstanten des Pakets ein; in ihnen steht oft das SQL.
func (g *aufrufgraph) liesPaketwerte(angaben *types.Info, e *ast.GenDecl) {
	for _, angabe := range e.Specs {
		werte, ok := angabe.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, name := range werte.Names {
			if objekt := angaben.Defs[name]; objekt != nil {
				for _, wert := range werte.Values {
					g.lies(angaben, knotenVon(objekt), wert)
				}
			}
		}
	}
}

// lies trägt ein, was unter dem Knoten genannt wird und welche Texte darin stehen.
func (g *aufrufgraph) lies(angaben *types.Info, knoten string, wurzel ast.Node) {
	if g.kanten[knoten] == nil {
		g.kanten[knoten] = map[string]bool{}
	}
	ast.Inspect(wurzel, func(n ast.Node) bool {
		switch k := n.(type) {
		case *ast.BasicLit:
			if k.Kind == token.STRING {
				g.texte[knoten] = append(g.texte[knoten], k.Value)
			}
		case *ast.Ident:
			if ziel := knotenVon(angaben.Uses[k]); ziel != "" {
				g.kanten[knoten][ziel] = true
			}
		}
		return true
	})
}

// knotenVon liefert den Knoten einer Funktion oder eines Werts auf Paketebene, sonst "".
func knotenVon(objekt types.Object) string {
	switch o := objekt.(type) {
	case *types.Func:
		return o.FullName()
	case *types.Var, *types.Const:
		if o.Pkg() != nil && o.Parent() == o.Pkg().Scope() {
			return o.Pkg().Path() + "." + o.Name()
		}
	}
	return ""
}

var routenMuster = regexp.MustCompile(`^(GET|POST|PUT|PATCH|DELETE) /`)

// liesRouten trägt die Anmeldungen der Routen ein (mux.Handle mit „METHODE /pfad"). Nennt die Anmeldung
// eine Variable der Funktion, zählt, womit sie belegt ist.
func (g *aufrufgraph) liesRouten(angaben *types.Info, rumpf *ast.BlockStmt) {
	belegt := map[types.Object][]ast.Expr{}
	ast.Inspect(rumpf, func(n ast.Node) bool {
		if z, ok := n.(*ast.AssignStmt); ok && len(z.Lhs) == len(z.Rhs) {
			for i, links := range z.Lhs {
				if name, ok := links.(*ast.Ident); ok && angaben.Defs[name] != nil {
					belegt[angaben.Defs[name]] = append(belegt[angaben.Defs[name]], z.Rhs[i])
				}
			}
		}
		return true
	})
	ast.Inspect(rumpf, func(n ast.Node) bool {
		aufruf, ok := n.(*ast.CallExpr)
		if !ok || len(aufruf.Args) < 2 {
			return true
		}
		auswahl, ok := aufruf.Fun.(*ast.SelectorExpr)
		if !ok || auswahl.Sel.Name != "Handle" && auswahl.Sel.Name != "HandleFunc" {
			return true
		}
		text, ok := aufruf.Args[0].(*ast.BasicLit)
		if !ok {
			return true
		}
		route, err := strconv.Unquote(text.Value)
		if err != nil || !routenMuster.MatchString(route) {
			return true
		}
		g.lies(angaben, "route "+route, aufruf.Args[1])
		ast.Inspect(aufruf.Args[1], func(n ast.Node) bool {
			if name, ok := n.(*ast.Ident); ok {
				for _, wert := range belegt[angaben.Uses[name]] {
					g.lies(angaben, "route "+route, wert)
				}
			}
			return true
		})
		g.routen[route] = g.kanten["route "+route]
		return true
	})
}

// verbindeSchnittstellen führt von jeder Methode einer Schnittstelle zu der jedes Typs, der sie erfüllt.
func (g *aufrufgraph) verbindeSchnittstellen() {
	for _, s := range g.schnittstellen {
		schnittstelle, ok := s.Underlying().(*types.Interface)
		if !ok {
			continue
		}
		for _, typ := range g.typen {
			zeiger := types.NewPointer(typ)
			if !types.Implements(typ, schnittstelle) && !types.Implements(zeiger, schnittstelle) {
				continue
			}
			for methode := range schnittstelle.Methods() {
				objekt, _, _ := types.LookupFieldOrMethod(zeiger, true, typ.Obj().Pkg(), methode.Name())
				ziel, ok := objekt.(*types.Func)
				if !ok {
					continue
				}
				von := methode.FullName()
				if g.kanten[von] == nil {
					g.kanten[von] = map[string]bool{}
				}
				g.kanten[von][ziel.FullName()] = true
			}
		}
	}
}

// erreicht liefert alles, was von einem Knoten aus genannt wird.
func (g *aufrufgraph) erreicht(knoten string) map[string]bool {
	gesehen := map[string]bool{knoten: true}
	offen := []string{knoten}
	for len(offen) > 0 {
		k := offen[len(offen)-1]
		offen = offen[:len(offen)-1]
		for ziel := range g.kanten[k] {
			if !gesehen[ziel] {
				gesehen[ziel] = true
				offen = append(offen, ziel)
			}
		}
	}
	return gesehen
}

// pruefe liefert, was an einem Signal nicht stimmt: schreibende Routen ohne Meldung, Ausnahmen, die nichts
// mehr ausnehmen, und einen Detektor, der ins Leere greift.
func (g *aufrufgraph) pruefe(s liveSignal) []string {
	schreiber := map[string]bool{}
	for knoten, texte := range g.texte {
		schreiber[knoten] = slices.ContainsFunc(texte, s.schreibt.MatchString)
	}
	var schweigend, veraltet []string
	schreibend := 0
	for route := range g.routen {
		erreicht := g.erreicht("route " + route)
		var wo []string
		for knoten := range erreicht {
			if schreiber[knoten] && s.ausgenommen[knoten] == "" {
				wo = append(wo, knoten)
			}
		}
		meldet := slices.ContainsFunc(s.sender, func(f string) bool { return erreicht[f] })
		if len(wo) > 0 {
			schreibend++
		}
		switch ausgenommen := s.ohneSignal[route] != ""; {
		case ausgenommen && (len(wo) == 0 || meldet):
			veraltet = append(veraltet, route+" meldet (oder schreibt nicht mehr), die Ausnahme streichen")
		case !ausgenommen && len(wo) > 0 && !meldet:
			sort.Strings(wo)
			schweigend = append(schweigend, route+" schreibt ("+strings.Join(wo, ", ")+") und meldet es nicht")
		}
	}
	for knoten := range s.ausgenommen {
		if !schreiber[knoten] {
			veraltet = append(veraltet, knoten+" schreibt nichts mehr, die Ausnahme streichen")
		}
	}
	sort.Strings(schweigend)
	sort.Strings(veraltet)
	var funde []string
	if schreibend < s.mindestens {
		funde = append(funde, "nur "+strconv.Itoa(schreibend)+" schreibende Routen gefunden, erwartet mindestens "+
			strconv.Itoa(s.mindestens)+": Das Muster trifft das SQL nicht mehr")
	}
	return append(append(funde, schweigend...), veraltet...)
}

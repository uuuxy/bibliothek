package altsoftware

import (
	"context"
	"fmt"
	"strings"

	"bibliothek/internal/pkg/leserart"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Die Konten des Kollegiums: welche schon bestehen und welches Kürzel ein neues bekommt. Konten
// halten eine Übernahme nicht an (PruefeLeereDatenbank); am Server der Schule stehen die der
// Bücherei und derer, die sich schon angemeldet haben.

// leserregel sagt, was am Leser nur mitkommt, wenn der Aufruf es nennt.
type leserregel struct {
	// Kuerzel macht das Kürzel der Lehrkraft zur Kennung ihres Kontos: Damit meldet sie sich am
	// Verzeichnisdienst der Schule an.
	Kuerzel bool
	// SchuelerMail legt die E-Mail des Schülers als die der Eltern ab, Telefon seine Nummern. Beides
	// darf die Schule nur mit Einwilligung führen (SchDSV, Anlage 1, 1.5 und 1.15).
	SchuelerMail, Telefon bool
}

// kontenlauf hält die Konten zusammen, die vor dem Lauf bestanden, und die Kürzel des Altbestands.
type kontenlauf struct {
	mitKuerzel bool
	// vorher sind die Konten, die schon bestanden: Nur an sie hängt der Lauf eine Person, nie an ein
	// Konto, das er selbst angelegt hat.
	vorher []string
	// belegt sind die Kennungen dieser Konten, mehrfach die Kürzel, die Altsoftware bei mehr als einer
	// Person führt, beide klein geschrieben.
	belegt, mehrfach map[string]bool
	// verbraucht sind die Leserzeilen, an denen schon eine Person aus Altsoftware hängt.
	verbraucht map[string]bool
}

// bereiteVor liest die Konten, bevor der Lauf eigene anlegt, und zählt die Kürzel.
func (k *kontenlauf) bereiteVor(ctx context.Context, db repository.Datenbank, leser []Leser) error {
	k.belegt, k.verbraucht = map[string]bool{}, map[string]bool{}
	rows, err := db.Query(ctx, `SELECT id::text, lower(coalesce(ldap_kennung, '')) FROM benutzer`)
	if err != nil {
		return fmt.Errorf("konnte die vorhandenen Konten nicht lesen: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, kennung string
		if err := rows.Scan(&id, &kennung); err != nil {
			return fmt.Errorf("konnte die vorhandenen Konten nicht lesen: %w", err)
		}
		k.vorher = append(k.vorher, id)
		k.belegt[kennung] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("konnte die vorhandenen Konten nicht lesen: %w", err)
	}
	k.zaehleKuerzel(leser)
	return nil
}

// zaehleKuerzel merkt sich die Kürzel, die bei mehr als einer Person stehen. Gezählt wird bei allen,
// auch bei denen ohne Konto: Ein Sammelkonto mit demselben Kürzel macht es genauso mehrdeutig. Das
// leere steht auch dabei; nach ihm fragt niemand (istOffen).
func (k *kontenlauf) zaehleKuerzel(leser []Leser) {
	k.mehrfach = map[string]bool{}
	gesehen := map[string]bool{}
	for _, l := range leser {
		kuerzel := strings.ToLower(l.Kuerzel)
		if gesehen[kuerzel] {
			k.mehrfach[kuerzel] = true
		}
		gesehen[kuerzel] = true
	}
}

// kuerzel ist die Kennung, mit der sich eine Person künftig anmeldet, leer ohne. Ein Kürzel, das
// Altsoftware bei zwei Personen führt oder das schon zu einem Konto gehört, bekommt niemand: Wer sich
// damit anmeldet, stünde sonst vor den Büchern eines anderen.
func (k *kontenlauf) kuerzel(l Leser) string {
	if !k.mitKuerzel || !leserart.HatKonto(l.Art.zielArt()) || k.istOffen(l) {
		return ""
	}
	return l.Kuerzel
}

// istOffen sagt, ob das Kürzel der Person nicht mitkommt, weil es nicht ihr allein gehört.
func (k *kontenlauf) istOffen(l Leser) bool {
	klein := strings.ToLower(l.Kuerzel)
	return k.mitKuerzel && klein != "" && (k.mehrfach[klein] || k.belegt[klein])
}

// sqlVorhandenesKonto findet die Konten einer Person unter denen, die schon bestanden, das sicherste
// zuerst: am Kürzel, an der E-Mail, am Namen. Am Kürzel nur mit demselben Nachnamen, denn die Schule
// vergibt ein Kürzel nach dem Weggang neu, und Altsoftware führt das alte weiter.
const sqlVorhandenesKonto = `
	SELECT l.id::text, coalesce(l.barcode_id, ''), t.rang
	FROM benutzer b JOIN leser l ON l.id = b.leser_id AND l.deleted_at IS NULL
	CROSS JOIN LATERAL (SELECT CASE
		WHEN $5 <> '' AND lower(b.ldap_kennung) = lower($5) AND suchnorm(b.nachname) = suchnorm($3) THEN 1
		WHEN $4 <> '' AND lower(b.email) = $4 THEN 2
		WHEN suchnorm(b.vorname) = suchnorm($2) AND suchnorm(b.nachname) = suchnorm($3) THEN 3
	END AS rang) t
	WHERE b.id = ANY($1::text[]::uuid[]) AND t.rang IS NOT NULL
	ORDER BY t.rang
	LIMIT 2`

// vorhandenesKonto ist die Leserzeile eines Kontos, das schon bestand, mit seinem Ausweis. Rang sagt,
// woran es erkannt ist (sqlVorhandenesKonto).
type vorhandenesKonto struct {
	LeserID, Ausweis string
	Rang             int
}

// vorhandenes ist das Konto, das die Person schon hat, leer ohne. Hat sie zwei, gilt das sicherer
// erkannte. Sind zwei gleich sicher, oder hängt schon jemand daran, gilt keins (unklar): Welches ihres
// ist, entscheidet jemand, der sie kennt.
func (k *kontenlauf) vorhandenes(ctx context.Context, tx pgx.Tx, l Leser) (konto vorhandenesKonto, unklar bool, err error) {
	rows, err := tx.Query(ctx, sqlVorhandenesKonto, k.vorher, l.Vorname, l.Nachname, kleinOhneRand(l.EMail), l.Kuerzel)
	if err != nil {
		return vorhandenesKonto{}, false, err
	}
	treffer, err := pgx.CollectRows(rows, pgx.RowToStructByPos[vorhandenesKonto])
	if err != nil || len(treffer) == 0 {
		return vorhandenesKonto{}, false, err
	}
	if len(treffer) == 2 && treffer[0].Rang == treffer[1].Rang || k.verbraucht[treffer[0].LeserID] {
		return vorhandenesKonto{}, true, nil
	}
	return treffer[0], false, nil
}

// bucheKonto zählt, wie eine Person des Kollegiums zu ihrem Konto kam, und meldet, was jemand
// nachsehen soll. Das Protokoll nennt die Nummer, nicht das Kürzel.
func (p *personenlauf) bucheKonto(l Leser, neu Zielleser) {
	if neu.unklar {
		p.s.prot.Warnung(l.ID, l.Lesernummer,
			"welches der vorhandenen Konten dieser Person gehört, ist nicht eindeutig; sie steht für sich, bitte zusammenführen")
	}
	switch {
	case neu.vorhanden:
		p.konten.verbraucht[neu.LeserID] = true
		p.bericht.Vorhanden++
		p.s.prot.Warnung(l.ID, l.Lesernummer,
			"das Konto besteht schon und bleibt, wie es ist; Ausweis und Ausleihen aus Altsoftware hängen an seiner Leserzeile")
	case neu.kuerzel != "":
		p.bericht.Kuerzel++
	case p.konten.istOffen(l):
		p.bericht.KuerzelOffen++
		p.s.prot.Warnung(l.ID, l.Lesernummer,
			"das Kürzel gehört nicht dieser Person allein; nicht übernommen, in der Benutzerverwaltung nachtragen")
	}
}

// LeserBilanz zählt, was am Leser neben Name, Klasse und Anschrift im Altbestand steht und mitkommt.
type LeserBilanz struct {
	Telefon, Bemerkung, SchuelerMail, Kuerzel int
	// KuerzelMehrfach zählt die Personen, deren Kürzel Altsoftware auch bei einer anderen führt.
	KuerzelMehrfach int
}

// ZaehleLeserangaben zählt ohne die Datenbank, was die Übernahme am Leser mitnähme.
func ZaehleLeserangaben(ab *Altbestand) LeserBilanz {
	var b LeserBilanz
	konten := kontenlauf{mitKuerzel: ab.leserregel.Kuerzel}
	konten.zaehleKuerzel(ab.Leser)
	for _, l := range ab.Leser {
		art := l.Art.zielArt()
		if leserart.IstSchueler(art) && ab.leserregel.Telefon && l.Telefon != "" {
			b.Telefon++
		}
		if leserart.IstSchueler(art) && ab.leserregel.SchuelerMail && l.EMail != "" {
			b.SchuelerMail++
		}
		if l.Bemerkung != "" {
			b.Bemerkung++
		}
		switch {
		case konten.kuerzel(l) != "":
			b.Kuerzel++
		case leserart.HatKonto(art) && konten.istOffen(l):
			b.KuerzelMehrfach++
		}
	}
	return b
}

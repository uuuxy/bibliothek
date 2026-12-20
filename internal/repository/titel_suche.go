package repository

import "context"

// FindeTitel sucht mit der Titelsuche des Programms (sqlTitelTrifft) und liefert höchstens 50
// Titel mit einem Exemplar (sqlTitelHatExemplar); vorn steht, was der Volltext am besten trifft.
func (a *KatalogAbfragen) FindeTitel(ctx context.Context, suchtext string) ([]Titel, error) {
	trifft, args := sqlTitelTrifft("b", suchtext, 2)
	query := `
		SELECT 
			b.id, coalesce(b.titel, ''), coalesce(b.untertitel, ''), coalesce(b.autor, ''), coalesce(b.isbn, ''), coalesce(b.verlag, ''), coalesce(b.erscheinungsjahr, 0), coalesce(b.cover_url, ''), coalesce(b.medientyp, ''), coalesce(b.signatur, ''), coalesce(b.auflage, ''), b.mehrjahresband, b.ist_lernmittel, b.erstellt_am, b.aktualisiert_am, coalesce(b.erweiterte_eigenschaften, '{}'::jsonb),
			` + SQLBestandGesamt + `, ` + SQLBestandVerfuegbar + `, ` + SQLBestandImZulauf + `
		FROM buecher_titel b
		WHERE ` + trifft + ` AND ` + sqlTitelHatExemplar("b") + `
		ORDER BY ts_rank(b.search_vector, plainto_tsquery('german', $1::text)) DESC, b.titel COLLATE deutsch ASC, b.id
		LIMIT 50
	`
	rows, err := a.db.Query(ctx, query, append([]any{TiteltextNormalform(suchtext)}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var treffer []Titel
	for rows.Next() {
		t, err := leseTitelMitBestand(rows)
		if err != nil {
			return nil, err
		}
		treffer = append(treffer, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return treffer, nil
}

// FindeTitelUnscharf sucht für die Liste beim Tippen mit der Titelsuche des Programms
// (sqlTitelTrifft), höchstens limit Titel mit einem Exemplar, und liefert zusätzlich die
// Gesamtzahl der Treffer (nicht nur die des Limits), in der Ordnung sqlTitelanfangZuerst. Jeder
// Treffer trägt die eigenen Signaturen seiner Exemplare: Wer ihn liest, geht zum Platz des Buchs.
func (a *KatalogAbfragen) FindeTitelUnscharf(ctx context.Context, suchtext string, limit int) ([]Titel, int, error) {
	woerter := suchwoerter(suchtext)
	if len(woerter) == 0 {
		return nil, 0, nil
	}
	trifft, args := sqlTitelTrifft("b", suchtext, 3)
	woerterSQL, ordnung := sqlTitelanfangZuerst("b", "$1")
	query := `
		WITH ` + woerterSQL + `
		SELECT
			id, coalesce(titel, ''), coalesce(untertitel, ''), coalesce(autor, ''), coalesce(isbn, ''), coalesce(verlag, ''), coalesce(erscheinungsjahr, 0), coalesce(cover_url, ''), coalesce(medientyp, ''), coalesce(signatur, ''), coalesce(auflage, ''), mehrjahresband, ist_lernmittel, erstellt_am, aktualisiert_am, coalesce(erweiterte_eigenschaften, '{}'::jsonb),
			` + SQLBestandGesamt + `, ` + SQLBestandVerfuegbar + `, ` + SQLBestandImZulauf + `,
			count(*) OVER () AS treffer_gesamt
		FROM buecher_titel b
		WHERE ` + trifft + ` AND ` + sqlTitelHatExemplar("b") + `
		ORDER BY ` + ordnung + `
		LIMIT $2
	`
	rows, err := a.db.Query(ctx, query, append([]any{woerter, limit}, args...)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var treffer []Titel
	gesamt := 0
	for rows.Next() {
		var zeilenGesamt int
		t, err := leseTitelMitBestand(rows, &zeilenGesamt)
		if err != nil {
			return nil, 0, err
		}
		gesamt = zeilenGesamt
		treffer = append(treffer, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	ids := make([]string, len(treffer))
	for i := range treffer {
		ids[i] = treffer[i].ID
	}
	signaturen, err := ladeSignaturenDerTitel(ctx, a.db, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range treffer {
		treffer[i].Signaturen = signaturen[treffer[i].ID]
	}
	return treffer, gesamt, nil
}

// leseTitelMitBestand liest die feste Spaltenliste eines Titels und danach die Bestandszahlen.
// Getrennt von leseTitelMitZusatz, weil die übrigen Abfragen die Zahlen nicht mitliefern: Ein
// Titel mit nil-Bestand sagt „nicht gezählt", nicht „keine da".
func leseTitelMitBestand(row scanner, zusatz ...any) (*Titel, error) {
	var gesamt, verfuegbar, imZulauf int
	t, err := leseTitelMitZusatz(row, append([]any{&gesamt, &verfuegbar, &imZulauf}, zusatz...)...)
	if err != nil {
		return nil, err
	}
	t.Bestand = &gesamt
	t.Verfuegbar = &verfuegbar
	t.ImZulauf = &imZulauf
	return t, nil
}

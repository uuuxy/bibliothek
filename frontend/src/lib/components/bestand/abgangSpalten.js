// Die Spalten eines Abgangs, gleich im Abgangsbuch und unter den Aussonderungen des
// Schulbuch-Bestands.

/** @type {{ kopf: string, feld: string, klasse?: string }[]} */
export const ABGANG_SPALTEN = [
	{ kopf: 'Abgang', feld: 'datum', klasse: 'whitespace-nowrap' },
	{ kopf: 'Titel', feld: 'titel' },
	{ kopf: 'Signatur', feld: 'signatur', klasse: 'whitespace-nowrap' },
	{ kopf: 'Grund', feld: 'grund_text', klasse: 'whitespace-nowrap' },
	{ kopf: 'Anzahl', feld: 'anzahl', klasse: 'whitespace-nowrap tabular-nums' },
	{ kopf: 'Barcodes', feld: 'barcodes', klasse: 'font-mono min-w-48' }
];

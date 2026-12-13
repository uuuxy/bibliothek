// Die Reiter des Bestellwesens mit dem Recht ihrer Routen. Der Menüpunkt ist ein Sammelpunkt über
// ihnen (menue.js): Wer nur Klassensätze bereitstellt oder nur Meldungen erledigt, erreicht seine
// Liste, ohne Bestellungen mit Preisen und Lieferanten zu sehen.

/** @type {{ id: string, label: string, recht: string }[]} */
export const BESTELLWESEN_REITER = [
	// GET /api/bestellungen, GET /api/bestellungen/zulauf, GET /api/bestellhistorie
	{ id: 'bestellungen', label: 'Bestellungen', recht: 'view_orders' },
	{ id: 'wareneingang', label: 'Wareneingang', recht: 'view_orders' },
	{ id: 'historie', label: 'Bestellhistorie', recht: 'view_orders' },
	// GET /api/reservierungen/klassensatz
	{ id: 'klassensaetze', label: 'Klassensatz-Reservierungen', recht: 'handle_requests' },
	// GET /api/anliegen/offen
	{ id: 'anliegen', label: 'Meldungen', recht: 'handle_reports' }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet mindestens einen Reiter. */
export const BESTELL_RECHTE = [...new Set(BESTELLWESEN_REITER.map((r) => r.recht))];

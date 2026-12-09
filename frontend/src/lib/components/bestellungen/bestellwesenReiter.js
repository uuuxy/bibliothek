// Die Reiter des Bestellwesens mit dem Recht ihrer Routen. Der Menüpunkt ist ein Sammelpunkt über
// ihnen (menue.js): Wer nur Klassensätze und Meldungen erledigt, erreicht die beiden Listen, ohne
// Bestellungen mit Preisen und Lieferanten zu sehen.

/** @type {{ id: string, label: string, recht: string }[]} */
export const BESTELLWESEN_REITER = [
	// GET /api/bestellungen, GET /api/bestellungen/zulauf, GET /api/bestellhistorie
	{ id: 'bestellungen', label: 'Bestellungen', recht: 'view_orders' },
	{ id: 'wareneingang', label: 'Wareneingang', recht: 'view_orders' },
	{ id: 'historie', label: 'Bestellhistorie', recht: 'view_orders' },
	// GET /api/reservierungen/klassensatz, GET /api/anliegen/offen
	{ id: 'klassensaetze', label: 'Klassensatz-Reservierungen', recht: 'handle_requests' },
	{ id: 'anliegen', label: 'Meldungen', recht: 'handle_requests' }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet mindestens einen Reiter. */
export const BESTELL_RECHTE = [...new Set(BESTELLWESEN_REITER.map((r) => r.recht))];

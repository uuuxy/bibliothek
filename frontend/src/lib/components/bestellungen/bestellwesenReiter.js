// Die Reiter des Bestellwesens mit den Rechten ihrer Routen; eines davon öffnet den Reiter (darfSehen).
// Der Menüpunkt ist ein Sammelpunkt über ihnen (menue.js): Wer nur Reservierungen oder nur Meldungen
// erledigt, erreicht seine Liste, ohne Bestellungen mit Preisen und Lieferanten zu sehen.

/** @type {{ id: string, label: string, permissions: string[] }[]} */
export const BESTELLWESEN_REITER = [
	// GET /api/bestellungen, GET /api/bestellungen/zulauf, GET /api/bestellhistorie
	{ id: 'bestellungen', label: 'Bestellungen', permissions: ['view_orders'] },
	{ id: 'wareneingang', label: 'Wareneingang', permissions: ['view_orders'] },
	{ id: 'historie', label: 'Bestellhistorie', permissions: ['view_orders'] },
	// GET /api/vormerkungen/zuruecklegen und /nicht-abgeholt, GET /api/reservierungen/klassensatz: Jede
	// Liste erscheint nur mit ihrem Recht.
	{
		id: 'reservierungen',
		label: 'Reservierungen',
		permissions: ['manage_vormerkungen', 'handle_requests']
	},
	// GET /api/anliegen/offen
	{ id: 'anliegen', label: 'Meldungen', permissions: ['handle_reports'] }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet mindestens einen Reiter. */
export const BESTELL_RECHTE = [...new Set(BESTELLWESEN_REITER.flatMap((r) => r.permissions))];

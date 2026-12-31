// Die Reiter von „Anfragen“ mit dem Recht ihrer Routen. Der Menüpunkt ist ein Sammelpunkt über ihnen
// (menue.js): Wer nur eine der Listen abarbeitet, erreicht sie ohne die anderen.

/** @type {{ id: string, label: string, recht: string }[]} */
export const ANFRAGEN_REITER = [
	// GET /api/vormerkungen/zuruecklegen, GET /api/vormerkungen/nicht-abgeholt
	{ id: 'vormerkungen', label: 'Reservierungen', recht: 'manage_vormerkungen' },
	// GET /api/reservierungen/klassensatz
	{ id: 'klassensaetze', label: 'Klassensätze', recht: 'handle_requests' },
	// GET /api/anliegen/offen
	{ id: 'meldungen', label: 'Meldungen', recht: 'handle_reports' }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet einen Reiter. */
export const ANFRAGEN_RECHTE = ANFRAGEN_REITER.map((r) => r.recht);

// Die Reiter von „Berichte“ mit dem Recht ihrer Routen. Der Menüpunkt ist ein Sammelpunkt über
// ihnen (menue.js): Hinge er an einem der Rechte, verlöre, wer nur das andere hat, seine Tür.

/** @type {{ id: string, label: string, recht: string }[]} */
export const BERICHTE_REITER = [
	// GET /api/bestand/zugangsbuch, /abgangsbuch und /schulbuecher
	{ id: 'zugangsbuch', label: 'Zugangsbuch', recht: 'view_stock_books' },
	{ id: 'abgangsbuch', label: 'Abgangsbuch', recht: 'view_stock_books' },
	{ id: 'schulbuchbestand', label: 'Schulbuch-Bestand', recht: 'view_stock_books' },
	// GET /api/bestellhistorie/bericht
	{ id: 'bestellberichte', label: 'Bestellberichte', recht: 'view_orders' },
	// GET /api/statistiken
	{ id: 'statistiken', label: 'Statistiken', recht: 'view_stats' }
];

/** Eines davon öffnet den Menüpunkt, denn jedes öffnet mindestens einen Reiter. */
export const BERICHTE_RECHTE = [...new Set(BERICHTE_REITER.map((r) => r.recht))];

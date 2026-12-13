// Die Reiter von „Systematik & Schlagworte“ mit den Rechten der Routen dahinter; ein Reiter braucht
// jedes seiner Rechte. Der Menüpunkt ist ein Sammelpunkt über ihnen (menue.js).

/** @type {{ id: string, label: string, rechte: string[] }[]} */
export const SYSTEMATIK_REITER = [
	// Gepflegt wird mit edit_systematik; die Fächer und die Bücher einer Signatur liest der Server nur
	// mit view_books. Ein Reiter ohne beides wäre eine Tür ins Leere.
	{ id: 'signaturen', label: 'Signaturen', rechte: ['edit_systematik', 'view_books'] },
	{ id: 'faecher', label: 'Fächer', rechte: ['edit_systematik', 'view_books'] },
	// GET /api/schlagworte/pflege
	{ id: 'schlagworte', label: 'Schlagworte', rechte: ['edit_keywords'] }
];

/** Eines davon öffnet den Menüpunkt; fehlt zu edit_systematik view_books, nennt die Seite es. */
export const SYSTEMATIK_RECHTE = ['edit_systematik', 'edit_keywords'];

/**
 * Wo das Exemplar steht oder hingehört, für die Zeile unter dem Titel.
 * @param {{ signatur?: string, standort?: string }} e
 */
export const platzTeile = (e) => [
	e.signatur && `Signatur ${e.signatur}`,
	e.standort && `Standort ${e.standort}`
];

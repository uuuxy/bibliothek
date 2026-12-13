/**
 * Der Bereich einer neuen Inventur, wie der Start-Dialog ihn gewählt hat, in der Form, in der er an
 * den Server geht (POST /api/inventur/start). Reicht die Wahl noch nicht, steht in `fehlt` der Satz
 * dazu, und es gibt keine Nutzlast.
 * @param {{ art: string, signatur: string, fach: string, jahrgang: string | number }} wahl
 * @returns {{
 *   nutzlast?: { type: string, signatur?: string, subject?: string, grade?: number },
 *   fehlt?: string
 * }}
 */
export function bereichNutzlast({ art, signatur, fach, jahrgang }) {
	if (art === 'signature') {
		const text = signatur.trim();
		if (!text) return { fehlt: 'Bitte wähle eine Signatur aus' };
		return { nutzlast: { type: art, signatur: text } };
	}
	if (art === 'filter') {
		if (!fach && !jahrgang) return { fehlt: 'Bitte wähle mindestens ein Fach oder eine Klasse' };
		return {
			nutzlast: {
				type: art,
				...(fach && { subject: fach }),
				...(jahrgang && { grade: Number(jahrgang) })
			}
		};
	}
	return { nutzlast: { type: art } };
}

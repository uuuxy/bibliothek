import { bucheOhneAkte } from './ohneAkte.js';

/**
 * „Gefunden, zurückbuchen“ an einem gesuchten Buch unter „Meldungen“: dieselbe Tür wie der Scan an
 * der Theke, ohne geöffneten Leser. Dann bucht der Server die Rückgabe dessen, der das Buch hatte, samt
 * Vormerkung. Geliefert werden der Satz für die Meldung unten und, wenn jemand auf das Buch wartet, das
 * Exemplar für den Dialog „Ins Abholfach legen“.
 * @param {{ titel_text: string, barcode_id?: string }} meldung die Zeile der Liste
 * @returns {Promise<{ fehler: string } | { satz: string, abholfach: import('../../stores/abholfach.svelte.js').ImAbholfach[] }>}
 */
export async function bucheGefunden(meldung) {
	const erg = await bucheOhneAkte(meldung.barcode_id ?? '', 'Nicht zurückgebucht');
	if ('fehler' in erg) return erg;
	const { type, book } = erg.antwort;
	// Eine andere Antwort heißt: Unter der Nummer steht kein verliehenes Buch mehr, etwa weil das
	// Etikett neu gedruckt wurde. Gebucht ist dann nichts, außer jemand wartet auf das Buch: Dann
	// liegt es jetzt für ihn bereit („abholfach“).
	if (type !== 'rueckgabe' && type !== 'abholfach') {
		return { fehler: 'Nicht zurückgebucht, zur Nummer gehört kein verliehenes Buch' };
	}
	const titel = book?.titel ?? meldung.titel_text;
	return {
		satz: type === 'rueckgabe' ? `„${titel}“ zurückgebucht` : `„${titel}“ war schon zurück`,
		abholfach: erg.abholfach
	};
}

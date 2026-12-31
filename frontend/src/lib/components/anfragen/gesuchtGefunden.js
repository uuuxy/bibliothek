import { apiClient, leseApiFehler } from '../../apiFetch.js';

/**
 * „Gefunden, zurückbuchen“ an einem gesuchten Buch unter „Meldungen“: dieselbe Tür wie der Scan an
 * der Theke (POST /api/action), ohne geöffneten Leser. Dann bucht der Server die Rückgabe dessen, der
 * das Buch hatte, samt Vormerkung (service.NimmZurueck). Geliefert werden der Satz für die Meldung
 * unten und, wenn jemand auf das Buch wartet, das Exemplar für den Dialog „Ins Abholfach legen“.
 * @param {{ titel_text: string, barcode_id?: string }} meldung die Zeile der Liste
 * @returns {Promise<{ fehler: string } | { satz: string, abholfach: { barcode_id: string, titel: string, abholfach: string }[] }>}
 */
export async function bucheGefunden(meldung) {
	const res = await apiClient.post('/api/action', {
		query: meldung.barcode_id,
		idempotency_key: crypto.randomUUID()
	});
	if (!res.ok) return { fehler: await leseApiFehler(res, 'Nicht zurückgebucht') };
	const d = await res.json();
	// Eine andere Antwort heißt: Unter der Nummer steht kein verliehenes Buch mehr, etwa weil das
	// Etikett neu gedruckt wurde. Gebucht ist dann nichts, außer jemand wartet auf das Buch: Dann
	// liegt es jetzt für ihn bereit („abholfach“).
	if (d.type !== 'rueckgabe' && d.type !== 'abholfach') {
		return { fehler: 'Nicht zurückgebucht, zur Nummer gehört kein verliehenes Buch' };
	}
	const titel = d.book?.titel ?? meldung.titel_text;
	return {
		satz: d.type === 'rueckgabe' ? `„${titel}“ zurückgebucht` : `„${titel}“ war schon zurück`,
		abholfach: d.has_vormerkung
			? [
					{
						barcode_id: meldung.barcode_id ?? '',
						titel: d.vormerkung_titel || titel,
						abholfach: d.vormerkung_user ?? ''
					}
				]
			: []
	};
}

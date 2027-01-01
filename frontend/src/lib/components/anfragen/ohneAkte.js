import { apiClient, leseApiFehler } from '../../apiFetch.js';

/**
 * Bucht eine Nummer an der Tür der Theke (POST /api/action) ohne offene Akte: Ausgeliehen wird dabei nie. Ein
 * verliehenes Buch nimmt der Server zurück, ein freies legt er für den Ersten zurück, der darauf wartet
 * (service.NimmZurueck).
 * @param {string} nummer
 * @param {string} ersatz der Satz, wenn kein Grund dabeisteht, etwa beim Neustart des Servers
 * @returns {Promise<{ fehler: string } | { antwort: any, abholfach: import('../../stores/abholfach.svelte.js').ImAbholfach[] }>}
 *   abholfach nennt das Buch für den Dialog „Ins Abholfach legen“, leer, wenn niemand darauf wartet
 */
export async function bucheOhneAkte(nummer, ersatz) {
	const res = await apiClient.post('/api/action', {
		query: nummer,
		idempotency_key: crypto.randomUUID()
	});
	if (!res.ok) return { fehler: await leseApiFehler(res, ersatz) };
	const antwort = await res.json();
	return {
		antwort,
		abholfach: antwort.has_vormerkung
			? [
					{
						barcode_id: antwort.book?.barcode_id ?? nummer,
						titel: antwort.vormerkung_titel || antwort.book?.titel || '',
						abholfach: antwort.vormerkung_user ?? ''
					}
				]
			: []
	};
}

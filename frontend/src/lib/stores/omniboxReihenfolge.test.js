import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import 'fake-indexeddb/auto';

// Kommt der Server nach einem Ausfall zurück, gehen neue Scans wieder direkt hinaus, während
// Buchungen von vorher noch auf dem Rechner warten. Überholt dabei eine Rückgabe die Ausleihe
// desselben Buchs, bleibt sie ohne Wirkung, und danach steht das Buch bei einem Kind, das es
// abgegeben hat. Geprüft wird der Weg des Scans bis zum Versand, mit der echten Warteschlange.
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiClient } from '../apiFetch.js';
import { serverAntwort } from '../serverAntwort.js';
import { omniboxStore as theke } from './omnibox.svelte.js';
import { thekeLeeren } from './thekeLeeren.js';
import { offlineSync } from './offlineSync.svelte.js';
import {
	ladeWarteschlange,
	dequeueOfflineAction,
	enqueueOfflineAction
} from './offlineWarteschlange.js';
import { meldeWarteschlange } from './fensterSignale.js';

/** Was den Server erreicht hat, in der Reihenfolge der Ankunft. @type {string[]} */
let angekommen = [];

/**
 * Der Server: Er bucht die Warteschlange mit `nachbuchen` und jeden Scan am Netz. Ein Status
 * statt eines Ergebnisses beantwortet die ganze Warteschlange damit.
 * @param {{ nachbuchen?: (barcode: string) => string, status?: number }} [verhalten]
 */
function serverLaeuft({ nachbuchen = () => 'ausgeliehen', status = 200 } = {}) {
	vi.mocked(apiClient.post).mockImplementation(async (pfad, rumpf) => {
		if (pfad === '/api/action') {
			angekommen.push(`Scan ${rumpf.query}`);
			const person = { id: 'k-7', vorname: 'Anna', nachname: 'Beispiel', klasse: '5a' };
			if (rumpf.query.startsWith('S-'))
				return serverAntwort(200, { type: 'student', student: person });
			return serverAntwort(200, { type: 'rueckgabe', book: { titel: 'Mathematik 7' } });
		}
		if (status !== 200) return serverAntwort(status, { error: 'So nicht' });
		const ergebnisse = rumpf.eintraege.map((/** @type {any} */ e) => {
			angekommen.push(`Nachbuchung ${e.barcode}`);
			return { schluessel: e.schluessel, ergebnis: nachbuchen(e.barcode) };
		});
		return serverAntwort(200, { uhr_versatz_sekunden: 0, ergebnisse });
	});
}

const serverWeg = () => vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed'));

/** @param {string} nummer */
async function scanne(nummer) {
	theke.eingabe = nummer;
	await theke.fuehreAktionAus(null, null);
}

/**
 * `storage` feuert nur in den anderen Fenstern: hier von Hand, mit dem, was das Signal schreibt.
 * @param {() => void} signal
 */
function ausDemAnderenFenster(signal) {
	const schreibt = vi.spyOn(Storage.prototype, 'setItem');
	signal();
	const [key, newValue] = schreibt.mock.calls[0];
	schreibt.mockRestore();
	window.dispatchEvent(new StorageEvent('storage', { key, newValue }));
}

const wartend = async () => (await ladeWarteschlange()).map((e) => `${e.art} ${e.barcode}`);

describe('Was auf dem Rechner wartet, geht vor dem nächsten Scan hinaus', () => {
	beforeEach(async () => {
		for (const e of await ladeWarteschlange()) await dequeueOfflineAction(e.id);
		await offlineSync.zaehleNeu();
		vi.clearAllMocks();
		vi.spyOn(console, 'warn').mockImplementation(() => {});
		// Die Warteschlange ordnet nach dem Zeitpunkt des Scans, und im Test fallen zwei in dieselbe
		// Millisekunde.
		let uhr = Date.now();
		vi.spyOn(Date, 'now').mockImplementation(() => ++uhr);
		angekommen = [];
		thekeLeeren();
		serverWeg();
		theke.aktiverLeser = { id: 'k-7', vorname: 'Anna', nachname: 'Beispiel' };
		await scanne('B-1');
		theke.aktiverLeser = null;
		expect(await wartend(), 'Ausgangslage').toEqual(['ausleihe B-1']);
	});
	afterEach(() => {
		theke.stoppeZeitgeber();
		vi.restoreAllMocks();
	});

	it('die Rückgabe desselben Buchs kommt nach der Ausleihe an', async () => {
		serverLaeuft();
		await scanne('B-1');
		expect(angekommen).toEqual(['Nachbuchung B-1', 'Scan B-1']);
		expect(await wartend()).toEqual([]);
	});

	it('auch ein Scan, der schon in der Reihe steht, kommt nach dem abgelegten', async () => {
		serverLaeuft();
		await offlineSync.starteAbgleich();
		angekommen = [];
		vi.mocked(apiClient.post).mockRejectedValueOnce(new TypeError('Failed'));
		const abgelegt = scanne('B-3');
		const inDerReihe = scanne('B-4');
		await Promise.all([abgelegt, inDerReihe]);
		expect(angekommen).toEqual(['Nachbuchung B-3', 'Scan B-4']);
	});

	it('ist der Server noch weg, kommt der Scan ohne zweite Anfrage dazu', async () => {
		vi.mocked(apiClient.post).mockClear();
		await scanne('B-2');
		expect(await wartend()).toEqual(['ausleihe B-1', 'rueckgabe B-2']);
		expect(apiClient.post, 'eine zweite wartete noch einmal bis zu 10 s').toHaveBeenCalledOnce();
	});

	it.each([423, 502, 503, 504])('auch bei einer Antwort %i kommt er dazu', async (status) => {
		serverLaeuft({ status });
		await scanne('B-2');
		expect(await wartend()).toEqual(['ausleihe B-1', 'rueckgabe B-2']);
		expect(angekommen).toEqual([]);
	});

	it('bucht der Server die Ausleihe gerade noch, wartet nur dasselbe Buch', async () => {
		serverLaeuft({ nachbuchen: (b) => (b === 'B-1' ? 'wiederholen' : 'zurueckgegeben') });
		await scanne('B-2');
		expect(angekommen).toEqual(['Nachbuchung B-1', 'Scan B-2']);
		await scanne('B-1');
		expect(await wartend()).toEqual(['ausleihe B-1', 'rueckgabe B-1']);
		expect(angekommen.filter((a) => a === 'Scan B-1')).toEqual([]);
	});

	it.each([
		[400, 'B-1'],
		[403, 'B-1'],
		[500, 'B-2']
	])('nimmt er die Warteschlange mit %i nicht an, bucht die Theke weiter', async (status, buch) => {
		serverLaeuft({ status });
		await scanne(buch);
		expect(angekommen).toEqual([`Scan ${buch}`]);
		expect(await wartend()).toEqual(['ausleihe B-1']);
	});

	it('erst die Warteschlange, dann der gemerkte Ausweis, dann das Buch', async () => {
		await scanne('S-7');
		expect(theke.offlineAusweis).toBe('S-7');
		serverLaeuft();
		await scanne('B-2');
		expect(angekommen).toEqual(['Nachbuchung B-1', 'Scan S-7', 'Scan B-2']);
	});

	// Zwei Fenster eines Browsers teilen die Warteschlange, aber nicht die gezählte Zahl. Ohne das
	// Signal ginge die Rückgabe in diesem Fenster an der Ausleihe vorbei, die das andere abgelegt hat.
	it('auch was ein anderes Fenster abgelegt hat, geht vor', async () => {
		serverLaeuft();
		await offlineSync.starteAbgleich();
		const abmelden = offlineSync.init();
		angekommen = [];
		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'ausleihe',
			barcode: 'B-9',
			leser_id: 'k-7',
			gescannt_am: Date.now()
		});
		expect(offlineSync.wartendeAnzahl, 'dieses Fenster weiß davon noch nichts').toBe(0);
		ausDemAnderenFenster(meldeWarteschlange);
		await vi.waitFor(() => expect(offlineSync.wartendeAnzahl).toBe(1));
		abmelden();

		await scanne('B-9');
		expect(angekommen).toEqual(['Nachbuchung B-9', 'Scan B-9']);
	});

	it('wird die Theke beim Warten geleert, geht das Buch nie ohne den gemerkten Ausweis hinaus', async () => {
		await scanne('S-7');
		serverLaeuft();
		const nachbuchen = vi.mocked(apiClient.post).getMockImplementation();
		vi.mocked(apiClient.post).mockImplementation(async (pfad, rumpf, optionen) => {
			if (pfad !== '/api/action') thekeLeeren();
			return /** @type {any} */ (nachbuchen)(pfad, rumpf, optionen);
		});
		await scanne('B-2');
		expect(angekommen).toEqual(['Nachbuchung B-1']);
		expect(await ladeWarteschlange()).toMatchObject([{ barcode: 'B-2', ausweis_barcode: 'S-7' }]);
	});
});

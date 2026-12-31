import 'fake-indexeddb/auto';
import { describe, it, expect, vi, beforeEach } from 'vitest';

// Die Attrappe behält leseApiFehler: Damit liest der Abgleich den Grund einer Ablehnung.
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { apiClient } from '../apiFetch.js';
import {
	enqueueOfflineAction,
	ladeWarteschlange,
	dequeueOfflineAction
} from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import { serverAntwort } from '../serverAntwort.js';

/** Einträge in Format 2, wie schnappschuss() sie im Omnibox-Store baut. */
let zaehler = 0;
/** @param {string} barcode @param {string} schuelerId */
const ausleihe = (barcode, schuelerId) => ({
	id: crypto.randomUUID(),
	art: /** @type {const} */ ('ausleihe'),
	barcode,
	leser_id: schuelerId,
	gescannt_am: ++zaehler
});
/** @param {string} barcode */
const rueckgabe = (barcode) => ({
	id: crypto.randomUUID(),
	art: /** @type {const} */ ('rueckgabe'),
	barcode,
	leser_id: null,
	gescannt_am: ++zaehler
});

async function clearQueue() {
	for (const item of await ladeWarteschlange()) {
		await dequeueOfflineAction(item.id);
	}
}

/**
 * Antwortet wie die Nachbuch-Tuer: je Eintrag ein Ergebnis, gebaut AUS DEM GESENDETEN
 * RUMPF statt aus einer geratenen Reihenfolge. Die Warteschlange ordnet nach
 * Scan-Zeitpunkt, und zwei Eintraege derselben Millisekunde sind nicht geordnet — ein
 * Test, der die Reihenfolge raet, misst die falsche Zeile.
 *
 * @param {(eintrag: any) => any} jeEintrag Ergebnis-Objekt ohne `schluessel`
 */
function antworte(jeEintrag) {
	return /** @type {any} */ (
		async (/** @type {any} */ _pfad, /** @type {any} */ rumpf) => ({
			ok: true,
			json: async () => ({
				uhr_versatz_sekunden: 0,
				ergebnisse: rumpf.eintraege.map((/** @type {any} */ e) => ({
					schluessel: e.schluessel,
					...jeEintrag(e)
				}))
			})
		})
	);
}

/** Das haeufigste Ergebnis: gebucht wie gescannt. */
const wieGescannt = (/** @type {any} */ e) => ({
	ergebnis: e.absicht === 'ausleihe' ? 'ausgeliehen' : 'zurueckgegeben',
	daten: { type: e.absicht }
});

// Die Offline-Queue ist der riskante Teil des PWA-Verhaltens — bewusst als
// Unit-Test statt E2E (Service-Worker-Offline-Simulation ist CI-flaky).
describe('offlineWarteschlange', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	it('reiht Aktionen mit eindeutigen Idempotenz-Keys ein und entfernt gezielt', async () => {
		await enqueueOfflineAction(rueckgabe('B-1'));
		await enqueueOfflineAction(ausleihe('B-2', 'schueler-1'));

		const q = await ladeWarteschlange();
		expect(q).toHaveLength(2);
		expect(new Set(q.map((i) => i.id)).size).toBe(2);

		const checkout = q.find((i) => i.art === 'ausleihe');
		expect(checkout?.leser_id).toBe('schueler-1');

		await dequeueOfflineAction(q[0].id);
		expect(await ladeWarteschlange()).toHaveLength(1);
	});
});

describe('offlineSync.starteAbgleich', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	// Seit dem 16.09.2026 geht der Sync an die NACHBUCH-Tuer. Die alte Stapel-Tuer war
	// nie die vorgesehene: Sie kennt weder den Scan-Zeitpunkt noch den Schluessel als
	// Buchungssperre noch einen offline gescannten Ausweis.
	it('sendet die Portion an die Nachbuch-Tuer und leert sie bei Erfolg', async () => {
		await enqueueOfflineAction(ausleihe('B-100', 'schueler-42'));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		const [pfad, rumpf] = vi.mocked(apiClient.post).mock.calls[0];
		expect(pfad).toBe('/api/action/nachbuchen');
		// Die Sendezeit gehoert zur Portion, nicht zum Eintrag: Aus ihr rechnet der Server
		// den Uhrversatz dieses Rechners.
		expect(rumpf.gesendet_am).toMatch(/^\d{4}-\d{2}-\d{2}T/);
		expect(rumpf.eintraege).toHaveLength(1);
		expect(rumpf.eintraege[0]).toMatchObject({
			barcode: 'B-100',
			absicht: 'ausleihe',
			leser_id: 'schueler-42',
			schluessel: expect.any(String)
		});
		expect(rumpf.eintraege[0].gescannt_am).toMatch(/^\d{4}-\d{2}-\d{2}T/);
		expect(await ladeWarteschlange()).toHaveLength(0);
		expect(offlineSync.wartendeAnzahl).toBe(0);
	});

	it('wirft fachlich Abgelehntes (nicht_gebucht) aus der Queue statt endlos zu haengen', async () => {
		await enqueueOfflineAction(rueckgabe('B-KAPUTT'));
		vi.mocked(apiClient.post).mockImplementation(
			antworte(() => ({ ergebnis: 'nicht_gebucht', grund: 'Barcode nicht gefunden' }))
		);

		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange()).toHaveLength(0);
	});

	it('behält die Queue, wenn die Anfrage selbst scheitert (z. B. 502)', async () => {
		await enqueueOfflineAction(rueckgabe('B-200'));

		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 502 }));

		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange()).toHaveLength(1);
		// 502 heißt „der Server kommt gleich wieder" — nichts anzusagen, die nächste Runde
		// läuft in einer Minute.
		expect(offlineSync.abgelehnt).toBeNull();
	});

	// Warten hilft nicht bei einer Antwort, die sich von selbst nicht ändert
	// (Rasterdurchgang 16.09.2026): 403, weil der gerade angemeldete Mensch
	// nicht buchen darf. Bis hierher endete die Runde genauso still wie bei 502 und lief
	// jede Minute erneut ins Leere; im Band stand weiter nur „noch nicht im System".
	it('merkt sich eine Ablehnung, bei der Warten nicht hilft (403)', async () => {
		await enqueueOfflineAction(rueckgabe('B-201'));

		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 403 }));

		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange(), 'die Vorgänge bleiben gespeichert').toHaveLength(1);
		expect(offlineSync.abgelehnt?.status).toBe(403);
	});

	// Wer die Bibliothek verständigt, nennt den Grund des Servers, nicht nur „lässt sich nicht buchen".
	it('merkt sich zur Ablehnung den Grund des Servers', async () => {
		await enqueueOfflineAction(rueckgabe('B-205'));
		vi.mocked(apiClient.post).mockResolvedValue(
			serverAntwort(400, { error: 'Höchstens 50 Einträge je Aufruf' })
		);

		await offlineSync.starteAbgleich();
		expect(offlineSync.abgelehnt).toEqual({
			status: 400,
			grund: 'Höchstens 50 Einträge je Aufruf'
		});
	});

	// 423 heißt „gesperrt nach Inaktivität": Nach dem Aufschließen geht derselbe Stapel durch.
	// Als Ablehnung angesagt stünde im Band „lässt sich nicht buchen", obwohl nur das Passwort fehlt.
	it('behält die Queue bei 423 und sagt keine Ablehnung an', async () => {
		await enqueueOfflineAction(rueckgabe('B-203'));

		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 423 }));

		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange(), 'die Vorgänge bleiben gespeichert').toHaveLength(1);
		expect(offlineSync.abgelehnt).toBeNull();
	});

	// Die Sperre nach Inaktivität wartet auf das Ende der Übertragung (leerlaufSperre). Liefe der
	// zweite Aufruf sofort zurück, sperrte sie mitten im Stapel.
	it('ein zweiter Aufruf während eines Laufs wartet auf dessen Ende', async () => {
		await enqueueOfflineAction(rueckgabe('B-204'));
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValue(
			/** @type {any} */ (new Promise((fertig) => (antworte = fertig)))
		);

		const erster = offlineSync.starteAbgleich();
		let zweiterFertig = false;
		const zweiter = offlineSync.starteAbgleich().then(() => {
			zweiterFertig = true;
		});
		await new Promise((fertig) => setTimeout(fertig, 20));
		expect(zweiterFertig, 'der Lauf ist noch unterwegs').toBe(false);

		antworte({ ok: false, status: 502 });
		await Promise.all([erster, zweiter]);
		expect(zweiterFertig).toBe(true);
	});

	it('vergisst die Ablehnung, sobald ein Stapel wieder durchgeht', async () => {
		await enqueueOfflineAction(rueckgabe('B-202'));
		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 403 }));
		await offlineSync.starteAbgleich();
		expect(offlineSync.abgelehnt?.status).toBe(403);

		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ ergebnisse: [] }) })
		);
		await offlineSync.starteAbgleich();
		expect(offlineSync.abgelehnt).toBeNull();
	});
});

// Was der Server ABLEHNT, darf nicht spurlos verschwinden (Rasterdurchgang 06.09.2026).
//
// Dass ein 4xx nicht ewig wiederholt wird, ist richtig — der Server hat fachlich
// entschieden. Falsch war, dass es niemand erfuhr: Der Eintrag flog aus der
// Warteschlange, der Zähler ging auf 0, und der Erfolgston lief. Eine Klasse gibt 18
// Bücher offline zurück, vier werden abgelehnt (abgeriebenes Etikett, gesperrter Schüler,
// falscher Zustand) — die Ausleihen bleiben offen und laufen ins Mahnwesen.
describe('offlineSync: abgelehnte Vorgänge', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	it('meldet abgelehnte Scans mit Barcode, statt sie still zu löschen', async () => {
		await enqueueOfflineAction(rueckgabe('B-10234'));
		await enqueueOfflineAction(rueckgabe('B-10243')); // Etikett abgerieben, gibt es nicht
		// Die Antwort wird aus dem Payload gebaut: Die Reihenfolge in der Warteschlange
		// hängt am Zeitstempel, und zwei Einträge derselben Millisekunde sind nicht
		// geordnet. Ein Test, der die Reihenfolge rät, misst die falsche Zeile.
		vi.mocked(apiClient.post).mockImplementation(
			antworte((e) =>
				e.barcode === 'B-10243'
					? { ergebnis: 'nicht_gebucht', grund: 'Barcode nicht gefunden' }
					: wieGescannt(e)
			)
		);

		await offlineSync.starteAbgleich();

		expect(await ladeWarteschlange(), 'die Warteschlange ist geleert').toHaveLength(0);
		const meldungen = vi.mocked(melde).mock.calls.map((c) => String(c[0]));
		expect(meldungen.join(' | ')).toContain('B-10243');
		expect(meldungen.join(' | '), 'der angenommene Scan gehört nicht in die Warnung').not.toContain(
			'B-10234'
		);
	});

	it('schweigt, wenn alles angenommen wurde (Gegenprobe)', async () => {
		await enqueueOfflineAction(rueckgabe('B-10234'));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));
		await offlineSync.starteAbgleich();
		expect(vi.mocked(melde)).not.toHaveBeenCalled();
	});
});

// Eine nachgesendete Ausleihe trägt ihre Person als active_leser_id mit.
// Seit Migration 125 ist das EIN Feld — vorher schickte der Payload-Bauer für eine
// Lehrkraft gar nichts, und der Server buchte aus der Ausleihe still eine Rückgabe.
describe('offlineSync: die Ausleihe trägt ihren Leser mit', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	/** @param {string | null} leserID */
	async function sendeAusleiheMit(leserID) {
		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'ausleihe',
			barcode: 'B-10236',
			leser_id: leserID,
			gescannt_am: ++zaehler
		});
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));
		await offlineSync.starteAbgleich();
		return vi.mocked(apiClient.post).mock.calls[0][1].eintraege[0];
	}

	it('schickt leser_id — auch für einen Kollegen', async () => {
		const e = await sendeAusleiheMit('leser-3');
		expect(e.leser_id, 'ohne Person bucht der Server eine Rückgabe').toBe('leser-3');
	});

	// Gegenprobe: Ohne Person darf das Feld NICHT mitgehen — sonst würde eine Rückgabe zur
	// Ausleihe an niemanden.
	it('schickt ohne Person kein Feld', async () => {
		const e = await sendeAusleiheMit(null);
		expect(e.leser_id).toBeUndefined();
	});

	// Daran nimmt der Server ein Buch zurück, das schon vor dem Besuch auf dem Konto lag, wie am
	// Netz (nachbuchen_buchen.go). Die Warteschlange liest jeden Eintrag beim Laden neu ein
	// (normalisiereEintrag) und darf das Feld dabei nicht verlieren.
	it('schickt mit einer Ausleihe die Dauer des Besuchs', async () => {
		await enqueueOfflineAction({ ...ausleihe('B-10237', 'leser-3'), besuch_seit_ms: 20000 });
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));
		await offlineSync.starteAbgleich();
		const e = vi.mocked(apiClient.post).mock.calls[0][1].eintraege[0];
		expect(e.besuch_seit_ms, 'ohne sie bliebe ein abgegebenes Buch auf dem Konto').toBe(20000);
	});
});

// Erledigt ist nur, was der Server WIE GESCANNT gebucht hat. Bis
// zum 15.09.2026 galt als erledigt: success, jeder 4xx außer 429 und „Server nannte den Index
// nicht"; der Antworttyp wurde nie mit der Absicht verglichen, und ein liegengebliebener
// Eintrag (5xx, 429) wurde ohne Pause sofort erneut gesendet.
describe('offlineSync: erledigt nur, was wie gescannt gebucht wurde', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	it('Schweigen des Servers (kein Ergebnis zum Index) ist kein Erfolg', async () => {
		await enqueueOfflineAction(rueckgabe('B-10234'));
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ ergebnisse: [] }) })
		);
		await offlineSync.starteAbgleich();
		expect(
			await ladeWarteschlange(),
			'der Eintrag bleibt, bis der Server ihn beantwortet'
		).toHaveLength(1);
		expect(apiClient.post, 'keine Endlosschleife: die Runde endet').toHaveBeenCalledTimes(1);
	});

	it('Rückgabe gescannt, Ausleihe gebucht: ausgebucht UND gemeldet, mit Barcode und beiden Typen', async () => {
		await enqueueOfflineAction(rueckgabe('B-10234'));
		vi.mocked(apiClient.post).mockImplementation(
			antworte(() => ({ ergebnis: 'bereits_gebucht', daten: { type: 'ausleihe' } }))
		);
		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange(), 'endgueltig entschieden, also ausgebucht').toHaveLength(0);
		const meldungen = vi
			.mocked(melde)
			.mock.calls.map((c) => String(c[0]))
			.join(' | ');
		expect(meldungen).toContain('B-10234');
		expect(meldungen).toMatch(/Ausleihe/);
		expect(meldungen).toMatch(/Rückgabe/);
	});

	// Ein Scan mit Person nimmt zurück, was schon auf ihrem Konto lag: Am Netz hätte derselbe
	// Scan es ebenso getan, eine Abweichung ist das nicht.
	it('Ausleihe mit Person gescannt, Rückgabe gebucht: still ausgebucht', async () => {
		await enqueueOfflineAction(ausleihe('B-10234', 'schueler-7'));
		vi.mocked(apiClient.post).mockImplementation(
			antworte(() => ({ ergebnis: 'zurueckgegeben', daten: { type: 'rueckgabe' } }))
		);
		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange()).toHaveLength(0);
		expect(melde).not.toHaveBeenCalled();
	});

	it('wie gescannt gebucht: still ausgebucht', async () => {
		await enqueueOfflineAction(ausleihe('B-10234', 'schueler-7'));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));
		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange()).toHaveLength(0);
		expect(melde).not.toHaveBeenCalled();
	});

	// „wiederholen" ist das einzige der neun Woerter, das NICHT endgueltig ist: Der Server
	// war nicht erreichbar, oder derselbe Schluessel wird gerade gebucht.
	it('„wiederholen" bleibt liegen, und die Runde endet, statt sofort erneut zu senden', async () => {
		await enqueueOfflineAction(rueckgabe('B-10234'));
		vi.mocked(apiClient.post)
			.mockImplementationOnce(
				antworte(() => ({ ergebnis: 'wiederholen', grund: 'Server nicht erreichbar' }))
			)
			.mockImplementation(antworte(wieGescannt));
		await offlineSync.starteAbgleich();
		expect(apiClient.post, 'ein Versuch je Runde').toHaveBeenCalledTimes(1);
		expect(await ladeWarteschlange(), 'der Eintrag wartet auf die nächste Runde').toHaveLength(1);
	});
});

// Der Offline-Scan mit geladenem Schüler ist eine AUSLEIHE, keine Rückgabe
// (Rasterdurchgang 06.09.2026). Bis dahin legte die Omnibox jeden Offline-Scan als
// „checkin" ab, und der Payload-Bauer schickte `active_leser_id` nur bei „checkout" —
// einem Typ, den niemand je einreihte. Der Server las das Schweigen als Rückgabe: Das
// Buch war schon draußen, die Rückgabe scheiterte, der Eintrag flog aus der Warteschlange.
describe('offlineSync: Ausleihe trägt den Schüler mit', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	it('schickt leser_id für eine offline gespeicherte Ausleihe', async () => {
		await enqueueOfflineAction(ausleihe('B-10234', 'schueler-7'));
		await enqueueOfflineAction(rueckgabe('B-10235'));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		const eintraege = vi.mocked(apiClient.post).mock.calls[0][1].eintraege;
		const mitSchueler = eintraege.find((/** @type {any} */ e) => e.barcode === 'B-10234');
		const ohneSchueler = eintraege.find((/** @type {any} */ e) => e.barcode === 'B-10235');
		expect(mitSchueler.leser_id, 'ohne Schüler bucht der Server eine Rückgabe').toBe('schueler-7');
		expect(ohneSchueler.leser_id).toBeUndefined();
	});
});

// Was nur die Nachbuch-Tuer kann — und was der alte Stapel-Sync nie konnte.
describe('offlineSync: die Nachbuch-Tuer', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	// „umgebucht" heisst: Das Buch lag bei jemand anderem, wurde dort zurueckgenommen und
	// neu ausgeliehen. Ein Buch hat die Person gewechselt — das gehoert gesagt.
	it('meldet ein umgebuchtes Exemplar mit Barcode', async () => {
		await enqueueOfflineAction(ausleihe('B-10234', 'schueler-7'));
		vi.mocked(apiClient.post).mockImplementation(
			antworte(() => ({ ergebnis: 'umgebucht', daten: { type: 'ausleihe' } }))
		);

		await offlineSync.starteAbgleich();

		expect(await ladeWarteschlange(), 'endgueltig entschieden').toHaveLength(0);
		const meldungen = vi
			.mocked(melde)
			.mock.calls.map((c) => String(c[0]))
			.join(' | ');
		expect(meldungen).toContain('B-10234');
		expect(meldungen).toMatch(/jemand anderem/);
	});

	// Die Uhr des Theken-Rechners wird oft in dem Moment korrigiert, in dem das Netz
	// zurueckkommt — also zwischen Scan und Versand. Der Server rechnet den Scan-Zeitpunkt
	// ueber den Versatz zur Sendezeit um; passt der Scan-Zeitpunkt nicht zur Sendezeit,
	// ist die Umrechnung falsch, und Frist und Mahnwesen rechnen ab dem falschen Tag.
	it('rechnet den Scan-Zeitpunkt aus dem Uhr-Anker, wenn die Wanduhr gesprungen ist', async () => {
		const jetztMono = Math.round(performance.now());
		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'rueckgabe',
			barcode: 'B-10234',
			leser_id: null,
			// Die gespeicherte Wanduhr-Zeit ist um zwei Stunden falsch — so, wie sie eine
			// ungestellte Theken-Uhr liefert.
			gescannt_am: Date.now() - 2 * 60 * 60 * 1000,
			// Der Anker sagt die Wahrheit: Der Scan war vor 5 Sekunden, in DIESEM Seitenaufruf.
			mono: jetztMono - 5000,
			ursprung: Math.round(performance.timeOrigin ?? 0)
		});
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		const rumpf = vi.mocked(apiClient.post).mock.calls[0][1];
		const gescannt = new Date(rumpf.eintraege[0].gescannt_am).getTime();
		const gesendet = new Date(rumpf.gesendet_am).getTime();
		// Der Abstand zwischen Scan und Versand ist rund 5 Sekunden, nicht zwei Stunden.
		expect(gesendet - gescannt).toBeGreaterThanOrEqual(4000);
		expect(gesendet - gescannt).toBeLessThan(15000);
	});

	// Ohne Anker (Eintrag aus einem frueheren Seitenaufruf oder aus einer eingespielten
	// Sicherung) gilt der gespeicherte Wert — dort gibt es nichts Besseres, und Raten
	// waere schlechter als der ehrliche Zeitstempel.
	it('laesst den gespeicherten Zeitpunkt stehen, wenn kein Anker dabei ist', async () => {
		const vorhin = Date.now() - 90 * 60 * 1000;
		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'rueckgabe',
			barcode: 'B-10235',
			leser_id: null,
			gescannt_am: vorhin
		});
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		const rumpf = vi.mocked(apiClient.post).mock.calls[0][1];
		expect(new Date(rumpf.eintraege[0].gescannt_am).getTime()).toBe(vorhin);
	});

	// Portion 25: Die Tuer nimmt bis zu 50, aber eine kleinere Portion laesst nach einem
	// Abbruch weniger erneut laufen.
	it('sendet hoechstens 25 Eintraege je Portion', async () => {
		for (let i = 0; i < 30; i++) await enqueueOfflineAction(rueckgabe(`B-${1000 + i}`));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		expect(vi.mocked(apiClient.post).mock.calls[0][1].eintraege).toHaveLength(25);
		expect(await ladeWarteschlange(), 'die zweite Portion folgt in derselben Runde').toHaveLength(
			0
		);
	});

	// Sprang die Wanduhr zwischen zwei Scans zurück, trägt der spätere die frühere Zeit. Ginge er
	// deshalb mit der ersten Portion hinaus, buchte der Server ihn vor allem, was vorher gescannt ist.
	it('schneidet die Portionen in der Reihenfolge der Scans, nicht nach der Wanduhr', async () => {
		const anker = Math.round(performance.now());
		const ursprung = Math.round(performance.timeOrigin ?? 0);
		const vorDemSprung = Date.now() + 5 * 60 * 1000;
		for (let i = 0; i < 26; i++) {
			await enqueueOfflineAction({
				...rueckgabe(`B-${2000 + i}`),
				gescannt_am: vorDemSprung + i * 1000,
				mono: anker - 60000 + i * 1000,
				ursprung
			});
		}
		await enqueueOfflineAction({
			...ausleihe('B-2025', 'leser-3'),
			gescannt_am: Date.now(),
			mono: anker - 10000,
			ursprung
		});
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		const gesendet = vi
			.mocked(apiClient.post)
			.mock.calls.flatMap((c) => c[1].eintraege.map((/** @type {any} */ e) => e.absicht));
		expect(gesendet).toHaveLength(27);
		expect(gesendet.indexOf('ausleihe'), 'zuletzt gescannt, zuletzt gesendet').toBe(26);
	});
});

// Der Wortlaut dessen, was der Bediener von Hand prüfen soll: Barcode, Grund und Reihenfolge.
describe('offlineSync: der Wortlaut der Meldung', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	const HAND = 'Bitte von Hand prüfen.';
	const AUFGABE = 'Die Forderung steht auf einem Bescheid, der schon abgegeben ist.';

	/**
	 * Bucht einen Eintrag nach und liefert, was dem Bediener gemeldet wurde.
	 * @param {any} eintrag @param {any} ergebnis die Antwort der Nachbuch-Tuer zu diesem Eintrag
	 */
	async function meldungenNach(eintrag, ergebnis) {
		await enqueueOfflineAction(eintrag);
		vi.mocked(apiClient.post).mockImplementation(antworte(() => ergebnis));
		await offlineSync.starteAbgleich();
		return vi.mocked(melde).mock.calls;
	}

	it.each([
		['nicht_gebucht', 'Barcode nicht gefunden', 'nicht gebucht, Grund: Barcode nicht gefunden'],
		['veraltet', 'schon zurückgegeben', 'nicht gebucht, Grund: schon zurückgegeben'],
		['nicht_gebucht', undefined, 'nicht gebucht'],
		['veraltet', '', 'nicht gebucht']
	])('„%s“ mit dem Grund „%s“ heißt „%s“', async (ergebnis, grund, text) => {
		const meldungen = await meldungenNach(rueckgabe('B-10243'), { ergebnis, grund });

		expect(meldungen).toEqual([[`Offline-Scan „B-10243“: ${text}. ${HAND}`, 'error']]);
		expect(await ladeWarteschlange(), 'endgültig entschieden, also ausgebucht').toHaveLength(0);
	});

	it('nennt erst die Absicht des Scans, dann die Wirkung am Server', async () => {
		const meldungen = await meldungenNach(rueckgabe('B-10234'), {
			ergebnis: 'bereits_gebucht',
			daten: { type: 'ausleihe' }
		});

		expect(meldungen).toEqual([
			[
				`Offline-Scan „B-10234“: als Rückgabe gescannt, der Server buchte Ausleihe. ${HAND}`,
				'error'
			]
		]);
	});

	// „bereits_gebucht“ kann ohne Daten kommen. Ohne genannte Wirkung gibt es nichts zu vergleichen.
	it('meldet nichts, wenn der Server keine Wirkung nennt', async () => {
		const meldungen = await meldungenNach(rueckgabe('B-10234'), { ergebnis: 'bereits_gebucht' });

		expect(meldungen).toEqual([]);
		expect(await ladeWarteschlange()).toHaveLength(0);
	});

	it('gibt eine offene Aufgabe mit dem Barcode weiter, auch wenn wie gescannt gebucht wurde', async () => {
		const meldungen = await meldungenNach(rueckgabe('B-1'), {
			ergebnis: 'zurueckgegeben',
			daten: { type: 'rueckgabe' },
			aufsicht_informieren: AUFGABE
		});

		expect(meldungen).toEqual([[`Offline-Scan „B-1“: ${AUFGABE} ${HAND}`, 'error']]);
	});

	// Am Netz zeigt die Theke dafür einen Hinweis, der das Scanfeld sperrt; hier liegt das Buch schon auf dem
	// Wagen. „bereits_gebucht“ ist die Antwort des Online-Versands, die nie ankam: Auch sie sagte es niemandem.
	it.each([
		[
			'zurueckgegeben',
			{ type: 'rueckgabe', has_vormerkung: true, vormerkung_user: 'Ben Zweiter, 07B' },
			'Reserviert für Ben Zweiter, 07B: nicht ins Regal stellen, ins Abholfach legen.'
		],
		[
			'bereits_gebucht',
			{ type: 'rueckgabe', has_vormerkung: true },
			'Reserviert: nicht ins Regal stellen, ins Abholfach legen.'
		],
		[
			'ausgeliehen',
			{ type: 'ausleihe', regalfreigabe_barcode: 'B-2' },
			'Reserviertes Exemplar B-2 zurück ins Regal räumen.'
		],
		[
			'umgebucht',
			{
				type: 'ausleihe',
				regalfreigabe_barcode: 'B-2',
				abholfach_jetzt_fuer: 'Anna Erste, 07B'
			},
			'lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen; „B-1“: Reserviertes Exemplar B-2 bleibt im Abholfach, jetzt für Anna Erste, 07B.'
		],
		['bereits_gebucht', { type: 'rueckgabe', aufsicht_informieren: AUFGABE }, AUFGABE]
	])('nach „%s“ sagt die Meldung, was zu tun ist: %j', async (ergebnis, daten, text) => {
		const eintrag = daten.type === 'ausleihe' ? ausleihe('B-1', 'schueler-7') : rueckgabe('B-1');
		const meldungen = await meldungenNach(eintrag, { ergebnis, daten });

		const kopf = ergebnis === 'umgebucht' ? '2 Offline-Scans brauchen Prüfung: ' : 'Offline-Scan ';
		expect(meldungen).toEqual([[`${kopf}„B-1“: ${text} ${HAND}`, 'error']]);
	});

	it('nennt von alten Etiketten die Nummer, die darauf gedruckt ist', async () => {
		const meldungen = await meldungenNach(ausleihe('7688700012351', 'schueler-7'), {
			ergebnis: 'ausgeliehen',
			daten: { type: 'ausleihe', regalfreigabe_barcode: '9152400012358' }
		});

		expect(meldungen).toEqual([
			[
				`Offline-Scan „76887“: Reserviertes Exemplar 91524 zurück ins Regal räumen. ${HAND}`,
				'error'
			]
		]);
	});

	it('sagt nach einer abgewiesenen Ausleihe, für wen das Buch ins Abholfach gehört', async () => {
		const meldungen = await meldungenNach(ausleihe('B-1', 'schueler-7'), {
			ergebnis: 'nicht_gebucht',
			grund: 'gesperrt',
			abholfach_fuer: 'Ben Zweiter, 07B'
		});

		expect(meldungen).toEqual([
			[
				`2 Offline-Scans brauchen Prüfung: „B-1“: nicht gebucht, Grund: gesperrt; „B-1“: Reserviert für Ben Zweiter, 07B: nicht ins Regal stellen, ins Abholfach legen. ${HAND}`,
				'error'
			]
		]);
	});

	// Das vorgemerkte Buch hat der mitgenommen, für den es bereitlag.
	it('meldet bei einer Ausleihe keine Vormerkung', async () => {
		const meldungen = await meldungenNach(ausleihe('B-1', 'schueler-7'), {
			ergebnis: 'ausgeliehen',
			daten: { type: 'ausleihe', has_vormerkung: true, vormerkung_user: 'Ben Zweiter, 07B' }
		});

		expect(meldungen).toEqual([]);
	});

	it('stellt die offene Aufgabe hinter die Meldung zum selben Scan', async () => {
		const meldungen = await meldungenNach(rueckgabe('B-2'), {
			ergebnis: 'nicht_gebucht',
			grund: 'gesperrt',
			aufsicht_informieren: AUFGABE
		});

		expect(meldungen).toEqual([
			[
				`2 Offline-Scans brauchen Prüfung: „B-2“: nicht gebucht, Grund: gesperrt; „B-2“: ${AUFGABE} ${HAND}`,
				'error'
			]
		]);
	});
});

// Der Server rechnet den Versatz der Uhr selbst heraus. Die Zeile in der Konsole sagt der
// Wartung, dass die Uhr dieses Rechners falsch geht; gebucht wird trotzdem.
describe('offlineSync: die Uhr des Rechners', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	/** @param {number} versatz Sekunden, die der Server als Abweichung nennt */
	async function bucheMitVersatz(versatz) {
		const warnung = vi.spyOn(console, 'warn').mockImplementation(() => {});
		await enqueueOfflineAction(rueckgabe('B-10234'));
		vi.mocked(apiClient.post).mockImplementation(
			/** @type {any} */ (
				async (/** @type {any} */ _pfad, /** @type {any} */ rumpf) => ({
					ok: true,
					json: async () => ({
						uhr_versatz_sekunden: versatz,
						ergebnisse: rumpf.eintraege.map((/** @type {any} */ e) => ({
							schluessel: e.schluessel,
							...wieGescannt(e)
						}))
					})
				})
			)
		);
		await offlineSync.starteAbgleich();
		const zeilen = warnung.mock.calls.map((c) => String(c[0]));
		warnung.mockRestore();
		return zeilen;
	}

	it('vermerkt eine Abweichung von mehr als einer Minute, in beide Richtungen', async () => {
		expect(await bucheMitVersatz(-75)).toEqual([
			'Offline-Sync: Uhr dieses Rechners weicht um -75 s ab.'
		]);
		expect(await bucheMitVersatz(61)).toEqual([
			'Offline-Sync: Uhr dieses Rechners weicht um 61 s ab.'
		]);
		expect(await ladeWarteschlange()).toHaveLength(0);
	});

	it('schweigt bis zu einer Minute', async () => {
		expect(await bucheMitVersatz(60)).toEqual([]);
		expect(await bucheMitVersatz(-60)).toEqual([]);
	});
});

// Fällt der Rechner aus, solange Vorgänge warten, sind sie verloren. Die Sicherung legt sie als
// Datei ab.
describe('offlineSync: Sicherung der Warteschlange als Datei', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.restoreAllMocks();
	});

	/** @returns {{ dateien: Blob[], klick: import('vitest').MockInstance }} */
	function fangeDownload() {
		/** @type {Blob[]} */
		const dateien = [];
		URL.createObjectURL = vi.fn((/** @type {Blob} */ datei) => {
			dateien.push(datei);
			return 'blob:sicherung';
		});
		URL.revokeObjectURL = vi.fn();
		const klick = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
		return { dateien, klick };
	}

	it('legt die wartenden Vorgänge als Datei zum Herunterladen an', async () => {
		await enqueueOfflineAction(ausleihe('B-SICHERUNG', 'schueler-1'));
		const { dateien, klick } = fangeDownload();

		await offlineSync.exportiereWarteschlange();

		expect(klick).toHaveBeenCalledTimes(1);
		const inhalt = JSON.parse(await dateien[0].text());
		expect(inhalt.map((/** @type {any} */ e) => e.barcode)).toEqual(['B-SICHERUNG']);
	});

	// Der Tag im Namen ist der Kalendertag am Arbeitsplatz: Um 0:30 Uhr in Berlin ist in UTC noch
	// der Vortag. Die Zone steht fest, damit der Fall auch auf einem Rechner in UTC gilt.
	it('nennt im Dateinamen den Tag am Arbeitsplatz, nicht den in UTC', async () => {
		const zone = process.env.TZ;
		process.env.TZ = 'Europe/Berlin';
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date('2026-11-27T23:30:00Z'));
		try {
			await enqueueOfflineAction(ausleihe('B-NACHT', 'schueler-1'));
			const { klick } = fangeDownload();

			await offlineSync.exportiereWarteschlange();

			const link = /** @type {HTMLAnchorElement} */ (klick.mock.contexts[0]);
			expect(link.download).toBe('offline_scans_backup_2026-11-28.json');
		} finally {
			vi.useRealTimers();
			if (zone === undefined) delete process.env.TZ;
			else process.env.TZ = zone;
		}
	});

	it('ohne wartende Vorgänge entsteht keine Datei', async () => {
		const { klick } = fangeDownload();

		await offlineSync.exportiereWarteschlange();

		expect(klick).not.toHaveBeenCalled();
	});
});

// Die zweite Sicherung eines Rechners trägt die Vorgänge der ersten noch einmal, solange sie
// nicht übertragen sind. Das zweite Einreihen derselben ID wies IndexedDB ab (ConstraintError),
// die Datei galt als unlesbar („Die Sicherungsdatei ist nicht lesbar"), obwohl ihre übrigen
// Vorgänge eingereiht waren; gezählt und übertragen wurde danach nichts. Geprüft an der echten
// Warteschlange: offlineImport.test.js ersetzt das Einreihen durch eine Attrappe, die immer
// gelingt, und sah den Fall deshalb nicht.
describe('offlineSync: Sicherung einspielen, die schon Wartendes enthält', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
		// Der Server ist nicht erreichbar: Was eingereiht ist, bleibt in der Warteschlange.
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(503, {}));
	});

	/** @param {any[]} eintraege */
	const datei = (eintraege) =>
		/** @type {File} */ (
			/** @type {unknown} */ ({
				name: 'offline_scans_backup.json',
				text: async () => JSON.stringify(eintraege)
			})
		);
	const barcodes = async () => (await ladeWarteschlange()).map((e) => e.barcode).sort();

	it('übernimmt die übrigen Vorgänge, zählt sie und stößt den Abgleich an', async () => {
		const [a, b, c] = [rueckgabe('B-A'), rueckgabe('B-B'), rueckgabe('B-C')];
		await enqueueOfflineAction(a);

		expect(await offlineSync.importiereWarteschlange(datei([a, b, c]))).toBe(3);

		expect(await barcodes()).toEqual(['B-A', 'B-B', 'B-C']);
		expect(offlineSync.wartendeAnzahl).toBe(3);
		await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalled());
		await offlineSync.starteAbgleich();
	});

	it('reiht einen Vorgang, der in der Datei doppelt steht, einmal ein', async () => {
		const a = rueckgabe('B-DOPPELT');

		expect(await offlineSync.importiereWarteschlange(datei([a, a]))).toBe(2);

		expect(await barcodes()).toEqual(['B-DOPPELT']);
		await offlineSync.starteAbgleich();
	});
});

// Ein Zeitpunkt außerhalb dessen, was ein Date darstellt, ist eine endliche Zahl, und
// toISOString wirft trotzdem. Beim Bauen der Portion brach damit die Runde ab, die Anzeige blieb
// auf „gleicht ab", und jede weitere Runde scheiterte an derselben Portion.
describe('offlineSync: ein Zeitpunkt außerhalb des Datumsbereichs', () => {
	beforeEach(async () => {
		await clearQueue();
		vi.clearAllMocks();
	});

	it('wird beim Lesen zu jetzt, und der Vorgang geht hinaus', async () => {
		await enqueueOfflineAction({ ...rueckgabe('B-WEIT'), gescannt_am: 1e20 });
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));

		await offlineSync.starteAbgleich();

		expect(offlineSync.gleichtAb).toBe(false);
		expect(await ladeWarteschlange()).toEqual([]);
		const [, rumpf] = vi.mocked(apiClient.post).mock.calls[0];
		expect(Math.abs(Date.parse(rumpf.eintraege[0].gescannt_am) - Date.now())).toBeLessThan(60_000);
	});

	// Das Fangnetz dahinter: Wirft beim Bauen der Portion künftig etwas anderes, endet die Runde
	// mit dem Fehler, aber die Anzeige geht zurück, und die nächste Runde läuft.
	it('eine Ausnahme in der Runde lässt die Anzeige nicht auf „gleicht ab" stehen', async () => {
		await enqueueOfflineAction(rueckgabe('B-AUSNAHME'));
		vi.mocked(apiClient.post).mockImplementation(antworte(wieGescannt));
		const uhr = vi.spyOn(performance, 'now').mockImplementation(() => {
			throw new Error('Uhr kaputt');
		});
		let fehler;
		try {
			await offlineSync.starteAbgleich();
		} catch (e) {
			fehler = e;
		} finally {
			uhr.mockRestore();
		}

		expect(String(fehler)).toContain('Uhr kaputt');
		expect(offlineSync.gleichtAb).toBe(false);

		await offlineSync.starteAbgleich();
		expect(await ladeWarteschlange()).toEqual([]);
	});
});

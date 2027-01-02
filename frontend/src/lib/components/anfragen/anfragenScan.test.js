import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

// leseApiFehler bleibt echt: Der Satz des Servers soll bis zur Meldung kommen.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { appState } from '../../../inventur/lib/store.svelte.js';
import { apiClient } from '../../apiFetch.js';
import { abholfachStore, erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigen, bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { spieleErfolgston, spieleFehlerton } from '../../utils/audio.js';
import { erzeugeAnfragenScan } from './anfragenScan.js';

// Ein Scan auf der Seite „Anfragen“ bucht ohne offene Akte (POST /api/action). Jede Antwort des Servers
// braucht eine Folge, die man sieht oder hört: Der Scanner piept immer.

const MIA = { vorname: 'Mia', nachname: 'Muster', klasse: '06B' };
const MOMO = { id: 'e1', barcode_id: 'B-10001', titel: 'Momo' };
const FUER_MIA = {
	has_vormerkung: true,
	vormerkung_titel: 'Momo',
	vormerkung_user: 'Mia Muster, 06B'
};

/** @param {any} rumpf @param {number} [status] */
const antwort = (rumpf, status = 200) =>
	/** @type {any} */ (
		new Response(JSON.stringify(rumpf), {
			status,
			headers: { 'Content-Type': 'application/json' }
		})
	);
/** @param {any} rumpf @param {number} [status] */
const server = (rumpf, status) =>
	vi.mocked(apiClient.post).mockImplementation(async () => antwort(rumpf, status));
const gesendet = () =>
	vi.mocked(apiClient.post).mock.calls.map(([, rumpf]) => /** @type {any} */ (rumpf).query);
const meldung = () => snackbars.toasts.map(({ message, type }) => [message, type])[0];
/** Ein Scan und alles, was er auslöst. @param {string} nummer */
async function scanne(nummer) {
	erzeugeAnfragenScan().scanne(nummer);
	await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalled());
	await new Promise((fertig) => setTimeout(fertig));
}
const toene = () => [
	vi.mocked(spieleErfolgston).mock.calls.length,
	vi.mocked(spieleFehlerton).mock.calls.length
];

const vorher = authStore.currentUser;
beforeEach(() => {
	vi.clearAllMocks();
	authStore.currentUser = { email: 'theke@schule.example' };
});
afterEach(() => {
	authStore.currentUser = vorher;
	abholfachStore.verwirf();
	snackbars.toasts = [];
	appState.triggerStudentScan = '';
	omniboxStore.aktiverLeser = null;
	omniboxStore.offlineAusweis = '';
	omniboxStore.stoppeZeitgeber();
});

describe('Scan auf der Seite „Anfragen“: gebucht', () => {
	it('geht ohne Leser an die Tür der Theke, mit vereinheitlichter Nummer', async () => {
		server({ type: 'abholfach', book: MOMO, ...FUER_MIA });
		await scanne('bß10001');
		const [adresse, rumpf] = vi.mocked(apiClient.post).mock.calls[0];
		expect(adresse).toBe('/api/action');
		expect(Object.keys(/** @type {any} */ (rumpf)).sort()).toEqual(['idempotency_key', 'query']);
		expect(gesendet()).toEqual(['B-10001']);
	});

	it('nennt im Fenster, für wen das Buch aus dem Regal ist', async () => {
		server({ type: 'abholfach', book: MOMO, ...FUER_MIA });
		await scanne('B-10001');
		expect(abholfachStore.exemplare).toEqual([
			{ barcode_id: 'B-10001', titel: 'Momo', abholfach: 'Mia Muster, 06B' }
		]);
		expect(toene()).toEqual([1, 0]);
		expect(meldung()).toBeUndefined();
	});

	it('sagt bei einem verliehenen Buch, bei wem es war, und nennt auch dann den Wartenden', async () => {
		server({ type: 'rueckgabe', book: MOMO, student: { ...MIA, vorname: 'Ben' }, ...FUER_MIA });
		await scanne('B-10001');
		expect(meldung()).toEqual(['„Momo“ zurückgegeben, war bei Ben Muster aus der 06B', 'success']);
		expect(abholfachStore.exemplare).toHaveLength(1);
		expect(toene()).toEqual([1, 0]);
	});

	it('bestätigt ein nicht abgeholtes Buch, das niemand ausgeliehen hatte', async () => {
		server({ type: 'rueckgabe', book: MOMO });
		await scanne('B-10001');
		expect(meldung()).toEqual(['„Momo“ erfolgreich zurückgegeben', 'success']);
		expect(abholfachStore.offen).toBe(false);
	});

	it('sagt bei einem abgeschriebenen, was noch zu tun ist, und nennt den Hinweis am Buch', async () => {
		server({
			type: 'info',
			book: { ...MOMO, hinweis: '1 CD hinten im Buch' },
			message: 'Buch reaktiviert',
			aufsicht_informieren: 'Bitte die Aufsicht informieren'
		});
		await scanne('B-10001');
		expect(meldung()).toEqual([
			'Buch reaktiviert. Bitte die Aufsicht informieren. „Momo“: 1 CD hinten im Buch.',
			'warning'
		]);
	});
});

describe('Scan auf der Seite „Anfragen“: nicht gebucht', () => {
	it.each([
		[
			'eine fremde Nummer',
			'B-99999',
			200,
			{ type: 'search_results' },
			'Nummer „B-99999“ wurde nicht gefunden'
		],
		[
			'der Strichcode vom Verlag',
			'9783100012357',
			200,
			{ type: 'search_results' },
			'„9783100012357“ ist die ISBN vom Verlag. Scanne das Etikett der Bibliothek.'
		],
		[
			'ein Buch, auf das niemand wartet',
			'B-10001',
			409,
			{ error: 'Dieses Buchexemplar ist aktuell nicht ausgeliehen' },
			'Dieses Buchexemplar ist aktuell nicht ausgeliehen'
		]
	])('%s: Fehlerton und der Grund', async (_name, nummer, status, rumpf, satz) => {
		server(rumpf, status);
		await scanne(nummer);
		expect(meldung()).toEqual([satz, 'error']);
		expect(toene()).toEqual([0, 1]);
		expect(abholfachStore.offen).toBe(false);
	});

	it('ohne Verbindung: nennt die gedruckte Nummer', async () => {
		vi.mocked(apiClient.post).mockRejectedValue(new Error('Keine Verbindung'));
		await scanne('7688700012351');
		expect(meldung()).toEqual(['„76887“ ist nicht gebucht: Keine Verbindung', 'error']);
		expect(toene()).toEqual([0, 1]);
	});

	it('beim Neustart des Servers antwortet der Proxy, ohne einen Grund zu nennen', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(new Response(null, { status: 502 }));
		await scanne('7688700012351');
		expect(meldung()).toEqual(['„76887“ ist nicht gebucht: Server antwortet nicht', 'error']);
		expect(toene()).toEqual([0, 1]);
	});

	it('in ein offenes Fenster: Fehlerton und Meldung', () => {
		erzeugeAnfragenScan().scanInsFenster();
		expect(meldung()).toEqual([
			'Das Buch ist nicht gebucht: Erst das Fenster schließen, dann scannen',
			'error'
		]);
		expect(toene()).toEqual([0, 1]);
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	it('in „Ins Abholfach legen“: Der Ton kommt von dort, hinter einer Rückfrage von hier', () => {
		void erzeugeAbholfachHinweis()([{ barcode_id: 'B-1', titel: 'Momo', abholfach: 'Mia, 06B' }]);
		erzeugeAnfragenScan().scanInsFenster();
		expect(meldung()[1]).toBe('error');
		expect(toene()).toEqual([0, 0]);

		void bestaetigen({ titel: 'Reservierung löschen?' });
		erzeugeAnfragenScan().scanInsFenster();
		expect(toene()).toEqual([0, 1]);
		bestaetigungStore.antworten(false);
	});
});

describe('Scan auf der Seite „Anfragen“: was nur an der Ausleihe geht', () => {
	it.each([
		['ein Ausweis', 'A-10011', { type: 'student', student: MIA }],
		['ein Gerät mit Zubehör', 'G-10001', { type: 'geraet_check', geraet: { modellname: 'Beamer' } }]
	])('%s geht dorthin', async (_name, nummer, rumpf) => {
		server(rumpf);
		await scanne(nummer);
		expect(appState.triggerStudentScan).toBe(nummer);
		expect(meldung()).toBeUndefined();
	});

	// Dort zählte der Scan sonst für den, dessen Akte noch offen steht, und das Gerät ginge an ihn.
	it.each([
		['der offenen Akte', () => (omniboxStore.aktiverLeser = { id: 'l-1', ...MIA })],
		['dem ohne Netz gemerkten Ausweis', () => (omniboxStore.offlineAusweis = 'S-10001')]
	])('ein Gerät geht nicht an den Leser aus %s', async (_name, oeffne) => {
		oeffne();
		server({ type: 'geraet_check', geraet: { modellname: 'Beamer' } });
		await scanne('G-10001');
		expect([omniboxStore.aktiverLeser, omniboxStore.offlineAusweis]).toEqual([null, '']);
	});

	// Blieben sie stehen, bekäme sie der nächste Leser: „bitte erneut scannen“.
	it('mit der Akte gehen auch die Nummern, die für sie nicht gebucht sind', async () => {
		omniboxStore.aktiverLeser = { id: 'l-1', ...MIA };
		omniboxStore.rueckmeldung.nenneNichtGebucht(['B-10002']);
		expect(omniboxStore.rueckmeldung.fehler).toContain('B-10002');
		server({ type: 'geraet_check', geraet: { modellname: 'Beamer' } });
		await scanne('G-10001');
		expect(omniboxStore.rueckmeldung.fehler).toBe('');
	});
});

describe('Scan auf der Seite „Anfragen“: mehrere', () => {
	/** Antworten, die der Test einzeln freigibt. @type {((a: any) => void)[]} */
	let offen;
	beforeEach(() => {
		offen = [];
		vi.mocked(apiClient.post).mockImplementation(
			() => new Promise((antworte) => offen.push(/** @type {any} */ (antworte)))
		);
	});
	const naechste = (/** @type {any} */ rumpf) => {
		offen.shift()?.(antwort(rumpf));
		return new Promise((fertig) => setTimeout(fertig));
	};

	it('bucht einen nach dem anderen und dieselbe Nummer vor der Antwort nur einmal', async () => {
		const scan = erzeugeAnfragenScan();
		for (const nummer of ['B-10001', 'B-10001', 'B-10002']) scan.scanne(nummer);
		expect(gesendet()).toEqual(['B-10001']);
		await naechste({ type: 'abholfach', book: MOMO, ...FUER_MIA });
		expect(gesendet()).toEqual(['B-10001', 'B-10002']);
		await naechste({ type: 'rueckgabe', book: { ...MOMO, barcode_id: 'B-10002' } });
		scan.scanne('B-10001');
		expect(gesendet()).toEqual(['B-10001', 'B-10002', 'B-10001']);
	});

	it('zeigt dem nächsten Konto nichts von einem Scan davor', async () => {
		const scan = erzeugeAnfragenScan();
		scan.scanne('B-10001');
		scan.scanne('A-10011');
		authStore.currentUser = { email: 'andere@schule.example' };
		await naechste({ type: 'rueckgabe', book: MOMO, student: MIA });
		await naechste({ type: 'student', student: MIA });
		expect(meldung()).toBeUndefined();
		expect(appState.triggerStudentScan).toBe('');
		expect(toene()).toEqual([0, 0]);
	});
});

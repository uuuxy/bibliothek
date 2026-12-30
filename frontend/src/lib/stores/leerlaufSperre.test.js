import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
// Der Netz-Zustand wird gestellt, nicht gemessen: Die Sperre haengt seit dem 16.09.2026
// daran, und `navigator.onLine` laesst sich in jsdom nicht zuverlaessig umschalten.
const netz = vi.hoisted(() => ({
	ohneNetz: false,
	wartendeAnzahl: 0,
	starteAbgleich: async () => {}
}));
vi.mock('./offlineSync.svelte.js', () => ({ offlineSync: netz }));
// Die Rückkehr des Netzes meldet netzLage (gemessen an /health), nicht mehr das
// `online`-Ereignis des Fensters: Ein Browser, der dauerhaft „offline" meldet, feuert es nie.
const rueckkehr = vi.hoisted(() => /** @type {Set<() => void>} */ (new Set()));
vi.mock('./netzLage.svelte.js', () => ({
	serverErreichbar: async () => true,
	netzLage: {
		get offline() {
			return netz.ohneNetz;
		},
		beiRueckkehr: (/** @type {() => void} */ h) => {
			rueckkehr.add(h);
			return () => rueckkehr.delete(h);
		}
	}
}));
const netzIstZurueck = () => [...rueckkehr].forEach((h) => h());
vi.mock('../liveEvents.js', () => ({
	abonniere: vi.fn(() => vi.fn()),
	verbinde: vi.fn(),
	trenne: vi.fn()
}));

import { apiFetch } from '../apiFetch.js';
import { serverAntwort } from '../serverAntwort.js';
import { abonniere } from '../liveEvents.js';
import { meldeAktivitaet } from './fensterSignale.js';
import { LeerlaufSperre } from './leerlaufSperre.svelte.js';
import { authStore } from './authStore.svelte.js';
import { omniboxStore } from './omnibox.svelte.js';

/**
 * Der Inaktivitäts-Wächter (A4): Die Theke muss nach der kurzen Frist leer sein, die
 * Sperre nach der langen kommen, echte Bedienung muss beide Uhren neu stellen, und die
 * Wiederanmeldung darf nur mit gültigem Passwort entsperren. Alles mit gestellter Uhr —
 * die Fristen sind Minuten, kein Test wartet fünf davon.
 */
describe('leerlaufSperre', () => {
	/** @type {LeerlaufSperre} */
	let lock;

	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(abonniere).mockClear();
		// Der Merker einer Sperre liegt im Browser und überlebt sonst den Test davor.
		localStorage.clear();
		lock = new LeerlaufSperre();
		lock.thekeLeerenMinuten = 1;
		lock.sperreMinuten = 3;
		omniboxStore.aktiverLeser = { id: 's1', vorname: 'Mia' };
		omniboxStore.eingabe = 'Mü';
		authStore.currentUser = { email: 'theke@schule.example', rolle: 'mitarbeiter' };
		netz.ohneNetz = false;
		netz.wartendeAnzahl = 0;
	});

	afterEach(() => {
		lock.stop();
		vi.useRealTimers();
	});

	it('leert die Theke nach der kurzen Frist, sperrt nach der langen', async () => {
		lock.start();
		await vi.advanceTimersByTimeAsync(59_000);
		expect(omniboxStore.aktiverLeser).not.toBeNull();
		await vi.advanceTimersByTimeAsync(2_000);
		expect(omniboxStore.aktiverLeser).toBeNull();
		expect(omniboxStore.eingabe).toBe('');
		expect(lock.gesperrt).toBe(false);
		await vi.advanceTimersByTimeAsync(2 * 60_000);
		expect(lock.gesperrt).toBe(true);
	});

	it('echte Bedienung stellt beide Uhren neu (Scanner = Tastatur)', () => {
		lock.start();
		for (let i = 0; i < 5; i++) {
			vi.advanceTimersByTime(50_000);
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }));
		}
		// 250 s vergangen, aber nie 60 s am Stück: Theke steht noch, keine Sperre.
		expect(omniboxStore.aktiverLeser).not.toBeNull();
		expect(lock.gesperrt).toBe(false);
	});

	it('0 = aus: ohne Fristen passiert nichts', () => {
		lock.thekeLeerenMinuten = 0;
		lock.sperreMinuten = 0;
		lock.start();
		vi.advanceTimersByTime(60 * 60_000);
		expect(omniboxStore.aktiverLeser).not.toBeNull();
		expect(lock.gesperrt).toBe(false);
	});

	it('sperren räumt die Theke mit ab; Bedienung im gesperrten Zustand entsperrt NICHT', async () => {
		lock.start();
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
		expect(omniboxStore.aktiverLeser).toBeNull();
		window.dispatchEvent(new MouseEvent('pointerdown'));
		await vi.advanceTimersByTimeAsync(10 * 60_000);
		expect(lock.gesperrt).toBe(true);
	});

	it('entsperrt nur mit gültigem Passwort — am Server, an der gesperrten Anmeldung', async () => {
		const konto = { email: 'theke@schule.example', rolle: 'mitarbeiter', permissions: [] };
		const uebernimm = vi.spyOn(authStore, 'uebernimmKonto').mockImplementation(() => {});
		lock.start();
		// Die Sperre geht in der Reihe hinaus (sperreAmServer.js), also erst nach diesem Takt.
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
		vi.mocked(apiFetch).mockReset();

		// Falsches Passwort: 401, und der Server führt die Anmeldung weiter als gesperrt.
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 401 }))
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 423 }));
		expect(await lock.entsperren('falsch')).toBe(false);
		expect(lock.gesperrt).toBe(true);
		expect(lock.entsperrFehler).toMatch(/Passwort falsch/);
		expect(uebernimm).not.toHaveBeenCalled();

		vi.mocked(apiFetch).mockResolvedValueOnce(
			/** @type {any} */ ({ ok: true, status: 200, json: async () => konto })
		);
		expect(await lock.entsperren('richtig')).toBe(true);
		expect(lock.gesperrt).toBe(false);
		const [url, opts] = vi.mocked(apiFetch).mock.calls[2];
		expect(url).toBe('/api/auth/entsperren');
		// Wer aufschließt, sagt der Server aus der Anmeldung — der Browser schickt nur das Passwort.
		expect(JSON.parse(String(opts?.body))).toEqual({ password: 'richtig' });
		expect(uebernimm).toHaveBeenCalledWith(konto);
		uebernimm.mockRestore();
		// Nach dem Entsperren läuft die Uhr wieder von vorn.
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
	});

	it('fragt den Server ohne Passwort nicht: Es zählte dort als Fehlversuch', async () => {
		lock.start();
		lock.sperren();
		// Die Sperre selbst geht noch zum Server.
		await vi.advanceTimersByTimeAsync(0);
		vi.mocked(apiFetch).mockClear();
		expect(await lock.entsperren('')).toBe(false);
		expect(lock.entsperrFehler).toBe('Bitte Passwort eingeben');
		expect(apiFetch).not.toHaveBeenCalled();
	});

	// Hinter der Sperre steht die Live-Leitung still, die eine neue Frist sonst meldet.
	it('holt nach dem Aufschließen die Fristen, die inzwischen gelten', async () => {
		lock.start();
		lock.sperren();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			serverAntwort(
				200,
				url === '/api/einstellungen/sitzung'
					? { theke_leeren_minuten: 7, sperre_minuten: 9 }
					: { email: 'theke@schule.example', rolle: 'mitarbeiter', permissions: [] }
			)
		);
		expect(await lock.entsperren('richtig')).toBe(true);
		await vi.advanceTimersByTimeAsync(0);
		expect([lock.thekeLeerenMinuten, lock.sperreMinuten]).toEqual([7, 9]);
	});

	it('Theke leeren stoppt den Kamera-Scanner — er würde sonst hinter der Sperre weiterbuchen', () => {
		const stop = vi.fn(() => Promise.resolve());
		omniboxStore.kamera = /** @type {any} */ ({ stop });
		omniboxStore.kameraOffen = true;
		lock.start();
		vi.advanceTimersByTime(60_000 + 10);
		expect(stop).toHaveBeenCalledTimes(1);
		expect(omniboxStore.kamera).toBeNull();
		expect(omniboxStore.kameraOffen).toBe(false);
	});

	it('lädt die Fristen neu, wenn der Server sitzungsfristen signalisiert', async () => {
		lock.start();
		const abo = vi.mocked(abonniere).mock.calls.find(([name]) => name === 'sitzungsfristen');
		expect(abo, 'start() muss das SSE-Ereignis sitzungsfristen abonnieren').toBeDefined();

		vi.mocked(apiFetch).mockResolvedValueOnce(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ theke_leeren_minuten: 7, sperre_minuten: 0 })
			})
		);
		await abo?.[1](/** @type {any} */ ({}));
		expect(vi.mocked(apiFetch).mock.calls[0]?.[0]).toBe('/api/einstellungen/sitzung');
		expect(lock.thekeLeerenMinuten).toBe(7);
		expect(lock.sperreMinuten).toBe(0);
		// Sie gelten gleich, nicht erst nach der nächsten Bedienung: Die alten Uhren liefen auf 1 und 3 Minuten.
		vi.advanceTimersByTime(6 * 60_000);
		expect([omniboxStore.aktiverLeser?.id, lock.gesperrt]).toEqual(['s1', false]);
		vi.advanceTimersByTime(60_000 + 10);
		expect(omniboxStore.aktiverLeser).toBeNull();
	});

	it('stop meldet das Fristen-Abo ab — sonst lädt jeder Logout-Login-Zyklus doppelt', () => {
		lock.start();
		const stelle = vi.mocked(abonniere).mock.calls.findIndex(([n]) => n === 'sitzungsfristen');
		const abmelden = vi.mocked(abonniere).mock.results[stelle]?.value;
		lock.stop();
		expect(abmelden).toHaveBeenCalledTimes(1);
	});

	it('stop hebt Sperre und Uhren auf (Logout)', async () => {
		lock.start();
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
		lock.stop();
		expect(lock.gesperrt).toBe(false);
		omniboxStore.aktiverLeser = { id: 's2' };
		await vi.advanceTimersByTimeAsync(60 * 60_000);
		expect(omniboxStore.aktiverLeser).not.toBeNull();
	});

	// Ohne Netz sperrt die Theke nicht: Der Sperrbildschirm öffnet nur mit dem Passwort
	// gegen den Schul-Mailserver, und die offline gescannten Vorgänge lägen sonst hinter
	// einer Tür, die niemand öffnen kann.
	describe('ohne Netz', () => {
		it('leert die Theke, sperrt aber nicht', () => {
			netz.ohneNetz = true;
			lock.start();
			vi.advanceTimersByTime(4 * 60_000);
			// Der Datenschutz-Teil greift weiter: Der naechste Bediener sieht das Profil
			// des vorigen nicht.
			expect(omniboxStore.aktiverLeser).toBeNull();
			expect(omniboxStore.eingabe).toBe('');
			// Verdecken ohne Aufschliessen waere Aussperren.
			expect(lock.gesperrt).toBe(false);
		});

		it('holt die faellige Sperre nach, sobald die Verbindung zurueck ist', async () => {
			netz.ohneNetz = true;
			lock.start();
			await vi.advanceTimersByTimeAsync(4 * 60_000);
			expect(lock.gesperrt).toBe(false);

			netz.ohneNetz = false;
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			// Es war laenger als die Frist niemand da, und der Bildschirm stand offen.
			expect(lock.gesperrt).toBe(true);
		});

		// Wer ohne Netz scannt, arbeitet: Die nachgeholte Sperre nähme ihm den gemerkten Ausweis.
		// Eine Bewegung der Maus sagt das nicht, etwa gleich nach dem Aufwachen des Rechners. Den Scan
		// vermerkt die Reihe der Theke (omniboxReihe.svelte.js, omniboxScanReihe.test.js).
		const scanne = () => meldeAktivitaet(Date.now());
		it.each([
			['sperrt nicht nach, wenn inzwischen jemand ohne Netz gescannt hat', false, true],
			['sperrt nicht nach, wenn zu Wartendem ein Scan dazugekommen ist', true, true],
			['sperrt nach, wenn sich inzwischen nur etwas bewegt hat', false, false],
			['sperrt nach, wenn nur wartet, was vor der Frist gescannt wurde', true, false]
		])('%s', async (_, vorher, nachher) => {
			netz.ohneNetz = true;
			lock.start();
			if (vorher) scanne();
			await vi.advanceTimersByTimeAsync(4 * 60_000);
			expect(lock.gesperrt).toBe(false);

			window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
			if (nachher) scanne();

			netz.ohneNetz = false;
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt).toBe(!nachher);
		});

		it('sperrt beim Netzwechsel NICHT, wenn gar keine Sperre faellig war', () => {
			netz.ohneNetz = true;
			lock.start();
			vi.advanceTimersByTime(30_000);
			netz.ohneNetz = false;
			netzIstZurueck();
			expect(lock.gesperrt).toBe(false);
		});

		it('nennt beim Entsperren den Grund statt „Netzwerkfehler"', async () => {
			// Gesperrt wurde MIT Netz; verloren ging es erst danach.
			lock.start();
			await vi.advanceTimersByTimeAsync(4 * 60_000);
			expect(lock.gesperrt).toBe(true);

			netz.ohneNetz = true;
			const ok = await lock.entsperren('geheim');
			expect(ok).toBe(false);
			// Die Auskunft muss sagen, dass Warten hilft und nichts verloren ist.
			expect(lock.entsperrFehler).toContain('Schulserver');
			expect(lock.entsperrFehler).toContain('bleiben gespeichert');
			// Ohne Netz wird gar nicht erst gefragt.
			const gefragt = vi.mocked(apiFetch).mock.calls.map(([url]) => url);
			expect(gefragt).not.toContain('/api/auth/entsperren');
		});
	});
});

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
const netz = vi.hoisted(() => ({
	ohneNetz: false,
	wartendeAnzahl: 0,
	starteAbgleich: /** @type {() => Promise<void>} */ (async () => {})
}));
vi.mock('./offlineSync.svelte.js', () => ({ offlineSync: netz }));
const rueckkehr = vi.hoisted(() => /** @type {Set<() => void>} */ (new Set()));
vi.mock('./netzLage.svelte.js', () => ({
	netzLage: {
		beiRueckkehr: (/** @type {() => void} */ h) => {
			rueckkehr.add(h);
			return () => rueckkehr.delete(h);
		}
	}
}));
vi.mock('../liveEvents.js', () => ({
	abonniere: vi.fn(() => vi.fn()),
	verbinde: vi.fn(),
	trenne: vi.fn()
}));

import { apiFetch } from '../apiFetch.js';
import { trenne } from '../liveEvents.js';
import { LeerlaufSperre } from './leerlaufSperre.svelte.js';
import { authStore } from './authStore.svelte.js';
import { omniboxStore } from './omnibox.svelte.js';

const SPERRE = 'bibliothek.sperre';
const AKTIVITAET = 'bibliothek.aktivitaet';
const KONTO = { email: 'theke@schule.example', rolle: 'mitarbeiter', permissions: [] };
const SPERRBAR = { '/api/auth/sperren': { status: 200, body: { gesperrt: true } } };
const NICHT_SPERRBAR = { '/api/auth/sperren': { status: 200, body: { gesperrt: false } } };

/**
 * Antwort des Servers je Pfad; ohne Eintrag 200 ohne Inhalt.
 * @param {Record<string, { status: number, body?: any }>} antworten
 */
function serverAntwortet(antworten) {
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const a = antworten[String(url)] ?? { status: 200, body: {} };
		return /** @type {any} */ ({
			ok: a.status >= 200 && a.status < 300,
			status: a.status,
			json: async () => a.body ?? {}
		});
	});
}

const aufrufe = () => vi.mocked(apiFetch).mock.calls.map(([url]) => String(url));
const signal = () => (localStorage.getItem(SPERRE) ?? '').split(':')[0];

/**
 * Ein Signal aus einem anderen Fenster desselben Browsers.
 * @param {string} key @param {string} newValue
 */
function anderesFenster(key, newValue) {
	window.dispatchEvent(new StorageEvent('storage', { key, newValue }));
}

/**
 * Die Sperre nach Inaktivität gilt am Server und für alle Fenster eines Browsers. Der Server
 * selbst steht in internal/auth/sperre_pg_test.go; hier steht, was das Fenster ihm sagt und glaubt.
 */
describe('leerlaufSperre: Sperre am Server', () => {
	/** @type {LeerlaufSperre} */
	let lock;
	/** @type {import('vitest').MockInstance} */
	let uebernimm;
	/** @type {import('vitest').MockInstance} */
	let abgelaufen;

	beforeEach(() => {
		vi.useFakeTimers();
		localStorage.clear();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(trenne).mockClear();
		serverAntwortet(SPERRBAR);
		netz.ohneNetz = false;
		netz.wartendeAnzahl = 0;
		netz.starteAbgleich = async () => {};
		uebernimm = vi.spyOn(authStore, 'uebernimmKonto').mockImplementation(() => {});
		abgelaufen = vi.spyOn(authStore, 'sitzungAbgelaufen').mockImplementation(() => {});
		lock = new LeerlaufSperre();
		lock.thekeLeerenMinuten = 1;
		lock.sperreMinuten = 3;
		omniboxStore.aktiverLeser = { id: 's1', vorname: 'Mia' };
		authStore.currentUser = { ...KONTO };
	});

	afterEach(() => {
		lock.stop();
		uebernimm.mockRestore();
		abgelaufen.mockRestore();
		vi.useRealTimers();
	});

	/** Lässt die Frist ablaufen: verdeckt, und die Anfrage an den Server ist durch. */
	async function fristLaeuftAb() {
		lock.start();
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
	}

	it('sperrt nach der Frist am Server, sagt es den anderen Fenstern und beendet die Live-Leitung', async () => {
		await fristLaeuftAb();
		expect(aufrufe()).toContain('/api/auth/sperren');
		expect(signal()).toBe('gesperrt');
		expect(trenne).toHaveBeenCalled();
	});

	it('schickt erst die ohne Netz gescannten Vorgänge, dann die Sperre', async () => {
		/** @type {string[]} */
		const reihenfolge = [];
		netz.wartendeAnzahl = 2;
		netz.starteAbgleich = async () => {
			await new Promise((fertig) => setTimeout(fertig, 500));
			reihenfolge.push('warteschlange');
		};
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			reihenfolge.push(String(url));
			return /** @type {any} */ ({ ok: true, status: 200, json: async () => ({ gesperrt: true }) });
		});
		lock.start();
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		// Verdeckt ist sofort, am Server gesperrt erst nach der Warteschlange.
		expect(lock.gesperrt).toBe(true);
		expect(reihenfolge).toEqual([]);
		await vi.advanceTimersByTimeAsync(600);
		expect(reihenfolge).toEqual(['warteschlange', '/api/auth/sperren']);
	});

	it('sperrt nicht nachträglich, wenn während der Warteschlange aufgeschlossen wurde', async () => {
		netz.wartendeAnzahl = 1;
		netz.starteAbgleich = () => new Promise((fertig) => setTimeout(fertig, 5_000));
		serverAntwortet({ ...SPERRBAR, '/api/auth/entsperren': { status: 200, body: KONTO } });
		await fristLaeuftAb();
		expect(await lock.entsperren('richtig')).toBe(true);
		await vi.advanceTimersByTimeAsync(6_000);
		expect(aufrufe(), 'eine verspätete Sperre träfe jemanden bei der Arbeit').not.toContain(
			'/api/auth/sperren'
		);
	});

	// Käme die Sperre am Server nach dem Aufschließen an, sperrte er erneut, und die nächste
	// Anfrage brächte den Sperrbildschirm zurück.
	it('das Aufschließen geht erst hinaus, wenn die Sperre beantwortet ist', async () => {
		/** @type {(antwort: any) => void} */
		let sperreKommtAn = () => {};
		vi.mocked(apiFetch).mockImplementation((url) =>
			String(url) === '/api/auth/sperren'
				? new Promise((fertig) => (sperreKommtAn = fertig))
				: Promise.resolve(/** @type {any} */ ({ ok: true, status: 200, json: async () => KONTO }))
		);
		await fristLaeuftAb();
		const aufgeschlossen = lock.entsperren('richtig');
		await vi.advanceTimersByTimeAsync(10);
		expect(aufrufe()).toEqual(['/api/auth/sperren']);

		sperreKommtAn({ ok: true, status: 200, json: async () => ({ gesperrt: true }) });
		expect(await aufgeschlossen).toBe(true);
		expect(aufrufe().slice(0, 2)).toEqual(['/api/auth/sperren', '/api/auth/entsperren']);
		expect(lock.gesperrt).toBe(false);
	});

	it('aufschließen übernimmt das Konto vom Server und sagt es den anderen Fenstern', async () => {
		serverAntwortet({ ...SPERRBAR, '/api/auth/entsperren': { status: 200, body: KONTO } });
		await fristLaeuftAb();
		expect(await lock.entsperren('richtig')).toBe(true);
		expect(lock.gesperrt).toBe(false);
		expect(signal()).toBe('offen');
		expect(uebernimm).toHaveBeenCalledWith(KONTO);
	});

	it('401 beim Aufschließen, und die Anmeldung gibt es nicht mehr: zur Anmeldemaske statt „Passwort falsch"', async () => {
		serverAntwortet({
			...SPERRBAR,
			'/api/auth/entsperren': { status: 401 },
			'/api/auth/me': { status: 401 }
		});
		await fristLaeuftAb();
		expect(await lock.entsperren('richtig')).toBe(false);
		expect(abgelaufen).toHaveBeenCalledTimes(1);
		expect(lock.entsperrFehler).toBeNull();
	});

	it('423 auf eine Anfrage verdeckt das Fenster, ohne den Server erneut zu sperren', () => {
		lock.start();
		lock.vomServerGesperrt();
		expect(lock.gesperrt).toBe(true);
		expect(signal()).toBe('gesperrt');
		expect(aufrufe()).not.toContain('/api/auth/sperren');
	});

	it('der Start in eine gesperrte Anmeldung ist verdeckt, bevor der Wächter läuft', () => {
		lock.verdeckeVorDemStart();
		expect(lock.gesperrt, 'sonst würde die Anwendung einmal gerendert').toBe(true);
		lock.start();
		expect(lock.gesperrt).toBe(true);
		expect(trenne).toHaveBeenCalled();
		// Die Uhren ruhen: Auch nach der Frist fragt das Fenster den Server nicht nach einer Sperre.
		vi.advanceTimersByTime(10 * 60_000);
		expect(aufrufe()).not.toContain('/api/auth/sperren');
	});

	// Was getippt und nicht gespeichert war, überlebt die Sperre nur, wenn die Anwendung
	// dahinter stehen bleibt (App.svelte). Nach einem Start in die Sperre gibt es sie nicht.
	describe('die Anwendung hinter der Sperre', () => {
		it('bleibt stehen, wenn die Frist im laufenden Fenster abläuft', async () => {
			lock.start();
			expect(lock.anwendungSteht).toBe(false);
			await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([true, true]);
		});

		it('bleibt stehen, wenn ein anderes Fenster gesperrt hat', () => {
			lock.start();
			lock.vomServerGesperrt();
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([true, true]);
		});

		it('nach einem Start in die Sperre steht nichts dahinter', () => {
			lock.verdeckeVorDemStart();
			lock.start();
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([true, false]);
		});

		it('nach dem Abmelden steht nichts mehr', async () => {
			await fristLaeuftAb();
			lock.stop();
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([false, false]);
		});
	});

	it('ein neu geladenes, gesperrtes Fenster geht mit auf, wenn nebenan aufgeschlossen wird', async () => {
		serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
		lock.verdeckeVorDemStart();
		lock.start();
		anderesFenster(SPERRE, `offen:${Date.now()}`);
		await vi.advanceTimersByTimeAsync(10);
		expect(lock.gesperrt).toBe(false);
		expect(uebernimm).toHaveBeenCalledWith(KONTO);
	});

	// Der Server sperrt nur, was sich auch ohne Mailserver wieder aufschließen lässt. Eine
	// Anmeldung ohne Prüfwert des Passworts verdeckt nur dieses Fenster.
	describe('eine Anmeldung, die der Server nicht sperren kann', () => {
		beforeEach(() =>
			serverAntwortet({ ...NICHT_SPERRBAR, '/api/auth/me': { status: 200, body: KONTO } })
		);

		it('verdeckt dieses Fenster und sagt den anderen nichts', async () => {
			await fristLaeuftAb();
			expect(signal(), 'am Server ist nichts gesperrt').toBe('');
		});

		it('ein falsches Passwort schließt nicht auf, obwohl der Server die Anmeldung als offen führt', async () => {
			serverAntwortet({
				...NICHT_SPERRBAR,
				'/api/auth/entsperren': { status: 401 },
				'/api/auth/me': { status: 200, body: KONTO }
			});
			await fristLaeuftAb();
			expect(await lock.entsperren('falsch')).toBe(false);
			expect(lock.gesperrt).toBe(true);
			expect(lock.entsperrFehler).toMatch(/Passwort falsch/);
			expect(uebernimm).not.toHaveBeenCalled();
		});

		it('weder der Blick ins Fenster noch ein Signal von nebenan schließen auf', async () => {
			await fristLaeuftAb();
			window.dispatchEvent(new Event('focus'));
			anderesFenster(SPERRE, `offen:${Date.now()}`);
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt, 'auf geht es nur mit dem Passwort').toBe(true);
			expect(uebernimm).not.toHaveBeenCalled();
		});
	});

	describe('nach der Rückkehr des Netzes', () => {
		const netzIstZurueck = () => [...rueckkehr].forEach((h) => h());

		it('geht eine Sperre, die den Server verfehlt hat, noch einmal an ihn', async () => {
			serverAntwortet({ '/api/auth/sperren': { status: 503 } });
			await fristLaeuftAb();
			expect(signal()).toBe('');

			serverAntwortet(SPERRBAR);
			vi.mocked(apiFetch).mockClear();
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(aufrufe()).toEqual(['/api/auth/sperren']);
			expect(signal()).toBe('gesperrt');
		});

		it('fragt eine bestätigte Sperre nicht noch einmal an', async () => {
			await fristLaeuftAb();
			vi.mocked(apiFetch).mockClear();
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(aufrufe()).toEqual([]);
		});

		/**
		 * Verdeckt, aber am Server offen; das Passwort ist unterwegs, da kommt das Netz zurück.
		 * @param {number} status Antwort des Servers auf das Passwort
		 */
		async function netzKommtWaehrendDesAufschliessens(status) {
			serverAntwortet({ '/api/auth/sperren': { status: 503 } });
			await fristLaeuftAb();
			/** @type {(antwort: any) => void} */
			let passwortGeprueft = () => {};
			vi.mocked(apiFetch).mockReset();
			vi.mocked(apiFetch).mockImplementation((url) =>
				String(url) === '/api/auth/entsperren'
					? new Promise((fertig) => (passwortGeprueft = fertig))
					: Promise.resolve(
							/** @type {any} */ ({ ok: true, status: 200, json: async () => ({ gesperrt: true }) })
						)
			);
			const aufgeschlossen = lock.entsperren('geheim');
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(aufrufe(), 'die Sperre wartet das Aufschließen ab').toEqual(['/api/auth/entsperren']);
			passwortGeprueft({ ok: status === 200, status, json: async () => KONTO });
			const offen = await aufgeschlossen;
			await vi.advanceTimersByTimeAsync(10);
			return offen;
		}

		it('schickt keine Sperre hinter einem Aufschließen her, das geöffnet hat', async () => {
			expect(await netzKommtWaehrendDesAufschliessens(200)).toBe(true);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
			expect(lock.gesperrt).toBe(false);
		});

		it('sperrt am Server, wenn das Passwort falsch war', async () => {
			expect(await netzKommtWaehrendDesAufschliessens(401)).toBe(false);
			expect(aufrufe()).toContain('/api/auth/sperren');
			expect(signal()).toBe('gesperrt');
		});
	});

	// Bis der Server die Sperre bestätigt, verdeckt sie nur dieses Fenster: Neuladen oder ein
	// neuer Tab öffneten die Anwendung ohne Passwort. Ein Fehler ohne erkennbaren Ausfall des
	// Netzes (Neustart des Servers, 503) meldet keine Rückkehr.
	describe('kommt die Sperre nicht beim Server an', () => {
		it('fragt das Fenster jede Minute noch einmal, bis der Server sie bestätigt', async () => {
			serverAntwortet({ '/api/auth/sperren': { status: 503 } });
			await fristLaeuftAb();
			vi.mocked(apiFetch).mockClear();
			await vi.advanceTimersByTimeAsync(60_000);
			expect(aufrufe()).toEqual(['/api/auth/sperren']);
			expect(signal()).toBe('');

			serverAntwortet(SPERRBAR);
			vi.mocked(apiFetch).mockClear();
			await vi.advanceTimersByTimeAsync(60_000);
			expect(aufrufe()).toEqual(['/api/auth/sperren']);
			expect(signal()).toBe('gesperrt');

			vi.mocked(apiFetch).mockClear();
			await vi.advanceTimersByTimeAsync(5 * 60_000);
			expect(aufrufe()).toEqual([]);
		});

		it('hört auf, sobald aufgeschlossen ist', async () => {
			vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));
			await fristLaeuftAb();
			serverAntwortet({ '/api/auth/entsperren': { status: 200, body: KONTO } });
			expect(await lock.entsperren('geheim')).toBe(true);
			vi.mocked(apiFetch).mockClear();
			// Kürzer als die Frist bis zur nächsten Sperre (drei Minuten).
			await vi.advanceTimersByTimeAsync(2 * 60_000);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
		});

		it('hört auf, wenn der Server die Anmeldung nicht mehr kennt', async () => {
			serverAntwortet({ '/api/auth/sperren': { status: 401 } });
			await fristLaeuftAb();
			vi.mocked(apiFetch).mockClear();
			await vi.advanceTimersByTimeAsync(5 * 60_000);
			expect(aufrufe()).toEqual([]);
		});
	});

	// „Zurück“ holt eine verlassene Seite aus dem Speicher des Browsers, ohne sie neu zu laden. Kein
	// Start fragt dann den Server, und die Uhren standen still, solange sie dort lag.
	describe('die Seite verlassen und mit „Zurück“ wiederkommen', () => {
		const verlasse = () => window.dispatchEvent(new Event('pagehide'));
		async function kommeZurueck() {
			window.dispatchEvent(new Event('pageshow'));
			await vi.advanceTimersByTimeAsync(10);
		}

		it('verlässt sie verdeckt und geht wieder auf, wenn die Anmeldung noch offen ist', async () => {
			lock.start();
			verlasse();
			expect(lock.gesperrt).toBe(true);
			expect(lock.anwendungSteht, 'was getippt ist, bleibt dahinter stehen').toBe(true);
			expect(aufrufe(), 'das Verlassen selbst sperrt nicht').not.toContain('/api/auth/sperren');

			serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
			await kommeZurueck();
			expect(lock.gesperrt).toBe(false);
		});

		it('bleibt verdeckt, wenn der Server inzwischen gesperrt hat', async () => {
			lock.start();
			verlasse();
			serverAntwortet({ '/api/auth/me': { status: 423, body: { grund: 'inaktivitaet' } } });
			await kommeZurueck();
			expect(lock.gesperrt).toBe(true);
		});

		it('meldet ab, wenn es die Anmeldung nicht mehr gibt', async () => {
			lock.start();
			verlasse();
			serverAntwortet({ '/api/auth/me': { status: 401 } });
			await kommeZurueck();
			expect(abgelaufen).toHaveBeenCalled();
		});

		it('öffnet keine Sperre, die der Server noch nicht kennt', async () => {
			serverAntwortet({ '/api/auth/sperren': { status: 503 } });
			await fristLaeuftAb();
			verlasse();
			serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO }, ...SPERRBAR });
			await kommeZurueck();
			expect(lock.gesperrt, 'die Frist war abgelaufen').toBe(true);
			await vi.advanceTimersByTimeAsync(60_000);
			expect(signal()).toBe('gesperrt');
		});
	});

	// Auf den öffentlichen Seiten läuft die Frist ab hier weiter (offeneAnmeldung.js).
	it('vermerkt schon den Start als Bedienung, den in eine Sperre nicht', () => {
		lock.start();
		expect(localStorage.getItem(AKTIVITAET)).toBe(String(Date.now()));

		lock.stop();
		localStorage.clear();
		lock.verdeckeVorDemStart();
		lock.start();
		expect(localStorage.getItem(AKTIVITAET)).toBeNull();
	});

	describe('mehrere Fenster eines Browsers', () => {
		it('Bedienung im anderen Fenster schiebt die Sperre hinaus, die eigene Theke leert sich trotzdem', async () => {
			lock.start();
			for (let i = 0; i < 6; i++) {
				await vi.advanceTimersByTimeAsync(40_000);
				anderesFenster(AKTIVITAET, String(Date.now()));
			}
			// Vier Minuten ohne Bedienung in diesem Fenster, im Browser nie mehr als 40 Sekunden.
			expect(lock.gesperrt, 'die Sperre träfe die Arbeit im anderen Fenster').toBe(false);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
			expect(omniboxStore.aktiverLeser, 'an dieser Theke war über eine Minute niemand').toBeNull();
			await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
			expect(lock.gesperrt).toBe(true);
		});

		it('eigene Bedienung meldet sich den anderen Fenstern', () => {
			lock.start();
			vi.advanceTimersByTime(5_000);
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }));
			expect(localStorage.getItem(AKTIVITAET)).toBe(String(Date.now()));
		});

		it('sperrt das andere Fenster, verdeckt sich dieses mit — ohne zweite Anfrage', () => {
			lock.start();
			anderesFenster(SPERRE, `gesperrt:${Date.now()}`);
			expect(lock.gesperrt).toBe(true);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
		});

		it('schließt das andere Fenster auf, fragt dieses den Server und geht mit auf', async () => {
			serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
			lock.start();
			anderesFenster(SPERRE, `gesperrt:${Date.now()}`);
			anderesFenster(SPERRE, `offen:${Date.now()}`);
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt).toBe(false);
			expect(uebernimm).toHaveBeenCalledWith(KONTO);
		});

		it('ein Signal „offen" ohne Aufschließen am Server ändert nichts', async () => {
			serverAntwortet({ '/api/auth/me': { status: 423, body: { email: KONTO.email } } });
			lock.start();
			anderesFenster(SPERRE, `gesperrt:${Date.now()}`);
			// Das Signal kann jeder auslösen, der vor dem Rechner sitzt (Entwicklerwerkzeuge).
			anderesFenster(SPERRE, `offen:${Date.now()}`);
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt, 'der Server führt die Anmeldung weiter als gesperrt').toBe(true);
			expect(uebernimm).not.toHaveBeenCalled();
		});

		it('meldet das andere Fenster ab, geht dieses zur Anmeldemaske', async () => {
			serverAntwortet({ '/api/auth/me': { status: 401 } });
			lock.start();
			anderesFenster(SPERRE, `gesperrt:${Date.now()}`);
			anderesFenster(SPERRE, `offen:${Date.now()}`);
			await vi.advanceTimersByTimeAsync(10);
			expect(abgelaufen).toHaveBeenCalledTimes(1);
		});
	});
});

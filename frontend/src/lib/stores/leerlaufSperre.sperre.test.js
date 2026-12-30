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
const serverErreichbar = vi.hoisted(() => vi.fn(async () => true));
vi.mock('./netzLage.svelte.js', () => ({
	serverErreichbar,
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
import { meldeAktivitaet } from './fensterSignale.js';
import { LeerlaufSperre } from './leerlaufSperre.svelte.js';
import { stelleSperrSchildAuf } from '../components/auth/sperrSchild.js';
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

const netzIstZurueck = () => [...rueckkehr].forEach((h) => h());
const aufrufe = () => vi.mocked(apiFetch).mock.calls.map(([url]) => String(url));
const signal = () => (localStorage.getItem(SPERRE) ?? '').split(':')[0];
/** Wie ein privates Fenster: Der Browser speichert nichts. @returns {() => void} hebt es wieder auf */
function ohneSpeicher() {
	const verweigert = /** @type {const} */ (['getItem', 'setItem']).map((name) =>
		vi.spyOn(Storage.prototype, name).mockImplementation(() => {
			throw new Error('SecurityError');
		})
	);
	return () => verweigert.forEach((v) => v.mockRestore());
}
/** Vermerkt, dass in diesem Browser zuletzt vor so vielen Minuten gearbeitet wurde. @param {number} minuten */
const bedient = (minuten) =>
	localStorage.setItem(AKTIVITAET, String(Date.now() - minuten * 60_000));

/**
 * Ein Signal aus einem anderen Fenster desselben Browsers.
 * @param {string} key @param {string} newValue
 */
function anderesFenster(key, newValue) {
	window.dispatchEvent(new StorageEvent('storage', { key, newValue }));
}

/** Was jeder Scan an der Theke nebenbei vermerkt (omniboxReihe.svelte.js, omniboxScanReihe.test.js). */
const scanne = () => meldeAktivitaet(Date.now());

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
		serverErreichbar.mockReset().mockResolvedValue(true);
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

	// Der Server prüft das Passwort beim Mailserver, das dauert Sekunden; „Abmelden“ geht in der Zeit.
	it('wer sich abmeldet, während das Passwort geprüft wird, bleibt abgemeldet', async () => {
		/** @type {(antwort: any) => void} */
		let passwortStimmt = () => {};
		await fristLaeuftAb();
		vi.mocked(apiFetch).mockImplementation(
			() => new Promise((fertig) => (passwortStimmt = fertig))
		);
		const aufgeschlossen = lock.entsperren('richtig');
		await vi.advanceTimersByTimeAsync(10);
		lock.stop();
		const vorher = signal();

		passwortStimmt({ ok: true, status: 200, json: async () => KONTO });
		await aufgeschlossen;
		expect(uebernimm).not.toHaveBeenCalled();
		expect(signal(), 'kein anderes Fenster geht deshalb auf').toBe(vorher);
	});

	const OHNE_VERBINDUNG =
		'Ohne Verbindung lässt sich das Passwort nicht prüfen, die Anmeldung läuft über den Schulserver. ' +
		'Sobald die Verbindung zurück ist, geht es hier weiter; gescannte Vorgänge bleiben gespeichert.';
	it.each([
		[429, 'Zu viele Versuche, bitte kurz warten'],
		[503, 'Anmeldedienst nicht erreichbar'],
		[502, OHNE_VERBINDUNG],
		[504, OHNE_VERBINDUNG]
	])('sagt bei %i, warum es zu bleibt: %s', async (status, grund) => {
		serverAntwortet({ ...SPERRBAR, '/api/auth/entsperren': { status } });
		await fristLaeuftAb();
		expect(await lock.entsperren('richtig')).toBe(false);
		expect([lock.gesperrt, lock.entsperrFehler]).toEqual([true, grund]);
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

		const gemeldet = localStorage.getItem(SPERRE);
		vi.advanceTimersByTime(1000);
		lock.vomServerGesperrt();
		expect(localStorage.getItem(SPERRE), 'jede weitere 423 meldet nichts Neues').toBe(gemeldet);
	});

	it('der Start in eine gesperrte Anmeldung ist verdeckt, bevor der Wächter läuft', async () => {
		netz.wartendeAnzahl = 2;
		const abgleich = vi.spyOn(netz, 'starteAbgleich');
		expect(await lock.pruefeStart(true)).toBe(true);
		expect(lock.gesperrt, 'sonst würde die Anwendung einmal gerendert').toBe(true);
		lock.start();
		expect(abgleich, 'hinter der Sperre nimmt der Server nichts an').not.toHaveBeenCalled();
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

		it('nach einem Start in die Sperre steht nichts dahinter', async () => {
			await lock.pruefeStart(true);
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
		await lock.pruefeStart(true);
		lock.start();
		await vi.advanceTimersByTimeAsync(10 * 60_000);
		// Wer nebenan aufschließt, arbeitet dort; sein Fenster vermerkt es vor dem Signal.
		bedient(0);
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

		it('kommt sie erst nach der Frist zurück, bleibt sie verdeckt, und der Server sperrt', async () => {
			lock.start();
			verlasse();
			serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO }, ...SPERRBAR });
			await vi.advanceTimersByTimeAsync(4 * 60_000);
			expect(aufrufe(), 'im Speicher des Browsers läuft keine Uhr').not.toContain(
				'/api/auth/sperren'
			);
			await kommeZurueck();
			expect(lock.gesperrt).toBe(true);
			expect(aufrufe()).toContain('/api/auth/sperren');
			expect(signal()).toBe('gesperrt');
		});

		it('geht nach der Frist auf, wenn solange in einem anderen Fenster gearbeitet wurde', async () => {
			lock.start();
			verlasse();
			serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
			await vi.advanceTimersByTimeAsync(4 * 60_000);
			bedient(1);
			await kommeZurueck();
			expect(lock.gesperrt).toBe(false);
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

	// Wer das Fenster schließt, ohne sich abzumelden, lässt die Anmeldung offen. Solange das Programm
	// zu ist, sperrt niemand; gefragt wird beim nächsten Öffnen.
	describe('beim Öffnen', () => {
		const FRISTEN = '/api/einstellungen/sitzung';
		/** @param {number} minuten  Frist laut Server */
		async function oeffne(minuten) {
			serverAntwortet({
				[FRISTEN]: { status: 200, body: { sperre_minuten: minuten } },
				...SPERRBAR
			});
			const gesperrt = await lock.pruefeStart(false);
			lock.start();
			await vi.advanceTimersByTimeAsync(10);
			return gesperrt;
		}

		it('beginnt es gesperrt, wenn seit der Frist niemand gearbeitet hat, und der Server sperrt', async () => {
			bedient(15);
			const vermerk = localStorage.getItem(AKTIVITAET);
			expect(await oeffne(15)).toBe(true);
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([true, false]);
			expect(aufrufe()).toContain('/api/auth/sperren');
			expect(signal()).toBe('gesperrt');
			expect(localStorage.getItem(AKTIVITAET), 'sonst ginge das nächste Fenster auf').toBe(vermerk);
		});

		it.each([
			['die Frist noch läuft', 14, 15],
			['die Schule eine längere eingestellt hat', 60, 480],
			['die Sperre ausgeschaltet ist', 600, 0]
		])('geht es auf, wenn %s', async (_, zuletzt, frist) => {
			bedient(zuletzt);
			expect(await oeffne(frist)).toBe(false);
			expect(lock.gesperrt).toBe(false);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
		});

		it('fragt es auch, wenn der Browser keine Bedienung vermerkt hat oder nichts verrät', async () => {
			expect(await oeffne(15)).toBe(true);

			lock.stop();
			lock = new LeerlaufSperre();
			const verweigert = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
				throw new Error('SecurityError');
			});
			const gesperrt = await oeffne(15).finally(() => verweigert.mockRestore());
			expect(gesperrt).toBe(true);
		});

		it('gelten 15 Minuten, wenn sich die Frist nicht lesen lässt', async () => {
			serverAntwortet({ [FRISTEN]: { status: 503 } });
			for (const [zuletzt, gesperrt] of /** @type {const} */ ([
				[14, false],
				[15, true]
			])) {
				bedient(zuletzt);
				expect(await new LeerlaufSperre().pruefeStart(false), `nach ${zuletzt} Minuten`).toBe(
					gesperrt
				);
			}
		});

		it('ist verdeckt, bevor der Server davon weiß, und bleibt es, bis er die Sperre bestätigt', async () => {
			bedient(20);
			serverAntwortet({ '/api/auth/sperren': { status: 503 } });
			expect(await lock.pruefeStart(false)).toBe(true);
			lock.start();
			await vi.advanceTimersByTimeAsync(10);
			expect([lock.gesperrt, signal()]).toEqual([true, '']);

			serverAntwortet(SPERRBAR);
			await vi.advanceTimersByTimeAsync(60_000);
			expect([lock.gesperrt, signal()]).toEqual([true, 'gesperrt']);
		});
	});

	// Schläft der Rechner, stehen die Uhren still, die Zeit geht weiter.
	describe('nach dem Aufwachen des Rechners', () => {
		/** @param {number} minuten */
		const schlafe = (minuten) => vi.setSystemTime(Date.now() + minuten * 60_000);
		const taste = () =>
			document.body.dispatchEvent(new KeyboardEvent('keydown', { key: '1', bubbles: true }));
		const inDerMaske = vi.fn();
		/** @type {() => void} */
		let schildAb;
		beforeEach(() => {
			schildAb = stelleSperrSchildAuf(lock);
			inDerMaske.mockClear();
			document.body.addEventListener('keydown', inDerMaske);
		});
		afterEach(() => {
			document.body.removeEventListener('keydown', inDerMaske);
			schildAb();
		});

		it('sperrt die erste Bedienung, wenn die Frist im Schlaf vergangen ist, und tut sonst nichts', async () => {
			lock.start();
			schlafe(4);
			taste();
			await vi.advanceTimersByTimeAsync(10);
			expect([lock.gesperrt, lock.anwendungSteht]).toEqual([true, true]);
			expect(aufrufe()).toContain('/api/auth/sperren');
			expect(inDerMaske, 'Enter speicherte sonst die offene Maske').not.toHaveBeenCalled();
		});

		// Sonst ginge das Buch, das nach dem Aufwachen gescannt wird, an den Leser davor.
		it('reicht der Schlaf nur für die Frist der Theke, ist sie vor der ersten Bedienung leer', () => {
			lock.start();
			schlafe(0.9);
			taste();
			expect(omniboxStore.aktiverLeser, 'die Frist ist noch nicht vorbei').not.toBeNull();
			schlafe(2);
			taste();
			expect([lock.gesperrt, omniboxStore.aktiverLeser]).toEqual([false, null]);
			expect(inDerMaske, 'die Eingabe selbst zählt').toHaveBeenCalledTimes(2);

			lock.thekeLeerenMinuten = 0;
			omniboxStore.aktiverLeser = { id: 's2', vorname: 'Ben' };
			schlafe(2);
			taste();
			expect(omniboxStore.aktiverLeser, 'null heißt aus').not.toBeNull();
		});

		it('nach einem kurzen Schlaf und bei Arbeit im anderen Fenster nicht', () => {
			lock.start();
			schlafe(2);
			taste();
			schlafe(4);
			bedient(1);
			taste();
			expect(lock.gesperrt).toBe(false);
		});

		it('ohne Netz leert sich die Theke einmal, danach wird weitergearbeitet', () => {
			lock.start();
			netz.ohneNetz = true;
			schlafe(4);
			taste();
			expect([lock.gesperrt, omniboxStore.aktiverLeser]).toEqual([false, null]);
			omniboxStore.aktiverLeser = { id: 's2', vorname: 'Ben' };
			taste();
			expect(omniboxStore.aktiverLeser, 'sonst leerte jede Taste die Theke').not.toBeNull();
			expect(inDerMaske).toHaveBeenCalledTimes(2);
		});

		// Gleich nach dem Aufwachen hat ein Rechner oft noch kein Netz: Aufschließen könnte ihn niemand.
		it('fehlt das Netz noch, kommt die Sperre mit ihm, auch wenn inzwischen die Maus bewegt wurde', async () => {
			lock.start();
			const vermerk = localStorage.getItem(AKTIVITAET);
			netz.ohneNetz = true;
			schlafe(4);
			taste();
			await vi.advanceTimersByTimeAsync(2000);
			taste();
			expect(lock.gesperrt).toBe(false);
			expect(localStorage.getItem(AKTIVITAET), 'neu geladen fragt es sonst nicht').toBe(vermerk);

			netz.ohneNetz = false;
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt).toBe(true);
			expect(aufrufe()).toContain('/api/auth/sperren');
		});

		it('wer dann ohne Netz scannt, gilt als bei der Arbeit, auch nach dem Neuladen', () => {
			lock.start();
			netz.ohneNetz = true;
			schlafe(4);
			taste();
			scanne();
			netz.ohneNetz = false;
			netzIstZurueck();
			expect(lock.gesperrt).toBe(false);
			expect(localStorage.getItem(AKTIVITAET)).toBe(String(Date.now()));
		});

		it('ein ohne Netz gescannter Ausweis bleibt auch dann nur bis zur Frist der Theke stehen', async () => {
			lock.start();
			netz.ohneNetz = true;
			schlafe(4);
			taste();
			omniboxStore.aktiverLeser = { id: 's2', vorname: 'Ben' };
			await vi.advanceTimersByTimeAsync(61_000);
			expect(omniboxStore.aktiverLeser, 'das nächste Buch ginge sonst auf seinen Namen').toBeNull();
		});
	});

	// Steht nur das Programm am Server, meldet der Browser weiter Netz. Der Sperrbildschirm ginge dann mit
	// keinem Passwort auf, und die Theke stünde, bis der Server wieder da ist.
	describe('antwortet nur das Programm am Server nicht', () => {
		const taste = () => window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }));
		/** @type {() => void} */
		let schildAb;
		beforeEach(() => {
			schildAb = stelleSperrSchildAuf(lock);
			lock.start();
			serverErreichbar.mockResolvedValue(false);
		});
		afterEach(() => schildAb());
		const nachDerFrist = () => vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		/** Der Server antwortet wieder, und eine Minute vergeht. */
		function serverIstZurueck() {
			serverErreichbar.mockResolvedValue(true);
			return vi.advanceTimersByTimeAsync(60_000);
		}

		it('leert sich die Theke und bleibt offen', async () => {
			await nachDerFrist();
			expect([lock.gesperrt, omniboxStore.aktiverLeser]).toEqual([false, null]);
			taste();
			expect(lock.gesperrt, 'auch die nächste Bedienung sperrt nicht').toBe(false);
			expect(aufrufe()).not.toContain('/api/auth/sperren');
		});

		it('kommt die Sperre, sobald er wieder antwortet, auch wenn inzwischen die Maus bewegt wurde', async () => {
			await nachDerFrist();
			await vi.advanceTimersByTimeAsync(60_000);
			window.dispatchEvent(new Event('pointermove'));
			expect(lock.gesperrt).toBe(false);
			await serverIstZurueck();
			expect(lock.gesperrt).toBe(true);
			expect(aufrufe()).toContain('/api/auth/sperren');
		});

		it.each([
			['', 0],
			[', auch wenn die Uhr des Rechners inzwischen zurückgestellt wurde', 60]
		])('arbeitet weiter, wer inzwischen gescannt hat%s', async (_, minuten) => {
			await nachDerFrist();
			vi.setSystemTime(Date.now() - minuten * 60_000);
			taste();
			scanne();
			await serverIstZurueck();
			expect(lock.gesperrt).toBe(false);
		});

		it('bleibt ein Ausweis stehen, der inzwischen gescannt ist', async () => {
			await nachDerFrist();
			taste();
			omniboxStore.aktiverLeser = { id: 's2', vorname: 'Ben' };
			serverErreichbar.mockClear();
			await vi.advanceTimersByTimeAsync(40_000);
			taste();
			await vi.advanceTimersByTimeAsync(40_000);
			expect(serverErreichbar, 'inzwischen ist noch einmal gefragt').toHaveBeenCalled();
			expect([lock.gesperrt, omniboxStore.aktiverLeser?.id]).toEqual([false, 's2']);
		});

		it('sperrt auch nicht, wer eine Taste drückt, während noch gefragt wird', async () => {
			serverErreichbar.mockImplementation(async () => {
				taste();
				return false;
			});
			await nachDerFrist();
			expect(serverErreichbar).toHaveBeenCalled();
			expect(lock.gesperrt).toBe(false);
		});

		it('sperrt nicht, wer scannt, während noch gefragt wird', async () => {
			serverErreichbar.mockImplementation(async () => {
				scanne();
				return true;
			});
			await nachDerFrist();
			expect(lock.gesperrt).toBe(false);
		});

		it('sperrt nicht mehr, wer abgemeldet ist, bevor der Server antwortet', async () => {
			serverErreichbar.mockImplementation(async () => {
				lock.stop();
				return true;
			});
			await nachDerFrist();
			expect(lock.gesperrt).toBe(false);
			expect(vi.getTimerCount(), 'abgemeldet läuft keine Uhr mehr').toBe(0);
		});

		it('wartet die Sperre auf den Server, auch wenn das Netz schon zurück ist', async () => {
			netz.ohneNetz = true;
			await nachDerFrist();
			expect(serverErreichbar, 'ohne Netz ist die Antwort bekannt').not.toHaveBeenCalled();
			netz.ohneNetz = false;
			netzIstZurueck();
			await vi.advanceTimersByTimeAsync(10);
			expect(lock.gesperrt).toBe(false);
			await serverIstZurueck();
			expect(lock.gesperrt).toBe(true);
		});

		it('trifft nach dem Abmelden nicht den Nächsten, auch wenn der Browser nichts speichert', async () => {
			const mitSpeicher = ohneSpeicher();
			try {
				await nachDerFrist();
				lock.stop();
				serverErreichbar.mockResolvedValue(true);
				lock.start();
				await vi.advanceTimersByTimeAsync(2 * 60_000);
				expect(lock.gesperrt).toBe(false);
			} finally {
				mitSpeicher();
			}
		});

		it('kommt nach dem Aufschließen nicht von selbst wieder', async () => {
			serverAntwortet({ ...SPERRBAR, '/api/auth/entsperren': { status: 200, body: KONTO } });
			await nachDerFrist();
			await serverIstZurueck();
			expect(lock.gesperrt).toBe(true);
			vi.setSystemTime(Date.now() - 60 * 60_000);
			expect(await lock.entsperren('geheim')).toBe(true);
			await vi.advanceTimersByTimeAsync(2 * 60_000);
			expect(lock.gesperrt).toBe(false);
		});
	});

	/** Alle zwei Minuten eine Taste, die Frist sind drei. */
	async function arbeite() {
		for (let i = 0; i < 6; i++) {
			await vi.advanceTimersByTimeAsync(2 * 60_000);
			window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }));
			expect(lock.gesperrt, `nach ${2 * (i + 1)} Minuten`).toBe(false);
		}
	}

	it('sperrt niemanden bei der Arbeit, auch wenn der Browser nichts speichert', async () => {
		const mitSpeicher = ohneSpeicher();
		const schildAb = stelleSperrSchildAuf(lock);
		try {
			lock.start();
			await arbeite();
		} finally {
			schildAb();
			mitSpeicher();
		}
	});

	it('sperrt niemanden bei der Arbeit, wenn die Uhr des Rechners zurückgestellt wird', async () => {
		lock.start();
		vi.setSystemTime(Date.now() - 60 * 60_000);
		await arbeite();
	});

	it('sperrt nach der Frist auch, wenn die Uhr des Rechners inzwischen zurückgestellt wurde', async () => {
		lock.start();
		vi.setSystemTime(Date.now() - 60 * 60_000);
		await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
		expect(lock.gesperrt).toBe(true);
	});

	// Auf den öffentlichen Seiten läuft die Frist ab hier weiter (offeneAnmeldung.js).
	it('vermerkt schon den Start als Bedienung, den in eine Sperre nicht', async () => {
		lock.start();
		expect(localStorage.getItem(AKTIVITAET)).toBe(String(Date.now()));

		lock.stop();
		localStorage.clear();
		await lock.pruefeStart(true);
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

		it('ein Scan ohne Netz im anderen Fenster hebt auch hier die fällige Sperre auf', async () => {
			netz.ohneNetz = true;
			lock.start();
			await vi.advanceTimersByTimeAsync(3 * 60_000 + 10);
			scanne();
			anderesFenster(AKTIVITAET, String(Date.now()));
			netz.ohneNetz = false;
			netzIstZurueck();
			expect(lock.gesperrt).toBe(false);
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

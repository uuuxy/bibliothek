import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import 'fake-indexeddb/auto';

// Ein Offline-Scan bei geladenem Schüler ist eine AUSLEIHE (Rasterdurchgang 06.09.2026).
//
// Bis dahin legte die Omnibox JEDEN Offline-Scan als „checkin" ab. Der Payload-Bauer des
// Syncs schickt `active_leser_id` nur bei „checkout" — einem Typ, den niemand je
// einreihte; der Zweig war unerreichbar. Der Server las das Schweigen als Rückgabe: Das
// Buch war schon draußen, die Rückgabe scheiterte mit 400, und der Eintrag flog aus der
// Warteschlange. Das Kind hatte das Buch, das System sagte „verfügbar".
//
// Geprüft wird der ECHTE Weg: fuehreAktionAus mit einem Netzwerkfehler, so wie er im
// WLAN-Loch entsteht.
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => {
		throw new TypeError('Failed to fetch');
	}),
	apiClient: { post: vi.fn() }
}));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
// Die Barcode-Liste wird gestellt: Hier geht es um das EINREIHEN, nicht um das Holen.
vi.mock('./buchBarcodes.svelte.js', () => ({
	buchBarcodes: {
		/** @param {string} n */
		istBuch: (n) => n === '76887' || n === '2345670012365',
		bereitstellen: vi.fn(),
		laden: vi.fn(),
		auffrischen: vi.fn(),
		anzahl: 1,
		geholtAm: 0
	}
}));

import { apiClient } from '../apiFetch.js';
import { omniboxStore } from './omnibox.svelte.js';
import { snackbars } from './snackbars.svelte.js';
import { thekeLeeren } from './thekeLeeren.js';

// Nach jedem Fall die Zeitgeber der Theke stoppen. `scanfeldWiederScharfstellen` plant
// einen Fokussprung über 50 ms, der `document` anfasst — endet die Datei vorher, baut
// Vitest jsdom ab, und der Rückruf reisst den GANZEN Lauf rot („Unhandled Errors:
// document is not defined"), obwohl jeder Test grün ist. Genau so stand die CI am
// 16.09.2026. Belegt in stores/omniboxZeitgeber.test.js.
afterEach(() => omniboxStore.stoppeZeitgeber());

import { ladeWarteschlange, dequeueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';

/**
 * Eine Server-Antwort, wie apiClient.post sie liefert.
 * @param {any} daten
 */
function antwort(daten) {
	return /** @type {any} */ ({ ok: true, status: 200, json: async () => daten });
}

/**
 * Eine Fehlantwort ohne Rumpf, wie ein Proxy sie gibt, dessen Backend fehlt.
 * @param {number} status
 */
function proxyFehler(status) {
	return /** @type {any} */ ({ ok: false, status, headers: new Headers(), text: async () => '' });
}

async function leere() {
	for (const item of await ladeWarteschlange()) await dequeueOfflineAction(item.id);
	await offlineSync.zaehleNeu();
}

describe('Omnibox offline', () => {
	beforeEach(async () => {
		await leere();
		vi.clearAllMocks();
		// Ein ECHTER Versandfehler, wie er im WLAN-Loch entsteht. Bis zum 15.09.2026 lieferte
		// der Mock undefined, und der TypeError kam aus `res.ok` — der Test maß den Fehler aus
		// Commit 2 (Auswertung im selben catch), nicht den Netzausfall.
		vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));
		omniboxStore.aktiverLeser = null;
		// Der Ausweis-Merker ueberlebt einen Scan mit Absicht — genau deshalb muss ihn
		// jeder Fall ausdruecklich raeumen, sonst misst der naechste die Spuren des vorigen.
		omniboxStore.offlineAusweis = '';
		omniboxStore.eingabe = '';
	});

	// Der Eintrag trägt die Person VOM SCAN, nicht die vom Zeitpunkt des Scheiterns.
	// Bis dahin las speichereOfflineAktion Person und Absicht erst
	// nach der hängenden Anfrage (Timeout 10 s): Escape oder „Theke leeren" in dieser Zeit,
	// und das Buch ging als Rückgabe ohne Person in die Warteschlange.
	it('hält Person und Absicht beim Scan fest, nicht erst beim Scheitern', async () => {
		/** @type {(e: Error) => void} */
		let scheitern = () => {};
		vi.mocked(apiClient.post).mockImplementationOnce(
			() => new Promise((_, rej) => (scheitern = /** @type {any} */ (rej)))
		);
		omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna', nachname: 'Müller' };
		omniboxStore.eingabe = 'B-10234';
		const laeuft = omniboxStore.fuehreAktionAus(new Event('submit'));
		// Während die Anfrage hängt: Escape an der Theke.
		omniboxStore.aktiverLeser = null;
		scheitern(new Error('Der Server hat nicht rechtzeitig geantwortet'));
		await laeuft;

		const q = await ladeWarteschlange();
		expect(q).toHaveLength(1);
		expect(q[0].leser_id, 'die Person vom Scan').toBe('schueler-7');
		expect(q[0].art, 'die Absicht vom Scan').toBe('ausleihe');
		expect(q[0].gescannt_am).toBeGreaterThan(0);
	});

	// Nur ein gescheiterter VERSAND gehört in die Warteschlange. Bis
	// dahin lag verarbeiteAktionsErgebnis im selben catch: Ein TypeError aus der Auswertung
	// einer gelungenen 200-Antwort wurde eingereiht — mit demselben Idempotenz-Schlüssel, den
	// der Server schon kannte; nach Ablauf des Caches (24 h) wäre neu gebucht worden.
	it('reiht eine gelungene, aber unauswertbare Antwort NICHT ein', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			// Die Auswertung wirft beim ersten Blick auf das Buch.
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					type: 'rueckgabe',
					get book() {
						throw new TypeError('Antwort nicht auswertbar');
					}
				})
			})
		);
		omniboxStore.eingabe = 'B-10234';
		await omniboxStore.fuehreAktionAus(new Event('submit'));
		expect(
			await ladeWarteschlange(),
			'eine Antwort kam an — das ist kein Netzausfall'
		).toHaveLength(0);
		expect(omniboxStore.rueckmeldung.fehler, 'der Fehler wird gezeigt, nicht versteckt').toMatch(
			/Fehler/
		);
	});

	// Bricht die Verbindung mitten in der Antwort ab, ist sie nicht angekommen. Gebucht ist
	// vielleicht schon, das weiß der Server am Schlüssel. Ein roter Fehler schickte das Buch ein
	// zweites Mal unter den Scanner, und der zweite Scan gäbe es zurück.
	it('reiht ein Buch ein, dessen Antwort mitten im Lesen abbricht', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => {
					throw new TypeError('network error');
				}
			})
		);
		omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna', nachname: 'Müller' };
		omniboxStore.eingabe = 'B-10234';
		await omniboxStore.fuehreAktionAus(new Event('submit'));

		const q = await ladeWarteschlange();
		expect(q).toMatchObject([{ barcode: 'B-10234', art: 'ausleihe', leser_id: 'schueler-7' }]);
		expect(q[0].id, 'mit dem Schlüssel des Scans, sonst buchte der Server zweimal').toBe(
			vi.mocked(apiClient.post).mock.calls[0][1].idempotency_key
		);
	});

	// „Buch zurückgeben" in der Akte ist eine RÜCKGABE — auch offline.
	// Online entscheidet der Server (das Buch liegt beim geladenen Schüler → Rückgabe); offline
	// entschied bis zum 15.09.2026 nur „Schüler geladen?", und der Knopf reihte eine Ausleihe
	// ein. Beim Nachbuchen wäre daraus eine Rückgabe geworden (Buch schon bei ihm) — beim
	// Doppelklick aber die zweite Ausleihe eine echte, und das Kind hätte das Buch wieder.
	it('„Buch zurückgeben" im Profil ist offline eine Rückgabe, auch beim Doppelklick', async () => {
		omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna', nachname: 'Müller' };
		await omniboxStore.gibZurueck('B-10234');
		await omniboxStore.gibZurueck('B-10234');
		const q = await ladeWarteschlange();
		expect(q.map((e) => e.art)).toEqual(['rueckgabe', 'rueckgabe']);
		expect(q.map((e) => e.leser_id)).toEqual(['schueler-7', 'schueler-7']);
	});

	// Mit geladenem Kollegen ist ein Offline-Buch eine Ausleihe an ihn.
	// Bis dahin entschied nur aktiverLeser, und
	// das Buch ging mit geladener Lehrkraft als Rückgabe in die Warteschlange.
	//
	// Seit Migration 125 steht ein Kollege in demselben Platz wie ein Schüler — der Eintrag
	// trägt seine Leser-Kennung im selben Feld.
	it('reiht mit geladenem Kollegen eine Ausleihe an ihn ein', async () => {
		omniboxStore.aktiverLeser = {
			id: 'leser-3',
			vorname: 'Karl',
			nachname: 'Kraft',
			art: 'lehrkraft'
		};
		omniboxStore.eingabe = 'B-10234';
		await omniboxStore.fuehreAktionAus(new Event('submit'));
		const q = await ladeWarteschlange();
		expect(q).toHaveLength(1);
		expect(q[0].art, 'eine Ausleihe, keine Rückgabe').toBe('ausleihe');
		expect(q[0].leser_id).toBe('leser-3');
		omniboxStore.aktiverLeser = null;
	});

	it('reiht mit geladenem Schüler eine Ausleihe ein, ohne ihn eine Rückgabe', async () => {
		omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna', nachname: 'Müller' };
		omniboxStore.eingabe = 'B-10234';
		await omniboxStore.fuehreAktionAus(new Event('submit'));

		let q = await ladeWarteschlange();
		expect(q, 'der Scan wurde offline gespeichert').toHaveLength(1);
		expect(q[0].art, 'mit Schüler an der Theke ist der Scan eine Ausleihe').toBe('ausleihe');
		expect(q[0].leser_id).toBe('schueler-7');
		expect(typeof q[0].besuch_seit_ms, 'die Dauer des Besuchs geht mit').toBe('number');

		// Gegenprobe: ohne Schüler bleibt es eine Rückgabe.
		await leere();
		omniboxStore.aktiverLeser = null;
		omniboxStore.eingabe = 'B-10235';
		await omniboxStore.fuehreAktionAus(new Event('submit'));
		q = await ladeWarteschlange();
		expect(q).toHaveLength(1);
		expect(q[0].art).toBe('rueckgabe');
		expect(q[0].leser_id).toBeNull();
		expect(q[0].besuch_seit_ms, 'ohne Person kein Besuch').toBeUndefined();
	});

	// Jede FORM, die an der Theke wirklich ueber den Tisch geht — nicht fuenfmal `B-10234`.
	//
	// Genau daran scheiterte der Nachweis am Stack (16.09.2026): `speichereOfflineAktion`
	// nahm nur `B-` an und warf alles andere mit einem nackten „Netzwerkfehler" weg. Kein
	// Testfall dieser Datei konnte das sehen, weil jeder `B-10234` scannte.
	describe('alle Buchformen, nicht nur B-', () => {
		it('reiht ein LMF-Buch ein — auch ohne Barcode-Liste', async () => {
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna', nachname: 'Müller' };
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(q).toHaveLength(1);
			expect(q[0].barcode).toBe('LMF-2025-0007');
			expect(q[0].art).toBe('ausleihe');
		});

		it('reiht eine nackte Nummer aus der bisherigen Bibliothekssoftware ein, die auf der Liste steht', async () => {
			omniboxStore.eingabe = '76887';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(q).toHaveLength(1);
			expect(q[0].barcode).toBe('76887');
		});

		it('bucht ein Etikett aus der bisherigen Bibliothekssoftware unter der NUMMER, nicht unter dem Strichcode', async () => {
			// Der Aufdruck lautet 76887, der Strichcode traegt die EAN-13 darum herum.
			// Der Server kennt nur die Nummer.
			omniboxStore.eingabe = '7688700012351';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(q).toHaveLength(1);
			expect(q[0].barcode).toBe('76887');
		});

		it('legt ein Buch, das mit seinem Strichcode auf der Liste steht, mit ihm ab und nennt die gedruckte Nummer', async () => {
			omniboxStore.eingabe = '2345670012365';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(q.map((eintrag) => eintrag.barcode)).toEqual(['2345670012365']);
			expect(snackbars.toasts.map((t) => t.message)).toContain(
				'Offline: Aktion für „234567“ gespeichert'
			);
		});

		it('bucht einen Ausweis nicht, sondern merkt ihn sich', async () => {
			// Bis zum 16.09.2026 wurde er mit einem nackten „Netzwerkfehler" verworfen;
			// kurz darauf abgewiesen mit Begruendung; seit dem Ausweis-Merker wird er
			// gemerkt. Eine Buchung ist er in keinem Fall.
			Object.defineProperty(navigator, 'onLine', { value: false, configurable: true });
			omniboxStore.eingabe = 'A-00042';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(await ladeWarteschlange(), 'ein Ausweis ist keine Buchung').toHaveLength(0);
			expect(omniboxStore.offlineAusweis).toBe('A-00042');
			Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
		});

		it('sagt bei einem getippten Namen, dass es ohne Netz keine Namenssuche gibt', async () => {
			omniboxStore.eingabe = 'Mueller';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(await ladeWarteschlange()).toHaveLength(0);
			expect(omniboxStore.rueckmeldung.fehler).toMatch(/nach Namen/);
			// Ueber einen Namen von „der Buchliste" zu reden, half niemandem weiter.
			expect(omniboxStore.rueckmeldung.fehler).not.toMatch(/Buchliste/);
		});

		it('nennt eine unbekannte Nummer unklar und bucht sie NICHT', async () => {
			omniboxStore.eingabe = '999999';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(await ladeWarteschlange()).toHaveLength(0);
			expect(omniboxStore.rueckmeldung.fehler).toMatch(/nicht eindeutig|NICHT gebucht/);
		});

		it.each([
			['ein altes Etikett mit der gedruckten Nummer', '9152400012358', '91524'],
			['eine ISBN vom Verlag ganz', '9783100012357', '9783100012357']
		])('nennt %s, wenn kein Buch auf der Liste sie trägt', async (_name, scan, genannt) => {
			omniboxStore.eingabe = scan;
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(await ladeWarteschlange()).toHaveLength(0);
			expect(omniboxStore.rueckmeldung.fehler).toContain(
				`„${genannt}“ ist ohne Netz nicht eindeutig`
			);
		});
	});

	// Der ohne Netz gescannte Ausweis (Stufe 3, Commit 15).
	//
	// Die Theke merkt sich die NUMMER und sonst nichts — Personendaten liegen bewusst
	// nicht auf dem Theken-Rechner. Aufloesen kann sie nur der Server beim Nachbuchen;
	// die Tuer kennt dafuer `ausweis_barcode`.
	describe('Ausweis ohne Netz', () => {
		/** @param {boolean} an */
		const netz = (an) =>
			Object.defineProperty(navigator, 'onLine', { value: an, configurable: true });

		beforeEach(() => netz(false));
		afterEach(() => netz(true));

		it('merkt sich den Ausweis und laesst die vorher geladene Person fallen', async () => {
			// Sonst zeigte die Theke einen Namen, waehrend die folgenden Buecher an eine
			// ANDERE Person gingen.
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(omniboxStore.offlineAusweis).toBe('S-10001');
			expect(omniboxStore.aktiverLeser).toBeNull();
			expect(await ladeWarteschlange(), 'der Ausweis selbst ist keine Buchung').toHaveLength(0);
		});

		// Ohne Konto steht unter dem Scanfeld sonst weiter, was zu den Büchern der vorigen Person gehört.
		it('nimmt mit der Person die Hinweise zu ihren Büchern weg', async () => {
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			const book = { id: 'ex-e', titel: 'Englisch 8', hinweis: '1 CD' };
			vi.mocked(apiClient.post).mockResolvedValueOnce(
				/** @type {any} */ ({ ok: true, json: async () => ({ type: 'ausleihe', book }) })
			);
			omniboxStore.eingabe = 'B-10234';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.ausgabeHinweise).toHaveLength(1);

			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.aktiverLeser).toBeNull();
			expect(omniboxStore.ausgabeHinweise).toEqual([]);
		});

		// Ein unklarer Scan kann der Ausweis eines anderen Kindes sein: Danach geht kein Buch mehr
		// an die Person, die vorher geladen war.
		it('laesst nach einem unklaren Scan auch die geladene Person fallen', async () => {
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			omniboxStore.eingabe = '999999';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.aktiverLeser).toBeNull();

			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(
				q.some((e) => e.leser_id === 'schueler-7'),
				'kein Buch an Anna'
			).toBe(false);
		});

		it('schreibt die folgenden Buecher dem gemerkten Ausweis zu', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			const q = await ladeWarteschlange();
			expect(q).toHaveLength(1);
			expect(q[0].ausweis_barcode).toBe('S-10001');
			// Ohne Person UND ohne Merker waere es eine Rueckgabe — mit Merker ist es eine
			// Ausleihe an die Person hinter der Karte.
			expect(q[0].art).toBe('ausleihe');
		});

		// Ein Ausweis aus der bisherigen Bibliothekssoftware traegt keine Vorsilbe; die Theke erkennt ihn an seiner Form und
		// behandelt ihn wie jeden Ausweis ohne Netz.
		it('merkt sich einen alten Ausweis aus der bisherigen Bibliothekssoftware und schreibt ihm die folgenden Buecher zu', async () => {
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			omniboxStore.eingabe = 'B12345678901';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.offlineAusweis).toBe('B12345678901');
			expect(omniboxStore.aktiverLeser).toBeNull();

			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const q = await ladeWarteschlange();
			expect(q).toHaveLength(1);
			expect(q[0]).toMatchObject({
				art: 'ausleihe',
				ausweis_barcode: 'B12345678901',
				leser_id: null
			});
		});

		// Mit jedem Buch geht die Dauer des Besuchs mit: Daran nimmt das Nachbuchen zurück, was
		// schon vor dem Besuch auf dem Konto lag, wie am Netz (nachbuchen_buchen.go). Gemessen
		// wird mit performance.now(), das nicht mit der Wanduhr springt.
		it('misst den Besuch ab dem ersten Scan der Person, neu mit jedem Ausweis', async () => {
			let uhr = 0;
			const jetzt = vi.spyOn(performance, 'now').mockImplementation(() => uhr);
			/** @param {string} code @param {number} ms */
			const scanne = async (code, ms) => {
				uhr = ms;
				omniboxStore.eingabe = code;
				await omniboxStore.fuehreAktionAus(new Event('submit'));
			};
			try {
				await scanne('S-10001', 1000);
				await scanne('LMF-2025-0007', 5000);
				await scanne('LMF-2025-0008', 25000);
				// Dieselbe Person zeigt ihren Ausweis noch einmal: ein neuer Besuch.
				await scanne('S-10001', 40000);
				await scanne('LMF-2025-0009', 41000);
			} finally {
				jetzt.mockRestore();
			}

			// Nach Barcode geordnet: Die Warteschlange ordnet nach der Wanduhr, und die steht im Test.
			const q = (await ladeWarteschlange()).sort((a, b) => a.barcode.localeCompare(b.barcode));
			expect(q.map((e) => [e.barcode, e.besuch_seit_ms])).toEqual([
				['LMF-2025-0007', 0],
				['LMF-2025-0008', 20000],
				['LMF-2025-0009', 1000]
			]);
		});

		// Fällt das Netz wieder aus, nachdem der Server den gemerkten Ausweis aufgelöst hat, steht
		// dieselbe Person an der Theke. Begänne ihr Besuch dann neu, gälte ein Buch von vorhin als
		// schon vorher ausgeliehen, und ein zweiter Scan gäbe es zurück.
		it('derselbe Besuch läuft weiter, wenn der gemerkte Ausweis aufgelöst ist', async () => {
			let uhr = 0;
			const jetzt = vi.spyOn(performance, 'now').mockImplementation(() => uhr);
			/** @param {string} code @param {number} ms */
			const scanne = async (code, ms) => {
				uhr = ms;
				omniboxStore.eingabe = code;
				await omniboxStore.fuehreAktionAus(new Event('submit'));
			};
			try {
				await scanne('S-10001', 1000);
				await scanne('LMF-2025-0007', 5000);

				netz(true);
				vi.mocked(apiClient.post).mockImplementation(async (pfad, body) => {
					if (pfad !== '/api/action') {
						const ergebnisse = body.eintraege.map((/** @type {any} */ e) => ({
							schluessel: e.schluessel,
							ergebnis: 'ausgeliehen'
						}));
						return antwort({ ergebnisse });
					}
					return body.query === 'S-10001'
						? antwort({ type: 'student', student: { id: 'leser-1', vorname: 'Mia' } })
						: antwort({ type: 'ausleihe', book: { titel: 'Momo' } });
				});
				await scanne('LMF-2025-0008', 25000);
				expect(omniboxStore.aktiverLeser?.id, 'die Person ist geladen').toBe('leser-1');

				vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));
				await scanne('LMF-2025-0007', 40000);
			} finally {
				jetzt.mockRestore();
			}
			expect(await ladeWarteschlange()).toMatchObject([
				{ barcode: 'LMF-2025-0007', leser_id: 'leser-1', besuch_seit_ms: 35000 }
			]);
		});

		it('ein unklarer Scan sperrt die Zuordnung: der Merker faellt', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			omniboxStore.eingabe = '999999'; // weder Buch noch erkennbarer Ausweis
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(omniboxStore.offlineAusweis, 'bis zum naechsten eindeutigen Ausweis').toBe('');
		});

		// DER gefaehrliche Fall: Merker steht, und das naechste Buch wird gescannt. Ginge
		// es einfach online hinaus, schickte es keine Person mit — und der Server liest das
		// Schweigen als RUECKGABE. Entschieden wird deshalb an der Wirkung eines
		// Ausweisscans, nicht an `navigator.onLine`.
		it('loest den Merker auf und bucht das Buch dann normal', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.offlineAusweis).toBe('S-10001');

			// Die Verbindung ist zurueck: Der Ausweis laedt die Person, das Buch wird gebucht.
			netz(true);
			vi.mocked(apiClient.post).mockImplementation(async (_pfad, body) =>
				body.query === 'S-10001'
					? antwort({
							type: 'student',
							student: { id: 'leser-1', vorname: 'Mia', nachname: 'Klein' }
						})
					: antwort({ type: 'ausleihe', book: { titel: 'Momo' } })
			);
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(await ladeWarteschlange(), 'online gebucht, nichts eingereiht').toHaveLength(0);
			expect(omniboxStore.offlineAusweis, 'der Merker ist verbraucht').toBe('');
			expect(omniboxStore.aktiverLeser?.id, 'die Person steht an der Theke').toBe('leser-1');
			// Drei Anfragen: der Ausweisscan ohne Netz (scheitert), die Aufloesung des
			// Merkers, dann das Buch.
			const gesendet = vi.mocked(apiClient.post).mock.calls.map((c) => c[1].query);
			expect(gesendet, 'erst der Ausweis, dann das Buch').toEqual([
				'S-10001',
				'S-10001',
				'LMF-2025-0007'
			]);
			expect(
				vi.mocked(apiClient.post).mock.calls[2][1].active_leser_id,
				'das Buch traegt die Person — sonst waere es eine Rueckgabe'
			).toBe('leser-1');
		});

		// Der haeufigste Ausfall: Der SERVER ist weg, das WLAN steht. `navigator.onLine`
		// sagt „online" — bis zum 16.09.2026 bat die Theke dann endlos um einen erneuten
		// Ausweisscan, der wieder nur offline ankam. Kein Buch war mehr buchbar.
		it('reiht das Buch ein, wenn das WLAN steht, aber der Server weg ist', async () => {
			netz(true); // WLAN da — der Browser weiss nichts vom Serverausfall
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.offlineAusweis, 'der Ausweis wird trotzdem gemerkt').toBe('S-10001');

			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			const q = await ladeWarteschlange();
			expect(q, 'das Buch liegt in der Warteschlange').toHaveLength(1);
			expect(q[0].ausweis_barcode).toBe('S-10001');
			expect(q[0].art).toBe('ausleihe');
			expect(omniboxStore.offlineAusweis, 'der Merker steht weiter').toBe('S-10001');
		});

		// Ist das Backend weg, antwortet der Proxy davor mit 502 (Caddy, update_caddy.sh); 503
		// kommt, wenn der Server die Sitzung nicht lesen kann, 504 bei einer Frist des Proxys.
		// Gearbeitet hat der Server dann nicht: ein gescheiterter Versand wie ein Netzfehler, und das
		// Band sagt „Scannen geht weiter". Beim Nachbuchen sagt der Schlüssel, falls doch gebucht.
		it.each([502, 503, 504])(
			'reiht ein Buch ein, wenn der Proxy mit %i antwortet',
			async (status) => {
				netz(true);
				vi.mocked(apiClient.post).mockResolvedValue(proxyFehler(status));
				omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
				omniboxStore.eingabe = 'LMF-2025-0007';
				await omniboxStore.fuehreAktionAus(new Event('submit'));

				const q = await ladeWarteschlange();
				expect(q, 'das Buch liegt in der Warteschlange').toHaveLength(1);
				expect(q[0].leser_id).toBe('schueler-7');
				expect(q[0].art).toBe('ausleihe');
				expect(omniboxStore.rueckmeldung.fehler).toBe('');
			}
		);

		// Trifft der Scan auf die Sperre der Anmeldung (423, auch zehn Stunden nach der
		// Passworteingabe), hat die Tür vor der Buchung abgelehnt. Der Haken in apiFetch zeigt den
		// Sperrbildschirm und leert dabei die Theke, bevor die Antwort hier ankommt. Das Buch geht
		// trotzdem mit der Person vom Scan in die Warteschlange und wird nach dem Aufschließen
		// nachgebucht; bis dahin verschwand es ohne Meldung.
		it('reiht ein Buch ein, wenn die Sperre beim Scan die Theke leert (423)', async () => {
			netz(true);
			vi.mocked(apiClient.post).mockImplementation(async () => {
				thekeLeeren();
				return proxyFehler(423);
			});
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			const q = await ladeWarteschlange();
			expect(q, 'das Buch liegt in der Warteschlange').toHaveLength(1);
			expect(q[0].leser_id).toBe('schueler-7');
			expect(q[0].art).toBe('ausleihe');
		});

		it('behält den gemerkten Ausweis, wenn seine Nachfrage eine 502 bekommt', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			netz(true);
			vi.mocked(apiClient.post).mockResolvedValue(proxyFehler(502));
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			const q = await ladeWarteschlange();
			expect(q, 'das Buch liegt mit dem Ausweis in der Warteschlange').toHaveLength(1);
			expect(q[0].ausweis_barcode).toBe('S-10001');
			expect(omniboxStore.offlineAusweis, 'ohne Merker wäre das nächste Buch eine Rückgabe').toBe(
				'S-10001'
			);
		});

		// Gegenprobe: Ein 500 kommt vom Server selbst. Er hat die Anfrage gesehen; der Fehler wird
		// gezeigt, und eingereiht wird nichts.
		it('zeigt einen 500 des Servers und reiht nichts ein', async () => {
			netz(true);
			vi.mocked(apiClient.post).mockResolvedValue(proxyFehler(500));
			omniboxStore.aktiverLeser = { id: 'schueler-7', vorname: 'Anna' };
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(await ladeWarteschlange()).toHaveLength(0);
			expect(omniboxStore.rueckmeldung.fehler).not.toBe('');
		});

		// Scheitert die Auflösung, ist offen, wem das Buch gehört. Online ginge es ohne Person
		// hinaus, und antwortet der Server inzwischen wieder, wäre es dort eine Rückgabe.
		it('reiht das Buch ein, wenn die Auflösung scheitert und der Server danach antwortet', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.offlineAusweis).toBe('S-10001');

			netz(true);
			vi.mocked(apiClient.post)
				.mockRejectedValueOnce(new TypeError('Failed to fetch'))
				.mockResolvedValue(antwort({ type: 'rueckgabe', book: { titel: 'Momo' } }));
			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(
				vi.mocked(apiClient.post).mock.calls.map((c) => c[1].query),
				'das Buch geht nicht ohne Person hinaus'
			).toEqual(['S-10001', 'S-10001']);
			const q = await ladeWarteschlange();
			expect(q, 'das Buch liegt mit dem Ausweis in der Warteschlange').toHaveLength(1);
			expect(q[0].ausweis_barcode).toBe('S-10001');
			expect(q[0].art).toBe('ausleihe');
			expect(omniboxStore.offlineAusweis, 'der Merker steht weiter').toBe('S-10001');
		});

		// Der Server antwortet, laedt aber keine Person: Nummer unbekannt, gesperrt,
		// Suchtreffer. Dann ist nicht sicher, WEM das Buch gehoert. Genannt wird die Nummer, die auf dem
		// Etikett steht.
		it('bucht nichts, wenn sich der gemerkte Ausweis nicht laden laesst', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			netz(true);
			vi.mocked(apiClient.post).mockResolvedValue(
				antwort({ type: 'search_results', students: [], books: [] })
			);
			omniboxStore.eingabe = '7688700012351';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			expect(await ladeWarteschlange(), 'nicht gebucht und nicht eingereiht').toHaveLength(0);
			expect(omniboxStore.rueckmeldung.fehler).toContain('„76887“ wurde NICHT gebucht');
			expect(omniboxStore.rueckmeldung.fehler).toContain('S-10001');
			expect(omniboxStore.offlineAusweis, 'der Merker ist verbraucht').toBe('');
			expect(
				vi.mocked(apiClient.post).mock.calls.map((c) => c[1].query),
				'der Ausweis ohne Netz, die Aufloesung — das Buch ging gar nicht erst hinaus'
			).toEqual(['S-10001', 'S-10001']);
		});

		it('einen Ausweis laesst sie bei zurueckgekehrter Verbindung durch — er ist der Ausweg', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			netz(true);
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			// Der Online-Weg uebernimmt (hier scheitert er im Test) — entscheidend ist,
			// dass die Bitte um den Ausweis nicht den Ausweis selbst abweist.
			expect(omniboxStore.rueckmeldung.fehler ?? '').not.toMatch(/noch einmal scannen/);
		});

		// Ein unbekannter Ausweis lädt niemanden: Der gemerkte bleibt wie online das Konto davor, und
		// das nächste Buch geht an seine Person statt als Rückgabe hinaus.
		it('behält den gemerkten Ausweis nach einem unbekannten Ausweis', async () => {
			omniboxStore.eingabe = 'S-10001';
			await omniboxStore.fuehreAktionAus(new Event('submit'));

			netz(true);
			vi.mocked(apiClient.post).mockImplementation(async (_pfad, body) => {
				if (body.query === 'S-99999') return proxyFehler(404);
				if (body.query === 'S-10001')
					return antwort({ type: 'student', student: { id: 'leser-1', vorname: 'Mia' } });
				return antwort({ type: 'ausleihe', book: { titel: 'Momo' } });
			});
			omniboxStore.eingabe = 'S-99999';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			expect(omniboxStore.offlineAusweis).toBe('S-10001');

			omniboxStore.eingabe = 'LMF-2025-0007';
			await omniboxStore.fuehreAktionAus(new Event('submit'));
			const buch = vi.mocked(apiClient.post).mock.calls.at(-1)?.[1];
			expect(buch.query).toBe('LMF-2025-0007');
			expect(buch.active_leser_id, 'ohne Person wäre es eine Rückgabe').toBe('leser-1');
		});
	});
});

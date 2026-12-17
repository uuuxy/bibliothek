import { describe, it, expect, vi, beforeEach } from 'vitest';
import { erzeugeSchuelerSuche } from './schuelerSuche.svelte.js';
import { apiFetch } from '../../apiFetch.js';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// Die Suche der Schülerdatei läuft auf dem Server, und nur die JÜNGSTE Antwort darf die
// Liste schreiben (`nr === ladeNr`). Bis zum 12.09.2026 hing daran auch das `res.ok`:
// Scheiterte der Lauf, blieb die Trefferliste der VORIGEN Suche stehen — unter dem neuen
// Suchtext. Das ist der Fund, mit dem der Sweep „verschluckte Fehlantwort" angefangen
// hat (die Theke zeigte unter dem neuen Text die Schüler des alten, Klick buchte auf den
// falschen Schüler); der Detektor sah diese Stelle nur nicht, weil die Bedingung ein
// zweites Glied trägt (Register, Bestands-Durchgang 10.09.2026).
const treffer = [{ id: 's1', vorname: 'Mia', nachname: 'Muster', klasse: '07A' }];

/**
 * @param {any} body
 * @param {number} [grenze] was der Server im Kopf X-Grenze nennt; ohne gilt keine Grenze
 */
const ok = (body, grenze = 0) =>
	/** @type {any} */ ({
		ok: true,
		headers: new Headers(grenze ? { 'X-Grenze': String(grenze) } : {}),
		json: async () => body
	});
/** @param {string} meldung */
const fehler = (meldung) =>
	/** @type {any} */ ({
		ok: false,
		status: 500,
		text: async () => JSON.stringify({ error: meldung })
	});

describe('Leserdatei-Suche', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('zeigt nach einem gescheiterten Lauf keine Treffer von vorher', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		// Der Store hängt einen $effect auf (Klassen-Stapeldruck aus dem Druck-Center) —
		// erzeugt wird er deshalb in einer Effekt-Wurzel, wie in useBuchakte.effekt.svelte.test.js.
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			await suche.lade();
			expect(suche.schueler).toHaveLength(1);

			vi.mocked(apiFetch).mockResolvedValue(fehler('Datenbank nicht erreichbar'));
			suche.suchtext = 'Xaver';
			await suche.lade();

			expect(suche.schueler, 'die Treffer der vorigen Suche stehen noch da').toHaveLength(0);
			expect(suche.ladefehler).toBe('Datenbank nicht erreichbar');

			// Und der nächste gelungene Lauf räumt die Meldung wieder weg.
			vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
			await suche.lade();
			expect(suche.schueler).toHaveLength(1);
			expect(suche.ladefehler).toBe('');
		} finally {
			stopp();
		}
	});

	// Nach dem Schließen einer Akte: Ohne Zeilen gäbe es die Stelle nicht, an die die Liste zurückrollt.
	it('lädt still nach: Die Liste bleibt stehen, bis die neue da ist', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			await suche.lade();
			vi.mocked(apiFetch).mockResolvedValue(ok([{ ...treffer[0], nachname: 'Neu' }]));
			const still = suche.lade({ still: true });
			expect([suche.beschaeftigt, suche.schueler.length]).toEqual([false, 1]);
			await still;
			expect(suche.schueler[0].nachname).toBe('Neu');

			const laut = suche.lade();
			expect(suche.beschaeftigt).toBe(true);
			await laut;
		} finally {
			stopp();
		}
	});

	// Auch das Lesen des Rumpfs dauert: Die Antwort der älteren Suche kann schon da sein, während
	// ihr Rumpf erst nach der neueren gelesen ist.
	it('lässt eine überholte Antwort nicht gewinnen, deren Rumpf zuletzt gelesen ist', async () => {
		/** @type {(daten: unknown) => void} */
		let gibAlt = () => {};
		const liesAlt = vi.fn(() => new Promise((ja) => (gibAlt = ja)));
		// Nach der Adresse, denn der Store holt beim Erzeugen auch die Jahrgänge.
		let ersteListe = true;
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			if (!String(url).startsWith('/api/schueler')) return ok([]);
			if (!ersteListe) return ok([{ id: 's2', vorname: 'Xaver', nachname: 'Neu', klasse: '08B' }]);
			ersteListe = false;
			return /** @type {any} */ ({ ok: true, headers: new Headers(), json: liesAlt });
		});
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			// Der Lauf beim Erzeugen ist der alte: Er liest seinen Rumpf, wenn die neue Suche beginnt.
			await vi.waitFor(() => expect(liesAlt).toHaveBeenCalled());
			suche.suchtext = 'Xaver';
			await suche.lade();
			gibAlt(treffer);
			await new Promise((fertig) => setTimeout(fertig, 20));

			expect(
				suche.schueler.map((/** @type {any} */ s) => s.id),
				'unter dem neuen Suchtext stehen die Treffer der älteren Suche'
			).toEqual(['s2']);
		} finally {
			stopp();
		}
	});

	// Die Leserdatei zeigt Schüler UND Kollegium. Dass sie das tut, hängt an einem
	// Zusatz an der Adresse: GET /api/schueler liefert ohne `art=alle` nur Schüler —
	// die Vorgabe gilt den anderen Aufrufern derselben Tür (Reiter „Ehemalige",
	// Schülersuche des Vormerkungs-Reiters), für die ein Kollege falsch wäre.
	// Fällt der Zusatz weg, stünde in der Leserdatei wieder nur die Schülerschaft,
	// und zwar ohne jede Fehlermeldung.
	it('fragt die Leserdatei an, nicht nur die Schülerschaft', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			await suche.lade();
			expect(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]).toBe('/api/schueler?art=alle');

			suche.suchtext = 'Wendlandt';
			await suche.lade();
			expect(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]).toBe('/api/schueler?art=alle&q=Wendlandt');
		} finally {
			stopp();
		}
	});
	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1).
	it('liest in einer gescannten Nummer ein ß hinter der Vorsilbe als Bindestrich', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			suche.suchtext = 'Sß10001';
			await suche.lade();
			expect(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]).toBe('/api/schueler?art=alle&q=S-10001');
		} finally {
			stopp();
		}
	});

	// Der Spaltenkopf ruft sortiere ohne sein Objekt auf (TabelleSortierKopf, onsortiere).
	it('ordnet auch losgelöst aufgerufen und lässt die Liste dabei stehen', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		const letzte = () => vi.mocked(apiFetch).mock.calls.at(-1)?.[0];
		try {
			await suche.lade();
			const { sortiere } = suche;
			sortiere('status');
			expect(letzte()).toBe('/api/schueler?art=alle&sortierung=status&richtung=auf');
			expect([suche.beschaeftigt, suche.schueler.length]).toEqual([false, 1]);
			sortiere('status');
			expect(letzte()).toBe('/api/schueler?art=alle&sortierung=status&richtung=ab');
		} finally {
			stopp();
		}
	});

	it('hängt Suchtext, Jahrgang und Sortierung in dieser Reihenfolge an die Adresse', async () => {
		vi.mocked(apiFetch).mockResolvedValue(ok(treffer));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		const letzte = () => vi.mocked(apiFetch).mock.calls.at(-1)?.[0];
		try {
			suche.jahrgang = '7';
			await suche.lade();
			expect(letzte()).toBe('/api/schueler?art=alle&jahrgang=7');

			suche.sortiere('nachname');
			expect(letzte()).toBe('/api/schueler?art=alle&jahrgang=7&sortierung=nachname&richtung=auf');

			suche.sortiere('nachname');
			expect(letzte()).toBe('/api/schueler?art=alle&jahrgang=7&sortierung=nachname&richtung=ab');

			suche.suchtext = 'Müller & Co';
			await suche.lade();
			expect(letzte()).toBe(
				'/api/schueler?art=alle&q=M%C3%BCller%20%26%20Co&jahrgang=7&sortierung=nachname&richtung=ab'
			);
		} finally {
			stopp();
		}
	});

	// Ob die Liste gekappt ist, sagt der Server mit der Antwort (repository.LeserListeGrenze):
	// ohne Suchtext ja, auch mit Filter; 520 Leser einer Klasse ergeben 500 Zeilen. Eine gekappte
	// Liste, die sich für vollständig ausgibt, ist der Fehler, gegen den diese Anzeige gebaut ist.
	it('meldet eine gekappte Liste auch dann, wenn nach Jahrgang gefiltert ist', async () => {
		const fuenfhundert = Array.from({ length: 500 }, (_, i) => ({
			id: `s${i}`,
			vorname: 'P',
			nachname: `Nr${i}`,
			klasse: '05F1'
		}));
		vi.mocked(apiFetch).mockResolvedValue(ok(fuenfhundert, 500));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			suche.jahrgang = '5';
			await suche.lade();
			expect(suche.schueler).toHaveLength(500);
			expect(suche.gekuerzt, 'die gefilterte Liste gibt sich als vollständig aus').toBe(true);

			// Mit Suchtext nennt der Server keine Grenze — dann ist die Liste vollständig.
			vi.mocked(apiFetch).mockResolvedValue(ok(fuenfhundert));
			suche.suchtext = 'Nr';
			await suche.lade();
			expect(suche.gekuerzt).toBe(false);
		} finally {
			stopp();
		}
	});

	// Die Zahl steht nur im Server. Mit einer eigenen 500 gäbe die Ansicht eine Liste, die der
	// Server bei 300 kappt, als vollständig aus.
	it('nimmt die Grenze aus der Antwort des Servers', async () => {
		const dreihundert = Array.from({ length: 300 }, (_, i) => ({
			id: `s${i}`,
			vorname: 'P',
			nachname: `Nr${i}`,
			klasse: '05F1'
		}));
		vi.mocked(apiFetch).mockResolvedValue(ok(dreihundert, 300));
		/** @type {any} */
		let suche;
		const stopp = $effect.root(() => {
			suche = erzeugeSchuelerSuche();
		});
		try {
			await suche.lade();
			expect(suche.gekuerzt).toBe(true);
		} finally {
			stopp();
		}
	});

	// Kamen die Jahrgänge nicht, stand nur „Jahrgänge nicht geladen", ohne den Grund des Servers.
	it('nennt den Grund, wenn die Jahrgänge nicht kamen', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		/** @type {[() => any, string][]} */
		const faelle = [
			[() => fehler('Datenbank nicht erreichbar'), 'Datenbank nicht erreichbar'],
			[
				() => {
					throw new Error('Keine Verbindung zum Server');
				},
				'Keine Verbindung zum Server'
			]
		];
		for (const [antwort, grund] of faelle) {
			vi.mocked(apiFetch).mockImplementation(async (url) =>
				String(url) === '/api/jahrgaenge' ? antwort() : ok([])
			);
			/** @type {any} */
			let suche;
			const stopp = $effect.root(() => {
				suche = erzeugeSchuelerSuche();
			});
			try {
				await vi.waitFor(() => expect(suche.jahrgaengeFehler).toBe(grund));
				expect(suche.jahrgaenge).toEqual([]);
			} finally {
				stopp();
			}
		}
	});
});

import { it, expect, vi } from 'vitest';
import { apiFetch } from '../apiFetch.js';
import { mahnwesenStore } from './mahnwesen.svelte.js';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

/** @param {string[]} ids @param {Record<string, number>} [tage] je Kind, sonst 5 */
const liste = (ids, tage = {}) => ({
	klassen: [
		{
			klasse: '07H2',
			schueler: ids.map((id) => ({
				schueler_id: id,
				name: `Kind ${id}`,
				klasse: '07H2',
				medien: [
					{ ausleihe_id: `a-${id}`, titel: 'Band', tage_ueberfaellig: tage[id] ?? 5, mahnstufe: 0 }
				]
			}))
		}
	]
});

/** Eine Antwort, die erst kommt, wenn der Test sie freigibt. */
function spaeteAntwort() {
	/** @type {(v: any) => void} */
	let gib = () => {};
	const versprechen = new Promise((r) => (gib = r));
	return {
		versprechen,
		gib: (/** @type {string[]} */ ids) => gib({ ok: true, json: async () => liste(ids) })
	};
}

const ids = () =>
	mahnwesenStore.gefilterteSchueler.map((/** @type {any} */ s) => s.schueler_id).sort();

// Zwei Abrufe überschneiden sich (Rückkehr auf die Seite, dann ein Nachladen nach einer Rückgabe):
// Kommt die Antwort des älteren zuletzt, darf sie den neueren Stand nicht überschreiben.
it('eine überholte Antwort überschreibt den neueren Stand nicht', async () => {
	const alt = spaeteAntwort();
	const neu = spaeteAntwort();
	/** @type {any} */ (apiFetch)
		.mockReturnValueOnce(alt.versprechen)
		.mockReturnValueOnce(neu.versprechen);
	const erster = mahnwesenStore.lade();
	const zweiter = mahnwesenStore.lade();
	neu.gib(['s2']);
	await zweiter;
	alt.gib(['s1', 's2']);
	await erster;
	expect(ids()).toEqual(['s2']);
	expect(mahnwesenStore.laedt).toBe(false);
});

// Die Seite lädt zum ersten Mal, da meldet ein anderer Platz eine Rückgabe, und dieses Nachladen
// scheitert: Die Antwort des ersten Abrufs ist dann die einzige. Ohne sie stünde eine leere Liste
// da, als wäre nichts überfällig. Der Speicher des Stores ist leer wie beim Öffnen der Seite.
it('eine überholte Antwort gilt, solange noch nichts dasteht', async () => {
	vi.resetModules();
	const { mahnwesenStore: frisch } = await import('./mahnwesen.svelte.js');
	const { apiFetch: abruf } = await import('../apiFetch.js');
	const erste = spaeteAntwort();
	/** @type {any} */ (abruf)
		.mockReturnValueOnce(erste.versprechen)
		.mockRejectedValueOnce(new Error('Server antwortet nicht'));
	const erster = frisch.lade();
	expect(await frisch.lade({ still: true })).toBe(false);
	erste.gib(['s1']);
	await erster;
	expect(frisch.gefilterteSchueler.map((/** @type {any} */ s) => s.schueler_id)).toEqual(['s1']);
	expect(frisch.laedt).toBe(false);
});

// Das stille Nachladen nach einer Rückgabe an einem anderen Platz lässt die Auswahl stehen, soweit
// die Kinder noch in der Liste sind; ein Laden von Hand fängt mit leerer Auswahl an.
it('das stille Nachladen behält die Auswahl der Kinder, die noch in der Liste stehen', async () => {
	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1', 's2', 's3'])
	});
	await mahnwesenStore.lade();
	mahnwesenStore.schalteAuswahl('s1');
	mahnwesenStore.schalteAuswahl('s2');

	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s2', 's3'])
	});
	expect(await mahnwesenStore.lade({ still: true })).toBe(true);
	expect([...mahnwesenStore.gewaehlteKennungen]).toEqual(['s2']);

	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s2', 's3'])
	});
	await mahnwesenStore.lade();
	expect([...mahnwesenStore.gewaehlteKennungen]).toEqual([]);
});

// Das älteste Buch eines markierten Kindes kommt an einem anderen Platz zurück: Das Kind wechselt die
// Stufe und fällt aus dem Reiter. Unsichtbar markiert öffnete „Schadensersatz-Bescheid“ für es, und
// „Alle auswählen“ zählte es mit.
it('das stille Nachladen nimmt die Markierung von Kindern, die aus der Ansicht fallen', async () => {
	const lang = { s1: 30, s2: 30 };
	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1', 's2'], lang)
	});
	await mahnwesenStore.lade();
	mahnwesenStore.stufenFilter = mahnwesenStore.gefilterteSchueler[0].mahnstufe;
	mahnwesenStore.schalteAuswahl('s1');
	mahnwesenStore.schalteAuswahl('s2');

	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1', 's2'], { ...lang, s2: 2 })
	});
	expect(await mahnwesenStore.lade({ still: true })).toBe(true);
	expect(ids()).toEqual(['s1']);
	expect([...mahnwesenStore.gewaehlteKennungen]).toEqual(['s1']);
	mahnwesenStore.stufenFilter = 'Alle';
});

const keinRecht = () => new Response('{"error":"Keine Berechtigung"}', { status: 403 });

// Wird während der Sitzung das Recht view_dunning entzogen, nennt die Liste von vorhin weiter Namen.
// Der nächste Versuch brächte dasselbe, deshalb true.
it.each([{ still: true }, { still: false }])(
	'ein entzogenes Recht nimmt die Liste und wird nicht nachgeholt (%o)',
	async (art) => {
		/** @type {any} */ (apiFetch).mockResolvedValueOnce({
			ok: true,
			json: async () => liste(['s1'])
		});
		await mahnwesenStore.lade();
		mahnwesenStore.schalteAuswahl('s1');
		/** @type {any} */ (apiFetch).mockResolvedValueOnce(keinRecht());
		expect(await mahnwesenStore.lade(art)).toBe(true);
		expect(mahnwesenStore.daten).toBeNull();
		expect(ids()).toEqual([]);
		expect([...mahnwesenStore.gewaehlteKennungen]).toEqual([]);
		expect(mahnwesenStore.fehler).toContain('Keine Berechtigung');
		expect(mahnwesenStore.laedt).toBe(false);
	}
);

it('die späte Ablehnung eines überholten Abrufs nimmt die neuere Liste nicht', async () => {
	/** @type {(r: Response) => void} */
	let gib = () => {};
	const neu = spaeteAntwort();
	/** @type {any} */ (apiFetch)
		.mockReturnValueOnce(new Promise((r) => (gib = r)))
		.mockReturnValueOnce(neu.versprechen);
	const erster = mahnwesenStore.lade();
	const zweiter = mahnwesenStore.lade();
	neu.gib(['s1']);
	await zweiter;
	gib(keinRecht());
	await erster;
	expect(ids()).toEqual(['s1']);
	expect(mahnwesenStore.fehler).toBeNull();
});

// Nach dem Abmelden gehört der Speicher dem Nächsten: keine Namen, keine Auswahl, keine Suche (ein
// getippter Name), und eine Antwort, die noch unterwegs ist, füllt ihn nicht wieder.
it('verwirf leert den Speicher, auch gegen eine Antwort, die noch unterwegs ist', async () => {
	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1'])
	});
	await mahnwesenStore.lade();
	mahnwesenStore.suche = 'Kind';
	mahnwesenStore.gewaehlteKlasse = '07H2';
	mahnwesenStore.stufenFilter = 'Mahnung';
	mahnwesenStore.schalteAuswahl('s1');
	const spaet = spaeteAntwort();
	/** @type {any} */ (apiFetch).mockReturnValueOnce(spaet.versprechen);
	const unterwegs = mahnwesenStore.lade({ still: true });

	mahnwesenStore.verwirf();
	const leer = () => ({
		daten: mahnwesenStore.daten,
		auswahl: [...mahnwesenStore.gewaehlteKennungen],
		suche: mahnwesenStore.suche,
		klasse: mahnwesenStore.gewaehlteKlasse,
		stufe: mahnwesenStore.stufenFilter,
		fehler: mahnwesenStore.fehler,
		laedt: mahnwesenStore.laedt
	});
	const VORN = {
		daten: null,
		auswahl: [],
		suche: '',
		klasse: '',
		stufe: 'Alle',
		fehler: null,
		laedt: true
	};
	expect(leer()).toEqual(VORN);
	spaet.gib(['s1']);
	await unterwegs;
	expect(leer()).toEqual(VORN);

	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s2'])
	});
	await mahnwesenStore.lade();
	expect(ids()).toEqual(['s2']);
});

// Scheitert das stille Nachladen, bleibt die Liste stehen und es kommt keine Fehlermeldung über
// die Seite; der Aufrufer (abonniereNeuladen) erfährt es und versucht es später neu.
it('ein gescheitertes stilles Nachladen lässt die Liste stehen und meldet false', async () => {
	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1'])
	});
	await mahnwesenStore.lade();
	/** @type {any} */ (apiFetch).mockRejectedValueOnce(new Error('Netz weg'));
	expect(await mahnwesenStore.lade({ still: true })).toBe(false);
	expect(ids()).toEqual(['s1']);
	expect(mahnwesenStore.fehler).toBeNull();
});

it('der Ladekreis gehört dem Laden, nicht dem stillen Nachladen', async () => {
	const sichtbar = spaeteAntwort();
	const still = spaeteAntwort();
	/** @type {any} */ (apiFetch)
		.mockReturnValueOnce(sichtbar.versprechen)
		.mockReturnValueOnce(still.versprechen);
	const laden = mahnwesenStore.lade();
	expect(mahnwesenStore.laedt).toBe(true);
	sichtbar.gib(['s1']);
	await laden;
	const nachladen = mahnwesenStore.lade({ still: true });
	expect(mahnwesenStore.laedt).toBe(false);
	still.gib(['s1']);
	await nachladen;
});

// Beim Laden steht der Ladekreis an der Stelle der Tabelle, nach einem Fehler dessen Meldung. Die Leiste
// mit „Mahnbriefe drucken“ hinge sonst an Kindern, die gerade niemand sieht.
it('das Laden nimmt die Auswahl gleich mit, auch wenn es scheitert', async () => {
	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1', 's2'])
	});
	await mahnwesenStore.lade();
	mahnwesenStore.schalteAuswahl('s1');

	/** @type {any} */ (apiFetch).mockRejectedValueOnce(new Error('Netz weg'));
	const laden = mahnwesenStore.lade();
	expect(mahnwesenStore.gewaehlteKennungen.size, 'solange geladen wird').toBe(0);
	await laden;
	expect(mahnwesenStore.fehler).toContain('Netz weg');
	expect(mahnwesenStore.gewaehlteKennungen.size, 'nach dem Fehler').toBe(0);
});

// Nach einem gescheiterten Laden lädt die nächste Rückgabe an einem anderen Platz still nach: Steht
// die Liste dann da, stünde der alte Fehler sonst weiter über ihr.
it('ein gescheitertes Laden nennt den Fehler, das nächste gelungene nimmt ihn zurück', async () => {
	/** @type {any} */ (apiFetch).mockRejectedValueOnce(new Error('Netz weg'));
	expect(await mahnwesenStore.lade()).toBe(false);
	expect(mahnwesenStore.fehler).toContain('Netz weg');
	expect(mahnwesenStore.laedt).toBe(false);

	/** @type {any} */ (apiFetch).mockResolvedValueOnce({
		ok: true,
		json: async () => liste(['s1'])
	});
	expect(await mahnwesenStore.lade({ still: true })).toBe(true);
	expect(mahnwesenStore.fehler).toBeNull();
});

it('der Fehler eines überholten Abrufs erscheint nicht', async () => {
	/** @type {(e: Error) => void} */
	let scheitere = () => {};
	const neu = spaeteAntwort();
	/** @type {any} */ (apiFetch)
		.mockReturnValueOnce(new Promise((_, nein) => (scheitere = nein)))
		.mockReturnValueOnce(neu.versprechen);
	const erster = mahnwesenStore.lade();
	const zweiter = mahnwesenStore.lade();
	neu.gib(['s1']);
	await zweiter;
	scheitere(new Error('Netz weg'));
	expect(await erster).toBe(false);
	expect(mahnwesenStore.fehler).toBeNull();
	expect(ids()).toEqual(['s1']);
});

// Der Store lebt weiter, und sein Stand aus den Tests davor auch; ein neuer hat noch nichts geladen. Scheitert
// dann das erste Laden und ein stilles dazwischen, hieße eine leere Liste ohne Fehler „nichts überfällig“.
it('scheitern das erste Laden und ein stilles dazwischen, steht ein Fehler da', async () => {
	vi.resetModules();
	const frisch = (await import('./mahnwesen.svelte.js')).mahnwesenStore;
	const fetchFrisch = /** @type {any} */ ((await import('../apiFetch.js')).apiFetch);
	/** @type {Array<(e: Error) => void>} */
	const scheitere = [];
	fetchFrisch.mockImplementation(() => new Promise((_, nein) => scheitere.push(nein)));
	const erster = frisch.lade();
	const still = frisch.lade({ still: true });
	for (const nein of scheitere) nein(new Error('Netz weg'));
	expect(await erster).toBe(false);
	expect(await still).toBe(false);
	expect(frisch.laedt).toBe(false);
	expect(frisch.fehler).toContain('Netz weg');

	// Steht die Liste da, bleibt ein stilles Scheitern still.
	fetchFrisch.mockResolvedValueOnce({ ok: true, json: async () => liste(['s1']) });
	expect(await frisch.lade()).toBe(true);
	fetchFrisch.mockRejectedValueOnce(new Error('Netz weg'));
	expect(await frisch.lade({ still: true })).toBe(false);
	expect(frisch.fehler).toBeNull();
});

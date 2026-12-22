import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiPut: vi.fn(async () => ({ ok: true, json: async () => ({}) })),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] })),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: { addToCart: vi.fn(), preiseErfassen: true }
}));

import { apiPut, apiFetch } from '../../apiFetch.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import TrefferPruefung from './TrefferPruefung.svelte';
import { authStore } from '../../stores/authStore.svelte.js';

// Ein über die Bestellsuche neu angelegter Titel entsteht ohne Kennzeichen. Die Art des Buchs in
// diesem Fenster entscheidet zweierlei: das Kennzeichen am Titel (Frist, Katalog, Bestellbedarf) und
// den Topf, den der Warenkorb für die Bestellung vorschlägt, Land oder Schulträger. Steht sie falsch,
// bestellt die Schule ein Schulbuch aus dem falschen Haushalt, und auf dem Anschreiben steht der
// falsche Vermerk. Den Server-Teil belegt internal/api/katalog/titel_lernmittel_pg_test.go.

const titel = { id: 't-1', titel: 'Mathematik 7', autor: 'Autor', isbn: '978', signatur: 'MA 7' };

/** @param {any} buch */
function fenster(buch = titel) {
	return render(TrefferPruefung, { treffer: buch, onDone: () => {} });
}

/** @param {ReturnType<typeof fenster>} screen @param {string} name */
const art = (screen, name) => screen.getByRole('button', { name });
/** Die gewählte Art des Buchs. @param {ReturnType<typeof fenster>} screen */
const gewaehlt = (screen) =>
	['Bibliothek', 'Lernmittel'].filter(
		(name) => art(screen, name).getAttribute('aria-pressed') === 'true'
	);

describe('TrefferPruefung: die Art des Buchs', () => {
	beforeEach(() => vi.clearAllMocks());

	it('schreibt „Lernmittel“ an den Titel und gibt es dem Warenkorb mit', async () => {
		const screen = fenster();
		expect(gewaehlt(screen)).toEqual(['Bibliothek']);

		art(screen, 'Lernmittel').click();
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/lernmittel', {
			ist_lernmittel: true
		});
		const [uebergeben] = vi.mocked(bestellStore.addToCart).mock.calls[0];
		expect(
			uebergeben.ist_lernmittel,
			'der Warenkorb bekäme den Treffer statt des geprüften Standes — und schlüge den falschen Topf vor'
		).toBe(true);
	});

	// Die unveränderte Art löst keinen Request aus: Das Fenster steht bei jeder Bestellposition
	// offen, und ein PUT je Treffer wäre Schreiblast ohne Änderung.
	it('schweigt, wenn die Art bleibt, wie sie am Titel steht', async () => {
		const screen = fenster();

		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).not.toHaveBeenCalledWith('/api/buecher/titel/t-1/lernmittel', expect.anything());
	});

	// Die Gegenrichtung: ein falsch gekennzeichnetes Schulbuch lässt sich hier auch
	// zurücknehmen.
	it('nimmt das Kennzeichen auch wieder zurück', async () => {
		const screen = fenster({ ...titel, ist_lernmittel: true });
		expect(gewaehlt(screen)).toEqual(['Lernmittel']);

		art(screen, 'Bibliothek').click();
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/lernmittel', {
			ist_lernmittel: false
		});
	});

	// Führt die DNB ein Buch als Schulbuch, das noch nie bestellt war, ist „Lernmittel“ vorgewählt.
	// Am Titel steht es noch nicht: Mit „In den Warenkorb“ wird es gespeichert, auch wenn niemand
	// die Wahl anfasst, sonst bestellte die Karte aus dem einen Topf und der Titel sagte das andere.
	it('wählt nach dem Vorschlag der DNB „Lernmittel“ vor und speichert es mit dem Übernehmen', async () => {
		const screen = fenster({ ...titel, lernmittel_vorschlag: true });
		expect(gewaehlt(screen)).toEqual(['Lernmittel']);
		expect(apiPut, 'gespeichert, bevor jemand übernommen hat').not.toHaveBeenCalled();

		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/lernmittel', {
			ist_lernmittel: true
		});
		expect(vi.mocked(bestellStore.addToCart).mock.calls[0][0].ist_lernmittel).toBe(true);
	});

	it('lässt sich vom Vorschlag auf „Bibliothek“ umschalten', async () => {
		const screen = fenster({ ...titel, lernmittel_vorschlag: true });

		art(screen, 'Bibliothek').click();
		await vi.waitFor(() => expect(gewaehlt(screen)).toEqual(['Bibliothek']));
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).not.toHaveBeenCalledWith('/api/buecher/titel/t-1/lernmittel', expect.anything());
		expect(vi.mocked(bestellStore.addToCart).mock.calls[0][0].ist_lernmittel).toBe(false);
	});

	// Ein abgebrochener Titel stünde sonst als Schulbuch ohne Exemplar im Portal des Kollegiums.
	it('speichert den Vorschlag nicht, wenn jemand abbricht', async () => {
		const screen = fenster({ ...titel, lernmittel_vorschlag: true });

		screen.getByRole('button', { name: 'Abbrechen' }).click();
		await new Promise((r) => setTimeout(r, 20));

		expect(apiPut).not.toHaveBeenCalled();
		expect(bestellStore.addToCart).not.toHaveBeenCalled();
	});

	// Scheitert das Speichern, nennt die Meldung den Grund, und der Titel geht trotzdem in den
	// Warenkorb. Vorher ersetzte ein fester Satz die Meldung von apiPut mit dem Grund.
	it('nennt den Grund, wenn das Kennzeichen nicht gespeichert wird, und bestellt trotzdem', async () => {
		vi.mocked(apiPut).mockImplementationOnce(() =>
			Promise.reject(
				Object.assign(new Error('Keine Berechtigung für diese Aktion'), { handled: true })
			)
		);
		const screen = fenster();

		art(screen, 'Lernmittel').click();
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Lernmittel-Kennzeichen nicht gespeichert: Keine Berechtigung für diese Aktion. Der Titel wird trotzdem bestellt.',
			'error'
		);
	});
});

// Die Signatur der Schülerbücherei ist die Regaladresse aus der bisherigen Bibliothekssoftware („Sk", „JF", „MANGA").
// Bis zum 22.09.2026 schlug das Fenster „BIB {Kategorie}" aus der DNB-Gattung vor — ein
// Wort, das in keinem Regal der Schule vorkommt; damit entstand neben dem Vokabular der bisherigen Bibliothekssoftware
// ein zweites. Jetzt bietet das Feld die Adressen AUS DEM BESTAND an und erfindet keine.
describe('TrefferPruefung: die Signatur kommt aus dem Bestand', () => {
	beforeEach(() => vi.clearAllMocks());

	it('bietet die vorhandenen Regaladressen an und füllt nichts Erfundenes vor', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{ signatur: 'JF', titel: 351, exemplare: 400 },
					{ signatur: 'MANGA', titel: 155, exemplare: 160 }
				]
			})
		);
		const screen = fenster({ ...titel, signatur: '' });

		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Signatur/));
		expect(feld.value, 'ein neuer Titel bekommt keine erfundene Signatur').toBe('');

		await fireEvent.click(await screen.findByRole('button', { name: 'Vorschläge zeigen' }));
		expect(
			screen.getAllByRole('option').map((o) => o.textContent?.replace(/\s+/g, ' ').trim())
		).toEqual(['JF 351 Titel', 'MANGA 155 Titel']);
		expect(apiFetch).toHaveBeenCalledWith('/api/signaturen');
	});

	it('nimmt bei einem Buch ohne Autor das Kürzel aus dem Titel', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [{ signatur: 'Kri', titel: 3, exemplare: 4 }]
			})
		);
		const screen = fenster({ ...titel, titel: 'Das Wetterbuch', autor: '', signatur: '' });
		const feld = /** @type {HTMLInputElement} */ (
			await screen.findByRole('combobox', { name: /Signatur/ })
		);
		await fireEvent.click(await screen.findByRole('button', { name: 'Vorschläge zeigen' }));
		await fireEvent.click(screen.getByRole('option', { name: /Kri/ }));
		expect(feld.value).toBe('Kri / Wet');
	});

	// Wie in der bisherigen Bibliothekssoftware: Zur gewählten Regaladresse kommt das Kürzel aus dem Nachnamen, und das
	// Feld bleibt schon beim Bestellen änderbar.
	it('hängt an die gewählte Regaladresse das Kürzel des Verfassers und lässt es ändern', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [{ signatur: 'JF', titel: 351, exemplare: 400 }]
			})
		);
		const screen = fenster({ ...titel, autor: 'Funke, Cornelia', signatur: '' });
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Signatur/));

		await fireEvent.click(await screen.findByRole('button', { name: 'Vorschläge zeigen' }));
		await fireEvent.click(screen.getByRole('option', { name: /JF/ }));
		expect(feld.value).toBe('JF / Fun');

		await fireEvent.input(feld, { target: { value: 'JF / Fu' } });
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/signatur', { signatur: 'JF / Fu' });
	});
});

// Schlagworte (Migration 138). Das Fenster ersetzt die Menge als Ganzes — es muss also
// zuerst wissen, welche der Titel schon trägt. Drei Fälle: unverändert schweigt es, ein
// neues Wort schickt die GANZE Menge, und ohne geladene Schlagworte bleibt das Feld zu.
describe('TrefferPruefung: Schlagworte', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['create_orders', 'view_books']
		});
	});
	afterEach(() => (authStore.currentUser = null));

	/** @param {string[] | null} vorhanden — null: Laden scheitert */
	function antworten(vorhanden) {
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			if (url === '/api/schlagworte') {
				return /** @type {any} */ ({
					ok: true,
					json: async () => [{ wort: 'Fantasy', titel: 12 }]
				});
			}
			if (String(url) === '/api/buecher/titel/t-1/schlagworte') {
				return /** @type {any} */ (
					vorhanden === null
						? { ok: false, status: 500, json: async () => ({}) }
						: { ok: true, json: async () => ({ id: 't-1', schlagworte: vorhanden }) }
				);
			}
			return /** @type {any} */ ({ ok: true, json: async () => [] });
		});
	}
	/** @param {any} screen */
	async function feldBereit(screen) {
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Schlagworte'));
		await vi.waitFor(() => expect(feld.disabled).toBe(false));
		return feld;
	}

	it('zeigt die vorhandenen und schreibt nichts, wenn niemand sie ändert', async () => {
		antworten(['Tiere']);
		const screen = fenster();
		await feldBereit(screen);
		expect(screen.getByRole('button', { name: '„Tiere“ entfernen' })).toBeTruthy();

		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).not.toHaveBeenCalledWith(
			'/api/buecher/titel/t-1/schlagworte',
			expect.anything()
		);
	});

	it('schickt die ganze Menge, wenn ein Wort dazukommt — in der Schreibweise des Vorschlags', async () => {
		antworten(['Tiere']);
		const screen = fenster();
		const feld = await feldBereit(screen);
		// Die Vorschläge sind geladen, sobald das Feld seinen Pfeil zeigt.
		await vi.waitFor(() =>
			expect(
				feld.parentElement?.querySelector('button[aria-label="Vorschläge zeigen"]')
			).toBeTruthy()
		);

		await fireEvent.input(feld, { target: { value: 'fantasy' }, inputType: 'insertText' });
		await fireEvent.keyDown(feld, { key: 'Enter' });
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/schlagworte', {
			schlagworte: ['Tiere', 'Fantasy']
		});
	});

	// Der Vorschlag aus der DNB (docs/OFFEN.md 4.20): angeboten, nicht eingetragen. Ein
	// Klick übernimmt ihn in die Chips, gespeichert wird mit „In den Warenkorb" — und nur,
	// was jemand übernommen hat.
	it('bietet den DNB-Vorschlag an und schreibt nur, was jemand übernimmt', async () => {
		antworten([]);
		const screen = fenster({
			...titel,
			schlagwort_vorschlaege: ['Krieg', 'Erste Liebe'],
			dnb_vorschlag_da: true
		});
		await feldBereit(screen);
		expect(screen.getByRole('group', { name: 'Vorschläge aus der DNB' })).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: '„Krieg“ übernehmen' }));
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());

		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/schlagworte', {
			schlagworte: ['Krieg']
		});
	});

	// Normdatei-Wörter, die die Liste noch nicht kennt (entschieden am
	// 30.09.2026): eine eigene Zeile „Neue Schlagworte aus der DNB", nie vorbelegt. Erst ein
	// Klick übernimmt das Wort; gespeichert wird es wie jedes andere.
	it('bietet neue Normdatei-Wörter in eigener Zeile an und schreibt nur, was jemand übernimmt', async () => {
		antworten([]);
		const screen = fenster({
			...titel,
			schlagwort_vorschlaege: ['Krieg'],
			schlagwort_vorschlaege_neu: ['Judo', 'Schulstress'],
			dnb_vorschlag_da: true
		});
		await feldBereit(screen);
		const neu = screen.getByRole('group', { name: 'Neue Schlagworte aus der DNB' });
		expect(neu.textContent).toContain('Judo');
		expect(screen.getByRole('group', { name: 'Vorschläge aus der DNB' }).textContent).not.toContain(
			'Judo'
		);

		await fireEvent.click(screen.getByRole('button', { name: '„Judo“ übernehmen' }));
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/schlagworte', {
			schlagworte: ['Judo']
		});
	});

	// Nachbestellen (entschieden am 30.09.2026): Ein Titel, der schon im Katalog stand, bringt
	// keinen Vorschlag mit — die Tür hat die DNB nicht gefragt. Der Knopf holt ihn; angeboten wird
	// nur, was der Titel noch nicht trägt, und geschrieben erst mit dem Warenkorb.
	it('holt beim vorhandenen Titel den DNB-Vorschlag auf Knopfdruck, ohne die vorhandenen', async () => {
		antworten(['Krieg']);
		const ohneDnb = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(async (url, ...rest) =>
			String(url) === '/api/schlagworte/dnb-vorschlag?isbn=9783751200530'
				? /** @type {any} */ ({
						ok: true,
						json: async () => ({
							dnb_satz: true,
							schlagwort_vorschlaege: ['Freundschaft', 'Krieg'],
							schlagwort_vorschlaege_neu: ['Schulstress']
						})
					})
				: /** @type {any} */ (ohneDnb?.(url, ...rest))
		);
		const screen = fenster({ ...titel, isbn: '978-3-7512-0053-0' });
		await feldBereit(screen);

		await fireEvent.click(screen.getByRole('button', { name: 'Vorschläge aus der DNB holen' }));
		const liste = await vi.waitFor(() =>
			screen.getByRole('group', { name: 'Vorschläge aus der DNB' })
		);
		expect(liste.textContent).toContain('Freundschaft');
		expect(liste.textContent, 'trägt der Titel schon').not.toContain('Krieg');
		expect(
			screen.getByRole('group', { name: 'Neue Schlagworte aus der DNB' }).textContent
		).toContain('Schulstress');

		await fireEvent.click(screen.getByRole('button', { name: '„Freundschaft“ übernehmen' }));
		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).toHaveBeenCalledWith('/api/buecher/titel/t-1/schlagworte', {
			schlagworte: ['Krieg', 'Freundschaft']
		});
	});

	// Trägt der vorhandene Titel noch kein Schlagwort, kommt der Vorschlag ohne Klick.
	it('holt beim vorhandenen Titel ohne Schlagworte den DNB-Vorschlag von selbst', async () => {
		antworten([]);
		const ohneDnb = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(async (url, ...rest) =>
			String(url) === '/api/schlagworte/dnb-vorschlag?isbn=9783751200530'
				? /** @type {any} */ ({
						ok: true,
						json: async () => ({
							dnb_satz: true,
							schlagwort_vorschlaege: ['Freundschaft'],
							schlagwort_vorschlaege_neu: []
						})
					})
				: /** @type {any} */ (ohneDnb?.(url, ...rest))
		);
		const screen = fenster({ ...titel, isbn: '978-3-7512-0053-0' });

		const liste = await vi.waitFor(() =>
			screen.getByRole('group', { name: 'Vorschläge aus der DNB' })
		);
		expect(liste.textContent).toContain('Freundschaft');
		expect(screen.queryByRole('button', { name: 'Vorschläge aus der DNB holen' })).toBeNull();
		expect(apiPut, 'eingetragen wird nur, was jemand anklickt').not.toHaveBeenCalledWith(
			'/api/buecher/titel/t-1/schlagworte',
			expect.anything()
		);
	});

	it('zeigt beim eben aus der DNB angelegten Titel keinen Knopf — der Vorschlag liegt bei', async () => {
		antworten([]);
		const screen = fenster({
			...titel,
			isbn: '9783751200530',
			schlagwort_vorschlaege: ['Krieg'],
			dnb_vorschlag_da: true
		});
		await feldBereit(screen);
		expect(screen.queryByRole('button', { name: 'Vorschläge aus der DNB holen' })).toBeNull();
		expect(screen.getByRole('group', { name: 'Vorschläge aus der DNB' }).textContent).toContain(
			'Krieg'
		);
	});

	// Beim Tippen fragt das Feld über alle Wörter nach (Rasterdurchgang vom 30.09.2026): Ein
	// Wort jenseits der 500 häufigsten, die es beim Öffnen lädt, steht danach in der Liste.
	it('fragt beim Tippen den Server und bietet danach auch ein seltenes Wort an', async () => {
		antworten([]);
		const ohneSuche = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(async (url, ...rest) =>
			String(url) === '/api/schlagworte?suche=zwerg'
				? /** @type {any} */ ({ ok: true, json: async () => [{ wort: 'Zwergpilze', titel: 1 }] })
				: /** @type {any} */ (ohneSuche?.(url, ...rest))
		);
		const screen = fenster();
		const feld = await feldBereit(screen);

		await fireEvent.input(feld, { target: { value: 'zwerg' }, inputType: 'insertText' });
		await vi.waitFor(() =>
			expect(screen.queryByRole('option', { name: /Zwergpilze/ })).toBeTruthy()
		);
	});

	it('schreibt keinen Vorschlag, den niemand übernommen hat', async () => {
		antworten([]);
		const screen = fenster({ ...titel, schlagwort_vorschlaege: ['Krieg'], dnb_vorschlag_da: true });
		await feldBereit(screen);

		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).not.toHaveBeenCalledWith(
			'/api/buecher/titel/t-1/schlagworte',
			expect.anything()
		);
	});

	it('bleibt gesperrt und schreibt nichts, wenn die vorhandenen nicht zu laden sind', async () => {
		antworten(null);
		const screen = fenster();
		await vi.waitFor(() => expect(screen.getByText(/Konnten nicht geladen werden/)).toBeTruthy());
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Schlagworte'));
		expect(feld.disabled, 'ein offenes Feld ersetzte mit dem ersten Wort alle vorhandenen').toBe(
			true
		);

		screen.getByRole('button', { name: 'In den Warenkorb' }).click();
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		expect(apiPut).not.toHaveBeenCalledWith(
			'/api/buecher/titel/t-1/schlagworte',
			expect.anything()
		);
	});
});

// Bei langsamer Antwort auf Signatur und Kennzeichen legte ein Doppelklick den Titel zweimal in
// den Warenkorb, die Menge stand bei 2, in Chromium, Firefox und WebKit.
describe('TrefferPruefung: ein zweiter Klick', () => {
	beforeEach(() => vi.clearAllMocks());

	it('legt den Titel einmal in den Warenkorb, während das Kennzeichen gespeichert wird', async () => {
		/** @type {(antwort: any) => void} */
		let liefere = () => {};
		vi.mocked(apiPut).mockImplementationOnce(() => new Promise((fertig) => (liefere = fertig)));
		const screen = fenster();

		art(screen, 'Lernmittel').click();
		const knopf = screen.getByRole('button', { name: 'In den Warenkorb' });
		knopf.click();
		await vi.waitFor(() => expect(apiPut).toHaveBeenCalledTimes(1));
		knopf.click();
		liefere({});
		await vi.waitFor(() => expect(bestellStore.addToCart).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 20));

		expect(
			bestellStore.addToCart,
			'der zweite Klick legte ihn noch einmal hinein'
		).toHaveBeenCalledTimes(1);
	});
});

// Die Schlagworte stehen hinter view_books (GET /api/schlagworte, GET …/titel/{id}/schlagworte).
// Ohne das Recht fragt das Fenster nicht und zeigt kein Feld, statt zweimal 403 zu ernten und
// „Konnten nicht geladen werden“ zu sagen (OFFEN 5.227).
describe('TrefferPruefung: die Schlagworte nur mit dem Recht des Katalogs', () => {
	beforeEach(() => vi.clearAllMocks());
	afterEach(() => (authStore.currentUser = null));

	it.each([
		[['create_orders'], false],
		[['create_orders', 'view_books'], true]
	])('mit %j steht das Feld da: %s', (rechte, feld) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
		const screen = fenster();
		expect(!!screen.queryByLabelText('Schlagworte')).toBe(feld);
		const gefragt = vi
			.mocked(apiFetch)
			.mock.calls.some(([pfad]) => String(pfad).includes('schlagworte'));
		expect(gefragt).toBe(feld);
	});
});

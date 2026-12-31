import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';

// leseApiFehler bleibt echt: Den Satz des Servers liest sie aus der Antwort.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { put: vi.fn() },
	apiFetch: vi.fn()
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));
// Die Kamera sieht das Etikett von „Das Pferd am Deich“.
vi.mock('$lib/components/scanner/barcodeErkennung.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	erzeugeBarcodeErkenner: async () => ({
		name: 'test',
		detector: { detect: async () => [{ rawValue: 'B-40004' }] }
	})
}));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { buecherstapel } from '../../stores/buecherstapel.svelte.js';
import { leerlaufSperre } from '../../stores/leerlaufSperre.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { spieleErfolgston, spieleFehlerton } from '../../utils/audio.js';
import { tippe } from '../../utils/scanTippen.js';
import Buecherstapel from './Buecherstapel.svelte';

// Bücher nacheinander scannen und zusammen umstellen oder löschen. Schiefgehen kann hier: ein Scan, der
// verloren geht, weil der vorige noch unterwegs ist oder der Fokus auf einem Kästchen steht; ein Buch,
// das ohne Haken mitgelöscht wird; Werte in der Tabelle, die niemand gespeichert hat.

/** @param {string} nr @param {string} titel @param {string} autor @param {any} [mehr] */
const buch = (nr, titel, autor, mehr = {}) => ({
	id: `e${nr}`,
	titel_id: `t${nr}`,
	barcode: `B-400${nr.padStart(2, '0')}`,
	titel,
	autor,
	isbn: '',
	cover_url: '',
	signatur: `Tie / ${autor.slice(0, 3)}`,
	titel_signatur: `Tie / ${autor.slice(0, 3)}`,
	standort: '',
	im_bestand: true,
	...mehr
});
/** @type {Record<string, any>} */
const BESTAND = {
	'B-40004': buch('4', 'Das Pferd am Deich', 'Beispiel, Jan'),
	'B-40007': buch('7', 'Der Wald im Winter', 'Beispiel, Anna', { standort: 'Magazin' }),
	'B-40013': buch('13', 'Die Insel der Vögel', 'Muster, Mara', { signatur: '' }),
	'B-40014': buch('14', 'Die Insel der Vögel', 'Muster, Mara', { titel_id: 't13' }),
	'B-40020': buch('20', 'Der neue Atlas', 'Neu, Nele', { im_bestand: false }),
	'B-40099': buch('99', 'Altes Buch', 'Alt, Alma', { ausgesondert: true })
};
/** Zu einer Nummer oder Kennung: wartet, bis der Test die Antwort gibt. @type {Record<string, Promise<any>>} */
let spaeter = {};
/** Die Exemplare, deren Löschen der Server ablehnt. @type {string[]} */
let verliehen = [];

const feld = () => /** @type {HTMLInputElement} */ (screen.getByRole('searchbox'));
/** Ein Scan nach dem anderen, ohne auf die Antwort zu warten. @param {string[]} nummern */
async function scanne(...nummern) {
	for (const nummer of nummern) {
		tippe(feld(), nummer);
		await tick();
	}
}
/** Die Zeilen der Tabelle: Nummer, Signatur, Standort und ob der Haken sitzt. */
const zeilen = () =>
	screen
		.queryAllByRole('row')
		.slice(1)
		.map((z) => {
			const zellen = within(z).getAllByRole('cell');
			const haken = /** @type {HTMLInputElement} */ (within(z).getByRole('checkbox'));
			return [...zellen.slice(3).map((c) => c.textContent?.trim()), haken.checked];
		});
const nummern = () => zeilen().map(([nummer]) => nummer);
/** @param {string} nummer */
const kaestchen = (nummer) => screen.getByLabelText(`Exemplar ${nummer} auswählen`);
/** @param {string} name */
const klicke = (name) => fireEvent.click(screen.getByRole('button', { name }));
const meldungen = () => snackbars.toasts.map((t) => t.message);

beforeEach(() => {
	vi.clearAllMocks();
	spaeter = {};
	verliehen = [];
	buecherstapel.leere();
	for (const { id } of [...snackbars.toasts]) snackbars.removeToast(id);
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	document.elementFromPoint = () => feld();
	vi.mocked(apiFetch).mockImplementation(async (url, optionen) => {
		const adresse = String(url);
		const code = decodeURIComponent(adresse.split('code=')[1] ?? '');
		if (code) {
			await spaeter[code];
			return serverAntwort(200, { treffer: BESTAND[code] ?? null });
		}
		const id = adresse.split('/').at(-1) ?? '';
		await spaeter[id];
		if (optionen?.method === 'DELETE' && verliehen.includes(id))
			return serverAntwort(409, { error: 'Das Exemplar ist ausgeliehen.' });
		return serverAntwort(200, []);
	});
});
afterEach(() => {
	bestaetigungStore.antworten(null);
	leerlaufSperre.gesperrt = false;
	authStore.currentUser = null;
});

describe('Bücherstapel: scannen', () => {
	it('beginnt mit dem Feld allein, der Fokus steht darin', () => {
		render(Buecherstapel);
		expect(document.activeElement).toBe(feld());
		expect(feld().placeholder).toBe('Bücher nacheinander scannen …');
		expect(screen.queryByRole('table')).toBeNull();
		expect(screen.queryByRole('heading')).toBeNull();
	});

	it('legt jedes Buch mit Haken oben auf, mit Signatur und Standort', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007', 'B-40013');
		await waitFor(() =>
			expect(zeilen()).toEqual([
				['B-40013', '–', '–', true],
				['B-40007', 'Tie / Bei', 'Magazin', true],
				['B-40004', 'Tie / Bei', '–', true]
			])
		);
		expect(screen.getByRole('heading').textContent?.trim()).toBe('3 Bücher');
		expect(screen.getByText('3 ausgewählt')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Alle auswählen' })).toBeNull();
		expect(within(screen.getAllByRole('row')[1]).getByText('Muster, Mara')).toBeTruthy();
		expect(spieleErfolgston).toHaveBeenCalledTimes(3);
		expect(feld().value).toBe('');
	});

	it('verliert keinen Scan, während der vorige noch am Server ist', async () => {
		let gib = () => {};
		spaeter['B-40004'] = new Promise((ja) => (gib = () => ja(undefined)));
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await new Promise((r) => setTimeout(r, 20));
		expect(nummern()).toEqual([]);
		gib();
		await waitFor(() => expect(nummern()).toEqual(['B-40007', 'B-40004']));
	});

	it('tut nichts bei Enter im leeren Feld', async () => {
		render(Buecherstapel);
		await scanne('');
		expect(apiFetch).not.toHaveBeenCalled();
		expect(meldungen()).toEqual([]);
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('nimmt einen Scan auch an, wenn der Fokus auf einem Kästchen steht', async () => {
		render(Buecherstapel);
		await scanne('B-40004');
		await waitFor(() => expect(nummern()).toEqual(['B-40004']));
		kaestchen('B-40004').focus();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'B' }));
		expect(document.activeElement).toBe(feld());
	});

	it('nimmt auch auf, was die Kamera liest', async () => {
		vi.stubGlobal('navigator', {
			...navigator,
			mediaDevices: { getUserMedia: async () => ({ getTracks: () => [] }) }
		});
		vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue(undefined);
		vi.spyOn(HTMLMediaElement.prototype, 'readyState', 'get').mockReturnValue(2);
		render(Buecherstapel);
		await fireEvent.click(screen.getByRole('button', { name: /Kamera-Barcode-Scanner/ }));
		await waitFor(() => expect(nummern()).toEqual(['B-40004']), { timeout: 4000 });
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('führt ein zweimal gescanntes Buch einmal und holt es nach oben', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007', 'b-40004');
		await waitFor(() => expect(nummern()).toEqual(['B-40004', 'B-40007']));
		expect(screen.getByText('2 ausgewählt')).toBeTruthy();
	});

	it.each([
		[
			'9783060158423',
			'„9783060158423“ ist die ISBN vom Verlag. Scanne das Etikett der Bibliothek.'
		],
		['B-49999', 'Nummer „B-49999“ wurde nicht gefunden'],
		['B-40099', 'Exemplar B-40099 ist ausgesondert und gehört zu „Altes Buch“']
	])('sagt zu %s, warum es nicht dazukommt', async (nummer, satz) => {
		render(Buecherstapel);
		await scanne(nummer);
		await waitFor(() => expect(meldungen()).toEqual([satz]));
		expect(nummern()).toEqual([]);
		expect(spieleFehlerton).toHaveBeenCalledOnce();
		expect(spieleErfolgston).not.toHaveBeenCalled();
	});

	it('nennt ohne Antwort die Nummer, die fehlt, und nimmt die nächste auf', async () => {
		render(Buecherstapel);
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Der Server antwortet nicht'));
		await scanne('7688700012351', 'B-40007');
		await waitFor(() => expect(nummern()).toEqual(['B-40007']));
		expect(meldungen(), 'genannt wird die Nummer auf dem alten Etikett').toEqual([
			'„76887“ ist nicht im Stapel: Der Server antwortet nicht'
		]);
	});

	it('nennt eine ISBN vom Verlag ganz', async () => {
		render(Buecherstapel);
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Der Server antwortet nicht'));
		await scanne('9783100012357');
		await waitFor(() =>
			expect(meldungen()).toEqual([
				'„9783100012357“ ist nicht im Stapel: Der Server antwortet nicht'
			])
		);
	});
});

describe('Bücherstapel: was keinen Haken mehr hat, geht mit dem nächsten Scan', () => {
	it('das abgewählte Buch, die übrigen bleiben', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		await fireEvent.click(kaestchen('B-40004'));
		expect(nummern()).toEqual(['B-40007', 'B-40004']);
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
		await scanne('B-40013');
		await waitFor(() => expect(nummern()).toEqual(['B-40013', 'B-40007']));
	});

	it('der ganze Stapel nach dem X, bis dahin wählt das Kästchen im Kopf alle wieder', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		const alle = /** @type {HTMLInputElement} */ (screen.getByLabelText('Alle Bücher auswählen'));
		expect([alle.checked, alle.indeterminate]).toEqual([true, false]);
		await fireEvent.click(kaestchen('B-40004'));
		expect([alle.checked, alle.indeterminate], 'nur ein Teil').toEqual([false, true]);
		await klicke('Auswahl aufheben');
		expect([alle.checked, alle.indeterminate]).toEqual([false, false]);
		expect(zeilen().map((z) => z.at(-1))).toEqual([false, false]);
		await fireEvent.click(alle);
		expect(screen.getByText('2 ausgewählt')).toBeTruthy();
		await klicke('Auswahl aufheben');
		await scanne('B-40013');
		await waitFor(() => expect(nummern()).toEqual(['B-40013']));
	});
});

describe('Bücherstapel: „Stapel leeren“', () => {
	it('leert ohne Rückfrage nur die Liste, danach steht der Fokus im Feld', async () => {
		render(Buecherstapel);
		expect(screen.queryByRole('button', { name: 'Stapel leeren' })).toBeNull();
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		screen.getByRole('button', { name: 'Stapel leeren' }).focus();
		await klicke('Stapel leeren');
		expect(nummern()).toEqual([]);
		expect(screen.queryByRole('button', { name: 'Stapel leeren' })).toBeNull();
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(meldungen()).toEqual(['Stapel geleert']);
		expect(document.activeElement).toBe(feld());
		// Außer den beiden Abfragen zu den Nummern ging nichts an den Server.
		expect(vi.mocked(apiFetch).mock.calls).toHaveLength(2);
		await scanne('B-40013');
		await waitFor(() => expect(nummern()).toEqual(['B-40013']));
	});

	it('„Rückgängig“ legt die Bücher mit ihren Haken wieder hin', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007', 'B-40013');
		await waitFor(() => expect(nummern()).toHaveLength(3));
		await fireEvent.click(kaestchen('B-40007'));
		const vorher = zeilen();
		await klicke('Stapel leeren');
		snackbars.toasts[0].aktion?.onClick();
		await tick();
		expect(zeilen()).toEqual(vorher);
		expect(screen.getByText('2 ausgewählt')).toBeTruthy();
	});

	it('„Rückgängig“ lässt oben, was seither gescannt ist, und nennt kein Buch doppelt', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		await klicke('Stapel leeren');
		await scanne('B-40007', 'B-40013');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		await fireEvent.click(kaestchen('B-40007'));
		snackbars.toasts[0].aktion?.onClick();
		await tick();
		expect(zeilen().map((z) => [z[0], z.at(-1)])).toEqual([
			['B-40013', true],
			['B-40007', false],
			['B-40004', true]
		]);
	});
});

describe('Bücherstapel: umstellen und löschen', () => {
	/** @param {any[]} exemplare */
	const antworte = (exemplare) =>
		vi
			.mocked(apiClient.put)
			.mockResolvedValue(serverAntwort(200, { geaendert: exemplare.length, exemplare }));

	it('zeigt nach „Standort ändern“ die gespeicherten Werte ohne Haken', async () => {
		antworte([
			{ id: 'e4', signatur: 'Tie / Bei', standort: 'Keller' },
			{ id: 'e13', signatur: 'Tie / Mus', standort: 'Keller' }
		]);
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007', 'B-40013');
		await waitFor(() => expect(nummern()).toHaveLength(3));
		await fireEvent.click(kaestchen('B-40007'));
		await klicke('Standort ändern');
		const dialog = within(screen.getByRole('dialog'));
		expect(dialog.getByText('Gilt für 2 Exemplare')).toBeTruthy();
		await fireEvent.input(dialog.getByLabelText('Standort'), { target: { value: ' Keller ' } });
		await fireEvent.click(dialog.getByRole('button', { name: 'Standort ändern' }));
		await waitFor(() =>
			expect(zeilen()).toEqual([
				['B-40013', 'Tie / Mus', 'Keller', false],
				['B-40007', 'Tie / Bei', 'Magazin', false],
				['B-40004', 'Tie / Bei', 'Keller', false]
			])
		);
		expect(vi.mocked(apiClient.put).mock.calls[0]).toEqual([
			'/api/exemplare/standort',
			{ exemplar_ids: ['e13', 'e4'], standort: 'Keller' }
		]);
	});

	it('lässt nach „Eigentum ändern“ Signatur und Standort stehen und nimmt den Haken weg', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(serverAntwort(200, { geaendert: 1 }));
		render(Buecherstapel);
		await scanne('B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(1));
		await klicke('Eigentum ändern');
		const dialog = within(screen.getByRole('dialog'));
		await fireEvent.click(dialog.getByRole('radio', { name: 'Vorgabe' }));
		await fireEvent.input(dialog.getByRole('textbox'), { target: { value: 'Spende gebucht' } });
		await fireEvent.click(dialog.getByRole('button', { name: 'Eigentum ändern' }));
		await waitFor(() => expect(meldungen()).toEqual(['Eigentum geändert: 1 Exemplar']));
		expect(zeilen()).toEqual([['B-40007', 'Tie / Bei', 'Magazin', false]]);
	});

	// Der Scan war schon unterwegs, als der Dialog aufging. Ohne Haken ginge das Buch mit dem nächsten Scan
	// aus dem Stapel, ohne dass es jemand geändert hat.
	it('lässt dem Buch den Haken, das erst während des Speicherns dazukommt', async () => {
		let gib = () => {};
		let speichere = () => {};
		spaeter['B-40007'] = new Promise((ja) => (gib = () => ja(undefined)));
		const stelle = { id: 'e4', signatur: 'Tie / Bei', standort: 'Keller' };
		vi.mocked(apiClient.put).mockReturnValue(
			new Promise((ja) => {
				speichere = () => ja(serverAntwort(200, { geaendert: 1, exemplare: [stelle] }));
			})
		);
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toEqual(['B-40004']));
		await klicke('Standort ändern');
		const dialog = within(screen.getByRole('dialog'));
		await fireEvent.input(dialog.getByLabelText('Standort'), { target: { value: 'Keller' } });
		await fireEvent.click(dialog.getByRole('button', { name: 'Standort ändern' }));
		gib();
		await waitFor(() => expect(nummern()).toEqual(['B-40007', 'B-40004']));
		speichere();
		await waitFor(() =>
			expect(zeilen()).toEqual([
				['B-40007', 'Tie / Bei', 'Magazin', true],
				['B-40004', 'Tie / Bei', 'Keller', false]
			])
		);
	});

	/** Öffnet „Signatur ändern“, trägt „Nat“ ein und liefert, was an den Server geht. */
	async function stelleUnterNat() {
		await klicke('Signatur ändern');
		const dialog = within(screen.getByRole('dialog'));
		await fireEvent.input(dialog.getByLabelText('Signatur'), { target: { value: 'Nat' } });
		const kasten = dialog.getByLabelText(/^Signatur des Titels nehmen/);
		const etikett = kasten.closest('label')?.textContent?.trim();
		await fireEvent.click(dialog.getByRole('button', { name: 'Signatur ändern' }));
		await waitFor(() => expect(apiClient.put).toHaveBeenCalledOnce());
		return { etikett, rumpf: vi.mocked(apiClient.put).mock.calls[0][1] };
	}

	it('schickt bei verschiedenen Titeln je Buch sein Kürzel mit', async () => {
		antworte([]);
		render(Buecherstapel);
		await scanne('B-40004', 'B-40013');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		expect(await stelleUnterNat()).toEqual({
			etikett: 'Signatur des Titels nehmen',
			rumpf: { exemplar_ids: ['e13', 'e4'], signatur: 'Nat', kuerzel: { e4: 'Bei', e13: 'Mus' } }
		});
	});

	it('behandelt Exemplare eines Titels wie die Buchakte: eine Signatur für alle', async () => {
		antworte([]);
		render(Buecherstapel);
		await scanne('B-40013', 'B-40014');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		expect(await stelleUnterNat()).toEqual({
			etikett: 'Signatur des Titels nehmen: Tie / Mus',
			rumpf: { exemplar_ids: ['e14', 'e13'], signatur: 'Nat' }
		});
	});

	it('löscht mit Grund; ein verliehenes bleibt mit Haken stehen, und die Meldung nennt warum', async () => {
		verliehen = ['e7'];
		render(Buecherstapel);
		await scanne('B-40004', 'B-40007', 'B-40013');
		await waitFor(() => expect(nummern()).toHaveLength(3));
		await fireEvent.click(kaestchen('B-40004'));
		await klicke('Löschen');
		expect(bestaetigungStore.anfrage?.titel).toBe('2 Exemplare löschen?');
		bestaetigungStore.antworten(true, { grund: 'AUSSORTIERT', zusatz: false });
		await waitFor(() => expect(nummern()).toEqual(['B-40007', 'B-40004']));
		expect(zeilen().map((z) => z.at(-1))).toEqual([true, false]);
		expect(meldungen()).toContain(
			'1 von 2 Exemplaren nicht gelöscht: Das Exemplar ist ausgeliehen.'
		);
		const geloescht = vi.mocked(apiFetch).mock.calls.filter(([, o]) => o?.method === 'DELETE');
		expect(geloescht.map(([url, o]) => [url, o?.body])).toEqual([
			['/api/buecher/exemplare/e13', '{"grund":"AUSSORTIERT"}'],
			['/api/buecher/exemplare/e7', '{"grund":"AUSSORTIERT"}']
		]);
	});

	it('nimmt ein Buch, das noch als bestellt geführt wird, vom Abgangsbuch aus', async () => {
		render(Buecherstapel);
		await scanne('B-40004', 'B-40020');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		await klicke('Löschen');
		expect(bestaetigungStore.anfrage?.text).toBe(
			'Sie kommen mit diesem Grund ins Abgangsbuch, außer dem bestellten'
		);
	});

	it('sperrt „Löschen“, solange es läuft', async () => {
		let gib = () => {};
		spaeter.e7 = new Promise((ja) => (gib = () => ja(undefined)));
		verliehen = ['e7'];
		render(Buecherstapel);
		await scanne('B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(1));
		const knopf = () =>
			/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Löschen' }));
		await fireEvent.click(knopf());
		bestaetigungStore.antworten(true, { grund: 'AUSSORTIERT', zusatz: false });
		await waitFor(() => expect(knopf().disabled).toBe(true));
		gib();
		await waitFor(() => expect(knopf().disabled).toBe(false));
	});

	// Der Scanner piept auch, wenn ein Fenster offen ist. Drückte sein Enter dort „Abbrechen“ oder
	// verschwände der Scan still, fehlte das Buch im Stapel, ohne dass es jemand merkt.
	it.each([['Löschen'], ['Standort ändern']])(
		'meldet einen Scan bei offenem Fenster „%s“ und lässt es offen',
		async (knopf) => {
			render(Buecherstapel);
			await scanne('B-40004');
			await waitFor(() => expect(nummern()).toHaveLength(1));
			await klicke(knopf);
			const steht = () => !!bestaetigungStore.anfrage || !!screen.queryByRole('dialog');
			expect(steht()).toBe(true);
			const ziel = document.activeElement ?? document.body;
			for (const key of [...'B-40007', 'Enter']) await fireEvent.keyDown(ziel, { key });
			expect(meldungen()).toEqual([
				'Das Buch ist nicht im Stapel: Erst das Fenster schließen, dann scannen'
			]);
			expect(spieleFehlerton).toHaveBeenCalledOnce();
			expect(steht()).toBe(true);
			expect(nummern()).toEqual(['B-40004']);
		}
	);

	// Hinter dem Sperrbildschirm bleibt das Fenster offen. Den Scan dort beantwortet die Sperre selbst.
	it('überlässt einen Scan am Sperrbildschirm der Sperre', async () => {
		render(Buecherstapel);
		await scanne('B-40004');
		await waitFor(() => expect(nummern()).toHaveLength(1));
		await klicke('Standort ändern');
		const sperre = document.createElement('div');
		sperre.dataset.sperrbildschirm = '';
		const passwort = sperre.appendChild(document.createElement('input'));
		document.body.append(sperre);
		leerlaufSperre.gesperrt = true;
		const beiEnter = vi.fn();
		passwort.addEventListener('keydown', (e) => e.key === 'Enter' && beiEnter());
		for (const key of [...'B-40007', 'Enter']) await fireEvent.keyDown(passwort, { key });
		sperre.remove();
		expect(beiEnter).toHaveBeenCalledOnce();
		expect(meldungen()).toEqual([]);
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('löscht nach „Abbrechen“ nichts', async () => {
		render(Buecherstapel);
		await scanne('B-40004');
		await waitFor(() => expect(nummern()).toHaveLength(1));
		await klicke('Löschen');
		bestaetigungStore.antworten(null);
		await new Promise((r) => setTimeout(r, 10));
		expect(zeilen()).toEqual([['B-40004', 'Tie / Bei', '–', true]]);
		expect(vi.mocked(apiFetch).mock.calls.some(([, o]) => o?.method === 'DELETE')).toBe(false);
	});

	it.each([
		['edit_copies', ['Signatur ändern', 'Standort ändern', 'Eigentum ändern']],
		['delete_copies', ['Löschen']]
	])('bietet mit %s nur an, was das Recht erlaubt', async (recht, knoepfe) => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_books', recht]
		});
		render(Buecherstapel);
		await scanne('B-40004');
		const leiste = within(await screen.findByRole('region'));
		expect(leiste.getAllByRole('button').map((k) => k.textContent?.trim())).toEqual([
			...knoepfe,
			''
		]);
	});
});

describe('Bücherstapel: wie lange er liegt', () => {
	it('bleibt, wenn jemand den Reiter verlässt und zurückkommt', async () => {
		const seite = render(Buecherstapel);
		await scanne('B-40004', 'B-40007');
		await waitFor(() => expect(nummern()).toHaveLength(2));
		seite.unmount();
		render(Buecherstapel);
		expect(nummern()).toEqual(['B-40007', 'B-40004']);
	});

	it.each([['kommt'], ['scheitert']])(
		'nimmt nach dem Leeren keinen Scan davor mehr an, auch keinen wartenden: Die Antwort %s',
		async (ausgang) => {
			let gib = () => {};
			spaeter['B-40004'] = new Promise((ja, nein) => {
				gib = () => (ausgang === 'kommt' ? ja(undefined) : nein(new Error('Netz weg')));
			});
			render(Buecherstapel);
			await scanne('B-40004', 'B-40007');
			buecherstapel.leere();
			gib();
			await new Promise((r) => setTimeout(r, 10));
			expect(nummern()).toEqual([]);
			expect(meldungen()).toEqual([]);
			expect(spieleErfolgston).not.toHaveBeenCalled();
			expect(spieleFehlerton).not.toHaveBeenCalled();
		}
	);
});

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { erzeugeBeispielkonto } from './beispielkonto.js';
import { ABMELDEN_NACH_MS } from './eigenesKonto.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { schule } from '../../stores/schule.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { formatDatum } from '../../utils/format.js';

// Die Schüleransicht zum Vorführen, am Bauteil der ganzen Seite: Der Server sagt nur, ob es sie gibt.
// Alles Weitere beantwortet der Browser; eine Anfrage an das Schülerkonto wäre ein Fehler.

const COVER = '/uploads/tagebuch.webp';
const verliehen = { autor: '', verfuegbar: 0, gesamt: 1, vormerkbar: true };
const TAGEBUCH = { id: 't1', titel: 'Gregs Tagebuch 19', isbn: '9783833909214', cover_url: COVER };
const RINGE = { ...verliehen, id: 't2', titel: 'Die Gefährten', isbn: '9783608935417' };
const TSCHICK = { ...verliehen, id: 't3', titel: 'Tschick' };
/** @type {Record<string, object[]>} */
const KATALOG = {
	[TAGEBUCH.isbn]: [TAGEBUCH],
	[RINGE.isbn]: [RINGE],
	Ringe: [RINGE],
	Tschick: [TSCHICK]
};

/** @type {{ schueleransicht: boolean, schuelerkonto: boolean, sucheGeht: boolean }} */
let server;
/** @type {ReturnType<typeof vi.fn>} */
let abruf;

beforeEach(() => {
	server = { schueleransicht: true, schuelerkonto: false, sucheGeht: true };
	abruf = vi.fn(async (/** @type {string} */ url) => {
		if (url === '/api/public/schule') {
			const { schueleransicht, schuelerkonto } = server;
			return new Response(
				JSON.stringify({ name: 'Testschule', ort: '', schuelerkonto, schueleransicht })
			);
		}
		if (url === '/api/public/opac/neu') return new Response('[]');
		if (!url.startsWith('/api/public/opac/suche')) throw new Error(`unerwartet: ${url}`);
		if (!server.sucheGeht) return new Response('', { status: 503 });
		return new Response(JSON.stringify(KATALOG[url.split('=')[1]] ?? []));
	});
	vi.stubGlobal('fetch', abruf);
	window.history.replaceState(null, '', '/katalog?schueleransicht');
});

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	window.history.replaceState(null, '', '/');
	schule.name = '';
	schule.schuelerkonto = false;
	schule.schueleransicht = false;
	snackbars.toasts = [];
	bestaetigungStore.antworten(false);
});

/** @param {number} tage */
const inTagen = (tage) => {
	const tag = new Date();
	tag.setDate(tag.getDate() + tage);
	return formatDatum(tag);
};
const MIA = { name: 'Mia Muster, Klasse 6b' };

async function oeffneAnsicht() {
	const seite = render(OpacSuche);
	await seite.findByRole('heading', MIA);
	return seite;
}

/** @param {Awaited<ReturnType<typeof oeffneAnsicht>>} seite */
async function meldeAn(seite) {
	for (const feld of ['Benutzername', 'Passwort']) {
		await fireEvent.input(seite.getByLabelText(feld), { target: { value: 'gast' } });
	}
	await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));
}

/** @param {Awaited<ReturnType<typeof oeffneAnsicht>>} seite @param {string} titel */
const zeile = (seite, titel) =>
	seite
		.getAllByRole('listitem')
		.find((li) => li.textContent?.includes(titel))
		?.textContent?.replace(/[\s\u00a0]+/g, ' ')
		.trim();

describe('Schüleransicht', () => {
	it('zeigt ohne Anmeldung die Seite eines erfundenen Kindes und sagt, dass sie ein Beispiel ist', async () => {
		const seite = await oeffneAnsicht();
		expect(seite.getByText('Beispiel mit erfundenen Daten')).toBeTruthy();
		expect(seite.queryByText(/Keine Namen sichtbar/)).toBeNull();
		expect(seite.getByRole('tab', { selected: true }).textContent?.trim()).toBe('Deine Ausleihen');
		expect(zeile(seite, 'Der Herr der Ringe')).toContain(`Wartet seit: ${inTagen(-4)}`);
		expect(zeile(seite, 'Gregs Tagebuch')).toContain(`Zurück bis ${inTagen(9)}`);
		expect(zeile(seite, 'Die Wilden Hühner')).toContain(`Zurück bis ${inTagen(16)}`);
		expect(zeile(seite, 'Mathematik 6')).toMatch(/Zurück bis 23\.06\.\d{4} · Schulbuch$/);
		const bilder = [...seite.container.querySelectorAll('li img')];
		expect(bilder.map((b) => b.getAttribute('src'))).toEqual([COVER]);
	});

	it('verlängert zweimal um 21 Tage, danach steht der Grund da', async () => {
		const seite = await oeffneAnsicht();
		const knopf = () => seite.queryByRole('button', { name: /^Gregs Tagebuch.*verlängern$/ });
		await fireEvent.click(/** @type {HTMLElement} */ (knopf()));
		await vi.waitFor(() =>
			expect(zeile(seite, 'Gregs Tagebuch')).toContain(`Zurück bis ${inTagen(30)}`)
		);
		expect(zeile(seite, 'Gregs Tagebuch')).toMatch(/noch 1.mal verlängerbar/);
		expect(snackbars.toasts[0].message).toBe(`Verlängert bis ${inTagen(30)}`);
		await fireEvent.click(/** @type {HTMLElement} */ (knopf()));
		await vi.waitFor(() => expect(knopf()).toBeNull());
		expect(zeile(seite, 'Gregs Tagebuch')).toMatch(/schon 2.mal verlängert$/);
	});

	it('erkennt das vorgemerkte Buch in der Suche, merkt ein anderes vor und löscht beide', async () => {
		const seite = await oeffneAnsicht();
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Ringe' } });
		await seite.findByText('Vorgemerkt');
		expect(seite.queryByRole('button', { name: /vormerken/ })).toBeNull();

		await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Tschick' } });
		await fireEvent.click(await seite.findByRole('button', { name: 'Tschick vormerken' }));
		await seite.findByText('Vorgemerkt');
		expect(snackbars.toasts[0].message).toBe('Vorgemerkt für Mia Muster');

		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(zeile(seite, 'Tschick')).toContain(`Wartet seit: ${inTagen(0)}`);
		for (let noch = 1; noch >= 0; noch--) {
			await fireEvent.click(seite.getAllByRole('button', { name: 'Vormerkung löschen' })[0]);
			bestaetigungStore.antworten(true);
			await vi.waitFor(() =>
				expect(seite.queryAllByRole('button', { name: 'Vormerkung löschen' })).toHaveLength(noch)
			);
		}
		await fireEvent.click(seite.getByRole('button', { name: 'Abmelden' }));
		await meldeAn(seite);
		await seite.findByRole('heading', MIA);
		expect(seite.queryByRole('heading', { name: 'Vorgemerkt' }), 'sie bleiben weg').toBeNull();
	});

	it('zeigt nach dem Abmelden die Anmeldung der Schüler und lässt mit jeder Eingabe wieder hinein', async () => {
		const seite = await oeffneAnsicht();
		await fireEvent.click(seite.getByRole('button', { name: 'Abmelden' }));
		expect(seite.getByText('Mit deinen Zugangsdaten vom Schulportal')).toBeTruthy();
		await meldeAn(seite);
		await seite.findByRole('heading', MIA);
	});

	it('bleibt stehen, solange niemand etwas eingibt', async () => {
		vi.useFakeTimers({ shouldAdvanceTime: true });
		const seite = await oeffneAnsicht();
		await vi.advanceTimersByTimeAsync(3 * ABMELDEN_NACH_MS);
		expect(seite.queryByRole('heading', MIA)).toBeTruthy();
	});

	it('kommt auch, wenn die Suche nach den Covern scheitert', async () => {
		server.sucheGeht = false;
		const konto = await (await erzeugeBeispielkonto().frage('', 'GET')).json();
		expect(konto.name).toBe('Mia Muster');
		const buecher = [...konto.ausleihen, ...konto.vormerkungen];
		expect(buecher.map((b) => b.cover_url)).toEqual([undefined, undefined, undefined, undefined]);
	});
});

describe('Ohne Schüleransicht ist der Katalog der gewöhnliche', () => {
	const fragtSchuelerkonto = () =>
		abruf.mock.calls.some(([url]) => url.startsWith('/api/public/schuelerkonto'));

	it('an einer Schule, auch mit der Adresse', async () => {
		server.schueleransicht = false;
		server.schuelerkonto = true;
		const seite = render(OpacSuche);
		await seite.findByRole('tab', { name: 'Deine Ausleihen' });
		expect(seite.getByRole('tab', { selected: true }).textContent?.trim()).toBe('Bücher suchen');
		expect(seite.queryByText('Beispiel mit erfundenen Daten')).toBeNull();

		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		await meldeAn(seite);
		await seite.findByRole('alert');
		expect(fragtSchuelerkonto(), 'die Anmeldung geht an den Server').toBe(true);
		expect(seite.queryByRole('heading', MIA)).toBeNull();
	});

	it('auf dem Server zum Vorführen ohne die Adresse', async () => {
		window.history.replaceState(null, '', '/katalog');
		const seite = render(OpacSuche);
		await seite.findByText('DSGVO-konform · Keine Namen sichtbar');
		expect(seite.queryByRole('tab')).toBeNull();
		expect(seite.queryByRole('heading', MIA)).toBeNull();
	});
});

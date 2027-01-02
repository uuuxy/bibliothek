import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { schule } from '../../stores/schule.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { richteDoppelklickSchutzEin } from '../../utils/doppelklick.js';

// Selbst verlängern in „Deine Ausleihen“, am Bauteil der ganzen Seite. Der Server ist nachgestellt; ob
// es geht, entscheidet der echte (internal/service/verlaengerung.go).

const KONTO = '/api/public/schuelerkonto';
const FRIST = '2027-01-13T22:59:59Z';

/** @param {any} daten @param {number} [status] */
const antwort = (daten, status = 200) => new Response(JSON.stringify(daten), { status });

/** @param {string} titel @param {string} [verlaengerbarkeit] @param {object} [mehr] */
const ausleihe = (titel, verlaengerbarkeit, mehr) => ({
	ausleihe_id: `a-${titel}`,
	barcode_id: `B-${titel}`,
	titel,
	ist_geraet: false,
	rueckgabe_frist: FRIST,
	verlaengerbarkeit,
	verlaengerungen: 0,
	noch_verlaengerbar: 2,
	...mehr
});

/** @type {{ ausleihen: any[], verlaengern: (titel: string) => Response | Promise<Response> }} */
let server;
/** @type {ReturnType<typeof vi.fn>} */
let abruf;

beforeEach(() => {
	document.cookie = 'csrf_token=probe';
	server = { ausleihen: [], verlaengern: () => antwort({}, 500) };
	abruf = vi.fn(async (/** @type {string} */ url) => {
		if (url === '/api/public/schule') return antwort({ name: 'Testschule', schuelerkonto: true });
		if (url === '/api/public/opac/neu') return antwort([]);
		if (url === `${KONTO}/anmelden`) return antwort({ token: 'tok-mia' });
		if (url === KONTO)
			return antwort({
				name: 'Mia Muster',
				klasse: '07A',
				ausleihen: server.ausleihen,
				vormerkungen: []
			});
		return server.verlaengern(decodeURI(url).split('/a-')[1].split('/')[0]);
	});
	vi.stubGlobal('fetch', abruf);
});

afterEach(() => {
	vi.unstubAllGlobals();
	schule.name = '';
	schule.schuelerkonto = false;
	snackbars.toasts = [];
});

/** @param {any[]} ausleihen */
async function oeffneAusleihen(ausleihen) {
	server.ausleihen = ausleihen;
	const seite = render(OpacSuche);
	await seite.findByLabelText('Benutzername');
	await meldeAn(seite);
	await fireEvent.click(await seite.findByRole('tab', { name: 'Deine Ausleihen' }));
	return seite;
}

/** @param {import('@testing-library/svelte').RenderResult<any>} seite */
async function meldeAn(seite) {
	await fireEvent.input(seite.getByLabelText('Benutzername'), { target: { value: 'mia' } });
	await fireEvent.input(seite.getByLabelText('Passwort'), { target: { value: 'geheim' } });
	await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));
}

/** Die Zeilen ohne den Buchstaben des fehlenden Covers, mit gewöhnlichen Leer- und Bindestrichen.
 * @param {Awaited<ReturnType<typeof oeffneAusleihen>>} seite */
const zeilen = (seite) =>
	seite
		.getAllByRole('listitem')
		.map((li) =>
			li.textContent?.replace(/\s+/g, ' ').replaceAll('\u2011', '-').trim().replace(/^\S /, '')
		);

/** @param {Awaited<ReturnType<typeof oeffneAusleihen>>} seite @param {string} titel */
const knopf = (seite, titel) => seite.queryByRole('button', { name: `${titel} verlängern` });
const auftraege = () => abruf.mock.calls.filter(([url]) => url.endsWith('/verlaengern'));

describe('Deine Ausleihen: Verlängern', () => {
	it('bietet den Knopf nur an, wo es geht, und nennt sonst den Grund', async () => {
		const seite = await oeffneAusleihen([
			ausleihe('Momo', 'moeglich'),
			ausleihe('Krabat', 'anderer_wartet'),
			ausleihe('Ronja', 'hoechstzahl', { verlaengerungen: 3, noch_verlaengerbar: 0 }),
			ausleihe('Mathe', 'schulbuch'),
			ausleihe('Atlas', 'nur_theke'),
			ausleihe('Emil', 'schuljahr_ende'),
			ausleihe('Pippi', 'ueberfaellig', { rueckgabe_frist: '2020-02-03T22:59:59Z' }),
			ausleihe('Einstellung 0'),
			ausleihe('Lotta', 'nur_theke', {
				rueckgabe_frist: '2020-02-03T22:59:59Z',
				gesucht_seit: '2020-02-05T09:00:00Z'
			})
		]);
		expect(zeilen(seite)).toEqual([
			'Momo Barcode B-Momo · Zurück bis 13.01.2027 · noch 2-mal verlängerbar Verlängern',
			'Krabat Barcode B-Krabat · Zurück bis 13.01.2027 · ein anderes Kind wartet darauf',
			'Ronja Barcode B-Ronja · Zurück bis 13.01.2027 · schon 3-mal verlängert',
			'Mathe Barcode B-Mathe · Zurück bis 13.01.2027 · Schulbuch',
			'Atlas Barcode B-Atlas · Zurück bis 13.01.2027 · nur an der Theke verlängerbar',
			'Emil Barcode B-Emil · Zurück bis 13.01.2027 · länger geht es vor den Ferien nicht',
			'Pippi Barcode B-Pippi · Zurück bis 03.02.2020 Überfällig',
			'Einstellung 0 Barcode B-Einstellung 0 · Zurück bis 13.01.2027',
			'Lotta Barcode B-Lotta · Zurück bis 03.02.2020 · nur an der Theke verlängerbar Gesucht'
		]);
		expect(seite.getAllByRole('button', { name: /verlängern$/ })).toHaveLength(1);
		// Ohne die geschützten Zeichen bräche die Zeile am Handy nach „Barcode“ oder „noch 2-“ um.
		const [momo, , ronja] = seite.getAllByRole('listitem');
		expect(momo.textContent).toContain('Barcode\u00a0B-Momo');
		expect(momo.textContent).toContain('noch\u00a02\u2011mal\u00a0verlängerbar');
		expect(ronja.textContent).toContain('schon\u00a03\u2011mal\u00a0verlängert');
	});

	it('zeigt gleiche Bücher in eigenen Zeilen, auch wenn zwei dieselbe Nummer tragen', async () => {
		const seite = await oeffneAusleihen(
			['B-00001', 'B-00002', '76887', '7688700012351'].map((nr) =>
				ausleihe('Mathe', 'schulbuch', { ausleihe_id: `a-${nr}`, barcode_id: nr })
			)
		);
		expect(zeilen(seite)).toEqual([
			'Mathe Barcode B-00001 · Zurück bis 13.01.2027 · Schulbuch',
			'Mathe Barcode B-00002 · Zurück bis 13.01.2027 · Schulbuch',
			'Mathe Barcode 76887 · Zurück bis 13.01.2027 · Schulbuch',
			'Mathe Barcode 76887 · Zurück bis 13.01.2027 · Schulbuch'
		]);
	});

	it('nennt nach dem Klick die neue Frist, am selben Platz der Liste', async () => {
		const seite = await oeffneAusleihen([
			ausleihe('Momo', 'moeglich'),
			ausleihe('Krabat', 'moeglich')
		]);
		server.verlaengern = (titel) =>
			antwort(
				ausleihe(titel, 'hoechstzahl', {
					rueckgabe_frist: '2027-02-03T22:59:59Z',
					verlaengerungen: 1,
					noch_verlaengerbar: 0
				})
			);
		const momo = /** @type {HTMLElement} */ (knopf(seite, 'Momo'));
		momo.focus();
		await fireEvent.click(momo);
		await waitFor(() => expect(knopf(seite, 'Momo')).toBeNull());

		expect(zeilen(seite)).toEqual([
			'Momo Barcode B-Momo · Zurück bis 03.02.2027 · schon 1-mal verlängert',
			'Krabat Barcode B-Krabat · Zurück bis 13.01.2027 · noch 2-mal verlängerbar Verlängern'
		]);
		expect(snackbars.toasts.map((t) => t.message)).toEqual(['Verlängert bis 03.02.2027']);
		const [url, optionen] = auftraege()[0];
		expect([
			url,
			optionen.method,
			JSON.parse(optionen.body),
			optionen.headers.Authorization
		]).toEqual([
			`${KONTO}/ausleihen/a-Momo/verlaengern`,
			'POST',
			{ frist_bisher: FRIST },
			'Bearer tok-mia'
		]);
	});

	// Antwortete der Server schnell, verlängerte der zweite Klick eines Doppelklicks ein zweites Mal.
	it('verlängert bei einem Doppelklick einmal, auch wenn die Antwort dazwischen kommt', async () => {
		const seite = await oeffneAusleihen([ausleihe('Momo', 'moeglich')]);
		server.verlaengern = () => antwort(ausleihe('Momo', 'moeglich', { noch_verlaengerbar: 1 }));
		const schutzAus = richteDoppelklickSchutzEin(document);
		const momo = /** @type {HTMLButtonElement} */ (knopf(seite, 'Momo'));
		await fireEvent.pointerDown(momo);
		await fireEvent.click(momo, { detail: 1 });
		await seite.findByText(/noch 1.mal verlängerbar/);
		expect(momo.disabled, 'der Knopf ist wieder an').toBe(false);
		await fireEvent.pointerDown(momo);
		await fireEvent.click(momo, { detail: 2 });
		schutzAus();

		expect(auftraege()).toHaveLength(1);
	});

	it('nimmt einen zweiten Klick vor der Antwort nicht an', async () => {
		const seite = await oeffneAusleihen([ausleihe('Momo', 'moeglich')]);
		/** @type {(r: Response) => void} */
		let antworte = () => {};
		server.verlaengern = () => new Promise((fertig) => (antworte = fertig));
		const momo = /** @type {HTMLButtonElement} */ (knopf(seite, 'Momo'));
		await fireEvent.click(momo);
		expect(momo.disabled).toBe(true);
		await fireEvent.click(momo);
		antworte(antwort(ausleihe('Momo', 'moeglich', { noch_verlaengerbar: 1 })));
		await seite.findByText(/noch 1.mal verlängerbar/);
		expect(knopf(seite, 'Momo')).toHaveProperty('disabled', false);
		expect(auftraege()).toHaveLength(1);
	});

	it('nennt den Grund, wenn der Server inzwischen ablehnt, und zeigt die Liste von jetzt', async () => {
		const seite = await oeffneAusleihen([ausleihe('Momo', 'moeglich')]);
		const grund = 'Ein anderes Kind wartet auf dieses Buch. Bitte gib es pünktlich zurück.';
		server.verlaengern = () => {
			server.ausleihen = [ausleihe('Momo', 'anderer_wartet')];
			return antwort({ error: grund }, 409);
		};
		await fireEvent.click(/** @type {HTMLElement} */ (knopf(seite, 'Momo')));
		await seite.findByText(/ein anderes Kind wartet darauf/);
		expect(knopf(seite, 'Momo')).toBeNull();
		expect(snackbars.toasts.map((t) => [t.message, t.type])).toEqual([[grund, 'info']]);
	});

	it('verlangt nach abgelaufener Anmeldung eine neue und zeigt danach wieder die Liste', async () => {
		const seite = await oeffneAusleihen([ausleihe('Momo', 'moeglich')]);
		server.verlaengern = () => antwort({ error: 'Nicht angemeldet. Bitte neu anmelden.' }, 401);
		await fireEvent.click(/** @type {HTMLElement} */ (knopf(seite, 'Momo')));
		expect((await seite.findByRole('alert')).textContent?.trim()).toBe(
			'Du bist abgemeldet. Melde dich bitte neu an.'
		);
		expect(seite.queryByText('Momo')).toBeNull();
		await meldeAn(seite);
		await seite.findByText('Momo');
	});
});

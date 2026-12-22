import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

// „Als PDF“ zeichnet am Server den gespeicherten Plan. Was der Planer nur zeigt (den Vorschlag, eine
// Änderung, eine von ihm eingesetzte Klasse), wird deshalb zuerst gespeichert; bei einem
// veröffentlichten Plan erst nach der Frage, denn dort gilt jede Speicherung sofort.

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../../stores/bestaetigung.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	bestaetigen: vi.fn(async () => true)
}));

import { apiFetch } from '../../apiFetch.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';
import LmfPlan from './LmfPlan.svelte';

const RAHMEN = {
	erster_tag: '2027-06-24',
	startstunde: 4,
	letzter_tag: '2027-06-24',
	letzte_stunde: 4,
	stunden_je_tag: 6
};
const zeile = (/** @type {string} */ klasse) => ({ klassen: [klasse], vermerk: '' });
const PLAN = { ...RAHMEN, freie_tage: [], veroeffentlicht_am: null, aktualisiert_am: 's1' };
const LAUFEND = {
	plan: PLAN,
	zeilen: [zeile('09H1')],
	ausgelassen: [],
	vorbei: false,
	klassen: ['09H1'],
	eingangsjahrgaenge: [5, 7],
	sommerferien: { jahr: 2027, von: '2027-06-28', bis: '2027-08-06', bekannt: true }
};
const VORSCHLAG = {
	...LAUFEND,
	plan: null,
	zeilen: [],
	vorschlag: { quelle: 'regel', zeilen: [zeile('09H1')], ausgelassen: [], rahmen: RAHMEN }
};
const veroeffentlicht = (/** @type {any} */ stand) => ({
	...stand,
	plan: { ...stand.plan, veroeffentlicht_am: '2027-05-20T10:00:00+02:00' }
});
// 08G1 kennt der gespeicherte Plan nicht: Der Planer setzt sie beim Öffnen selbst ein.
const mitNeuerKlasse = { ...LAUFEND, klassen: ['08G1', '09H1'] };

const PDF = '/api/lmf-termine/entwurf/pdf';
const SPEICHERN = 'PUT /api/lmf-plan/rueckgabe';

/** @type {any} */
let gespeichert;
/** Öffnet den Planer, klickt „Als PDF“ und liefert, was er danach nacheinander schickt.
 *  @param {any} stand @param {() => Response} [aufSpeichern] */
async function alsPdf(
	stand,
	aufSpeichern = () => serverAntwort(200, { plan: stand.plan ?? PLAN })
) {
	/** @type {string[]} */
	const wege = [];
	vi.mocked(apiFetch).mockImplementation(async (url, o) => {
		if (url === PDF) wege.push(url);
		if (url === PDF) return serverAntwort(404, { error: 'Der LMF-Plan ist leer' });
		if (o?.method !== 'PUT') return serverAntwort(200, stand);
		const rumpf = JSON.parse(String(o.body));
		if (rumpf.vorschau) return serverAntwort(200, { zeilen: [], ausfaelle: [] });
		gespeichert = rumpf;
		wege.push(`PUT ${url}`);
		return aufSpeichern();
	});
	render(LmfPlan);
	await fireEvent.click(await screen.findByRole('button', { name: 'Als PDF' }));
	await new Promise((r) => setTimeout(r, 30));
	return wege;
}

beforeEach(() => {
	vi.clearAllMocks();
	gespeichert = null;
});
afterEach(() => {
	vi.mocked(bestaetigen).mockImplementation(async () => true);
});

describe('LMF-Planer: Als PDF', () => {
	it('lädt einen gespeicherten Plan, ohne zu speichern', async () => {
		expect(await alsPdf(LAUFEND)).toEqual([PDF]);
		expect(await alsPdf(veroeffentlicht(LAUFEND))).toEqual([PDF]);
		expect(bestaetigen).not.toHaveBeenCalled();
	});

	it('speichert den Vorschlag zuerst als Entwurf, ohne Frage', async () => {
		expect(await alsPdf(VORSCHLAG)).toEqual([SPEICHERN, PDF]);
		expect(gespeichert.zeilen).toEqual([{ ...zeile('09H1'), fest: null }]);
		expect(bestaetigen).not.toHaveBeenCalled();
		expect(melde).toHaveBeenCalledWith('Entwurf gespeichert', 'success');
	});

	it('speichert eine Klasse mit, die der Planer selbst eingesetzt hat', async () => {
		expect(await alsPdf(mitNeuerKlasse)).toEqual([SPEICHERN, PDF]);
		expect(gespeichert.zeilen.flatMap((/** @type {any} */ z) => z.klassen).sort()).toEqual([
			'08G1',
			'09H1'
		]);
	});

	it('fragt beim veröffentlichten Plan; „Abbrechen“ speichert und lädt nichts', async () => {
		expect(await alsPdf(veroeffentlicht(mitNeuerKlasse))).toEqual([SPEICHERN, PDF]);
		expect(bestaetigen).toHaveBeenCalledWith(
			expect.objectContaining({
				titel: 'Änderungen zuerst speichern?',
				text: expect.stringMatching(/sofort im Portal, und die Termine werden die Fristen/)
			})
		);

		document.body.innerHTML = '';
		vi.mocked(bestaetigen).mockImplementation(async () => false);
		expect(await alsPdf(veroeffentlicht(mitNeuerKlasse))).toEqual([]);
	});

	it('lädt kein PDF, wenn das Speichern scheitert', async () => {
		const abgelehnt = () => serverAntwort(409, { error: 'Der Plan wurde inzwischen geändert.' });
		expect(await alsPdf(VORSCHLAG, abgelehnt)).toEqual([SPEICHERN]);
		expect(melde).toHaveBeenCalledWith('Der Plan wurde inzwischen geändert.', 'error');
	});

	it('speichert keinen leeren Vorschlag', async () => {
		const leer = { ...VORSCHLAG.vorschlag, zeilen: [] };
		expect(await alsPdf({ ...VORSCHLAG, klassen: [], vorschlag: leer })).toEqual([PDF]);
	});

	it('führt zuerst zum fehlenden Feld', async () => {
		const ohneText = { klassen: [], vermerk: '' };
		const rahmen = { ...VORSCHLAG.vorschlag, zeilen: [zeile('09H1'), ohneText] };
		expect(await alsPdf({ ...VORSCHLAG, vorschlag: rahmen })).toEqual([]);
	});
});

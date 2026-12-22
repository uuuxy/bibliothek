import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

// Ein angekreuztes Paar ist dieselbe Person: Der Import legt die Zeile nicht neu an und macht den
// Datensatz nicht zum Ehemaligen. Die Vorschau zählte beide trotzdem mit und kündigte mehr an, als
// danach geschah.

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import LusdImport from './LusdImport.svelte';
import { mitGewaehltenPaaren } from './lusdPaare.js';

const person = (/** @type {string} */ id) => ({ id, vorname: 'Ada', nachname: id });
const paar = (/** @type {number} */ zeile, /** @type {string} */ schueler_id, sicher = true) => ({
	zeile,
	schueler_id,
	alt_vorname: 'Ada',
	alt_nachname: schueler_id,
	alt_klasse: '05A',
	neu_vorname: 'Ada',
	neu_nachname: `Neu${zeile}`,
	neu_klasse: '06A',
	grund: 'Gleicher Schuleintritt',
	sicher
});
/** @type {any} */
const VORSCHAU = {
	modus: 'name_geburtsdatum',
	karenz_tage: 90,
	total_csv_records: 2,
	active_db_students: 6,
	new_students: [person('zeile-2'), person('zeile-3')],
	graduates: [person('s1'), person('s2')],
	umbenennungen: [paar(2, 's1'), paar(3, 's2', false)]
};

describe('mitGewaehltenPaaren', () => {
	const liste = [person('s1'), person('bleibt')];
	const voll = { ...VORSCHAU, nicht_im_export: liste, nicht_abgleichbar: liste };

	it('nimmt ein gewähltes Paar aus denselben Listen wie der Import', () => {
		const r = mitGewaehltenPaaren(voll, new Set([2]));

		expect(r.new_students.map((s) => s.id)).toEqual(['zeile-3']);
		expect(r.graduates.map((s) => s.id)).toEqual(['s2']);
		expect(r.nicht_im_export.map((s) => s.id)).toEqual(['bleibt']);
		expect(r.nicht_abgleichbar.map((s) => s.id)).toEqual(['bleibt']);
		expect(r.umbenennungen, 'das Paar selbst bleibt stehen').toBe(voll.umbenennungen);
	});

	it('lässt ohne gewähltes Paar alles stehen, auch eine fehlende Liste', () => {
		const r = mitGewaehltenPaaren(VORSCHAU, new Set());

		expect(r.new_students).toEqual(VORSCHAU.new_students);
		expect(r.graduates).toEqual(VORSCHAU.graduates);
		expect(r.nicht_im_export).toEqual([]);
	});
});

describe('LUSD-Import: die Zahlen folgen den Kästchen', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	/** Lädt die Vorschau und liefert, was die Rubriken gerade zählen. */
	async function oeffne() {
		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(200, VORSCHAU));
		const seite = render(LusdImport);
		const feld = /** @type {HTMLInputElement} */ (seite.container.querySelector('[type="file"]'));
		const datei = new File(['x'], 'export.csv', { type: 'text/csv' });
		Object.defineProperty(feld, 'files', { value: [datei], configurable: true });
		await fireEvent.change(feld);
		await fireEvent.click(seite.getByRole('button', { name: /Vorschau laden/ }));
		await seite.findByRole('button', { name: /Import finalisieren/ });
		const zahl = (/** @type {string} */ rubrik) =>
			seite.queryByText(rubrik)?.closest('summary')?.lastElementChild?.textContent?.trim();
		const schalte = (/** @type {string} */ name) =>
			fireEvent.click(seite.getByRole('checkbox', { name: new RegExp(name) }));
		return { seite, zahl, schalte };
	}

	it('zählt das vorangekreuzte Paar nicht mit; abgewählt zählt es wieder', async () => {
		const { zahl, schalte } = await oeffne();
		expect([zahl('Neue Schüler'), zahl('Ehemalige')]).toEqual(['1', '1']);

		await schalte('Ada s1');
		expect([zahl('Neue Schüler'), zahl('Ehemalige')]).toEqual(['2', '2']);
	});

	it('sagt „Keine weiteren Änderungen“, wenn nur die Paare etwas ändern', async () => {
		const { seite, zahl, schalte } = await oeffne();
		await schalte('Ada s2');

		expect([zahl('Neue Schüler'), zahl('Ehemalige')]).toEqual([undefined, undefined]);
		expect(seite.getByText('Keine weiteren Änderungen')).toBeTruthy();
	});

	it('warnt vor vielen Ehemaligen nur, solange es so viele bleiben', async () => {
		const { seite, schalte } = await oeffne();
		expect(seite.queryByText(/Auffällig viele Ehemalige/), '1 von 6').toBeNull();

		await schalte('Ada s1');
		expect(seite.getByText(/Auffällig viele Ehemalige: 2 von 6/)).toBeTruthy();
	});
});

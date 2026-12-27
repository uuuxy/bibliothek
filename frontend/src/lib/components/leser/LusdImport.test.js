import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
import { apiFetch } from '../../apiFetch.js';
import LusdImport from './LusdImport.svelte';
import SchuljahreswechselBereich from '../admin/SchuljahreswechselBereich.svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

// Die Massenabgang-Bremse (409 vom Server) ist eine Bestätigung für GENAU EINE Datei.
//
// Bestands-Durchgang 10.09.2026: needsGraduateConfirm wurde nur in resetFlow() und nach
// einem Erfolg zurückgesetzt. Wer nach der Bremse eine ANDERE Datei direkt über die
// Ablagefläche wählte (sie bleibt im Vorschau-Schritt sichtbar), bekam nach deren
// Vorschau sofort den roten Knopf „Massenabgang bestätigen" — der erste Klick schickte
// confirm_graduates=true für eine Datei, die der Server nie gebremst hatte. Ein
// Teilexport machte so Hunderte zu Ehemaligen.

/** @type {any} */
const vorschau = {
	modus: 'lusd_id',
	total_csv_records: 10,
	active_db_students: 10,
	skipped_no_id: 0,
	dubletten_in_datei: 0,
	graduates: [],
	umbenennungen: []
};
/** @param {boolean} ok @param {number} status @param {any} body */
const antwort = (ok, status, body) => ({
	ok,
	status,
	json: async () => body,
	text: async () => JSON.stringify(body)
});

/** @param {HTMLElement} container @param {string} name */
async function waehleDatei(container, name) {
	const input = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
	const datei = new File(['vorname;nachname;klasse'], name, { type: 'text/csv' });
	Object.defineProperty(input, 'files', { value: [datei], configurable: true });
	await fireEvent.change(input);
}

describe('LusdImport: Massenabgang-Bestätigung', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('gilt nicht für eine danach gewählte andere Datei', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (antwort(true, 200, vorschau)))
			.mockResolvedValueOnce(
				/** @type {any} */ (antwort(false, 409, { error: 'Auffällig viele Ehemalige' }))
			)
			.mockResolvedValueOnce(/** @type {any} */ (antwort(true, 200, vorschau)));
		const { container, getByRole, findByRole, queryByRole } = render(LusdImport);

		await waehleDatei(container, 'teilexport.csv');
		await fireEvent.click(getByRole('button', { name: /Vorschau laden/ }));
		await fireEvent.click(await findByRole('button', { name: /Import finalisieren/ }));
		await findByRole('button', { name: /Massenabgang/ });

		await waehleDatei(container, 'andere.csv');
		await fireEvent.click(getByRole('button', { name: /Vorschau laden/ }));
		await findByRole('button', { name: /Import finalisieren/ });
		expect(queryByRole('button', { name: /Massenabgang/ })).toBeNull();
	});

	// Jedes angekreuzte Paar ist ein Ehemaliger weniger: Der Server hat eine andere Zahl gebremst.
	it('gilt nicht für danach angekreuzte Paare', async () => {
		const paar = { zeile: 3, schueler_id: 's1', name: 'Mia Alt', neuer_name: 'Mia Neu' };
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(
				/** @type {any} */ (antwort(true, 200, { ...vorschau, umbenennungen: [paar] }))
			)
			.mockResolvedValueOnce(
				/** @type {any} */ (antwort(false, 409, { error: 'Auffällig viele Ehemalige' }))
			)
			.mockResolvedValueOnce(/** @type {any} */ (antwort(true, 200, vorschau)));
		const { container, getByRole, findByRole, queryByRole } = render(LusdImport);

		await waehleDatei(container, 'export.csv');
		await fireEvent.click(getByRole('button', { name: /Vorschau laden/ }));
		await fireEvent.click(await findByRole('button', { name: /Import finalisieren/ }));
		await findByRole('button', { name: /Massenabgang/ });

		await fireEvent.click(getByRole('checkbox'));
		expect(queryByRole('button', { name: /Massenabgang/ })).toBeNull();
		await fireEvent.click(getByRole('button', { name: /Import finalisieren/ }));
		const rumpf = /** @type {FormData} */ (vi.mocked(apiFetch).mock.lastCall?.[1]?.body);
		expect(rumpf.get('umbenennungen')).toBe('[{"zeile":3,"schueler_id":"s1"}]');
		expect(rumpf.get('confirm_graduates')).toBeNull();
	});
});

// Der Import einer Schule dauert Sekunden. Wer inzwischen eine andere Kategorie aufschlägt, sieht das
// Band nicht mehr und hielte einen gescheiterten Import für übernommen.
it('nennt eine Ablehnung auch, wenn die Seite inzwischen verlassen ist', async () => {
	for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
	/** @type {(antwort: any) => void} */
	let gib = () => {};
	vi.mocked(apiFetch)
		.mockReset()
		.mockResolvedValueOnce(/** @type {any} */ (antwort(true, 200, vorschau)))
		.mockImplementationOnce(() => new Promise((ja) => (gib = ja)));
	const { container, getByRole, findByRole, unmount } = render(LusdImport);
	await waehleDatei(container, 'export.csv');
	await fireEvent.click(getByRole('button', { name: /Vorschau laden/ }));
	await fireEvent.click(await findByRole('button', { name: /Import finalisieren/ }));
	unmount();

	gib(antwort(false, 500, { error: 'Der Import wurde abgebrochen' }));
	await vi.waitFor(() =>
		expect(snackbars.toasts.map((t) => [t.message, t.type])).toEqual([
			['LUSD-Import: Der Import wurde abgebrochen', 'error']
		])
	);
});

// Die Vorschau sagt, wo die Karenz der Abgänger eingestellt und eine Klassenleitung nachgetragen
// wird. Den Weg nennt sie nur einem Konto, das die Seite öffnet; die Rechte reicht die
// Einstellungs-Kategorie herein.
describe('LUSD-Vorschau unter „LUSD & Versetzung“: Wege und Rechte', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});
	afterEach(() => {
		authStore.currentUser = vorher;
	});

	const karenzWeg = 'einstellbar unter Einstellungen › Datenschutz & Sitzung';
	const karenzRecht = 'die Karenz einzustellen braucht das Recht „Technik einstellen“';
	const leitungWeg = 'nachtragen unter Einstellungen › Klassenleitungen';
	const leitungRecht = 'nachtragen braucht das Recht „Klassenleitungen eintragen“';
	it.each([
		[['import_students'], [karenzRecht, leitungRecht], [karenzWeg, leitungWeg]],
		[
			['import_students', 'manage_settings'],
			[karenzWeg, leitungRecht],
			[karenzRecht, leitungWeg]
		],
		[
			['import_students', 'assign_class_teachers'],
			[karenzRecht, leitungWeg],
			[karenzWeg, leitungRecht]
		]
	])('mit %j: %j', async (permissions, saetze, nichtDiese) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		// Die Sätze stehen an ihrer Rubrik, und eine leere Rubrik zeigt die Vorschau nicht.
		const graduates = [{ id: 's1', vorname: 'Ada', nachname: 'Muster', alte_klasse: '10A' }];
		const ohne_konto = [{ klasse: '07G1', vorname: 'Max', nachname: 'Beispiel' }];
		const klassenleitungen = { geaendert: [], ohne_konto };
		const ergebnis = { ...vorschau, karenz_tage: 90, graduates, klassenleitungen };
		vi.mocked(apiFetch).mockResolvedValueOnce(/** @type {any} */ (antwort(true, 200, ergebnis)));
		const { container, getByRole, findByRole } = render(SchuljahreswechselBereich, {
			props: { daten: {} }
		});

		await waehleDatei(container, 'export.csv');
		await fireEvent.click(getByRole('button', { name: /Vorschau laden/ }));
		await findByRole('button', { name: /Import finalisieren/ });
		expect(container.textContent).toContain('nach 90 Tagen Karenz anonymisiert');
		for (const satz of saetze) expect(container.textContent).toContain(satz);
		for (const satz of nichtDiese) expect(container.textContent).not.toContain(satz);
	});
});

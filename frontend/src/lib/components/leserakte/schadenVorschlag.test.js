import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor, fireEvent } from '@testing-library/svelte';
import SchadenMeldenDialog from './SchadenMeldenDialog.svelte';
import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';

// leseApiFehler bleibt echt: Ohne ihn wirft schon das Lesen einer Ablehnung, und der Fehlerfall
// bestünde, ohne dass sein Weg lief (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

// Gate gegen die Rückkehr der festen 15,00 €.
//
// Bis zum 17.09.2026 stand im Feld „Ersatzbetrag" ein `$state(15.0)` — eine Zahl ohne
// jeden Bezug zum Buch. Das Protokoll des Medienzentrums vom 16.09.2026 nennt genau das:
// „weder Einkaufs- bzw. Listenpreise noch Beschädigungsgrade hinterlegt, fehlende
// Restwertberechnung z.Zt. Handeingabe."
//
// Geprüft wird beides: dass der Vorschlag ANKOMMT (Betrag im Feld) und dass seine
// HERLEITUNG dabeisteht. Nur der Betrag wäre die halbe Wahrheit — eine Zahl, die aus dem
// Nichts kommt, ist für die Bibliothekskraft dasselbe wie die alte 15. Die Herleitung ist
// der Unterschied zwischen „das System sagt 24,90" und „3. Verleihjahr, 60 % von 41,50 €".
//
// Ebenfalls geprüft: ein gescheiterter Abruf sagt es. Sonst stünde eine 0,00 € im Feld,
// die wie ein berechneter Vorschlag aussieht — und eine Forderung über 0 € ist keine.
describe('Betragsvorschlag im Melde-Dialog', () => {
	const buch = { id: 'e1', ausleihe_id: 'a1', titel: 'Momo', barcode_id: 'B-1' };

	/** @param {any} antwort */
	function serverLiefert(antwort) {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => antwort })
		);
	}

	// clearAllMocks, NICHT mockReset: `mockReset` nimmt dem Mock seine Implementation, und
	// in dieser Kombination meldet Vitest 5 die Ablehnung des Fehlerfalls als
	// unbehandelt — der Test wäre rot, obwohl der Dialog den Fehler sauber fängt
	// (am 17.09.2026 eingegrenzt: dieselbe Probe ohne mockReset ist grün). Gebraucht wird
	// hier ohnehin nur eine leere Aufrufhistorie; die Implementation setzt jeder Test selbst.
	beforeEach(() => vi.clearAllMocks());

	it('trägt den Vorschlag des Servers ein, nicht die alte feste 15', async () => {
		serverLiefert({
			betrag: 24.9,
			herleitung:
				'3. Verleihjahr → 60 % von 41,50 €, Grundlage Kaufpreis, kein Listenpreis hinterlegt',
			ist_lernmittel: true
		});

		const screen = render(SchadenMeldenDialog, {
			ausleihe: buch,
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});

		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		await waitFor(() => expect(feld.value).toBe('24,90'));
		expect(feld.value, 'die feste 15 darf nicht zurückkommen').not.toBe('15');
	});

	it('fragt den Server nach genau diesem Exemplar', async () => {
		serverLiefert({ betrag: 12, herleitung: 'egal', ist_lernmittel: false });

		render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit: vi.fn() });

		await waitFor(() =>
			expect(apiFetch).toHaveBeenCalledWith('/api/buecher/exemplare/e1/ersatzwert-vorschlag')
		);
	});

	it('zeigt die Herleitung unter dem Feld', async () => {
		serverLiefert({
			betrag: 12,
			herleitung: 'Bücherei-Bestand: Neuwert ohne Abschlag (12,00 €, kein Neupreis hinterlegt)',
			ist_lernmittel: false
		});

		const screen = render(SchadenMeldenDialog, {
			ausleihe: buch,
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});

		await waitFor(() =>
			expect(screen.container.textContent ?? '').toContain('Neuwert ohne Abschlag')
		);
	});

	// Mit dem Grund: Ohne ihn hieß jeder Fehlschlag gleich, ob das Netz fehlte oder der Server
	// den Vorschlag ablehnte.
	it.each([
		[
			'ohne Antwort',
			() => Promise.reject(new Error('Keine Verbindung zum Server')),
			'Vorschlag konnte nicht berechnet werden: Keine Verbindung zum Server. Bitte Betrag selbst eintragen.'
		],
		[
			'bei einer Ablehnung',
			async () => serverAntwort(503, { error: 'Die Datenbank antwortet nicht' }),
			'Vorschlag konnte nicht berechnet werden: Die Datenbank antwortet nicht. Bitte Betrag selbst eintragen.'
		]
	])('sagt %s, warum der Vorschlag fehlt', async (_, antwort, satz) => {
		// mockImplementation statt mockRejectedValue: Letzteres erzeugt das abgelehnte
		// Promise schon beim Aufsetzen des Mocks — also einen Tick, bevor der Dialog seine
		// Kette daranhängt. Vitest meldet das als unbehandelte Ablehnung und färbt den Test
		// rot, obwohl der Dialog den Fehler sauber fängt.
		vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (antwort));

		const screen = render(SchadenMeldenDialog, {
			ausleihe: buch,
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});

		await waitFor(() => expect(screen.container.textContent ?? '').toContain(satz));
	});

	// Der Vorschlag kann nach dem Tippen eintreffen, etwa bei langsamem Netz. Der getippte
	// Betrag bleibt dann stehen; sonst entstünde die Forderung über den Vorschlag — kennt der
	// Server keinen Preis, über 0 €.
	it('lässt einen schon getippten Betrag stehen, wenn der Vorschlag später kommt', async () => {
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(
			() =>
				new Promise((resolve) => {
					liefere = () =>
						resolve(
							/** @type {any} */ ({
								ok: true,
								json: async () => ({
									betrag: 0,
									herleitung: 'Kein Preis hinterlegt, bitte den Betrag eintragen'
								})
							})
						);
				})
		);
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });

		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		feld.focus();
		await fireEvent.input(feld, { target: { value: '12.5' } });
		liefere();
		await waitFor(() =>
			expect(screen.container.textContent ?? '').toContain(
				'Kein Preis hinterlegt, bitte den Betrag eintragen'
			)
		);

		expect(feld.value).toBe('12.5');
		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));
		expect(onSubmit).toHaveBeenCalledWith('Verloren', 12.5, 'nicht_zurueckgegeben');
	});

	// Scheitert der Vorschlag, hat niemand die 0 gewählt: Das Feld ist leer, und ein Klick legt keine
	// Forderung über 0 € an. Ein getippter Betrag bleibt, auch eine 0.
	it('meldet nach einem gescheiterten Vorschlag nichts, bis ein Betrag dasteht', async () => {
		vi.mocked(apiFetch).mockImplementation(() => Promise.reject(new Error('Netz weg')));
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		await screen.findByText(/Vorschlag konnte nicht berechnet werden/);
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		expect(feld.value).toBe('');
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');

		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));
		expect(onSubmit).not.toHaveBeenCalled();
		expect(screen.getByText('Bitte den Ersatzbetrag eintragen')).toBeTruthy();

		await fireEvent.input(feld, { target: { value: '0' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));
		expect(onSubmit).toHaveBeenCalledWith('Verloren', 0, 'nicht_zurueckgegeben');
	});

	it('lässt einen schon getippten Betrag stehen, wenn der Vorschlag danach scheitert', async () => {
		/** @type {(e: Error) => void} */
		let scheitere = () => {};
		vi.mocked(apiFetch).mockImplementation(
			() => /** @type {any} */ (new Promise((_, nein) => (scheitere = nein)))
		);
		const screen = render(SchadenMeldenDialog, {
			ausleihe: buch,
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		feld.focus();
		await fireEvent.input(feld, { target: { value: '12.5' } });
		scheitere(new Error('Netz weg'));
		await screen.findByText(/Vorschlag konnte nicht berechnet werden/);
		expect(feld.value).toBe('12.5');
	});

	it('meldet nicht mit leerem Betrag oder einem ohne Zahl: Der Server läse 0 €', async () => {
		serverLiefert({ betrag: 24.9, herleitung: 'Kaufpreis', ist_lernmittel: true });
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Ersatzbetrag/));
		await waitFor(() => expect(feld.value).toBe('24,90'));
		const melden = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Melden' })
		);

		// Der Knopf bleibt bedienbar: Der Klick nennt am Feld, was fehlt, und meldet nicht.
		await fireEvent.input(feld, { target: { value: '' } });
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Grund/));
		const vorher = grund.value;
		await fireEvent.input(grund, { target: { value: '' } });
		expect(grund.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		await fireEvent.input(grund, { target: { value: vorher } });
		for (const getippt of ['', 'zwölf']) {
			await fireEvent.input(feld, { target: { value: getippt } });
			expect(melden.disabled).toBe(false);
			await fireEvent.click(melden);
			expect(onSubmit).not.toHaveBeenCalled();
			expect(feld.getAttribute('aria-invalid')).toBe('true');
			expect(screen.getByText('Bitte den Ersatzbetrag eintragen')).toBeTruthy();
			await waitFor(() => expect(document.activeElement).toBe(feld));
		}
		await fireEvent.input(feld, { target: { value: '0' } });
		await fireEvent.click(melden);
		expect(onSubmit).toHaveBeenCalledWith('Verloren', 0, 'nicht_zurueckgegeben');
	});

	// Bis der Vorschlag da ist, steht im Feld der Startwert 0. Ein Klick in dieser Zeit schickte
	// eine Forderung über 0 €, die niemand gewählt hat.
	it('sperrt „Melden“, solange der Vorschlag berechnet wird', async () => {
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(
			() =>
				new Promise((resolve) => {
					liefere = () =>
						resolve(
							/** @type {any} */ ({
								ok: true,
								json: async () => ({ betrag: 24.9, herleitung: 'Neuwert laut Rechnung' })
							})
						);
				})
		);
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		const knopf = /** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Melden' }));
		// Einen gesperrten Knopf klickt der Browser nicht, jsdom liefert den Klick trotzdem aus;
		// darum prüft der Test die Sperre selbst.
		expect(knopf.disabled).toBe(true);
		liefere();
		await waitFor(() => expect(knopf.disabled).toBe(false));
		await fireEvent.click(knopf);
		expect(onSubmit).toHaveBeenCalledWith('Verloren', 24.9, 'nicht_zurueckgegeben');
	});

	it('meldet nicht ohne Grund und nennt das Feld', async () => {
		serverLiefert({ betrag: 24.9, herleitung: 'Kaufpreis', ist_lernmittel: true });
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Grund/));
		expect(screen.queryByText('Bitte den Grund eintragen')).toBeNull();
		await fireEvent.input(grund, { target: { value: '  ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Melden' }));
		expect(onSubmit).not.toHaveBeenCalled();
		expect(grund.getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByText('Bitte den Grund eintragen')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(grund));
	});

	it('fragt bei einem Kollegen gar nicht erst — dort entsteht keine Forderung', async () => {
		serverLiefert({ betrag: 99, herleitung: 'darf nie erscheinen', ist_lernmittel: true });

		render(SchadenMeldenDialog, {
			ausleihe: { ...buch, ohneForderung: true },
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});

		await new Promise((r) => setTimeout(r, 0));
		expect(apiFetch).not.toHaveBeenCalled();
	});
});

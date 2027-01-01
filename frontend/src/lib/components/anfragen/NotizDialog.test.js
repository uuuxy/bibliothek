import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import NotizDialog from './NotizDialog.svelte';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

// Das Fenster hinter „Abhaken“ (Meldungen) und „Bereitstellen“ (Klassensätze). Was die beiden Listen
// hineingeben, prüfen ihre eigenen Tests.
describe('NotizDialog', () => {
	const ERSTE = { id: 'm1' };
	const ZWEITE = { id: 'm2' };
	const onclose = vi.fn();
	/** @type {import('vitest').Mock<(zeile: any, notiz: string) => Promise<string>>} */
	const onsenden = vi.fn();
	/** @type {HTMLElement} */
	let anfang;

	beforeEach(() => {
		vi.clearAllMocks();
		onsenden.mockReset();
		bestaetigungStore.antworten(null);
		anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
	});
	afterEach(() => anfang.remove());

	function oeffne() {
		const s = render(NotizDialog, {
			zeile: ERSTE,
			titel: 'Meldung abhaken',
			wozu: 'Markl Biologie 2 · Klasse 8G3\n„Kapitel 3 fehlt“',
			etikett: 'Notiz',
			aktion: 'Senden',
			gescheitert: 'Nicht abgehakt',
			onsenden,
			onclose
		});
		onclose.mockImplementation(() => s.rerender({ zeile: null }));
		return {
			...s,
			feld: () => /** @type {HTMLInputElement} */ (s.getByLabelText('Notiz')),
			knopf: (name = 'Senden') => /** @type {HTMLButtonElement} */ (s.getByRole('button', { name }))
		};
	}
	/** Eine Antwort, die der Test gibt. */
	function spaeter() {
		/** @type {(grund: string) => void} */
		let antworte = () => {};
		onsenden.mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
		return (/** @type {string} */ grund) => antworte(grund);
	}

	it('nennt die Zeile, die es verdeckt, und wartet im Feld', async () => {
		const s = oeffne();
		const fenster = s.getByRole('dialog', { name: 'Meldung abhaken' });
		expect(fenster.textContent).toContain('Markl Biologie 2 · Klasse 8G3\n„Kapitel 3 fehlt“');
		await waitFor(() => expect(document.activeElement).toBe(s.feld()));
		expect(s.feld().maxLength).toBe(500);
	});

	// Die Mail braucht einen Moment. Ohne das Wort am Knopf sähe das Fenster aus, als sei nichts geschehen.
	it('sagt „Wird gesendet …“, schließt nach der Antwort und gibt den Fokus an den Inhalt', async () => {
		const antworte = spaeter();
		const s = oeffne();
		await fireEvent.input(s.feld(), { target: { value: 'kommt im Januar' } });
		await fireEvent.click(s.knopf());

		expect(onsenden).toHaveBeenCalledWith(ERSTE, 'kommt im Januar');
		expect(s.knopf('Wird gesendet …').disabled).toBe(true);
		expect(s.knopf('Abbrechen').disabled).toBe(false);
		expect(onclose).not.toHaveBeenCalled();

		antworte('');
		await waitFor(() => expect(s.queryByRole('dialog')).toBeNull());
		await waitFor(() => expect(document.activeElement).toBe(anfang));
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	// M3, Dialogs: „General errors such as network issues … should appear in a basic dialog when the
	// confirming action fails.“ Die Notiz bleibt stehen und geht mit „Erneut versuchen“ noch einmal hinaus.
	it.each([
		['der Server lehnt ab', () => Promise.resolve('Datenbank nicht erreichbar')],
		['die Leitung fehlt', () => Promise.reject(new Error('Datenbank nicht erreichbar'))]
	])('behält die Notiz, wenn es scheitert: %s', async (_, antwort) => {
		onsenden.mockImplementationOnce(antwort);
		const s = oeffne();
		await fireEvent.input(s.feld(), { target: { value: 'kommt im Januar' } });
		await fireEvent.click(s.knopf());

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht abgehakt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Datenbank nicht erreichbar');
		expect(s.feld().value).toBe('kommt im Januar');
		expect(s.knopf().disabled).toBe(false);
		expect(onclose).not.toHaveBeenCalled();

		onsenden.mockResolvedValueOnce('');
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(onsenden).toHaveBeenCalledTimes(2);
		expect(onsenden).toHaveBeenLastCalledWith(ERSTE, 'kommt im Januar');
	});

	// „Abbrechen“ ist nie gesperrt; was danach scheitert, sagt die Snackbar, denn das Fenster ist zu.
	it('sagt es nach dem Schließen in der Snackbar', async () => {
		const antworte = spaeter();
		const s = oeffne();
		await fireEvent.click(s.knopf());
		await fireEvent.click(s.knopf('Abbrechen'));
		antworte('Datenbank nicht erreichbar');

		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Datenbank nicht erreichbar', 'error')
		);
		expect(bestaetigungStore.anfrage).toBeNull();
	});

	// Die Mail zur ersten Zeile ist noch unterwegs, das Fenster schon zur zweiten offen: Es wartet, trägt
	// aber seine eigene Aufschrift, und die Antwort zur ersten schließt es nicht.
	it('wartet an der nächsten Zeile, beginnt dort leer und bleibt offen', async () => {
		const antworte = spaeter();
		const s = oeffne();
		await fireEvent.input(s.feld(), { target: { value: 'für die erste' } });
		await fireEvent.click(s.knopf());
		await fireEvent.click(s.knopf('Abbrechen'));
		await s.rerender({ zeile: ZWEITE });
		onclose.mockClear();

		expect(s.feld().value).toBe('');
		expect(s.knopf('Senden').disabled).toBe(true);
		await fireEvent.input(s.feld(), { target: { value: 'für die zweite' } });

		antworte('');
		await waitFor(() => expect(s.knopf('Senden').disabled).toBe(false));
		expect(onclose).not.toHaveBeenCalled();
		expect(s.feld().value).toBe('für die zweite');
		expect(document.activeElement).not.toBe(anfang);
	});
});

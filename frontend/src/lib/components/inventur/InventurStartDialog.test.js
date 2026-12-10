import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import InventurStartDialog from './InventurStartDialog.svelte';

// Ein zweiter Klick auf „Starten" vor der Antwort schickte einen zweiten Start. Der
// Server lehnt ihn ab, weil der Bereich schon läuft; nach dem Abschluss stand dann „Für diesen
// Bereich läuft bereits eine Inventur", obwohl keine lief. Gleich in Chromium, Firefox und WebKit.
describe('InventurStartDialog: Start', () => {
	it('schickt keinen zweiten Start, solange der erste läuft', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		const onStart = vi.fn(() => new Promise((weiter) => (fertig = () => weiter(undefined))));
		const k = render(InventurStartDialog, {
			props: {
				open: true,
				ablauf: {
					bereichArt: 'global',
					gewaehlteSignatur: '',
					gewaehltesFach: '',
					gewaehlterJahrgang: '',
					signaturen: [],
					faecher: [],
					fehler: ''
				},
				onClose: vi.fn(),
				onStart
			}
		});
		const knopf = /** @type {HTMLButtonElement} */ (k.getByRole('button', { name: 'Starten' }));

		await fireEvent.click(knopf);
		await fireEvent.click(knopf);

		expect(onStart, 'ein zweiter Start vor der Antwort').toHaveBeenCalledTimes(1);
		expect(knopf.disabled, 'gesperrt, solange der Start läuft').toBe(true);

		fertig();
		await waitFor(() => expect(knopf.disabled).toBe(false));
	});
});

describe('InventurStartDialog: fehlende Angaben', () => {
	/** @param {Record<string, any>} teil @param {any} [onStart] */
	const oeffne = (teil, onStart = vi.fn()) =>
		render(InventurStartDialog, {
			props: {
				open: true,
				ablauf: {
					bereichArt: 'global',
					gewaehlteSignatur: '',
					gewaehltesFach: '',
					gewaehlterJahrgang: '',
					signaturen: [],
					faecher: [],
					fehler: '',
					...teil
				},
				onClose: vi.fn(),
				onStart
			}
		});

	// Vorgeschlagen wird mit Namen und nur, was Bücher hat: Eine angelegte Signatur ohne Exemplar
	// zählte nichts. Was ein Anfang meint, steht darunter.
	it('schlägt die Signaturen mit Exemplaren vor, mit ihrem Namen', async () => {
		const k = oeffne({
			bereichArt: 'signature',
			signaturen: [
				{ signatur: 'Kri', name: 'Krimi', titel: 12, exemplare: 20 },
				{ signatur: 'Klima', name: 'Klima und Umwelt', titel: 0, exemplare: 0 },
				{ signatur: 'LMF Deu 7', name: '', titel: 1, exemplare: 1 }
			]
		});
		await fireEvent.click(k.getByRole('button', { name: 'Vorschläge zeigen' }));
		expect(k.getAllByRole('option').map((o) => o.textContent?.replace(/\s+/g, ' ').trim())).toEqual(
			['Kri · Krimi 20 Exemplare', 'LMF Deu 7 1 Exemplar']
		);
		expect(
			k.getByText('Eine Signatur zählt ihre Bücher, ein Anfang wie „LMF“ alle, die so beginnen')
		).toBeTruthy();
	});

	// Eine fehlende Signatur ist ein leeres Feld: Der Klick nennt sie dort und startet nichts.
	it('nennt eine fehlende Signatur beim Klick am Feld', async () => {
		const onStart = vi.fn();
		const k = oeffne({ bereichArt: 'signature' }, onStart);
		const knopf = /** @type {HTMLButtonElement} */ (k.getByRole('button', { name: 'Starten' }));
		expect(knopf.disabled).toBe(false);
		await fireEvent.click(knopf);
		expect(k.getByText('Bitte die Signatur eintragen')).toBeTruthy();
		const feld = k.getByLabelText(/Signatur auswählen/);
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(onStart).not.toHaveBeenCalled();
	});

	// Fach und Klasse sind eine Auswahl: Ohne eins von beiden ist keine Wahl getroffen.
	it('sperrt den Filter ohne Fach und Klasse', () => {
		const k = oeffne({ bereichArt: 'filter' });
		const knopf = /** @type {HTMLButtonElement} */ (k.getByRole('button', { name: 'Starten' }));
		expect(knopf.disabled).toBe(true);
	});
});

// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
// appear in a basic dialog when the confirming action fails.“
describe('InventurStartDialog: gescheiterter Start', () => {
	it('nennt den Grund im Dialog „Nicht gestartet“ und startet auf Wunsch noch einmal', async () => {
		bestaetigungStore.antworten(null);
		let versuche = 0;
		/** @type {any} */
		const ablauf = {
			bereichArt: 'global',
			gewaehlteSignatur: '',
			gewaehltesFach: '',
			gewaehlterJahrgang: '',
			signaturen: [],
			faecher: [],
			fehler: '',
			leereFehler: () => (ablauf.fehler = '')
		};
		const onStart = vi.fn(async () => {
			ablauf.fehler = ++versuche === 1 ? 'Die Datenbank antwortet nicht' : '';
		});
		const k = render(InventurStartDialog, {
			props: { open: true, ablauf, onClose: vi.fn(), onStart }
		});
		await fireEvent.click(k.getByRole('button', { name: 'Starten' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gestartet'));
		expect(bestaetigungStore.anfrage?.text).toBe('Die Datenbank antwortet nicht');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(ablauf.fehler, 'das Band der Seite steht nicht doppelt dahinter').toBe('');
		expect(k.queryByRole('alert')).toBeNull();

		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onStart).toHaveBeenCalledTimes(2));
		expect(bestaetigungStore.anfrage).toBeNull();
	});

	// Ging der Dialog zu und wieder auf, gehört der Grund nicht über den neuen: „Erneut versuchen“
	// startete sonst mit dessen Auswahl. Er bleibt im Band der Seite.
	it('nennt das Scheitern eines früheren Starts nicht über dem wieder geöffneten Dialog', async () => {
		bestaetigungStore.antworten(null);
		/** @type {any} */
		const ablauf = {
			bereichArt: 'global',
			gewaehlteSignatur: '',
			gewaehltesFach: '',
			gewaehlterJahrgang: '',
			signaturen: [],
			faecher: [],
			fehler: '',
			leereFehler: () => (ablauf.fehler = '')
		};
		/** @type {() => void} */
		let scheitere = () => {};
		const onStart = vi.fn(
			() =>
				new Promise((weiter) => {
					scheitere = () => {
						ablauf.fehler = 'Die Datenbank antwortet nicht';
						weiter(undefined);
					};
				})
		);
		const k = render(InventurStartDialog, {
			props: { open: true, ablauf, onClose: vi.fn(), onStart }
		});
		await fireEvent.click(k.getByRole('button', { name: 'Starten' }));
		await k.rerender({ open: false });
		await k.rerender({ open: true });
		scheitere();
		await new Promise((r) => setTimeout(r, 0));
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(ablauf.fehler).toBe('Die Datenbank antwortet nicht');
	});
});

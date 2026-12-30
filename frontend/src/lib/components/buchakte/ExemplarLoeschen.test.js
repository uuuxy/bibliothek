import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenMitGrund: vi.fn(async () => ({ grund: 'BESCHAEDIGUNG', zusatz: false }))
}));
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import BuchakteExemplare from './BuchakteExemplare.svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';

// Scheitert beim Löschen mehrerer Exemplare eines, nennt die Meldung den Grund des Servers, und
// das Exemplar bleibt markiert. Vorher stand der Fehlschlag nur in der Konsole.
describe('Buchakte: markierte Exemplare löschen', () => {
	beforeEach(() => {
		vi.mocked(melde).mockReset();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			String(url).endsWith('/e2')
				? serverAntwort(409, { error: 'Das Exemplar ist ausgeliehen.' })
				: serverAntwort(200)
		);
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	});

	it('meldet, was nicht gelöscht wurde, und lässt es markiert', async () => {
		const exemplare = ['e1', 'e2', 'e3'].map((id, i) => ({
			id,
			barcode_id: `B-${i + 1}`,
			ist_ausleihbar: true,
			ist_verfuegbar: true,
			im_bestand: true
		}));
		const screen = render(BuchakteExemplare, {
			props: { exemplare, titel: { id: 't-1', title: 'Momo' }, ladeAlles: () => {} }
		});
		for (const nummer of ['B-1', 'B-2', 'B-3']) {
			await fireEvent.click(screen.getByLabelText(`Exemplar ${nummer} auswählen`));
		}
		await fireEvent.click(screen.getByRole('button', { name: 'Löschen' }));

		await waitFor(() =>
			expect(melde).toHaveBeenCalledWith(
				'1 von 3 Exemplaren nicht gelöscht: Das Exemplar ist ausgeliehen.',
				'error'
			)
		);
		expect(melde).toHaveBeenCalledWith('2 Exemplare erfolgreich gelöscht', 'success');
		const bleibt = /** @type {HTMLInputElement} */ (
			screen.getByLabelText('Exemplar B-2 auswählen')
		);
		expect(bleibt.checked).toBe(true);
		expect(screen.queryByLabelText('Exemplar B-1 auswählen')).toBeNull();
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
	});

	// delete_copies ist ein eigenes Recht: Wer nur löschen darf, löscht Markiertes gemeinsam, sieht
	// aber Standort und Eigentum nicht, deren Türen edit_copies verlangen.
	it('lässt ohne edit_copies markieren und gemeinsam löschen', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_books', 'delete_copies']
		});
		const exemplare = [{ id: 'e1', barcode_id: 'B-1', ist_verfuegbar: true, im_bestand: true }];
		const screen = render(BuchakteExemplare, {
			props: { exemplare, titel: { id: 't-1', title: 'Momo' }, ladeAlles: () => {} }
		});
		await fireEvent.click(screen.getByLabelText('Exemplar B-1 auswählen'));
		expect(screen.getByRole('button', { name: 'Löschen' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Standort ändern' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Eigentum ändern' })).toBeNull();
	});

	// Sonst blieb die Leiste stehen, und „Löschen“ fragte nach der internen Kennung des gelöschten.
	it('ein einzeln gelöschtes Exemplar ist nicht mehr markiert', async () => {
		const exemplare = ['e1', 'e3'].map((id) => ({
			id,
			barcode_id: `B-${id}`,
			ist_ausleihbar: true,
			ist_verfuegbar: true,
			im_bestand: true
		}));
		const screen = render(BuchakteExemplare, {
			props: { exemplare, titel: { id: 't-1', title: 'Momo' }, ladeAlles: () => {} }
		});
		await fireEvent.click(screen.getByLabelText('Exemplar B-e1 auswählen'));
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();

		await fireEvent.click(screen.getAllByRole('button', { name: 'Exemplar löschen' })[0]);
		await waitFor(() => expect(screen.queryByLabelText('Exemplar B-e1 auswählen')).toBeNull());
		expect(screen.queryByText('1 ausgewählt')).toBeNull();

		await fireEvent.click(screen.getByLabelText('Exemplar B-e3 auswählen'));
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
	});

	// Lag das Exemplar im Abholfach, wartet dessen Vormerkung wieder: Die Akte lädt neu, sonst stünde
	// sie weiter „Abholbereit“. War es im Regal vorgemerkt, gilt die Vormerkung jetzt einem anderen.
	// Nach einem übrigen Exemplar aus dem Regal bleibt die Liste stehen, wo sie war.
	it.each([
		['aus dem Abholfach', { im_abholfach: true }],
		['das im Regal vorgemerkt war', { ist_verfuegbar: true, ist_vorgemerkt: true }]
	])('lädt nach dem Löschen eines Exemplars %s die Akte neu', async (_, lage) => {
		const ladeAlles = vi.fn();
		const exemplare = [
			{ id: 'e1', barcode_id: 'B-e1', ist_ausleihbar: true, im_bestand: true, ...lage },
			{ id: 'e3', barcode_id: 'B-e3', ist_ausleihbar: true, ist_verfuegbar: true, im_bestand: true }
		];
		const screen = render(BuchakteExemplare, {
			props: { exemplare, titel: { id: 't-1', title: 'Momo' }, ladeAlles }
		});
		const [fuerEinKind, uebrig] = screen.getAllByRole('button', { name: 'Exemplar löschen' });

		await fireEvent.click(uebrig);
		await waitFor(() => expect(screen.queryByLabelText('Exemplar B-e3 auswählen')).toBeNull());
		expect(ladeAlles).not.toHaveBeenCalled();

		await fireEvent.click(fuerEinKind);
		await waitFor(() => expect(ladeAlles).toHaveBeenCalledWith('t-1'));
	});
});

// Ein zweiter Auftrag vor der Antwort schickte ein zweites DELETE: Nach „Exemplar erfolgreich
// gelöscht" stand „Exemplar nicht gefunden oder schon ausgebucht", beim Löschen der markierten
// „2 von 2 Exemplaren nicht gelöscht", in Chromium, Firefox und WebKit.
describe('Buchakte: ein Auftrag je Exemplar', () => {
	const leereWarteschlange = () => new Promise((weiter) => setTimeout(weiter));
	/** @type {((antwort: any) => void)[]} */
	let offen = [];
	const exemplare = () =>
		['e1', 'e2'].map((id, i) => ({
			id,
			barcode_id: `B-${i + 1}`,
			ist_ausleihbar: true,
			ist_verfuegbar: true,
			im_bestand: true
		}));

	beforeEach(() => {
		offen = [];
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => offen.push(fertig)));
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	});
	const baue = () =>
		render(BuchakteExemplare, {
			props: { exemplare: exemplare(), titel: { id: 't-1', title: 'Momo' }, ladeAlles: () => {} }
		});

	it('schickt für dasselbe Exemplar kein zweites DELETE, solange das erste läuft', async () => {
		const screen = baue();
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getAllByRole('button', { name: 'Exemplar löschen' })[0]
		);

		await fireEvent.click(knopf);
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));
		await fireEvent.click(knopf);
		await leereWarteschlange();

		expect(apiFetch, 'ein zweites DELETE vor der Antwort').toHaveBeenCalledTimes(1);
		expect(knopf.disabled, 'gesperrt, solange das Löschen läuft').toBe(true);

		for (const liefere of offen)
			liefere(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		await waitFor(() => expect(knopf.disabled).toBe(false));
	});

	it('schickt für die markierten Exemplare kein zweites DELETE, solange das erste läuft', async () => {
		const screen = baue();
		for (const nummer of ['B-1', 'B-2']) {
			await fireEvent.click(screen.getByLabelText(`Exemplar ${nummer} auswählen`));
		}
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Löschen' })
		);

		await fireEvent.click(knopf);
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(2));
		await fireEvent.click(knopf);
		await leereWarteschlange();

		expect(apiFetch, 'zweite DELETE vor der Antwort').toHaveBeenCalledTimes(2);
		expect(knopf.disabled, 'gesperrt, solange das Löschen läuft').toBe(true);

		for (const liefere of offen)
			liefere(serverAntwort(503, { error: 'Datenbank nicht erreichbar' }));
		await waitFor(() => expect(knopf.disabled).toBe(false));
	});
});

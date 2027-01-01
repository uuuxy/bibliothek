import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import ExemplarStatusDialog from './ExemplarStatusDialog.svelte';
import { apiClient } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', () => ({
	apiClient: { put: vi.fn() },
	apiFetch: vi.fn()
}));

vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

/**
 * Der Beschädigungsgrad im Status-Fenster (Migration 127, Anforderungsliste Nr. 2).
 *
 * Die eine Regel, die hier hängt: Das Feld darf nur mitreisen, wenn sein Wert BEKANNT
 * ist oder ein Mensch etwas eingetragen hat. Schickte das Fenster immer eine 0 mit,
 * löschte jedes Speichern an einem Exemplar, dessen Grad die Antwort nicht enthielt,
 * einen erfassten Wasserschaden — und der Ersatzbetrag stiege beim nächsten Verlust
 * still auf den vollen Zeitwert (Bugklasse Upsert-Blanking).
 */

const ERFOLG = /** @type {any} */ ({ ok: true, json: async () => ({}) });

function feldWert(screen) {
	return screen.getByLabelText(/Wertverlust/);
}

beforeEach(() => {
	vi.mocked(apiClient.put).mockReset().mockResolvedValue(ERFOLG);
});

describe('Beschädigungsgrad im Status-Fenster', () => {
	it('schickt den eingetragenen Grad mit', async () => {
		const ex = {
			id: 'ex-1',
			ist_ausleihbar: true,
			zustand_notiz: '',
			zustand_abwertung_prozent: 0
		};
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });

		await fireEvent.input(feldWert(screen), { target: { value: '20' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		expect(apiClient.put).toHaveBeenCalledWith(
			'/api/buecher/exemplare/ex-1/status',
			expect.objectContaining({ zustand_abwertung_prozent: 20 })
		);
	});

	it('lässt das Feld weg, wenn der Grad unbekannt ist und niemand etwas eingetragen hat', async () => {
		// Kein zustand_abwertung_prozent in der Antwort: ein alter Stand oder eine andere
		// Lese-Tür. Dann darf das Fenster den Wert am Server nicht anfassen.
		const ex = { id: 'ex-2', ist_ausleihbar: false, zustand_notiz: 'gesperrt' };
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });

		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];
		expect(koerper).not.toHaveProperty('zustand_abwertung_prozent');
	});

	it('schickt eine 0 mit, wenn der Grad bekannt ist — Zurücknehmen muss möglich sein', async () => {
		const ex = {
			id: 'ex-3',
			ist_ausleihbar: true,
			zustand_notiz: '',
			zustand_abwertung_prozent: 30
		};
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });

		await fireEvent.input(feldWert(screen), { target: { value: '0' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		expect(apiClient.put).toHaveBeenCalledWith(
			'/api/buecher/exemplare/ex-3/status',
			expect.objectContaining({ zustand_abwertung_prozent: 0 })
		);
	});

	// Die Absage des Servers nennt das Feld bei seinem Namen in der Datenbank.
	it.each(['150', '-5', '12.5'])(
		'sagt am Feld, was bei %s nicht geht, und schickt nichts',
		async (wert) => {
			const ex = { id: 'ex-6', ist_ausleihbar: true, zustand_abwertung_prozent: 0 };
			const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
			const mahnt = () => [
				screen.queryByText('Bitte eine ganze Zahl von 0 bis 100 eintragen') !== null,
				feldWert(screen).getAttribute('aria-invalid') === 'true'
			];

			await fireEvent.input(feldWert(screen), { target: { value: wert } });
			expect(mahnt(), 'vor dem Klick').toEqual([false, false]);
			await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
			expect(mahnt()).toEqual([true, true]);
			expect(apiClient.put).not.toHaveBeenCalled();

			await fireEvent.input(feldWert(screen), { target: { value: '100' } });
			expect(mahnt(), 'berichtigt').toEqual([false, false]);
			await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
			expect(apiClient.put).toHaveBeenCalledWith(
				'/api/buecher/exemplare/ex-6/status',
				expect.objectContaining({ zustand_abwertung_prozent: 100 })
			);
		}
	);

	it('nimmt ein leeres Feld als „kein Schaden“', async () => {
		const ex = { id: 'ex-7', ist_ausleihbar: true, zustand_abwertung_prozent: 20 };
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
		await fireEvent.input(feldWert(screen), { target: { value: '' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		expect(apiClient.put).toHaveBeenCalledWith(
			'/api/buecher/exemplare/ex-7/status',
			expect.objectContaining({ zustand_abwertung_prozent: 0 })
		);
	});

	it('übernimmt den neuen Ersatzwert aus der Antwort des Servers', async () => {
		// Die Karte zeigt den Ersatzwert. Ohne diese Übernahme stünde dort nach dem
		// Speichern der ALTE Betrag — direkt neben dem Wertverlust, den der Mensch
		// gerade eingetragen hat.
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					status: 'success',
					ersatzwert: 19.92,
					ersatzwert_herleitung: '3. Verleihjahr → 60 % von 41,50 €, abzüglich 20 %'
				})
			})
		);
		const ex = {
			id: 'ex-5',
			ist_ausleihbar: true,
			zustand_notiz: '',
			zustand_abwertung_prozent: 0,
			ersatzwert: 24.9,
			ersatzwert_herleitung: 'alt'
		};
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });

		await fireEvent.input(feldWert(screen), { target: { value: '20' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		expect(ex.ersatzwert).toBe(19.92);
		expect(ex.ersatzwert_herleitung).toContain('abzüglich 20 %');
	});

	it('zeigt das Feld auch bei „Verfügbar" — der Abschlag überlebt den Status', () => {
		const ex = {
			id: 'ex-4',
			ist_ausleihbar: true,
			zustand_notiz: '',
			zustand_abwertung_prozent: 20
		};
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });

		// Die Notiz ist bei „Verfügbar" ausgeblendet, der Wertverlust nicht.
		expect(screen.queryByLabelText('Notiz zum Status')).toBeNull();
		expect(feldWert(screen).value).toBe('20');
	});
});

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiPost: vi.fn(),
	apiDelete: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({ bestaetigen: vi.fn() }));

import { apiPost, apiDelete, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
import BestellMailBlock from './BestellMailBlock.svelte';
import BestellStatusBlock from './BestellStatusBlock.svelte';
import BestellHistorieTabelle from './BestellHistorieTabelle.svelte';

const gescheitert = {
	id: 'b1',
	bestelldatum: '2026-10-07T08:00:00Z',
	lieferant_name: 'Buchhandlung Nord',
	lieferant_email: 'handel@example.org',
	kundennummer: 'K-1',
	mittel: 'land',
	anzahl_exemplare: 2,
	gesamtbetrag: 0,
	mit_bestaetigung: true,
	link_aktiv: true,
	mail_gescheitert_am: '2026-10-07T08:00:05Z',
	link_nicht_erhalten: true
};

// Scheitert die Mail an den Lieferanten, steht es an der Bestellung, und sie lässt sich von
// dort erneut senden.
describe('Bestellung: gescheiterter Versand der Bestellmail', () => {
	beforeEach(() => vi.clearAllMocks());

	it('nennt den gescheiterten Versand und sendet erneut, mit der Frist der Mail-Aufrufe', async () => {
		vi.mocked(apiPost).mockResolvedValue({ status: 'success', message: 'Bestellung gesendet.' });
		const neuLaden = vi.fn(async () => {});
		const screen = render(BestellMailBlock, {
			b: gescheitert,
			darfSenden: true,
			onAktualisieren: neuLaden
		});

		expect(screen.getByText('Die Bestellmail ist nicht rausgegangen')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut senden' }));

		await waitFor(() => expect(neuLaden).toHaveBeenCalledTimes(1));
		expect(apiPost).toHaveBeenCalledWith('/api/bestellungen/b1/mail', null, {
			timeoutMs: FRIST_MAILVERSAND_MS
		});
		expect(snackbars.addToast).toHaveBeenCalledWith('Bestellung gesendet.', 'success');
	});

	it('lädt die Bestellung auch nach einem gescheiterten Versuch neu', async () => {
		vi.mocked(apiPost).mockRejectedValue(new Error('Versand gescheitert'));
		const neuLaden = vi.fn(async () => {});
		const screen = render(BestellMailBlock, {
			b: gescheitert,
			darfSenden: true,
			onAktualisieren: neuLaden
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut senden' }));
		await waitFor(() => expect(neuLaden).toHaveBeenCalledTimes(1));
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('zeigt ohne das Recht zu bestellen den Hinweis ohne Knopf', () => {
		const screen = render(BestellMailBlock, {
			b: gescheitert,
			darfSenden: false,
			onAktualisieren: async () => {}
		});

		expect(screen.getByText('Die Bestellmail ist nicht rausgegangen')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Erneut senden' })).toBeNull();
	});

	// Hat der Händler die Bestellung auf anderem Weg erhalten, geht der Hinweis ohne Versand.
	describe('„Auf anderem Weg bestellt"', () => {
		const ohneSchritt = { ...gescheitert, mit_bestaetigung: false, link_aktiv: false };

		it('entfernt den Hinweis nach der Rückfrage, ohne zu senden', async () => {
			vi.mocked(bestaetigen).mockResolvedValue(true);
			vi.mocked(apiDelete).mockResolvedValue({ status: 'success', message: 'Hinweis entfernt.' });
			const neuLaden = vi.fn(async () => {});
			const screen = render(BestellMailBlock, {
				b: ohneSchritt,
				darfSenden: true,
				onAktualisieren: neuLaden
			});

			await fireEvent.click(screen.getByRole('button', { name: 'Auf anderem Weg bestellt' }));

			await waitFor(() => expect(neuLaden).toHaveBeenCalledTimes(1));
			expect(bestaetigen).toHaveBeenCalledWith(
				expect.objectContaining({
					titel: 'Auf anderem Weg bestellt?',
					aktion: 'Hinweis entfernen',
					gefaehrlich: true
				})
			);
			expect(apiDelete).toHaveBeenCalledWith('/api/bestellungen/b1/mail');
			expect(apiPost).not.toHaveBeenCalled();
			expect(snackbars.addToast).toHaveBeenCalledWith('Hinweis entfernt.', 'success');
		});

		it('tut nichts, wenn die Rückfrage abgelehnt wird', async () => {
			vi.mocked(bestaetigen).mockResolvedValue(false);
			const neuLaden = vi.fn(async () => {});
			const screen = render(BestellMailBlock, {
				b: ohneSchritt,
				darfSenden: true,
				onAktualisieren: neuLaden
			});

			await fireEvent.click(screen.getByRole('button', { name: 'Auf anderem Weg bestellt' }));
			await waitFor(() => expect(bestaetigen).toHaveBeenCalledTimes(1));

			expect(apiDelete).not.toHaveBeenCalled();
			expect(neuLaden).not.toHaveBeenCalled();
		});

		it('lädt die Bestellung auch nach einer Abweisung neu', async () => {
			vi.mocked(bestaetigen).mockResolvedValue(true);
			vi.mocked(apiDelete).mockRejectedValue(new Error('kein Hinweis offen'));
			const neuLaden = vi.fn(async () => {});
			const screen = render(BestellMailBlock, {
				b: ohneSchritt,
				darfSenden: true,
				onAktualisieren: neuLaden
			});

			await fireEvent.click(screen.getByRole('button', { name: 'Auf anderem Weg bestellt' }));
			await waitFor(() => expect(neuLaden).toHaveBeenCalledTimes(1));
			expect(snackbars.addToast).not.toHaveBeenCalled();
		});

		// Mit Bestätigungsschritt lehnt der Server ab; dort trägt man die Zusage nach.
		it('fehlt bei einer Bestellung mit Bestätigungsschritt und ohne das Recht zu bestellen', () => {
			const mitSchritt = render(BestellMailBlock, {
				b: gescheitert,
				darfSenden: true,
				onAktualisieren: async () => {}
			});
			expect(mitSchritt.queryByRole('button', { name: 'Auf anderem Weg bestellt' })).toBeNull();
			expect(mitSchritt.getByRole('button', { name: 'Erneut senden' })).toBeTruthy();
			mitSchritt.unmount();

			const ohneRecht = render(BestellMailBlock, {
				b: ohneSchritt,
				darfSenden: false,
				onAktualisieren: async () => {}
			});
			expect(ohneRecht.queryByRole('button', { name: 'Auf anderem Weg bestellt' })).toBeNull();
		});
	});

	// Der Link stand nur in der Mail, die nicht rausging: Auch wenn er noch gilt, hat ihn niemand.
	it('der Block der Bestätigung nennt den Link als nicht erhalten, nicht seinen Ablauf', () => {
		const screen = render(BestellStatusBlock, {
			b: gescheitert,
			darfAendern: true,
			onAktualisieren: async () => {}
		});

		expect(screen.queryByText(/Der Bestätigungs-Link gilt/)).toBeNull();
		expect(screen.getByText(/Der Händler hat den Bestätigungs-Link nicht erhalten/)).toBeTruthy();
	});

	// Nach dem Wareneingang fehlt der Hinweis zur Mail; den Link hat der Händler trotzdem nicht.
	it('nach der Lieferung auf anderem Weg nennt der Block den Link weiter als nicht erhalten', () => {
		const geliefert = { ...gescheitert, mail_gescheitert_am: undefined };
		const screen = render(BestellStatusBlock, {
			b: geliefert,
			darfAendern: true,
			onAktualisieren: async () => {}
		});

		expect(screen.queryByText(/Der Bestätigungs-Link gilt/)).toBeNull();
		expect(screen.getByText(/Der Händler hat den Bestätigungs-Link nicht erhalten/)).toBeTruthy();
	});

	// Ohne öffentliche Adresse geht die Mail hinaus, nur der Link fehlt darin.
	it.each([
		[false, 'Die Bestellmail ist nicht rausgegangen'],
		[true, 'Die Bestellmail ging ohne ihn hinaus']
	])('der Block sagt, warum der Link fehlt (Mail hinaus: %s)', (per_mail_hinaus, grund) => {
		const screen = render(BestellStatusBlock, {
			b: { ...gescheitert, mail_gescheitert_am: undefined, link_aktiv: false, per_mail_hinaus },
			darfAendern: true,
			onAktualisieren: async () => {}
		});

		expect(
			screen.getByText(`Der Händler hat den Bestätigungs-Link nicht erhalten: ${grund}`)
		).toBeTruthy();
	});

	it('die Zeile der Bestellhistorie nennt den gescheiterten Versand', () => {
		const geliefert = { ...gescheitert, id: 'b2', mail_gescheitert_am: undefined };
		const zeilen = [gescheitert, geliefert, { ...geliefert, id: 'b3', link_nicht_erhalten: false }];
		const screen = render(BestellHistorieTabelle, {
			bestellungen: zeilen,
			euro: String,
			datum: () => '07.10.2026',
			onOeffnen: () => {}
		});

		expect(screen.getAllByText('Mail nicht versendet')).toHaveLength(1);
		expect(screen.getAllByText('Noch nicht bestätigt')).toHaveLength(1);
		expect(screen.getAllByText('Wartet auf Händler')).toHaveLength(1);
	});

	// Die Zeile ist ein Knopf, und ein Knopf nennt nur seinen Namen: Mit einer eigenen Beschriftung
	// erführe der Bildschirmleser nicht, ob die Bestellung bestätigt ist.
	it('die Zeile der Bestellhistorie nennt den Stand auch im Namen des Knopfs', () => {
		const screen = render(BestellHistorieTabelle, {
			bestellungen: [
				{
					...gescheitert,
					lieferant_name: 'Musterbuch',
					mail_gescheitert_am: undefined,
					link_nicht_erhalten: false
				}
			],
			euro: String,
			datum: () => '07.10.2026',
			onOeffnen: () => {}
		});

		expect(
			screen.getByRole('button', {
				name: /^07\.10\.2026 Musterbuch .*Wartet auf Händler.*Bestellung öffnen$/
			})
		).toBeTruthy();
	});
});

// Über den Link hat der Händler selbst bestätigt; ein Nachtrag in der Bibliothek nennt keinen Link.
describe('BestellStatusBlock: die Quittung', () => {
	const bestaetigt = (/** @type {string} */ durch) =>
		render(BestellStatusBlock, {
			b: /** @type {any} */ ({
				id: 'b1',
				mit_bestaetigung: true,
				bestaetigt_am: '2026-10-12T10:00:00Z',
				bestaetigt_durch: durch
			}),
			darfAendern: true,
			onAktualisieren: async () => {}
		});

	// Die Quittung erscheint ohne Zutun, wenn der Händler bestätigt. Vorgelesen wird nur, was in eine
	// Region kommt, die schon dastand; der Kasten „Warten" gehört nicht hinein, sonst läse jede
	// Änderung an ihm auch seine Knöpfe vor.
	it('erscheint in einer Region, die vorher schon dasteht', async () => {
		const offen = /** @type {any} */ ({ id: 'b1', mit_bestaetigung: true, link_aktiv: true });
		const screen = render(BestellStatusBlock, {
			b: offen,
			darfAendern: true,
			onAktualisieren: async () => {}
		});
		const region = screen.getByRole('status');
		expect(region.textContent?.trim()).toBe('');
		expect(
			screen.getByText(/Sobald der Händler dort bestätigt, erscheint es hier von selbst/)
		).toBeTruthy();

		await screen.rerender({
			b: { ...offen, bestaetigt_am: '2026-10-12T10:00:00Z', bestaetigt_durch: 'lieferant' }
		});

		expect(screen.getByRole('status')).toBe(region);
		expect(region.textContent).toContain('Der Lieferant hat die Bestellung bestätigt');
		expect(screen.queryByText('Warten auf den Händler')).toBeNull();
	});

	// Der Mail-Block darüber sagt, dass die Mail nicht rausging; darunter kann niemand warten.
	it.each([
		[true, 'Noch nicht bestätigt'],
		[false, 'Warten auf den Händler']
	])('Link nicht erhalten: %s, Überschrift „%s“', (link_nicht_erhalten, ueberschrift) => {
		const screen = render(BestellStatusBlock, {
			b: /** @type {any} */ ({ ...gescheitert, link_nicht_erhalten }),
			darfAendern: true,
			onAktualisieren: async () => {}
		});
		expect(screen.getByText(ueberschrift)).toBeTruthy();
	});

	it('nennt den Link nur, wenn der Händler ihn benutzt hat', () => {
		expect(bestaetigt('lieferant').container.textContent).toContain('über den zugeschickten Link');
		expect(bestaetigt('bibliothek').container.textContent).not.toContain(
			'über den zugeschickten Link'
		);
	});
});

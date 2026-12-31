import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';
import AusleihQuittung from './AusleihQuittung.svelte';

// Die Quittung liest die Ausleihen so, wie die Leserakte sie vom Server bekommt
// (repository.LaufendeAusleihe: barcode_id, ausgeliehen_am, rueckgabe_frist). Mit anderen
// Feldnamen stand je Buch „-" und zweimal „Keine Angabe" auf dem Ausdruck.
describe('AusleihQuittung', () => {
	beforeEach(() => {
		const schule = { name: 'Testschule', strasse: 'Weg 1', plz: '12345', ort: 'Musterstadt' };
		vi.stubGlobal('fetch', async () => ({
			ok: true,
			headers: new Headers(),
			json: async () => schule
		}));
	});
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
	});

	// Die Angaben kommen nach dem Aufbau der Akte; der Kopf übernimmt sie, ohne dass jemand neu lädt.
	it('trägt den Kopf der Schule wie die Blätter vom Server', async () => {
		const { container } = render(AusleihQuittung, {
			leser: { vorname: 'Emil', nachname: 'Tischbein', entliehene_buecher: [] }
		});
		await vi.waitFor(() => {
			const text = container.textContent ?? '';
			expect(text).toContain('Testschule');
			expect(text).toContain('Weg 1 · 12345 Musterstadt');
			expect(text).toContain('Musterstadt, den ');
		});
	});

	// Das Datum oben steht wie die Daten darunter; ein unlesbares wird nicht zu „Invalid Date".
	it('schreibt das Datum oben zweistellig und ein unlesbares als „Keine Angabe"', () => {
		vi.useFakeTimers({ toFake: ['Date'] });
		vi.setSystemTime(new Date('2026-03-05T10:00:00'));
		const { container } = render(AusleihQuittung, {
			leser: {
				vorname: 'Emil',
				nachname: 'Tischbein',
				entliehene_buecher: [{ titel: 'Momo', barcode_id: 'B-2', ausgeliehen_am: 'kaputt' }]
			}
		});
		const text = container.textContent ?? '';
		expect(text).toContain('05.03.2026');
		expect(text).not.toContain('Invalid Date');
	});

	it('nennt je Ausleihe Nummer, Ausleihdatum und Frist', () => {
		const { container } = render(AusleihQuittung, {
			leser: {
				vorname: 'Emil',
				nachname: 'Tischbein',
				klasse: '05F',
				entliehene_buecher: [
					{
						titel: 'Emil und die Detektive',
						autor: 'Kästner',
						barcode_id: '2567890012363',
						ausgeliehen_am: '2026-09-04T08:00:00Z',
						rueckgabe_frist: '2026-09-24T12:00:00Z'
					}
				]
			}
		});
		const text = container.textContent ?? '';
		expect(text, 'die Nummer, die auf dem Buch steht').toContain('Kästner25678904.09.2026');
		expect(text).toContain('04.09.2026');
		expect(text).toContain('24.09.2026');
		expect(text).not.toContain('Keine Angabe');
	});

	// Eine Dauerleihe (Kollegium) hat keine Frist und wird nie überfällig, wie in der Leserakte.
	// Ihr Datum gehört deshalb nicht auf die Quittung.
	it('nennt eine Dauerleihe „ohne Frist“ und färbt nur die abgelaufene Frist', () => {
		/** @param {boolean} dauerleihe */
		const quittung = (dauerleihe) =>
			render(AusleihQuittung, {
				leser: {
					vorname: 'Kim',
					nachname: 'Kollegin',
					entliehene_buecher: [
						{
							titel: 'Handapparat',
							barcode_id: 'B-1',
							ausgeliehen_am: '2025-01-01T10:00:00Z',
							rueckgabe_frist: '2025-02-01T10:00:00Z',
							ist_dauerleihe: dauerleihe
						}
					]
				}
			}).container;

		const dauer = quittung(true);
		expect(dauer.textContent ?? '').toContain('ohne Frist');
		expect(dauer.textContent ?? '').not.toContain('01.02.2025');
		expect(dauer.querySelector('.text-error'), 'die Dauerleihe steht als überfällig da').toBeNull();

		const befristet = quittung(false);
		expect(befristet.textContent ?? '').toContain('01.02.2025 überfällig');
		expect(befristet.querySelector('.text-error')).not.toBeNull();
	});

	// Gemahnt wird ein gesuchtes Buch nicht; der Leser liest auf dem Blatt, dass es gesucht wird.
	it('nennt bei einem gesuchten Buch den Tag der Suche und färbt die Frist nicht', () => {
		const { container } = render(AusleihQuittung, {
			leser: {
				vorname: 'Ida',
				nachname: 'Birke',
				entliehene_buecher: [
					{
						titel: 'Andorra',
						barcode_id: 'B-1',
						ausgeliehen_am: '2025-01-01T10:00:00Z',
						rueckgabe_frist: '2025-02-01T10:00:00Z',
						gesucht_seit: '2025-03-10T10:00:00Z'
					}
				]
			}
		});
		expect(container.textContent ?? '').toContain('01.02.2025, gesucht seit 10.03.2025');
		expect(container.querySelector('.text-error')).toBeNull();
	});
});

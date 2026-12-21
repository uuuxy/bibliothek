import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import BestellBerichte from './BestellBerichte.svelte';
import { apiGet } from '../../apiFetch.js';

// Der bestellStore holt beides über apiGet (stores/bestellStore.svelte.js). Ein Mock, der nur
// apiFetch ersetzt, macht apiGet zu `undefined` — der Aufruf fliegt dann in den
// catch-Block des Stores, die Liste bleibt leer und der Test wäre rot, ohne dass an der
// Ansicht etwas falsch ist. Also die Türen mocken, die der Store wirklich benutzt.
vi.mock('../../apiFetch.js', () => ({
	apiGet: vi.fn(),
	apiPost: vi.fn(),
	apiPut: vi.fn(),
	apiDelete: vi.fn(),
	apiFetch: vi.fn()
}));

/**
 * Die Bestellberichte sind ein Reiter von „Berichte“ und hängen nicht im Bestellwesen: Die
 * Lieferantenliste und den Schalter „Preise im Bestellwesen" holen sie selbst. Täten sie es
 * nicht, bliebe die Lieferantenauswahl dauerhaft leer und der Schalter wirkungslos.
 *
 * Die Adresse des PDFs prüft bestellberichte.test.js an der reinen Funktion.
 *
 * Der Dateiname ist bewusst nicht „BestellBerichte.test.js": Auf einem
 * case-insensitiven Dateisystem ist das derselbe Name wie bestellberichte.test.js,
 * und die Datei würde beim Anlegen die andere überschreiben.
 */
/** @type {any} */
const getMock = apiGet;

beforeEach(() => {
	getMock.mockReset();
	getMock.mockImplementation(async (/** @type {string} */ url) => {
		if (url.startsWith('/api/lieferanten')) {
			return [{ id: 'l-1', name: 'E2E-Haendler', email: 'h@test.invalid' }];
		}
		if (url.startsWith('/api/bestellungen/konfiguration')) {
			return { preise_erfassen: false, bestelllink_ohne_adresse: false };
		}
		return null;
	});
});

describe('Bestellberichte außerhalb des Bestellwesens', () => {
	it('holt die Lieferanten selbst und bietet sie in der Abrechnung an', async () => {
		render(BestellBerichte);

		await waitFor(() =>
			expect(getMock.mock.calls.some((/** @type {any[]} */ c) => c[0] === '/api/lieferanten')).toBe(
				true
			)
		);

		// Die dritte Berichtsart ist die einzige mit Lieferantenauswahl.
		await fireEvent.click(await screen.findByRole('radio', { name: /Lieferanten/ }));
		const auswahl = await screen.findByLabelText('Lieferant');
		await waitFor(() => expect(auswahl.textContent).toContain('E2E-Haendler'));

		// Gegenprobe zum „leer ist auch grün": Ohne geladene Liste stünde hier der Satz
		// „Keine Lieferanten vorhanden." — dann wäre der Umzug halb erledigt.
		expect(screen.queryByText('Keine Lieferanten vorhanden')).toBeNull();
	});

	it('holt den Preis-Schalter selbst — ohne Preise heißt das Blatt Übersicht', async () => {
		render(BestellBerichte);

		// preise_erfassen: false steht im Mock oben. Ohne eigenes Laden bliebe die Vorgabe
		// `true` stehen und das Blatt hieße „Lieferantenabrechnung" — abgerechnet wird aber
		// nichts, es listet Mengen.
		expect(await screen.findByText('Lieferantenübersicht')).toBeTruthy();
		expect(screen.queryByText('Lieferantenabrechnung')).toBeNull();
	});
});

// Die gewählte Art trägt eine Linie links. Färbte sie alle vier Kanten, färbte sie auch die
// Trennlinie der Liste (divide-y): unter der gewählten Art blau, unter den übrigen unsichtbar
// (OFFEN 5.222).
describe('Bestellberichte: die Linie an der gewählten Art', () => {
	it('färbt nur die linke Kante', async () => {
		render(BestellBerichte);
		const zeilen = (await screen.findAllByRole('radio')).map((r) => r.closest('label'));
		const klassen = zeilen.map((z) => (z?.className ?? '').split(/\s+/));
		expect(klassen.flat()).not.toContain('border-primary');
		expect(klassen.flat()).not.toContain('border-transparent');
		expect(klassen.filter((k) => k.includes('border-l-primary'))).toHaveLength(1);
	});
});

describe('Bestellberichte: Zeitraum der Lieferantenabrechnung', () => {
	// Ein Fehler im Zeitraum steht am Feld wie bei jedem Feld des Hauses: Rahmen und Satz in
	// der Fehlerfarbe, und der Satz hängt am Feld, damit ein Vorleseprogramm ihn nennt.
	it('nennt „Von nach Bis" am Feld „Bis" und sperrt den Download', async () => {
		render(BestellBerichte);
		await fireEvent.click(await screen.findByRole('radio', { name: /Lieferanten/ }));
		await fireEvent.input(screen.getByLabelText('Von'), { target: { value: '2026-09-30' } });
		await fireEvent.input(screen.getByLabelText('Bis'), { target: { value: '2026-09-01' } });

		const bis = screen.getByLabelText('Bis');
		expect(bis.getAttribute('aria-invalid')).toBe('true');
		const hinweis = document.getElementById(bis.getAttribute('aria-describedby') ?? '');
		expect(hinweis?.textContent?.trim()).toBe('Das Von-Datum liegt nach dem Bis-Datum');

		// Gesperrt ein gesperrter Knopf statt eines Links: ui/Button mit href.
		expect(screen.getByRole('button', { name: /Als PDF/ })).toHaveProperty('disabled', true);
		expect(screen.queryByRole('link', { name: /Als PDF/ })).toBeNull();
	});

	// Ein leeres Feld ist kein Zeitraum: Der Bericht bleibt gesperrt, statt im neuen Reiter die
	// Ablehnung des Servers zu zeigen, und kein Feld nennt einen Fehler, den es nicht gibt.
	it.each(['Von', 'Bis'])(
		'sperrt den Download bei leerem Feld „%s“ ohne „Von nach Bis“',
		async (feld) => {
			render(BestellBerichte);
			await fireEvent.click(await screen.findByRole('radio', { name: /Lieferanten/ }));
			await screen.findByRole('link', { name: /Als PDF/ });

			await fireEvent.input(screen.getByLabelText(feld), { target: { value: '' } });

			expect(screen.queryByText('Das Von-Datum liegt nach dem Bis-Datum')).toBeNull();
			expect(screen.getByLabelText('Bis').getAttribute('aria-invalid')).not.toBe('true');
			expect(screen.getByRole('button', { name: /Als PDF/ })).toHaveProperty('disabled', true);
		}
	);
});

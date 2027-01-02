import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(async () => ({ ok: true, status: 200, json: async () => [] })),
	apiClient: { patch: vi.fn(async () => ({ ok: true, status: 200, json: async () => ({}) })) }
}));

import { apiClient } from '../../apiFetch.js';
import LeserBearbeiten from './LeserBearbeiten.svelte';
import { tippe } from '../../utils/scanTippen.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

// „Änderungen gespeichert." erschien nie: Die Maske zeigte ihre Meldungen in einer eigenen
// Snackbar und schließt mit dem Speichern (Leserakte, `nachBearbeiten`), die Meldung mit ihr.
const MIA = {
	id: 'leser-1',
	art: 'schueler',
	vorname: 'Mia',
	nachname: 'Muster',
	klasse: '07B',
	barcode_id: 'S-1'
};

afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	bestaetigungStore.antworten(null);
	vi.clearAllMocks();
});

describe('Stammdaten bearbeiten: die Meldung nach dem Speichern', () => {
	it('steht in der gemeinsamen Anzeige, auch wenn die Maske danach schließt', async () => {
		// Wie die Leserakte: Nach dem Speichern baut sie die Maske ab.
		const abbau = { maske: () => {} };
		const onSave = vi.fn(() => abbau.maske());
		const screen = render(LeserBearbeiten, { leser: MIA, onClose: () => {}, onSave });
		abbau.maske = () => screen.unmount();

		await fireEvent.input(screen.getByLabelText(/^Vorname/), { target: { value: 'Mila' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await vi.waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));

		expect(apiClient.patch).toHaveBeenCalledWith('/api/schueler/leser-1', { vorname: 'Mila' });
		expect(snackbars.toasts.map((t) => [t.message, t.type])).toEqual([
			['Änderungen gespeichert', 'success']
		]);
	});
});

// Eine neue Karte: Klick ins Feld, Scan, Speichern. Der Scanner tippt an die Stelle des Cursors, und
// gespeichert waren alte und neue Nummer als eine, mit der keine der beiden Karten ging.
describe('Stammdaten bearbeiten: Scan', () => {
	it('eine neue Karte ersetzt die Ausweisnummer, der Name bleibt, die Bemerkung nimmt die Nummer auf', async () => {
		const leser = { ...MIA, bemerkung: 'Laptop ' };
		const screen = render(LeserBearbeiten, { leser, onClose: () => {}, onSave: () => {} });
		const nummer = /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Ausweisnummer/));
		const vorname = /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Vorname/));

		tippe(nummer, 'A-100002');
		tippe(vorname, 'A-100003');
		expect([nummer.value, vorname.value]).toEqual(['A-100002', 'Mia']);
		tippe(screen.getByLabelText('Bemerkung'), 'G-0042');

		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		expect(apiClient.patch).toHaveBeenCalledWith('/api/schueler/leser-1', {
			barcode_id: 'A-100002',
			bemerkung: 'Laptop G-0042'
		});
	});

	// Nach einem Klick auf „Speichern“ oder mit der Tab-Taste steht der Fokus auf dem Knopf.
	it.each(['Speichern', 'Zurück'])('auf „%s“ drückt ein Scan den Knopf nicht', (name) => {
		const screen = render(LeserBearbeiten, { leser: MIA, onClose: () => {}, onSave: () => {} });
		const enter = tippe(screen.getByRole('button', { name }), 'A-100002');
		expect(enter.defaultPrevented).toBe(true);
		expect(snackbars.toasts.map((t) => t.message)).toEqual([
			'Der Scan zählt nicht: Erst in das Feld „Ausweisnummer“ klicken, dann scannen'
		]);
	});
});

// „Zurück" schloss die Maske samt allem Getippten, ebenso ein Wechsel der Seite (docs/OFFEN.md
// 5.80). Wie an der Buchmaske fragt sie jetzt vorher, und nur, wenn etwas ungespeichert ist.
describe('Stammdaten bearbeiten: Ungespeichertes geht nur nach Rückfrage verloren', () => {
	const antworteteMaske = () => new Promise((fertig) => setTimeout(fertig, 0));

	it('„Zurück" ohne Eingabe schließt ohne Frage', async () => {
		const onClose = vi.fn();
		const screen = render(LeserBearbeiten, { leser: MIA, onClose, onSave: () => {} });

		await fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));

		expect(bestaetigungStore.anfrage).toBeNull();
		expect(onClose).toHaveBeenCalledTimes(1);
	});

	it('„Zurück" mit Eingabe fragt; „Bleiben" lässt sie stehen, „Verwerfen" schließt', async () => {
		const onClose = vi.fn();
		const screen = render(LeserBearbeiten, { leser: MIA, onClose, onSave: () => {} });
		const vorname = /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Vorname/));
		await fireEvent.input(vorname, { target: { value: 'Mila' } });

		await fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
		expect(bestaetigungStore.anfrage).toMatchObject({
			titel: 'Ungespeicherte Änderungen',
			aktion: 'Verwerfen',
			abbruch: 'Bleiben'
		});
		bestaetigungStore.antworten(false);
		await antworteteMaske();
		expect(onClose).not.toHaveBeenCalled();
		expect(vorname.value).toBe('Mila');

		await fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
		bestaetigungStore.antworten(true);
		await vi.waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
		expect(apiClient.patch).not.toHaveBeenCalled();
	});

	it('hält mit Eingabe den Wechsel der Seite an und gibt den Wächter beim Abbau frei', async () => {
		const screen = render(LeserBearbeiten, { leser: MIA, onClose: () => {}, onSave: () => {} });
		expect(uiStore.verlassenSperre?.(), 'ohne Eingabe').toBe(false);

		await fireEvent.input(screen.getByLabelText(/^Vorname/), { target: { value: 'Mila' } });
		expect(uiStore.verlassenSperre?.()).toBe(true);

		screen.unmount();
		expect(uiStore.verlassenSperre).toBeNull();
	});
});

// M3 (Text fields, Required text indicator): Das Sternchen steht ohne Leerzeichen an der
// Beschriftung und ist für den Screenreader ausgeblendet; er hört „erforderlich“ aus
// aria-required. Ein Sternchen im Text der Beschriftung läse er mit.
describe('Stammdaten bearbeiten: Pflichtfelder nur beim Schüler, wie in ui/Feld', () => {
	it('markiert Geburtsdatum, Klasse, Abgangsjahr und Ausweisnummer eines Schülers, einer Lehrkraft nicht', () => {
		const schueler = render(LeserBearbeiten, { leser: MIA, onClose: () => {}, onSave: () => {} });
		for (const name of [/^Geburtsdatum/, /^Abgangsjahr/, /^Ausweisnummer/])
			expect(schueler.getByLabelText(name).getAttribute('aria-required'), String(name)).toBe(
				'true'
			);
		expect(schueler.getByRole('combobox', { name: /^Klasse/ }).getAttribute('aria-required')).toBe(
			'true'
		);
		for (const label of schueler.container.querySelectorAll('label'))
			expect(label.textContent, 'Sternchen mit Leerzeichen im Text').not.toMatch(/\s\*/);
		schueler.unmount();

		const lehrkraft = render(LeserBearbeiten, {
			leser: { ...MIA, art: 'lehrkraft', klasse: '' },
			onClose: () => {},
			onSave: () => {}
		});
		for (const name of [/^Geburtsdatum/, /^Abgangsjahr/])
			expect(lehrkraft.getByLabelText(name).getAttribute('aria-required')).toBeNull();
		// Pflicht ist die Schul-E-Mail nur beim Anlegen; in der Akte lässt sie sich nachtragen.
		expect(lehrkraft.getByLabelText('Schul-E-Mail').getAttribute('aria-required')).toBeNull();
		for (const label of lehrkraft.container.querySelectorAll('label'))
			expect(label.textContent, 'Sternchen mit Leerzeichen im Text').not.toMatch(/\s\*/);
	});
});

// Die LDAP-Kennung ist in der Akte Anzeige wie die Schul-E-Mail mit Konto: geändert wird sie in der
// Benutzerverwaltung (ARCHITEKTUR A30), und das Speichern der Akte schickt sie nie mit.
describe('Stammdaten bearbeiten: die LDAP-Kennung', () => {
	it('steht lesbar da und geht beim Speichern nicht mit', async () => {
		const lehrkraft = {
			id: 'leser-2',
			art: 'lehrkraft',
			vorname: 'Katrin',
			nachname: 'Wendland',
			barcode_id: 'A-00042',
			email: 'katrin.wendland@schule.invalid',
			ldap_kennung: 'WeK'
		};
		const onSave = vi.fn();
		const screen = render(LeserBearbeiten, { leser: lehrkraft, onClose: () => {}, onSave });
		const kennung = /** @type {HTMLInputElement} */ (screen.getByLabelText('LDAP-Kennung'));
		expect(kennung.value).toBe('WeK');
		expect(kennung.readOnly).toBe(true);
		expect(
			document.getElementById(String(kennung.getAttribute('aria-describedby')))?.textContent
		).toBe('Wird in der Benutzerverwaltung eingetragen und geändert');

		await fireEvent.input(screen.getByLabelText(/^Vorname/), { target: { value: 'Katja' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await vi.waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
		expect(apiClient.patch).toHaveBeenCalledWith('/api/schueler/leser-2', { vorname: 'Katja' });
	});
});

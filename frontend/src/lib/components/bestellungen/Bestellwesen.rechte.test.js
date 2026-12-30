import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn(),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({}) }))
}));

import { apiFetch, apiGet, apiPost } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { warenkorb } from '../../stores/warenkorb.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import {
	druckWarteschlange,
	leereDruckwarteschlange
} from '../../stores/druckWarteschlange.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { beginneBestellungenVorn } from '../../../inventur/lib/store.svelte.js';
import Bestellwesen from './Bestellwesen.svelte';

const FEHLT = {
	id: 't1',
	titel: 'Physik 8',
	isbn: '9783120000033',
	gesamt_bestand: 1,
	bedarf: 2,
	fehlen: 1
};
const LIEFERUNG = {
	id: 'b1',
	supplierName: 'Händler',
	date: '30.09.2026',
	mit_bestaetigung: true,
	items: [
		{ titel_id: 't1', titel: 'Titel A', isbn: '', cover_url: '', menge: 1, exemplar_ids: ['e1'] }
	]
};

/** @param {string[]} permissions */
function seiteMit(permissions) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
	return render(Bestellwesen);
}

const vorher = authStore.currentUser;
beforeEach(() => {
	vi.mocked(apiGet).mockImplementation(async (url) => {
		if (url === '/api/bestellungen')
			return {
				zeilen: [FEHLT],
				kinder: 600,
				kinder_mit_schulbuch: 540,
				ausgeschaltet: false
			};
		return url === '/api/bestellungen/zulauf' ? [LIEFERUNG] : [];
	});
	warenkorb.verwirf();
	beginneBestellungenVorn();
	for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
});
afterEach(() => {
	authStore.currentUser = vorher;
});

// Die Seite geht mit view_orders auf. Titel anlegen, Signatur, Lernmittel und Bestellen verlangen am
// Server create_orders: Ohne das Recht standen Suche, Warenkorb und „hinzufügen“ da, und der Klick
// endete mit einer Ablehnung.
describe('Bestellwesen: wer nur ansehen darf, sieht den Bestellbedarf', () => {
	it('mit create_orders stehen Suche, Zusammenfassung und „hinzufügen“ da', async () => {
		seiteMit(['view_orders', 'create_orders']);

		expect(await screen.findByRole('button', { name: '1 hinzufügen: Physik 8' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Weitere Aktionen zu Physik 8' })).toBeTruthy();
		expect(screen.getByLabelText('Titel suchen & hinzufügen')).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Zusammenfassung' })).toBeTruthy();
		expect(apiGet).toHaveBeenCalledWith('/api/warenkorb');
	});

	it('ohne create_orders steht der Bestellbedarf allein da, ohne Knöpfe zum Bestellen', async () => {
		seiteMit(['view_orders']);

		expect(await screen.findByText('Physik 8')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Bestellliste als PDF' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: /hinzufügen/ })).toBeNull();
		expect(screen.queryByRole('button', { name: /Weitere Aktionen/ })).toBeNull();
		expect(screen.queryByLabelText('Titel suchen & hinzufügen')).toBeNull();
		expect(screen.queryByRole('heading', { name: 'Zusammenfassung' })).toBeNull();
		expect(screen.queryByText('Warenkorb')).toBeNull();
		// Den Warenkorb führt der Server nur für create_orders; gefragt wird er gar nicht erst.
		expect(apiGet).not.toHaveBeenCalledWith('/api/warenkorb');
	});
});

// Jeder Reiter hängt am Recht seiner Routen (bestellwesenReiter.js): „Vormerkungen verwalten“,
// „Klassensätze bereitstellen“ und „Meldungen erledigen“ öffnen die Seite je mit ihrer Liste und fragen
// keine Tür der Bestellungen, die mit 403 antwortete; „Bestellungen anzeigen“ allein zeigt sie nicht.
describe('Bestellwesen: die Reiter folgen den Rechten', () => {
	it.each([
		[['manage_vormerkungen'], ['Reservierungen']],
		[['handle_requests'], ['Reservierungen']],
		[['handle_reports'], ['Meldungen']],
		[['view_orders'], ['Bestellungen', 'Wareneingang', 'Bestellhistorie']]
	])('mit %j', async (permissions, erwartet) => {
		// Die Listen der Klassensätze und Meldungen kommen über apiFetch als Liste.
		const sonst = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(
			async () => /** @type {any} */ ({ ok: true, json: async () => [] })
		);
		try {
			vi.mocked(apiGet).mockClear();
			seiteMit(permissions);
			const reiter = await screen.findAllByRole('tab');
			expect(reiter).toHaveLength(erwartet.length);
			for (const name of erwartet)
				expect(screen.getByRole('tab', { name: new RegExp(`^${name}`) })).toBeTruthy();
			expect(reiter[0].getAttribute('aria-selected')).toBe('true');
			expect(vi.mocked(apiGet).mock.calls.length > 0).toBe(permissions.includes('view_orders'));
		} finally {
			vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (sonst));
		}
	});

	// Die Listen stehen auf einem Reiter; ohne ihr Recht antwortete die Tür mit 403.
	it.each([
		[
			['manage_vormerkungen'],
			['Für Schüler zurücklegen', 'Zurück ins Regal'],
			['/api/vormerkungen/zuruecklegen', '/api/vormerkungen/nicht-abgeholt']
		],
		[['handle_requests'], ['Klassensätze'], ['/api/reservierungen/klassensatz']],
		[
			['manage_vormerkungen', 'handle_requests'],
			['Für Schüler zurücklegen', 'Zurück ins Regal', 'Klassensätze'],
			[
				'/api/vormerkungen/zuruecklegen',
				'/api/vormerkungen/nicht-abgeholt',
				'/api/reservierungen/klassensatz'
			]
		]
	])('„Reservierungen“ zeigt mit %j: %j', async (permissions, abschnitte, adressen) => {
		const sonst = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(
			async (adresse) =>
				/** @type {any} */ ({
					ok: true,
					json: async () =>
						String(adresse).endsWith('nicht-abgeholt')
							? [{ id: 'e1', barcode_id: 'B-1', titel: 'Momo' }]
							: []
				})
		);
		try {
			vi.mocked(apiFetch).mockClear();
			seiteMit(permissions);
			await screen.findByRole('tab', { name: /^Reservierungen/ });
			await waitFor(() =>
				expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual(
					abschnitte
				)
			);
			expect(vi.mocked(apiFetch).mock.calls.map(([adresse]) => adresse)).toEqual(adressen);
		} finally {
			vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (sonst));
		}
	});
});

// „Etiketten drucken“ öffnet im Druck-Center den Reiter „Buch-Etiketten“. Ohne dessen Rechte sprang
// der Klick auf einen anderen Reiter oder zur Theke. Die Zahl am Druck-Center fragt nur, wer
// edit_copies hat: Die Tür verlangt es, ohne das Recht kam bei jedem Einbuchen eine Ablehnung.
describe('Bestellwesen: die Meldung nach dem Einbuchen', () => {
	it.each([
		['mit dem Recht auf die Etiketten', ['view_books', 'edit_copies'], 'Etiketten drucken'],
		['ohne das Recht auf die Etiketten', ['view_books', 'edit_books'], undefined]
	])('%s', async (_name, zusatz, aktion) => {
		vi.mocked(apiPost).mockResolvedValue({
			received_items: [{ barcode_id: 'B-2' }],
			// Der Server zählt die früher eingebuchten derselben Bestellung mit.
			etiketten_offen: [{ barcode_id: 'B-1' }, { barcode_id: 'B-2' }]
		});
		seiteMit(['view_orders', 'receive_deliveries', ...zusatz]);
		await fireEvent.click(await screen.findByRole('tab', { name: /^Wareneingang/ }));
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Titel A auswählen' }));
		vi.mocked(apiFetch).mockClear();

		await fireEvent.click(screen.getByRole('button', { name: 'Einbuchen' }));

		await vi.waitFor(() => expect(snackbars.toasts).toHaveLength(1));
		expect(snackbars.toasts[0].message).toBe('Eingebucht. 2 Exemplare brauchen noch ein Etikett.');
		expect(snackbars.toasts[0].aktion?.label).toBe(aktion);
		snackbars.toasts[0].aktion?.onClick();
		expect(druckWarteschlange.copies).toEqual(
			aktion ? [{ barcode_id: 'B-1' }, { barcode_id: 'B-2' }] : null
		);
		leereDruckwarteschlange();
		const gezaehlt = JSON.stringify(vi.mocked(apiFetch).mock.calls).includes('etiketten-offen');
		expect(gezaehlt).toBe(zusatz.includes('edit_copies'));
	});
});

// Die Warnung zur fehlenden öffentlichen Adresse gehört zum Bestellen; die Konfiguration lädt nur,
// wer view_orders hat. Nach einem Kontowechsel ohne Neuladen stand sonst die Warnung des vorigen.
describe('Bestellwesen: die Warnung zur öffentlichen Adresse', () => {
	const WARNUNG = 'Bestellungen gehen ohne Bestätigungs-Link raus';
	afterEach(() => {
		bestellStore.bestelllinkOhneAdresse = false;
	});

	it('steht ohne view_orders nicht, auch wenn die vorige Anmeldung sie trug', async () => {
		// Die Reiter dieses Kontos laden Listen über apiFetch.
		const sonst = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(
			async () => /** @type {any} */ ({ ok: true, json: async () => [] })
		);
		try {
			bestellStore.bestelllinkOhneAdresse = true;
			seiteMit(['handle_requests']);
			await screen.findByRole('tab', { name: /^Reservierungen/ });
			expect(screen.queryByText(WARNUNG)).toBeNull();
		} finally {
			vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (sonst));
		}
	});

	it('steht mit view_orders, wenn die Adresse fehlt', async () => {
		// Nur die Konfiguration weicht ab: bestellStore hält, was er lädt, 60 Sekunden für frisch,
		// und ein leerer Bestellbedarf stünde sonst auch in den Tests, die die CI danach mischt.
		const sonst = /** @type {(url: string) => Promise<any>} */ (
			vi.mocked(apiGet).getMockImplementation()
		);
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bestellungen/konfiguration' ? { bestelllink_ohne_adresse: true } : sonst(url)
		);
		seiteMit(['view_orders']);
		expect(await screen.findByText(WARNUNG)).toBeTruthy();
	});
});

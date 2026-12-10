import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';
import { tick } from 'svelte';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import MahnwesenAktionen from './MahnwesenAktionen.svelte';
import { apiFetch } from '../../apiFetch.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

// Nur apiFetch ersetzen, den Rest des Moduls behalten: authStore importiert daraus auch
// registriereSitzungAbgelaufenHandler — ein Mock ohne diesen Export lässt schon das Laden
// des Stores scheitern, und der Test wäre rot aus dem falschen Grund.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

/**
 * „Alle anmahnen" schickt an POST /api/mail/send-bulk-overdue, und diese Route verlangt
 * send_dunning (internal/api/routen_leser.go). Die Seite selbst hängt an view_students — wer
 * sie sehen darf, darf also nicht zwangsläufig mahnen.
 *
 * Bis zum 18.09.2026 stand der Knopf trotzdem für jeden da: Er erschien allein, sobald
 * überfällige Schüler geladen waren. Wer ihn ohne das Recht drückte, bekam nach dem
 * Versanddialog samt Klassenauswahl einen 403 — nachgestellt am 18.09.2026 an der echten
 * Route mit der echten Middleware. Ab Werk trifft es niemanden (alle Rollen mit
 * view_students haben auch send_dunning); die Berechtigungsseite erlaubt die Kombination
 * aber, und „mahnen ja, bestellen nein" ist eine, die eine Schule plausibel will.
 *
 * Dieselbe Lücke wie beim Abgänger-Mail-Knopf (AbgaengerKopfzeile.test.js, 12.09.2026),
 * dieselbe Regel: Sichtbarkeit einer Aktion = hatRecht(user, '<Recht der Route>').
 *
 * „Mahnbriefe drucken" hängt am selben Recht: Der Druck zählt die Mahnung
 * (POST /api/admin/mahnungen/bulk-print, internal/api/routen_system.go).
 */
const PROPS = { onMahnlauf: () => {}, onBescheid: () => {} };

beforeEach(async () => {
	// Der Knopf setzt geladene Überfällige voraus — ohne sie wäre „kein Knopf" auch ohne
	// Rechteprüfung wahr, und der Test misst nichts. Je Test: Der Mahnlauf lädt die Liste neu.
	/** @type {any} */ (apiFetch).mockResolvedValue({
		ok: true,
		json: async () => ({
			klassen: [
				{
					klasse: '5a',
					schueler: [
						{
							schueler_id: 's1',
							name: 'Test Schüler',
							klasse: '5a',
							medien: [{ titel: 'Testbuch', faellig_am: '24.09.2026', tage_ueberfaellig: 11 }]
						}
					]
				}
			]
		})
	});
	await mahnwesenStore.lade();
	if (mahnwesenStore.klassen.length === 0) throw new Error('Testdaten nicht geladen');
});

describe('MahnwesenAktionen', () => {
	it('zeigt „Alle anmahnen" nur mit dem Recht der Route (darfMahnen)', () => {
		const mit = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: true });
		expect(mit.queryByRole('button', { name: /Alle anmahnen/ })).toBeTruthy();
		mit.unmount();

		const ohne = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: false });
		expect(ohne.queryByRole('button', { name: /Alle anmahnen/ })).toBeNull();
		// Die Seite bleibt bedienbar: „Aktualisieren" und „Liste drucken" hängen an view_students,
		// also am Recht, mit dem sie überhaupt offen ist. Die Liste zählt keine Mahnung.
		expect(ohne.queryByRole('button', { name: 'Aktualisieren' })).toBeTruthy();
		expect(ohne.queryByRole('button', { name: 'Liste drucken' })).toBeTruthy();
	});

	it('zeigt „Mahnbriefe drucken" nur mit dem Recht der Route (darfMahnen)', () => {
		// Der Knopf gehört zur Auswahl: Ohne ein markiertes Kind wäre „kein Knopf" auch ohne
		// Rechteprüfung wahr.
		mahnwesenStore.waehleAlle();
		try {
			expect(mahnwesenStore.gewaehlteKennungen.size).toBe(1);
			const mit = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: true });
			expect(mit.queryByRole('button', { name: 'Mahnbriefe drucken' })).toBeTruthy();
			mit.unmount();

			const ohne = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: false });
			expect(ohne.queryByRole('button', { name: 'Mahnbriefe drucken' })).toBeNull();
			// Die Auswahl selbst bleibt bedienbar.
			expect(ohne.queryByText('1 ausgewählt')).toBeTruthy();
			expect(ohne.queryByRole('button', { name: 'Auswahl aufheben' })).toBeTruthy();
		} finally {
			mahnwesenStore.waehleKeine();
		}
	});

	// Der Reiter „Schadensersatz“ zeigt die Forderungen. „Liste drucken“ und „Alle anmahnen“
	// wirken auf die Mahnliste; dort stünde das eine immer gesperrt und das andere mahnte die
	// Bücher der anderen Reiter an.
	it('zeigt im Reiter „Schadensersatz“ nur „Aktualisieren“', () => {
		mahnwesenStore.stufenFilter = 'Schadensersatz';
		try {
			const r = render(MahnwesenAktionen, { ...PROPS, darfBescheid: true, darfMahnen: true });
			expect(r.queryByRole('button', { name: 'Aktualisieren' })).toBeTruthy();
			expect(r.queryByRole('button', { name: 'Liste drucken' })).toBeNull();
			expect(r.queryByRole('button', { name: /Alle anmahnen/ })).toBeNull();
		} finally {
			mahnwesenStore.stufenFilter = 'Alle';
		}
	});

	// Der Bescheid ist ein Einzelfall: Jede Referenznummer wird unwiderruflich verbraucht. Der
	// Knopf erscheint bei genau einer Markierung und trägt deren Kennung.
	it('zeigt den Bescheid nur bei genau einer Markierung, für genau diese', async () => {
		const onBescheid = vi.fn();
		mahnwesenStore.gewaehlteKennungen.add('s1');
		try {
			const r = render(MahnwesenAktionen, {
				...PROPS,
				onBescheid,
				darfBescheid: true,
				darfMahnen: false
			});
			// Umrandet: In der Werkzeugzeile trägt nur „Mahnbriefe drucken“ Gewicht (docs/sweeps.md,
			// Toolbars).
			expect(r.getByRole('button', { name: 'Bescheid erstellen' }).className).toContain(
				'border-outline-variant'
			);
			await fireEvent.click(r.getByRole('button', { name: 'Bescheid erstellen' }));
			expect(onBescheid).toHaveBeenCalledWith('s1');

			mahnwesenStore.gewaehlteKennungen.add('s2');
			await tick();
			expect(r.queryByRole('button', { name: 'Bescheid erstellen' })).toBeNull();
		} finally {
			mahnwesenStore.waehleKeine();
		}
	});

	it('druckt mit „Liste drucken" die Liste, wie sie gerade dasteht', async () => {
		const fenster = {
			document: { open: vi.fn(), write: vi.fn(), close: vi.fn() },
			focus: vi.fn(),
			print: vi.fn()
		};
		const oeffnen = vi.spyOn(window, 'open').mockReturnValue(/** @type {any} */ (fenster));
		try {
			const zeile = render(MahnwesenAktionen, {
				...PROPS,
				darfBescheid: false,
				darfMahnen: false
			});
			await fireEvent.click(zeile.getByRole('button', { name: 'Liste drucken' }));

			const html = fenster.document.write.mock.calls[0][0];
			expect(html).toContain('<h1>Mahnliste</h1>');
			expect(html).toContain(
				'<td class="schmal">5a</td><td>Test Schüler</td><td>Testbuch</td><td class="schmal">24.09.2026</td>'
			);
			expect(fenster.print).toHaveBeenCalledTimes(1);
			zeile.unmount();

			// Nichts in der Liste, nichts zu drucken: Die Suche trifft kein Kind.
			mahnwesenStore.suche = 'gibt es nicht';
			const leer = render(MahnwesenAktionen, {
				...PROPS,
				darfBescheid: false,
				darfMahnen: false
			});
			expect(leer.getByRole('button', { name: 'Liste drucken' })).toHaveProperty('disabled', true);
		} finally {
			mahnwesenStore.suche = '';
			oeffnen.mockRestore();
		}
	});

	it('sagt es nur, wenn der Browser das Druckfenster sperrt', async () => {
		const meldung = vi.spyOn(snackbars, 'addToast');
		const oeffnen = vi.spyOn(window, 'open');
		try {
			const zeile = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: false });
			const knopf = zeile.getByRole('button', { name: 'Liste drucken' });

			oeffnen.mockReturnValue(
				/** @type {any} */ ({
					document: { open: vi.fn(), write: vi.fn(), close: vi.fn() },
					focus: vi.fn(),
					print: vi.fn()
				})
			);
			await fireEvent.click(knopf);
			expect(meldung).not.toHaveBeenCalled();

			oeffnen.mockReturnValue(null);
			await fireEvent.click(knopf);
			expect(meldung).toHaveBeenCalledWith(expect.any(String), 'warning');
		} finally {
			oeffnen.mockRestore();
			meldung.mockRestore();
		}
	});

	// Ein Mahnlauf dauert je Klasse eine Mail lang; ein zweiter Start verschickte jede Mahnliste
	// noch einmal (stores/sammelversand.svelte.js). M3, Progress indicators: „A circular
	// indicator can be placed in a button to show that the button's action is currently in
	// progress."
	it('sperrt „Alle anmahnen" und zeigt den Lauf, solange ein Mahnlauf läuft', async () => {
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		/** @type {any} */ (apiFetch).mockImplementationOnce(
			() => new Promise((fertig) => (antworte = fertig))
		);
		const lauf = mahnwesenStore.mahnlauf.sende({ klassen: ['5a'] });
		const zeile = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: true });
		const knopf = zeile.getByRole('button', { name: /Alle anmahnen/ });
		expect(knopf).toHaveProperty('disabled', true);
		expect(knopf.querySelector('[role="progressbar"]')).not.toBeNull();

		antworte({ ok: true, json: async () => ({ sent_count: 1 }) });
		await lauf;
		await tick();
		expect(knopf).toHaveProperty('disabled', false);
		expect(knopf.querySelector('[role="progressbar"]')).toBeNull();
	});

	it('bindet beide Knöpfe in Mahnwesen.svelte an send_dunning — das Recht der Routen', () => {
		// Quelltext-Prüfung, weil die Seite selbst (Live-Ereignisse, Laden beim Mount) hier
		// nicht gerendert wird. Die Knöpfe hängen an einem Prop; ohne diese Prüfung könnte die
		// Seite sie an ein beliebiges Recht binden, und die Tests oben blieben grün.
		let verzeichnis = process.cwd();
		while (!existsSync(resolve(verzeichnis, 'src/lib/components/mahnwesen/Mahnwesen.svelte'))) {
			const eltern = dirname(verzeichnis);
			if (eltern === verzeichnis) throw new Error('Mahnwesen.svelte nicht gefunden');
			verzeichnis = eltern;
		}
		const seite = readFileSync(
			resolve(verzeichnis, 'src/lib/components/mahnwesen/Mahnwesen.svelte'),
			'utf8'
		);
		// Bekannte Zeile als Nicht-leer-Garantie: Sie steht seit dem Bescheid-Knopf dort.
		expect(seite).toContain("hatRecht(authStore.currentUser, 'manage_claims')");
		expect(seite).toContain(
			"const darfMahnen = $derived(hatRecht(authStore.currentUser, 'send_dunning'))"
		);
		expect(seite).toContain('{darfMahnen}');
		// Der Versand-Dialog bietet nur Klassen an, nicht die Gruppe der Ehemaligen.
		expect(seite).toContain('klassen={mahnwesenStore.versandKlassen}');
	});

	it('bietet „Alle anmahnen" nicht an, wenn nur Ehemalige überfällig sind', async () => {
		// Die Gruppe der Ehemaligen geht an keine Klassenleitung; der Mahnlauf hätte niemanden.
		/** @type {any} */ (apiFetch).mockResolvedValue({
			ok: true,
			json: async () => ({
				klassen: [
					{
						klasse: 'Ehemalige',
						ehemalige: true,
						schueler: [{ schueler_id: 's9', name: 'Erik Test', klasse: 'Ehemalige', medien: [] }]
					}
				]
			})
		});
		await mahnwesenStore.lade();
		expect(mahnwesenStore.klassen).toHaveLength(1);
		expect(mahnwesenStore.versandKlassen).toEqual([]);

		const zeile = render(MahnwesenAktionen, { ...PROPS, darfBescheid: false, darfMahnen: true });
		expect(zeile.queryByRole('button', { name: /Alle anmahnen/ })).toBeNull();
		expect(zeile.queryByRole('button', { name: 'Aktualisieren' })).toBeTruthy();
	});
});

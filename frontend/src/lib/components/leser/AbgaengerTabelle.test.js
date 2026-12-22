import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import AbgaengerTabelle from './AbgaengerTabelle.svelte';
import { authStore } from '../../stores/authStore.svelte.js';

// Drei Zustände, ein Bildschirmbereich. Der E2E-Test kann nur den Zustand sehen, den der
// Kalender gerade hergibt (Saison Mai bis Juli) — hier stehen alle drei nebeneinander,
// damit die Verdrahtung des Fensters nicht acht Monate im Jahr ungeprüft bleibt.
const saison = { offen: true, von: '01.05.', bis: '31.07.' };
const winter = { offen: false, von: '01.05.', bis: '31.07.' };
const zeile = {
	id: 's1',
	vorname: 'Anna',
	nachname: 'Test',
	klasse: '09H1',
	offene_buecher: 2,
	ueberfaellig: 1,
	ist_gesperrt: false
};

describe('AbgaengerTabelle', () => {
	beforeEach(() => (authStore.currentUser = /** @type {any} */ ({ rolle: 'admin' })));
	afterEach(() => (authStore.currentUser = null));

	// Die Liste geht mit view_graduates auf, die Akte mit view_students. Ohne das Recht sprang der
	// Klick auf die Zeile zurück auf die Startseite.
	it.each([
		[['view_graduates'], false],
		[['view_graduates', 'view_students'], true]
	])('mit %j öffnet die Zeile die Akte: %s', async (permissions, oeffnet) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		const onProfil = vi.fn();
		const { container, getByText, queryByRole } = render(AbgaengerTabelle, {
			zeilen: [zeile],
			leer: false,
			fenster: saison,
			onProfil
		});

		expect(Boolean(queryByRole('button', { name: /Anna Test/ }))).toBe(oeffnet);
		expect(container.querySelector('tbody tr')?.hasAttribute('tabindex')).toBe(oeffnet);
		await fireEvent.click(getByText('Anna Test'));
		await fireEvent.keyDown(getByText('Anna Test'), { key: 'Enter' });
		expect(onProfil).toHaveBeenCalledTimes(oeffnet ? 2 : 0);
	});

	// Eine Rückgabe am anderen Platz nimmt die Zeile heraus. Der Fokus rückt auf den Anfang des Inhalts
	// und nicht auf die nächste Zeile: Ein Enter öffnete sonst die Akte eines anderen Kindes.
	it('fällt die Zeile mit dem Fokus aus der Liste, rückt er auf den Anfang des Inhalts', async () => {
		const anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
		try {
			const andere = { ...zeile, id: 's2', vorname: 'Ben' };
			const { getByRole, rerender } = render(AbgaengerTabelle, {
				zeilen: [zeile, andere],
				leer: false,
				fenster: saison,
				onProfil: () => {}
			});
			getByRole('button', { name: /Anna Test/ }).focus();

			await rerender({ zeilen: [andere] });

			expect(document.activeElement).toBe(anfang);
		} finally {
			anfang.remove();
		}
	});

	it('außerhalb der Saison: Hinweis mit beiden Daten, nicht „alle entlastet"', () => {
		const { getByText, queryByText, queryByRole } = render(AbgaengerTabelle, {
			zeilen: [],
			leer: true,
			fenster: winter,
			onProfil: () => {}
		});
		expect(getByText('Abschlussklassen erscheinen hier ab Mai')).toBeTruthy();
		expect(getByText(/01\.05\./)).toBeTruthy();
		expect(getByText(/31\.07\./)).toBeTruthy();
		// Im Mahnwesen steht ein Ehemaliger erst nach abgelaufener Frist, unter „Ehemalige“ immer.
		expect(getByText(/steht in der Leserdatei unter „Ehemalige“/)).toBeTruthy();
		expect(queryByText('Alle Abgänger entlastet')).toBeNull();
		expect(queryByRole('table')).toBeNull();
	});

	it('in der Saison ohne Posten: alle entlastet', () => {
		const { getByText, queryByText } = render(AbgaengerTabelle, {
			zeilen: [],
			leer: true,
			fenster: saison,
			onProfil: () => {}
		});
		expect(getByText('Alle Abgänger entlastet')).toBeTruthy();
		expect(queryByText('Abschlussklassen erscheinen hier ab Mai')).toBeNull();
	});

	// Bestands-Durchgang 10.09.2026: Scheiterte der erste Abruf (500, 429, Netz), blieb die
	// Liste leer und das Fenster auf seiner Vorgabe „offen" — die Tabelle meldete in der
	// Saison „Alle Abgänger entlastet", und die Bibliothek entließ Schüler, ohne Bücher
	// einzusammeln. Ein Ladefehler ist ein eigener Zustand, und er schlägt die anderen.
	it('Ladefehler: Fehlermeldung mit Wiederholen, nicht „alle entlastet"', () => {
		const { getByRole, queryByText } = render(AbgaengerTabelle, {
			zeilen: [],
			leer: true,
			fenster: saison,
			ladefehler: 'Die Abgängerliste konnte nicht geladen werden.',
			onErneut: () => {},
			onProfil: () => {}
		});
		expect(getByRole('alert').textContent).toContain('konnte nicht geladen werden');
		expect(getByRole('button', { name: /Erneut versuchen/ })).toBeTruthy();
		expect(queryByText('Alle Abgänger entlastet')).toBeNull();
	});

	// Die Sperre von Hand hält an der Theke wie die des Programms; die Liste vermerkt beide
	// (sperrStatus.ausleiheGesperrt), sonst stünde ein Gesperrter ohne Vermerk da.
	it('vermerkt auch die Sperre von Hand', () => {
		const { getByText } = render(AbgaengerTabelle, {
			zeilen: [{ ...zeile, is_manually_blocked: true }],
			leer: false,
			fenster: saison,
			onProfil: () => {}
		});
		expect(getByText('Sperre aktiv')).toBeTruthy();
	});

	it('in der Saison mit Posten: Tabelle mit Klasse, Name und Überfälligkeit', () => {
		const { getByRole, getByText } = render(AbgaengerTabelle, {
			zeilen: [zeile],
			leer: false,
			fenster: saison,
			onProfil: () => {}
		});
		expect(getByRole('table')).toBeTruthy();
		// Der Name kommt aus den Zellen: Die Zahl der Bücher hört auch der Bildschirmleser.
		expect(
			getByRole('button', { name: /^09H1 Anna Test .*1 überfällig.*Profil anzeigen$/ })
		).toBeTruthy();
		expect(getByText(/1 überfällig/)).toBeTruthy();
		// Die Zahl zählt auch verliehene Geräte, darum heißt sie Ausleihen.
		expect(getByRole('table', { name: 'Abgänger mit offenen Ausleihen' })).toBeTruthy();
		expect(getByText('Offene Ausleihen')).toBeTruthy();
		expect(getByText(/2 Ausleihen/)).toBeTruthy();
	});

	// Ohne Klick bleibt die Ordnung der Seite; ein Klick ordnet, ein zweiter dreht um.
	it('ordnet nach der Spalte, auf die geklickt wird', async () => {
		const leer = { ueberfaellig: 0, ist_gesperrt: false };
		const { container, getByRole } = render(AbgaengerTabelle, {
			zeilen: [
				{
					...leer,
					id: 'a',
					vorname: 'Anna',
					nachname: 'Zeidler',
					klasse: '10R',
					offene_buecher: 1,
					ist_gesperrt: true
				},
				{ ...leer, id: 'b', vorname: 'Bodo', nachname: 'Ahrens', klasse: '9H', offene_buecher: 3 },
				{ ...leer, id: 'c', vorname: 'Clara', nachname: 'Maier', klasse: '13', offene_buecher: 2 }
			],
			leer: false,
			fenster: saison,
			onProfil: () => {}
		});
		const namen = () =>
			[...container.querySelectorAll('tbody td:nth-child(2)')].map((td) => td.textContent?.trim());
		/** @param {string} name */
		const klicke = (name) => fireEvent.click(getByRole('button', { name }));

		expect(namen()).toEqual(['Anna Zeidler', 'Bodo Ahrens', 'Clara Maier']);
		await klicke('Nach Name sortieren');
		expect(namen()).toEqual(['Bodo Ahrens', 'Clara Maier', 'Anna Zeidler']);
		await klicke('Nach Klasse sortieren');
		expect(namen()).toEqual(['Bodo Ahrens', 'Anna Zeidler', 'Clara Maier']);
		await klicke('Nach Offene Ausleihen sortieren');
		expect(namen()).toEqual(['Anna Zeidler', 'Clara Maier', 'Bodo Ahrens']);
		await klicke('Nach Offene Ausleihen absteigend sortieren');
		expect(namen()).toEqual(['Bodo Ahrens', 'Clara Maier', 'Anna Zeidler']);
		// Gesperrte zuerst, darunter nach dem Nachnamen.
		await klicke('Nach Sperr-Status sortieren');
		expect(namen()).toEqual(['Anna Zeidler', 'Bodo Ahrens', 'Clara Maier']);
	});
});

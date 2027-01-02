import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import { tippe } from '../../utils/scanTippen.js';
import BestaetigungsDialog from './BestaetigungsDialog.svelte';
import {
	bestaetigen,
	fragen,
	bestaetigungStore,
	verwerfenFrage
} from '../../stores/bestaetigung.svelte.js';

// Bei „Ist es dasselbe Medium?" lösen beide Knöpfe etwas aus: der eine öffnet den vorhandenen
// Titel, der andere legt einen weiteren an. Wer den Dialog nur schließt, hat nicht geantwortet
// — sonst legte ein Druck auf Escape einen Titel an.
const FRAGE = {
	titel: 'Ist es dasselbe Medium?',
	aktion: 'Titel öffnen',
	abbruch: 'Anderes Medium'
};

/** Stellt die Frage und wartet, bis der Dialog steht.
 * @param {(frage: any) => Promise<any>} stelle */
async function oeffne(stelle) {
	const screen = render(BestaetigungsDialog);
	const antwort = stelle(FRAGE);
	await waitFor(() => screen.getByRole('dialog', { name: FRAGE.titel }));
	return { screen, antwort };
}

describe('BestaetigungsDialog: Antwort und Schließen', () => {
	it('fragen: der Knopf der Aktion ist true', async () => {
		const { screen, antwort } = await oeffne(fragen);
		await fireEvent.click(screen.getByRole('button', { name: 'Titel öffnen' }));
		expect(await antwort).toBe(true);
	});

	it('fragen: der zweite Knopf ist false', async () => {
		const { screen, antwort } = await oeffne(fragen);
		await fireEvent.click(screen.getByRole('button', { name: 'Anderes Medium' }));
		expect(await antwort).toBe(false);
	});

	it('fragen: Escape ist keine Antwort', async () => {
		const { antwort } = await oeffne(fragen);
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(await antwort).toBeNull();
	});

	it('fragen: der Klick neben den Dialog ist keine Antwort', async () => {
		const { screen, antwort } = await oeffne(fragen);
		await fireEvent.click(screen.getByRole('presentation'));
		expect(await antwort).toBeNull();
	});

	it('fragen: eine zweite Frage beantwortet die erste nicht', async () => {
		const { antwort } = await oeffne(fragen);
		const zweite = fragen({ titel: 'Zweite Frage' });
		expect(await antwort).toBeNull();
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(await zweite).toBeNull();
	});

	it('bestaetigen: Escape und der zweite Knopf sind beide „nein"', async () => {
		const erste = await oeffne(bestaetigen);
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(await erste.antwort).toBe(false);
		erste.screen.unmount();

		const zweite = await oeffne(bestaetigen);
		await fireEvent.click(zweite.screen.getByRole('button', { name: 'Anderes Medium' }));
		expect(await zweite.antwort).toBe(false);
	});

	it('bestaetigen: der Knopf der Aktion ist „ja"', async () => {
		const { screen, antwort } = await oeffne(bestaetigen);
		await fireEvent.click(screen.getByRole('button', { name: 'Titel öffnen' }));
		expect(await antwort).toBe(true);
	});
});

// Der Sperrbildschirm fragt selbst: Hinter ihm darf keine Frage der Anwendung erscheinen, auch
// keine, die vor der Sperre offen war.
describe('BestaetigungsDialog mit eigener Frage', () => {
	it('zeigt sie, meldet die Antwort an onantwort und lässt den Store in Ruhe', async () => {
		const onantwort = vi.fn();
		const screen = render(BestaetigungsDialog, {
			frage: verwerfenFrage('Verwerfen und abmelden'),
			onantwort
		});
		const bleiben = screen.getByRole('button', { name: 'Bleiben' });
		await waitFor(() =>
			expect(document.activeElement, 'gefährlich: der Fokus steht auf Bleiben').toBe(bleiben)
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Verwerfen und abmelden' }));
		expect(onantwort).toHaveBeenCalledWith(true);
		expect(bestaetigungStore.anfrage).toBeNull();
	});

	it('mit frage null zeigt er auch keine offene Frage des Stores', async () => {
		const offen = fragen(FRAGE);
		const screen = render(BestaetigungsDialog, { frage: null, onantwort: () => {} });
		expect(screen.queryByRole('dialog')).toBeNull();
		bestaetigungStore.antworten(null);
		expect(await offen).toBeNull();
	});
});

// M3, Dialogs, Accessibility: „When a dialog appears, focus should automatically land on the first
// interactive element within the dialog“; links steht „Abbrechen“. Enter löst so nichts aus, auch wo die
// Aktion nichts zerstört und in der Hauptfarbe steht.
describe('BestaetigungsDialog: Fokus beim Öffnen', () => {
	it('steht auf Abbrechen, auch vor einer Aktion in der Hauptfarbe', async () => {
		const screen = render(BestaetigungsDialog, {
			frage: { titel: 'Vorhandenen Titel öffnen?', aktion: 'Titel öffnen', abbruch: 'Abbrechen' },
			onantwort: () => {}
		});
		const abbrechen = screen.getByRole('button', { name: 'Abbrechen' });
		await waitFor(() => expect(document.activeElement).toBe(abbrechen));
		const oeffnen = screen.getByRole('button', { name: 'Titel öffnen' });
		expect(oeffnen.className).not.toMatch(/bg-error/);
		expect(oeffnen.className).toMatch(/bg-primary/);
	});

	// Wer weiterscannt, sieht nicht hin: Die Frage steht danach noch da.
	it('ein Scan beantwortet die Frage nicht', async () => {
		const { screen, antwort } = await oeffne(bestaetigen);
		const abbrechen = screen.getByRole('button', { name: FRAGE.abbruch });
		await waitFor(() => expect(document.activeElement).toBe(abbrechen));
		expect(tippe(abbrechen, '9783060130764').defaultPrevented).toBe(true);
		expect(screen.getByRole('dialog', { name: FRAGE.titel })).toBeTruthy();
		bestaetigungStore.antworten(null);
		await antwort;
	});

	// Zwei Antworten und kein „Abbrechen“: Enter soll weder öffnen noch anlegen.
	it('steht bei zwei Antworten auf der Überschrift, auf keinem Knopf', async () => {
		const { screen } = await oeffne(fragen);
		const ueberschrift = screen.getByRole('heading', { name: FRAGE.titel });
		await waitFor(() => expect(document.activeElement).toBe(ueberschrift));
		bestaetigungStore.antworten(null);
	});
});

// Was eine Aktion betrifft, steht in Zeilen: links die Bezeichnung, rechts der Wert. Als Liste aus
// Begriff und Wert liest ein Bildschirmleser die Paare zusammen.
describe('BestaetigungsDialog: Zeilen', () => {
	it('zeigt Bezeichnung und Wert als Begriff und Erklärung', () => {
		const screen = render(BestaetigungsDialog, {
			frage: {
				titel: 'Bestellung an Musterbuch senden?',
				aktion: 'Bestellung senden',
				abbruch: 'Abbrechen',
				zeilen: [
					{ name: 'An', wert: 'bestellung@muster.example' },
					{ name: 'Umfang', wert: '1 Exemplar' }
				]
			},
			onantwort: () => {}
		});
		expect(screen.getAllByRole('term').map((e) => e.textContent)).toEqual(['An', 'Umfang']);
		expect(screen.getAllByRole('definition').map((e) => e.textContent)).toEqual([
			'bestellung@muster.example',
			'1 Exemplar'
		]);
	});
});

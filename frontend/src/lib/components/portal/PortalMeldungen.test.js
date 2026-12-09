import { describe, it, expect, vi } from 'vitest';
import { render, within } from '@testing-library/svelte';
import PortalMeldungen from './PortalMeldungen.svelte';

// Die eigenen Meldungen der Lehrkraft mit ihrem Stand, unter der Suche des Portals. Der Knopf
// „Problem melden" steht am Treffer und im leeren Zustand der Suche (KollegiumPortal.test.js).

const MELDUNG = {
	id: 'a1',
	art: 'meldung',
	titel_text: 'Markl Biologie 2',
	klasse: '8G3',
	erstellt_am: 'x'
};

/** @param {Record<string, any>} [props] */
const aufbau = (props = {}) =>
	render(PortalMeldungen, { anliegen: [], onaktualisiert: vi.fn(), ...props });

describe('PortalMeldungen', () => {
	it('zeigt ohne Meldungen nichts, auch keinen Knopf', () => {
		const s = aufbau();

		expect(s.queryByRole('heading', { name: 'Deine Meldungen' })).toBeNull();
		expect(s.queryByRole('button', { name: 'Problem melden' })).toBeNull();
	});

	// Wünsche aus der Zeit des Buchwunschs stehen weiter in der Liste, bis sie abgehakt sind.
	it('zeigt die eigenen Meldungen mit Art, Stand und der Antwort der Bibliothek', () => {
		const s = aufbau({
			anliegen: [
				MELDUNG,
				{
					id: 'a2',
					art: 'wunsch',
					titel_text: 'Natura 2',
					klasse: '7G1',
					erstellt_am: 'x',
					erledigt_am: 'y',
					erledigt_notiz: 'liegt bereit'
				}
			]
		});

		expect(s.getByRole('heading', { name: 'Deine Meldungen' })).toBeTruthy();
		const [offen, erledigt] = s.getAllByRole('listitem');
		expect(within(offen).getByText('Meldung: Markl Biologie 2')).toBeTruthy();
		expect(within(offen).getByText('Klasse 8G3')).toBeTruthy();
		expect(within(offen).getByText('Offen')).toBeTruthy();
		expect(within(erledigt).getByText('Wunsch: Natura 2')).toBeTruthy();
		expect(within(erledigt).getByText(/· Bibliothek: „liegt bereit“/)).toBeTruthy();
		expect(within(erledigt).getByText('Erledigt')).toBeTruthy();
		/** @param {HTMLElement} li */
		const stand = (li) => li.querySelector('[data-chip]')?.className;
		expect(stand(erledigt)).toContain('bg-success-container');
		expect(stand(offen)).toContain('bg-surface-container');
	});

	// Ein offenes Anliegen hat noch keine Antwort; eine Notiz ohne Zeitpunkt ist keine.
	it('zeigt die Antwort der Bibliothek erst am Erledigten', () => {
		const s = aufbau({
			anliegen: [{ ...MELDUNG, erledigt_notiz: 'liegt bereit' }]
		});
		expect(s.queryByText(/Bibliothek:/)).toBeNull();
	});

	// Ein Buch ohne Cover ist ein Buch: der Anfangsbuchstabe, nicht das Symbol.
	it('zeigt am Buch ohne Cover den Platzhalter', () => {
		const s = aufbau({ anliegen: [{ ...MELDUNG, titel_id: 't1' }] });
		expect(s.getByRole('button', { name: /^Cover von/ }).textContent?.trim()).toBe('M');
		expect(s.container.querySelector('[data-icon="menu_book"]')).toBeNull();
	});

	it('zeigt am Buch das Cover, ohne Buch das Symbol', () => {
		const s = aufbau({
			anliegen: [
				{ ...MELDUNG, titel_id: 't1', isbn: '9783120000001', cover_url: 'https://c.invalid/m.jpg' },
				{ ...MELDUNG, id: 'a2', titel_text: 'Beamer in Raum 12' }
			]
		});
		const [mit, ohne] = s.getAllByRole('listitem');
		expect(
			within(mit).getByRole('button', { name: 'Cover von Markl Biologie 2 anzeigen' })
		).toBeTruthy();
		expect(mit.querySelector('img')?.getAttribute('src')).toContain('isbn=9783120000001');
		expect(within(ohne).queryByRole('button')).toBeNull();
		expect(ohne.querySelector('[data-icon="menu_book"]')).not.toBeNull();
	});
});

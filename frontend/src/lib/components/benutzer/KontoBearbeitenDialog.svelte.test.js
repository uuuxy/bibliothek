import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import KontoBearbeitenDialog from './KontoBearbeitenDialog.svelte';
import { leeresBenutzerFormular } from './benutzerFormular.js';

const GRUPPE = 'Sieht Klassensatz-Reservierungen und Meldungen für';

// Ohne Bereich sähe das Konto keine Klassensatz-Reservierungen und keine Meldungen. Das sagt der
// Dialog an den Kästchen, bevor er sendet. Das Formular kommt wie in Konten.svelte aus einem
// $state: Aus einem schlichten Objekt sähe der Dialog den neuen Haken nicht.
/** @param {string[]} zustaendig */
function zeige(zustaendig) {
	const formular = $state({ ...leeresBenutzerFormular(), zustaendig });
	const speichereKonto = vi.fn((/** @type {SubmitEvent} */ e) => e.preventDefault());
	const s = render(KontoBearbeitenDialog, {
		props: {
			open: true,
			onclose: () => {},
			istAenderung: false,
			formular,
			speichert: false,
			fehler: null,
			speichereKonto
		}
	});
	const form = /** @type {HTMLFormElement} */ (s.getByRole('dialog').querySelector('form'));
	const speichere = async () => {
		await fireEvent.submit(form);
		await tick();
	};
	return { s, speichereKonto, speichere, gruppe: s.getByRole('group', { name: GRUPPE }) };
}

describe('KontoBearbeitenDialog: kein Bereich gewählt', () => {
	it('sendet nicht, meldet es unter den Kästchen und setzt den Fokus aufs erste', async () => {
		const { s, speichereKonto, speichere, gruppe } = zeige([]);
		await speichere();
		expect(speichereKonto).not.toHaveBeenCalled();
		expect(within(gruppe).getByRole('alert').textContent?.trim()).toBe(
			'Mindestens einen Bereich wählen'
		);
		expect(gruppe.querySelectorAll('.border-error')).toHaveLength(3);
		expect(document.getElementById('benutzer-zustaendig')?.classList).toContain('text-error');
		expect(document.activeElement).toBe(s.getByRole('checkbox', { name: 'Bibliotheksbücher' }));
	});

	it('meldet nichts vor dem Speichern und nichts mehr nach einem Haken, dann speichert es', async () => {
		const { s, speichereKonto, speichere, gruppe } = zeige([]);
		expect(within(gruppe).queryByRole('alert')).toBeNull();
		await speichere();
		await fireEvent.click(s.getByRole('checkbox', { name: 'Lernmittel der Oberstufe' }));
		expect(within(gruppe).queryByRole('alert')).toBeNull();
		expect(gruppe.textContent).toContain('Gilt sofort, auch für Einträge, die schon da sind.');
		expect(gruppe.querySelectorAll('.border-error')).toHaveLength(0);
		await speichere();
		expect(speichereKonto).toHaveBeenCalledTimes(1);
	});
});

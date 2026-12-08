import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within, waitFor } from '@testing-library/svelte';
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
			feldFehler: null,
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

// Jedes Feld, das der Server in einer Ablehnung nennt (apierrors.AntworteFeldFehler in
// internal/api/benutzer), zeigt seinen Satz an sich und bekommt den Fokus; ein Feld ohne
// Anzeige verschluckte die Meldung.
describe('KontoBearbeitenDialog: Ablehnung des Servers an ihrem Feld', () => {
	const SATZ = 'Satz des Servers';
	/** @param {string} feld */
	function zeigeAbgelehnt(feld) {
		const formular = $state({
			...leeresBenutzerFormular(),
			id: 'u1',
			email: 'kora@test.local',
			anmeldeverfahren: 'ldap',
			ldap_kennung: 'mus',
			aktiv: false
		});
		const s = render(KontoBearbeitenDialog, {
			props: {
				open: true,
				onclose: () => {},
				istAenderung: true,
				formular,
				speichert: false,
				feldFehler: { feld, meldung: SATZ, wert: /** @type {any} */ (formular)[feld] },
				speichereKonto: () => {}
			}
		});
		return { s, formular };
	}

	for (const [feld, kennung] of [
		['vorname', 'vorname'],
		['nachname', 'nachname'],
		['email', 'email'],
		['barcode_id', 'barcode_id'],
		['ldap_kennung', 'ldap_kennung'],
		['rolle', 'rolle'],
		['anmeldeverfahren', 'anmeldeverfahren'],
		['aktiv', 'aktiv']
	]) {
		it(`zeigt den Satz an „${feld}“ und setzt dort den Fokus`, async () => {
			const { s } = zeigeAbgelehnt(feld);
			const element = /** @type {HTMLElement} */ (document.getElementById(kennung));
			await waitFor(() => expect(document.activeElement).toBe(element));
			const satz = s.getAllByText(SATZ);
			expect(satz).toHaveLength(1);
			const beschreibung = element.getAttribute('aria-describedby');
			if (beschreibung) {
				expect(document.getElementById(beschreibung)).toBe(satz[0]);
				expect(element.getAttribute('aria-invalid')).toBe('true');
			} else {
				expect(satz[0].getAttribute('role')).toBe('alert');
				expect(satz[0].previousElementSibling?.contains(element)).toBe(true);
			}
		});
	}

	it('nimmt den Satz weg, sobald die Angabe sich ändert', async () => {
		const { s, formular } = zeigeAbgelehnt('rolle');
		expect(s.getByText(SATZ)).toBeTruthy();
		formular.rolle = 'admin';
		await tick();
		expect(s.queryByText(SATZ)).toBeNull();
	});
});

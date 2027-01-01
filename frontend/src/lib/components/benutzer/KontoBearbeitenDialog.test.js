import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';
import { tippe } from '../../utils/scanTippen.js';
import KontoBearbeitenDialog from './KontoBearbeitenDialog.svelte';
import { leeresBenutzerFormular } from './benutzerFormular.js';

/** @param {Record<string, any>} formular @param {(e: SubmitEvent) => void} [speichereKonto] */
const zeige = (formular, speichereKonto = () => {}) =>
	render(KontoBearbeitenDialog, {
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

// Die LDAP-Kennung öffnet ein LDAP-Konto wie die E-Mail; ein IMAP-Konto hat keine, und ein
// leeres Feld daneben sähe aus wie eine vergessene Angabe.
describe('KontoBearbeitenDialog: Anmeldeverfahren', () => {
	it('fragt nach dem Verfahren und bei IMAP nach keiner Kennung', () => {
		const k = zeige(leeresBenutzerFormular());
		expect(k.getByLabelText('Anmeldung über')).toBeTruthy();
		expect(k.queryByLabelText('LDAP-Kennung*')).toBeNull();
	});

	it('verlangt bei LDAP die Kennung', () => {
		const k = zeige({ ...leeresBenutzerFormular(), anmeldeverfahren: 'ldap' });
		const feld = k.getByLabelText('LDAP-Kennung*');
		expect(feld.hasAttribute('required')).toBe(true);
	});
});

// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter. In „Benutzer bearbeiten“ sind
// alle Pflichtfelder gefüllt: Aus „Anna“ würde „AnnaB-00123“, und das Enter speicherte es.
describe('KontoBearbeitenDialog: Scan', () => {
	const konto = () => ({
		...leeresBenutzerFormular(),
		vorname: 'Anna',
		nachname: 'Muster',
		email: 'anna@schule.example',
		barcode_id: '',
		anmeldeverfahren: 'ldap',
		ldap_kennung: 'mus'
	});
	const speichereKonto = vi.fn((/** @type {SubmitEvent} */ e) => e.preventDefault());

	it.each(['Vorname*', 'Nachname*', 'E-Mail Adresse*', 'LDAP-Kennung*'])(
		'ein Scan in „%s“ ändert das Feld nicht und speichert nichts',
		(etikett) => {
			speichereKonto.mockClear();
			const k = zeige(konto(), speichereKonto);
			const feld = /** @type {HTMLInputElement} */ (k.getByLabelText(etikett));
			const vorher = feld.value;
			expect(tippe(feld, 'B-00123').defaultPrevented).toBe(true);
			expect(feld.value).toBe(vorher);
			expect(speichereKonto).not.toHaveBeenCalled();
		}
	);

	it('die Ausweisnummer nimmt den Scan an, gespeichert wird erst mit dem Knopf', () => {
		speichereKonto.mockClear();
		const k = zeige(konto(), speichereKonto);
		const feld = /** @type {HTMLInputElement} */ (k.getByLabelText('Ausweisnummer'));
		tippe(feld, 'L-00042');
		expect(feld.value).toBe('L-00042');
		tippe(feld, 'L-00043');
		expect(feld.value, 'eine neue Karte').toBe('L-00043');
		expect(speichereKonto).not.toHaveBeenCalled();
	});

	it('wer tippt, speichert mit Enter', () => {
		speichereKonto.mockClear();
		const k = zeige(konto(), speichereKonto);
		const feld = /** @type {HTMLInputElement} */ (k.getByLabelText('Vorname*'));
		tippe(feld, '-Lena', 120);
		expect(feld.value).toBe('Anna-Lena');
		expect(speichereKonto).toHaveBeenCalledTimes(1);
	});
});

// Die Rolle sagt, was ein Konto darf, die Bereiche, aus welchem Bestand es Klassensätze und
// Meldungen sieht. Ab Werk alle drei, damit niemand etwas verliert.
describe('KontoBearbeitenDialog: Bereiche', () => {
	it('zeigt drei Bereiche, ab Werk alle angehakt', () => {
		const s = zeige(leeresBenutzerFormular());
		const kaestchen = within(
			s.getByRole('group', {
				name: 'Sieht Reservierungen und Meldungen für'
			})
		).getAllByRole('checkbox');
		expect(kaestchen.map((k) => k.closest('label')?.textContent?.trim())).toEqual([
			'Bibliotheksbücher',
			'Lernmittel bis Jahrgang 10',
			'Lernmittel der Oberstufe'
		]);
		expect(kaestchen.every((k) => /** @type {HTMLInputElement} */ (k).checked)).toBe(true);
	});

	it('nimmt einen Bereich ab und wieder dazu, in der Reihenfolge der Liste', async () => {
		const formular = leeresBenutzerFormular();
		const s = zeige(formular);
		const mitte = s.getByRole('checkbox', { name: 'Lernmittel bis Jahrgang 10' });
		await fireEvent.click(mitte);
		expect(formular.zustaendig).toEqual(['buecherei', 'oberstufe']);
		await fireEvent.click(mitte);
		expect(formular.zustaendig).toEqual(['buecherei', 'lernmittel', 'oberstufe']);
	});
});

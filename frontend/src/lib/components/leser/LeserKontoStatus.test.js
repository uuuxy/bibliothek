import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import LeserKontoStatus from './LeserKontoStatus.svelte';

// Der Knopf beim Konto-Status richtet sich nach dem einen Prädikat (sperrStatus.js). Seit dem
// 24.09.2026 hebt er jede Sperre am Leser auf — auch die, die das Programm den Ehemaligen
// setzt; bis dahin stand bei einem gesperrten Ehemaligen „Schüler sperren". Einen Kollegen
// sperrt niemand: Der Knopf bleibt an seiner Stelle, verschlossen, mit dem Satz warum.
describe('LeserKontoStatus', () => {
	it('bietet bei der Sperre der Ehemaligen das Aufheben an', async () => {
		const onLock = vi.fn();
		const screen = render(LeserKontoStatus, {
			leser: {
				art: 'schueler',
				ist_gesperrt: true,
				block_reason: 'Automatisierte Ehemaligen-Sperre wegen offener Vorgänge'
			},
			onLock
		});
		expect(screen.getByText('Gesperrt')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: /Sperre aufheben/ }));
		expect(onLock).toHaveBeenCalledOnce();
	});

	it('bietet bei einem freien Schüler das Sperren an', () => {
		const screen = render(LeserKontoStatus, { leser: { art: 'schueler' }, onLock: vi.fn() });
		expect(screen.getByRole('button', { name: /Schüler sperren/ })).toBeTruthy();
	});

	it('verschließt den Knopf bei einem Kollegen und sagt warum', () => {
		const onLock = vi.fn();
		const screen = render(LeserKontoStatus, {
			leser: { art: 'lehrkraft', is_manually_blocked: true, block_reason: 'alt' },
			onLock
		});
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: /Kollegen sperren/ })
		);
		expect(knopf.disabled).toBe(true);
		expect(screen.getByText('Kollegen werden nicht gesperrt')).toBeTruthy();
		expect(screen.getByText('Aktiv')).toBeTruthy();
		// click() statt fireEvent: Wie im Browser erreicht ein Klick auf einen verschlossenen
		// Knopf keinen Handler; fireEvent schickt das Ereignis in jsdom trotzdem durch.
		knopf.click();
		expect(onLock).not.toHaveBeenCalled();
	});

	// „Bearbeiten“ steht über der Sperre und hängt am Recht, nicht an der Art: Auch an der Akte
	// eines Kollegen lässt sich nachtragen. Dazwischen steht, was nur er hat: das Markieren.
	it('bietet Bearbeiten über der Sperre an, auch beim Kollegen', async () => {
		const onEdit = vi.fn();
		const screen = render(LeserKontoStatus, {
			leser: { art: 'lehrkraft' },
			onLock: vi.fn(),
			onEdit
		});
		const knoepfe = screen.getAllByRole('button').map((k) => k.textContent?.trim());
		expect(knoepfe).toEqual(['Bearbeiten', 'Als ehemalig markieren', 'Kollegen sperren']);
		await fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
		expect(onEdit).toHaveBeenCalledOnce();
	});

	it('zeigt Bearbeiten ohne das Recht nicht', () => {
		const screen = render(LeserKontoStatus, { leser: { art: 'schueler' } });
		expect(screen.queryByRole('button', { name: /Bearbeiten/ })).toBeNull();
	});

	// Gesperrt wird ein Kollege nie, auch nicht als Ehemaliger: Dass er gegangen ist, sagt diese Zeile.
	it('nennt einen ehemaligen Kollegen „Ehemalig“, auch ohne das Recht zum Bearbeiten', () => {
		const screen = render(LeserKontoStatus, { leser: { art: 'lehrkraft', ist_abgaenger: true } });
		expect(screen.getByText('Ehemalig')).toBeTruthy();
		expect(screen.queryByText('Aktiv')).toBeNull();
	});

	// Die Zeile steht auch ohne Forderungen: Die Theke ohne Akte kennt sie nicht, die Leihfrist schon.
	it('nennt beim Kollegium die Dauerleihe, beim Schüler keine Leihfrist', () => {
		const kollege = render(LeserKontoStatus, { leser: { art: 'lehrkraft' } });
		expect(kollege.getByText('Leihfrist').parentElement?.textContent).toMatch(
			/Leihfrist\s*Dauerleihe/
		);
		kollege.unmount();

		const schueler = render(LeserKontoStatus, {
			leser: { art: 'schueler' },
			offen: { anzahl: 0, summe: 0 }
		});
		expect(schueler.queryByText('Leihfrist')).toBeNull();
	});

	// Was der Leser schuldet, steht beim Konto-Status — bei jedem Leser, damit eine fehlende
	// Zeile nie als „nichts offen" gelesen wird.
	it('nennt den offenen Betrag, wenn etwas offen ist', () => {
		const screen = render(LeserKontoStatus, {
			leser: { art: 'schueler' },
			offen: { anzahl: 2, summe: 19.5 }
		});
		expect(screen.getByText('Offene Forderungen')).toBeTruthy();
		expect(screen.getByText(/19,50\s€/)).toBeTruthy();
		expect(screen.queryByText('keine')).toBeNull();
	});

	// Die Theke ohne Akte kennt die Forderungen nicht und sagt nichts dazu.
	it('schweigt zu den Forderungen, wenn sie niemand geladen hat', () => {
		const screen = render(LeserKontoStatus, { leser: { art: 'schueler' } });

		expect(screen.getByText('Aktiv')).toBeTruthy();
		expect(screen.queryByText('Offene Forderungen')).toBeNull();
		expect(screen.queryByText('keine')).toBeNull();
	});

	it('sagt „keine", wenn nichts offen ist — auch beim Kollegen', () => {
		for (const art of ['schueler', 'lehrkraft']) {
			const screen = render(LeserKontoStatus, {
				leser: { art },
				offen: { anzahl: 0, summe: 0 }
			});
			expect(screen.getByText('Offene Forderungen')).toBeTruthy();
			expect(screen.getByText('keine')).toBeTruthy();
			screen.unmount();
		}
	});
});

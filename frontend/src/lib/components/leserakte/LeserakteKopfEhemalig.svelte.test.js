import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

// Das echte Modul bleibt, weil authStore beim Laden einen Haken darin anmeldet.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { patch: vi.fn() }
}));

import LeserakteKopf from './LeserakteKopf.svelte';
import { apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

// Ein Kollege, der gegangen ist, wird im Kopf der Akte von Hand markiert. Abgangsjahr und Konto-Status
// stehen danach sofort da: Der Knopf schreibt durch zwei Bindungen hindurch in den Leser der Akte.
/** @param {any} leser @param {any} [rechte] */
function zeige(leser, rechte = { bearbeiten: true, foto: false }) {
	const akte = $state({ leser: { id: 'k1', vorname: 'Kora', nachname: 'Kern', ...leser } });
	return render(LeserakteKopf, {
		props: {
			get leser() {
				return akte.leser;
			},
			set leser(wert) {
				akte.leser = wert;
			},
			rechte,
			timestamp: 1,
			showWebcam: false,
			onDeselect: () => {},
			onLock: () => {},
			onEdit: rechte.bearbeiten ? () => {} : undefined
		}
	});
}

describe('LeserakteKopf: ehemalige Kollegen', () => {
	afterEach(() => {
		snackbars.toasts = [];
	});

	it('zeigt nach dem Markieren Abgang und „Ehemalig“, nach dem Zurücksetzen beides nicht mehr', async () => {
		vi.mocked(/** @type {any} */ (apiClient).patch).mockImplementation(
			async (/** @type {string} */ _pfad, /** @type {any} */ { ist_abgaenger }) =>
				Response.json({ ist_abgaenger, abgaenger_jahr: ist_abgaenger ? 2026 : 0 })
		);
		zeige({ art: 'lehrkraft', abgaenger_jahr: 0 });
		expect(screen.getByText('Aktiv')).toBeTruthy();
		expect(screen.queryByText(/^Abgang/)).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Als ehemalig markieren' }));
		expect(await screen.findByText('Ehemalig')).toBeTruthy();
		expect(screen.getByText(/^Abgang 2026/)).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Wieder aktiv setzen' }));
		expect(await screen.findByText('Aktiv')).toBeTruthy();
		expect(screen.queryByText(/^Abgang/)).toBeNull();
	});

	// Schüler stellt der LUSD-Import um; markieren lässt sich nur mit dem Recht zum Bearbeiten.
	it('bietet das Markieren weder beim Schüler noch ohne das Recht an', () => {
		const schueler = zeige({ art: 'schueler', klasse: '10A', abgaenger_jahr: 2027 });
		expect(screen.queryByRole('button', { name: 'Als ehemalig markieren' })).toBeNull();
		schueler.unmount();

		zeige({ art: 'lehrkraft' }, { bearbeiten: false, foto: false });
		expect(screen.queryByRole('button', { name: 'Als ehemalig markieren' })).toBeNull();
	});
});

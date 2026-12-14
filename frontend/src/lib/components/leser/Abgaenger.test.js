import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor, fireEvent } from '@testing-library/svelte';

const leitung = vi.hoisted(() => ({
	/** @type {Map<string, Set<(e: any) => void>>} */
	hoerer: new Map(),
	/** @param {string} name @param {object} [daten] */
	sende(name, daten = {}) {
		const data = JSON.stringify(daten);
		for (const h of this.hoerer.get(name) ?? []) h({ data });
	}
}));
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (
		/** @type {string} */ name,
		/** @type {() => any} */ holeNeu,
		/** @type {(e: any) => boolean} */ gilt = () => true
	) => {
		/** @type {[string, (e: any) => any][]} */
		const zuhoerer = [
			[name, (e) => (gilt(e) ? holeNeu() : undefined)],
			['connected', () => holeNeu()]
		];
		for (const [n, h] of zuhoerer) {
			if (!leitung.hoerer.has(n)) leitung.hoerer.set(n, new Set());
			leitung.hoerer.get(n)?.add(h);
		}
		return () => zuhoerer.forEach(([n, h]) => leitung.hoerer.get(n)?.delete(h));
	}
}));
vi.mock('./abgaengerDienst.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	ladeAbgaenger: vi.fn(async () => ({ abgaenger: [], fenster: { offen: true, von: '', bis: '' } }))
}));

import { ladeAbgaenger } from './abgaengerDienst.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { beginneAbgaengerVorn } from '../../../inventur/lib/store.svelte.js';
import Abgaenger from './Abgaenger.svelte';

const abrufe = () => vi.mocked(ladeAbgaenger).mock.calls.length;
const FENSTER = { offen: true, von: '', bis: '' };
/** @param {string} id @param {string} nachname */
const abgaenger = (id, nachname) => ({
	id,
	vorname: 'Mia',
	nachname,
	klasse: '10a',
	barcode_id: id,
	offene_buecher: 1,
	ueberfaellig: 0
});
/** @param {...any} zeilen */
const liste = (...zeilen) => ({ abgaenger: zeilen, fenster: FENSTER });
/** Ein Signal und die Antwort des Holens, das es auslöst. */
const holeNeuAuf = async (/** @type {string} */ name, /** @type {object} */ daten = {}) => {
	const data = JSON.stringify(daten);
	const antworten = [...(leitung.hoerer.get(name) ?? [])].map((h) => h({ data }));
	return (await Promise.all(antworten))[0];
};

// Suchwort und Klasse überleben die Seite, damit sie nach der Leserakte noch dastehen; vorn beginnt
// sie im Programm über den Router.
beforeEach(beginneAbgaengerVorn);

// Ein zurückgegebenes Buch nimmt den Abgänger von selbst aus der Liste, auch wenn es an einem anderen
// Arbeitsplatz zurückkam. Fiel die Rückgabe in eine Unterbrechung, meldet sie niemand nach.
describe('Abgaenger: die Liste bleibt aktuell', () => {
	beforeEach(() => {
		vi.mocked(ladeAbgaenger).mockClear();
		leitung.hoerer.clear();
		for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
	});

	// Die Liste zeigt, was ein Abgänger noch hat und was davon überfällig ist: Auch eine Ausleihe, eine
	// Verlängerung oder ein gemeldeter Verlust ändert sie.
	it('holt die Liste nach jeder Änderung an einer Ausleihe und beim Aufbau der Leitung neu', async () => {
		render(Abgaenger);
		await waitFor(() => expect(abrufe()).toBe(1));

		for (const [i, event] of ['ausleihe', 'rueckgabe', 'fremdrueckgabe', 'aenderung'].entries()) {
			leitung.sende('action', { event });
			expect(abrufe(), event).toBe(i + 2);
		}

		leitung.sende('connected');
		expect(abrufe()).toBe(6);
	});

	it('hört nach dem Verlassen auf keine der beiden Meldungen mehr', async () => {
		const seite = render(Abgaenger);
		await waitFor(() => expect(abrufe()).toBe(1));

		seite.unmount();

		expect(leitung.hoerer.get('action')?.size).toBe(0);
		expect(leitung.hoerer.get('connected')?.size).toBe(0);
	});

	// Sonst stünde jemand mit erledigter Rückgabe wieder in der Liste.
	it('eine ältere Antwort überschreibt die neuere nicht', async () => {
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste(abgaenger('a', 'Lange')));
		const seite = render(Abgaenger);
		await seite.findByText('Mia Lange');

		/** @type {(antwort: any) => void} */
		let aeltereAntwort = () => {};
		vi.mocked(ladeAbgaenger).mockReturnValueOnce(
			new Promise((fertig) => (aeltereAntwort = fertig))
		);
		leitung.sende('action', { event: 'rueckgabe' });
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste());
		leitung.sende('action', { event: 'rueckgabe' });
		await seite.findByText('Alle Abgänger entlastet');

		aeltereAntwort(liste(abgaenger('a', 'Lange')));
		await new Promise((fertig) => setTimeout(fertig));

		expect(seite.queryByText('Mia Lange')).toBeNull();
		expect(seite.getByText('Alle Abgänger entlastet')).toBeTruthy();
	});

	it('eine späte Absage nennt keinen Fehler, wenn die jüngere Anfrage kam', async () => {
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste(abgaenger('a', 'Lange')));
		const seite = render(Abgaenger);
		await seite.findByText('Mia Lange');

		/** @type {(grund: Error) => void} */
		let aeltereScheitert = () => {};
		vi.mocked(ladeAbgaenger).mockReturnValueOnce(
			new Promise((_, nein) => (aeltereScheitert = nein))
		);
		leitung.sende('action', { event: 'rueckgabe' });
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste(abgaenger('b', 'Neumann')));
		leitung.sende('action', { event: 'rueckgabe' });
		await seite.findByText('Mia Neumann');

		aeltereScheitert(new Error('Probe'));
		await new Promise((fertig) => setTimeout(fertig));

		expect(seite.getByText('Mia Neumann')).toBeTruthy();
		expect(snackbars.toasts).toHaveLength(0);
	});

	// An der Liste wird gerade gearbeitet: Ein Kasten „nicht geladen" anstelle der Liste nähme sie
	// weg, nur weil das Auffrischen scheiterte.
	it('scheitert das Auffrischen, bleibt die Liste stehen, und die Leitung holt nach', async () => {
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste(abgaenger('a', 'Lange')));
		const seite = render(Abgaenger);
		await seite.findByText('Mia Lange');

		vi.mocked(ladeAbgaenger).mockRejectedValueOnce(new Error('Datenbank kurz weg'));
		expect(await holeNeuAuf('action', { event: 'rueckgabe' })).toBe(false);

		expect(seite.getByText('Mia Lange')).toBeTruthy();
		expect(seite.queryByRole('alert')).toBeNull();
		expect(snackbars.toasts.map((t) => [t.message, t.type])).toEqual([
			['Die Liste wurde nicht aktualisiert: Datenbank kurz weg', 'error']
		]);

		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste());
		expect(await holeNeuAuf('connected')).toBe(true);
		expect(await seite.findByText('Alle Abgänger entlastet')).toBeTruthy();
	});

	it('fehlt das Recht, geht auch die Liste von vorhin', async () => {
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(liste(abgaenger('a', 'Lange')));
		const seite = render(Abgaenger);
		await seite.findByText('Mia Lange');

		vi.mocked(ladeAbgaenger).mockRejectedValueOnce(
			Object.assign(new Error('Keine Berechtigung'), { status: 403 })
		);
		// true: Der nächste Versuch brächte dieselbe Antwort (docs/sweeps.md, „Signal ohne Nachholen“).
		expect(await holeNeuAuf('action', { event: 'rueckgabe' })).toBe(true);

		expect((await seite.findByRole('alert')).textContent).toContain('Keine Berechtigung');
		expect(seite.queryByText('Mia Lange')).toBeNull();
		expect(snackbars.toasts).toHaveLength(0);
	});

	it('scheitert der erste Abruf, nennt der Kasten den Grund, keine Meldung', async () => {
		vi.mocked(ladeAbgaenger).mockRejectedValueOnce(new Error('Datenbank kurz weg'));
		const seite = render(Abgaenger);

		const kasten = await seite.findByRole('alert');
		expect(kasten.textContent).toContain('Abgängerliste nicht geladen');
		expect(kasten.textContent).toContain('Datenbank kurz weg');
		expect(snackbars.toasts).toHaveLength(0);
	});
});

// Dieselbe Regel wie an der Theke (utils/suchnorm.js): ohne Akzente, ohne Bindestrich, Vor- und
// Nachname in beliebiger Reihenfolge.
describe('Abgaenger: die Suche', () => {
	it.each([
		['ozturk', 'Mia Öztürk'],
		['alkahil', 'Mia Al-Kahil'],
		['kahil mia', 'Mia Al-Kahil']
	])('findet zu „%s“ %s', async (suche, gesucht) => {
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(
			liste(abgaenger('a1', 'Öztürk'), abgaenger('a2', 'Al-Kahil'))
		);
		const seite = render(Abgaenger);
		await seite.findByText('Mia Öztürk');

		await fireEvent.input(seite.getByRole('searchbox', { name: 'Abgänger suchen' }), {
			target: { value: suche }
		});

		await waitFor(() => expect(seite.queryAllByText(/^Mia /)).toHaveLength(1));
		expect(seite.getByText(gesucht)).toBeTruthy();
	});

	// Die Leserakte, die aus einer Zeile aufgeht, baut die Seite ab.
	it('steht beim Wiederkommen noch da, mit der gewählten Klasse', async () => {
		const alle = liste(abgaenger('a1', 'Öztürk'), { ...abgaenger('a2', 'Al-Kahil'), klasse: '9b' });
		vi.mocked(ladeAbgaenger).mockResolvedValueOnce(alle).mockResolvedValueOnce(alle);
		const seite = render(Abgaenger);
		await seite.findByText('Mia Öztürk');
		await fireEvent.input(seite.getByRole('searchbox', { name: 'Abgänger suchen' }), {
			target: { value: 'mia' }
		});
		await fireEvent.click(seite.getByRole('combobox', { name: 'Klasse' }));
		await fireEvent.click(seite.getByRole('option', { name: '9b' }));
		seite.unmount();

		const wieder = render(Abgaenger);
		await wieder.findByText('Mia Al-Kahil');
		expect(wieder.queryByText('Mia Öztürk')).toBeNull();
		expect(wieder.getByRole('searchbox', { name: 'Abgänger suchen' })).toHaveProperty(
			'value',
			'mia'
		);
		expect(wieder.getByRole('combobox', { name: 'Klasse' }).textContent).toContain('9b');
	});
});

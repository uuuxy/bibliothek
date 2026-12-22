import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import AktiveLeserListe from './AktiveLeserListe.svelte';

const MIA = { id: 'l1', vorname: 'Mia', nachname: 'Muster', art: 'schueler', klasse: '7a' };
/** @param {string[]} [markiert] */
const liste = (markiert = []) => {
	const onSelectStudent = vi.fn();
	const onToggle = vi.fn();
	const screen = render(AktiveLeserListe, {
		leserListe: [MIA],
		laedt: false,
		onSelectStudent,
		auswahl: new Set(markiert),
		onToggle,
		onToggleAlle: vi.fn()
	});
	return { screen, onSelectStudent, onToggle };
};

// Markiert ist nur, was dasteht (docs/sweeps.md, „Unsichtbar markiert“): Ein Leser, der beim
// Nachladen wegfiel, macht das Kopfkästchen nicht halb voll.
describe('Kopfkästchen der Leserdatei', () => {
	/** @param {string[]} markiert */
	const kopf = (markiert) =>
		/** @type {HTMLInputElement} */ (
			liste(markiert).screen.container.querySelector('[data-auswahl-alle]')
		);

	it('ist leer, wenn nur ein Leser markiert ist, der nicht mehr dasteht', () => {
		const k = kopf(['weg']);
		expect([k.checked, k.indeterminate]).toEqual([false, false]);
	});

	it('ist voll, wenn alle angezeigten markiert sind, auch neben einem, der wegfiel', () => {
		const k = kopf(['l1', 'weg']);
		expect([k.checked, k.indeterminate]).toEqual([true, false]);
	});
});

// Die Maus öffnet das Profil überall in der Zeile, auch am Pfeil am Ende, der beim Zeigen
// erscheint (M3 Lists: „The primary action should take up the majority of the space“).
// Kästchen und Name lösen es nicht ein zweites Mal aus.
describe('Zeile der Leserdatei', () => {
	it('ein Klick in die Zeile öffnet das Profil', async () => {
		const { screen, onSelectStudent } = liste();
		await fireEvent.click(screen.getByText('Kl. 7a'));
		expect(onSelectStudent).toHaveBeenCalledTimes(1);
		expect(onSelectStudent).toHaveBeenCalledWith(MIA);
	});

	it('der Name öffnet es genau einmal', async () => {
		const { screen, onSelectStudent } = liste();
		await fireEvent.click(screen.getByRole('button', { name: /Profil von Mia Muster/ }));
		expect(onSelectStudent).toHaveBeenCalledTimes(1);
	});

	it('Ankreuzen wählt nur aus und öffnet nichts', async () => {
		const { screen, onSelectStudent, onToggle } = liste();
		await fireEvent.click(
			screen.getByRole('checkbox', { name: /Mia Muster für den Ausweisdruck/ })
		);
		expect(onToggle).toHaveBeenCalledWith('l1');
		expect(onSelectStudent).not.toHaveBeenCalled();
	});
});

// Die Theke hält ein Kind mit offener Forderung an; „Alles ok“ in der Leserdatei widerspräche ihr.
// Einen Kollegen hält sie nicht an.
describe('Status mit offener Forderung', () => {
	it.each([
		['schueler', 'Forderung offen'],
		['lehrkraft', 'Alles ok']
	])('%s: %s', (art, status) => {
		const screen = render(AktiveLeserListe, {
			leserListe: [{ ...MIA, art, forderung_offen: true }],
			laedt: false,
			onSelectStudent: vi.fn(),
			auswahl: new Set(),
			onToggle: vi.fn(),
			onToggleAlle: vi.fn()
		});
		expect(screen.getByText(status)).toBeTruthy();
	});
});

// M3, Desktop: „Select a range: Shift + click“. Der Anfang des Bereichs ist der zuletzt
// angeklickte Leser, auch nachdem die Liste umsortiert wurde, nicht sein alter Platz.
describe('Umschalt-Klick nach dem Umsortieren', () => {
	it('reicht vom zuletzt angeklickten Leser bis zum neuen Klick', async () => {
		const leser = ['Anna Alt', 'Ben Berg', 'Cem Cetin', 'Dana Dorn'].map((name) => {
			const [vorname, nachname] = name.split(' ');
			return { id: vorname, vorname, nachname, art: 'schueler', klasse: '7a' };
		});
		const onToggle = vi.fn();
		const { getByRole, rerender } = render(AktiveLeserListe, {
			leserListe: leser,
			laedt: false,
			onSelectStudent: vi.fn(),
			auswahl: new Set(),
			onToggle,
			onToggleAlle: vi.fn()
		});
		const kaestchen = (/** @type {string} */ name) =>
			getByRole('checkbox', { name: new RegExp(`${name} für den Ausweisdruck`) });

		await fireEvent.click(kaestchen('Anna Alt'));
		await rerender({ leserListe: [...leser].reverse() });
		onToggle.mockClear();
		await fireEvent.click(kaestchen('Cem Cetin'), { shiftKey: true });

		expect(onToggle.mock.calls.map(([id]) => id).sort()).toEqual(['Ben', 'Cem']);
	});
});

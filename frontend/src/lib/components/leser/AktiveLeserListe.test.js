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

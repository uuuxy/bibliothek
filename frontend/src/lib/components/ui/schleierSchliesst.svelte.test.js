import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, screen } from '@testing-library/svelte';
import { createRawSnippet, mount, unmount, tick } from 'svelte';
import Dialog from './Dialog.svelte';
import ChipFeld from './ChipFeld.svelte';
import Datumsfeld from './Datumsfeld.svelte';
import Feld from './Feld.svelte';
import Kaestchen from './Kaestchen.svelte';
import Radio from './Radio.svelte';
import Select from './Select.svelte';
import Suchfeld from './Suchfeld.svelte';
import Suchpille from './Suchpille.svelte';
import Switch from './Switch.svelte';
import VorschlagFeld from './VorschlagFeld.svelte';

/** @param {any} Bauteil @param {any} props Ein Fenster mit dem Bauteil darin. */
function fenster(Bauteil, props) {
	const zu = vi.fn();
	const inhalt = createRawSnippet(() => ({
		render: () => '<div></div>',
		setup: (ziel) => {
			const teil = mount(Bauteil, { target: ziel, props });
			return () => unmount(teil);
		}
	}));
	const { container } = render(Dialog, { open: true, onclose: zu, children: inhalt });
	const schleier = /** @type {HTMLElement} */ (container.querySelector('[role="presentation"]'));
	/** @param {HTMLElement} [druck] wo der Druck beginnt; losgelassen wird neben dem Fenster */
	const daneben = async (druck = schleier) => {
		await fireEvent.pointerDown(druck);
		await fireEvent.click(schleier, { detail: 1 });
	};
	return { zu, daneben };
}

/** @param {HTMLElement} ziel */
async function klicke(ziel) {
	await fireEvent.pointerDown(ziel);
	await fireEvent.click(ziel);
}
/** @param {string} text @param {string} [taste] */
async function tippe(text, taste) {
	const feld = screen.getByLabelText('Etikett');
	await fireEvent.keyDown(feld, { key: text[0] });
	await fireEvent.input(feld, { target: { value: text } });
	if (taste) await fireEvent.keyDown(feld, { key: taste });
}
const knopf = (/** @type {string} */ name) => screen.getByRole('button', { name });
const ETIKETT = { etikett: 'Etikett' };
const STATUS = {
	value: 'a',
	options: [
		{ value: 'a', label: 'Verfügbar' },
		{ value: 'b', label: 'Gesperrt' }
	]
};
const FACH = { ...ETIKETT, value: '', vorschlaege: [{ wert: 'Mathematik' }, { wert: 'Musik' }] };

/** @type {Record<string, [any, any, () => Promise<void>][]>} */
const FELDER = {
	ChipFeld: [[ChipFeld, ETIKETT, () => tippe('Atlas', 'Enter')]],
	Datumsfeld: [
		[Datumsfeld, { ...ETIKETT, value: '2026-08-01' }, () => tippe('3.9.2026')],
		[
			Datumsfeld,
			{ ...ETIKETT, value: '2026-08-01' },
			async () => {
				await klicke(knopf('Kalender öffnen'));
				await klicke(screen.getByText('15'));
				await klicke(knopf('OK'));
			}
		]
	],
	Feld: [
		[Feld, ETIKETT, () => tippe('Atlas')],
		[Feld, { ...ETIKETT, mehrzeilig: true }, () => tippe('Atlas')]
	],
	Kaestchen: [[Kaestchen, ETIKETT, () => klicke(screen.getByRole('checkbox'))]],
	Radio: [[Radio, { ...ETIKETT, group: 'a', value: 'b' }, () => klicke(screen.getByRole('radio'))]],
	Select: [
		[
			Select,
			STATUS,
			async () => {
				await klicke(screen.getByRole('combobox'));
				await klicke(screen.getByRole('option', { name: 'Gesperrt' }));
			}
		]
	],
	Suchfeld: [[Suchfeld, ETIKETT, () => tippe('Atlas')]],
	Suchpille: [[Suchpille, ETIKETT, () => tippe('Atlas')]],
	Switch: [[Switch, ETIKETT, () => klicke(screen.getByRole('switch'))]],
	VorschlagFeld: [
		[
			VorschlagFeld,
			FACH,
			async () => {
				await klicke(knopf('Vorschläge zeigen'));
				await klicke(screen.getByRole('option', { name: 'Musik' }));
			}
		]
	]
};
const FAELLE = Object.entries(FELDER).flatMap(([name, faelle]) =>
	faelle.map(([teil, props, aendere], i) => ({ name: `${name} ${i + 1}`, teil, props, aendere }))
);

// Vorher verwarf ein Klick neben das Fenster jede Eingabe; er sieht auf dem Bildschirm aus wie
// einer ins Leere.
describe('Klick neben das Fenster', () => {
	it.each(FAELLE)('$name: schließt unberührt, nach einer Änderung nicht', async (fall) => {
		const { zu, daneben } = fenster(fall.teil, fall.props);
		await daneben();
		expect(zu, 'unberührt').toHaveBeenCalledTimes(1);
		await fall.aendere();
		await daneben();
		expect(zu, 'nach der Änderung').toHaveBeenCalledTimes(1);
	});

	it('kennt jedes Bauteil, das einen Wert hält', () => {
		const quellen = import.meta.glob('./*.svelte', {
			query: '?raw',
			import: 'default',
			eager: true
		});
		const mitWert = Object.entries(quellen)
			.filter(([, text]) =>
				/\b(value|werte?|checked|group) = \$bindable/.test(/** @type {string} */ (text))
			)
			.map(([pfad]) => pfad.slice(2, -'.svelte'.length));
		expect(mitWert.toSorted()).toEqual(Object.keys(FELDER));
	});

	it('schließt wieder, wenn die Änderung zurückgenommen ist', async () => {
		const { zu, daneben } = fenster(Feld, { ...ETIKETT, value: 'Atlas' });
		await tippe('Atlanten');
		await daneben();
		expect(zu).not.toHaveBeenCalled();
		await tippe('Atlas');
		await daneben();
		expect(zu).toHaveBeenCalledTimes(1);
	});

	it('zählt nicht, was das Fenster vor dem ersten Handgriff lädt', async () => {
		const props = $state({ ...ETIKETT, value: '' });
		const { zu, daneben } = fenster(Feld, props);
		props.value = 'vom Server';
		await tick();
		await daneben();
		expect(zu).toHaveBeenCalledTimes(1);
	});

	it('zählt eine Eingabe ohne Taste und Zeiger (Diktat)', async () => {
		const { zu, daneben } = fenster(Feld, ETIKETT);
		const feld = screen.getByLabelText('Etikett');
		await fireEvent(feld, new InputEvent('beforeinput', { bubbles: true }));
		await fireEvent.input(feld, { target: { value: 'Atlas' } });
		await daneben();
		expect(zu).not.toHaveBeenCalled();
	});

	it('hört nach dem Schließen nicht weiter auf jeden Druck der Seite', () => {
		const an = vi.spyOn(window, 'addEventListener');
		const ab = vi.spyOn(window, 'removeEventListener');
		const drucke = (/** @type {any} */ spion) =>
			spion.mock.calls.filter((/** @type {any[]} */ [art]) => art === 'pointerdown');
		const { unmount: schliesse } = render(Dialog, {
			open: true,
			onclose: vi.fn(),
			children: createRawSnippet(() => ({ render: () => '<div></div>' }))
		});
		expect(drucke(an)).toHaveLength(1);
		schliesse();
		expect(drucke(ab)).toEqual(drucke(an));
		vi.restoreAllMocks();
	});

	it('zählt nur, wenn auch der Druck daneben begann', async () => {
		const { zu, daneben } = fenster(Feld, ETIKETT);
		await daneben(screen.getByLabelText('Etikett'));
		expect(zu, 'Text über den Rand hinaus markiert').not.toHaveBeenCalled();
		await daneben();
		expect(zu).toHaveBeenCalledTimes(1);
	});

	it.each([
		{ name: 'Select', teil: Select, props: STATUS, oeffner: () => screen.getByRole('combobox') },
		{
			name: 'VorschlagFeld',
			teil: VorschlagFeld,
			props: FACH,
			oeffner: () => knopf('Vorschläge zeigen')
		}
	])('$name: schließt erst die offene Liste, dann das Fenster', async (fall) => {
		const { zu, daneben } = fenster(fall.teil, fall.props);
		await klicke(fall.oeffner());
		expect(screen.queryByRole('listbox')).not.toBeNull();
		await daneben();
		expect(screen.queryByRole('listbox')).toBeNull();
		expect(zu, 'die Liste ging zu').not.toHaveBeenCalled();
		await daneben();
		expect(zu).toHaveBeenCalledTimes(1);
	});
});

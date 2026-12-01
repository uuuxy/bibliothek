import { it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';
import KlassenVersandDialog from './KlassenVersandDialog.svelte';

const klasse = (/** @type {string} */ name) => ({
	klasse: name,
	lehrer_email: `${name}@schule.example`,
	schueler: [{}]
});

// Hinter dem offenen Dialog lädt die Liste nach, wenn an einem anderen Platz etwas zurückkommt. Ist
// eine Klasse damit fertig, stand dort „2 von 1 Klasse“, und ohne jede Klasse blieb der Knopf offen.
// Die Props brauchen $state, sonst ändern sie sich für den Dialog nicht.
it('eine Klasse, die beim Nachladen wegfällt, zählt nicht mehr und wird nicht verschickt', async () => {
	const onconfirm = vi.fn();
	const props = $state({
		titel: 'Mahnlauf konfigurieren',
		beschreibung: 'Wähle die Klassen aus',
		aktion: 'anmahnen',
		hinweis: '',
		open: true,
		klassen: ['05A', '06B', '07C'].map(klasse),
		onclose: () => {},
		onconfirm
	});
	const k = render(KlassenVersandDialog, { props });
	const knopf = () =>
		/** @type {HTMLButtonElement} */ (k.getByRole('button', { name: /anmahnen/ }));
	const text = (/** @type {Element} */ el) => (el.textContent ?? '').replace(/\s+/g, ' ').trim();
	const zeile = () => /\d+ von \d+ Klassen? · \d+ Schüler/.exec(text(document.body))?.[0];
	const alle = () =>
		/** @type {HTMLInputElement} */ (k.getByRole('checkbox', { name: 'Alle auswählen' }));

	// 07C ist abgewählt und bleibt es.
	await fireEvent.click(k.getByRole('checkbox', { name: /07C/ }));
	expect(zeile()).toBe('2 von 3 Klassen · 2 Schüler');

	props.klassen = ['05A', '07C'].map(klasse);
	await tick();
	expect(zeile()).toBe('1 von 2 Klassen · 1 Schüler');
	expect(text(knopf())).toContain('1 Klasse anmahnen');
	expect([alle().checked, alle().indeterminate]).toEqual([false, true]);
	await fireEvent.click(knopf());
	expect(onconfirm).toHaveBeenLastCalledWith({ klassen: ['05A'], overrideEmail: '' });

	props.klassen = [klasse('05A')];
	await tick();
	expect([alle().checked, alle().indeterminate]).toEqual([true, false]);

	props.klassen = [];
	await tick();
	expect(knopf().disabled).toBe(true);
	expect([alle().checked, alle().indeterminate]).toEqual([false, false]);
});

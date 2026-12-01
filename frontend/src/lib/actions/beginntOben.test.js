import { afterEach, describe, expect, it } from 'vitest';
import { beginntOben } from './beginntOben.js';

/** Ein Knoten in zwei rollenden Bereichen; beide stehen weit unten. */
function aufbau() {
	document.body.innerHTML = `<div id="aussen" style="overflow-y: auto">
		<main id="innen" style="overflow-y: auto"><section><p id="ansicht"></p></section></main></div>`;
	const [aussen, innen, ansicht] = ['aussen', 'innen', 'ansicht'].map(
		(id) => /** @type {HTMLElement} */ (document.getElementById(id))
	);
	aussen.scrollTop = 300;
	innen.scrollTop = 500;
	return { aussen, innen, ansicht };
}

afterEach(() => (document.body.innerHTML = ''));

describe('beginntOben', () => {
	it('rollt beim Einhängen den Bereich nach oben, in dem die Ansicht steht, und nur den', () => {
		const { aussen, innen, ansicht } = aufbau();
		beginntOben(ansicht, 'eins');
		expect(innen.scrollTop).toBe(0);
		expect(aussen.scrollTop).toBe(300);
	});

	it('rollt mit jedem neuen Schlüssel wieder nach oben', () => {
		const { innen, ansicht } = aufbau();
		const aktion = beginntOben(ansicht, 'eins');
		innen.scrollTop = 500;
		aktion?.update?.('zwei');
		expect(innen.scrollTop).toBe(0);
	});

	it('lässt eine Ansicht ohne rollenden Bereich in Ruhe', () => {
		document.body.innerHTML = '<p id="ansicht"></p>';
		const ansicht = /** @type {HTMLElement} */ (document.getElementById('ansicht'));
		expect(() => beginntOben(ansicht, 'eins')).not.toThrow();
	});
});

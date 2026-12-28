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

// Dass ein neuer Schlüssel wieder nach oben rollt, prüft Hilfe.test.js am eingehängten Bauteil.
describe('beginntOben', () => {
	it('rollt beim Einhängen den Bereich nach oben, in dem die Ansicht steht, und nur den', () => {
		const { aussen, innen, ansicht } = aufbau();
		beginntOben(() => 'eins')(ansicht);
		expect(innen.scrollTop).toBe(0);
		expect(aussen.scrollTop).toBe(300);
	});

	it('lässt eine Ansicht ohne rollenden Bereich in Ruhe', () => {
		document.body.innerHTML = '<p id="ansicht"></p>';
		const ansicht = /** @type {HTMLElement} */ (document.getElementById('ansicht'));
		expect(() => beginntOben(() => 'eins')(ansicht)).not.toThrow();
	});
});

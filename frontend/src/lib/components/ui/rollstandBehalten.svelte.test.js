import { describe, it, expect, afterEach } from 'vitest';
import { flushSync } from 'svelte';
import { rollstandBehalten } from './rollstandBehalten.svelte.js';

// jsdom rollt nicht. Der Bereich hier rechnet wie ein Browser: Weiter als sein Inhalt reicht, rollt er
// nicht, und wird der Inhalt kürzer, rückt er nach. Im Browser prüft e2e/liste-steht-wieder-da.spec.js.
describe('rollstandBehalten', () => {
	/** @type {(() => void)[]} */
	let aufraeumen = [];
	afterEach(() => {
		for (const raeume of aufraeumen) raeume();
		aufraeumen = [];
	});

	/**
	 * Eine Seite, die zwischen einer Liste und der Einzelansicht wechselt; je Zeile 100 px, fünf im Bild.
	 * @param {{ offen?: boolean, ablage?: { stand: number }, gerollt?: number }} [anfang]
	 */
	function seite({ offen = false, ablage, gerollt = 0 } = {}) {
		const bereich = document.createElement('main');
		bereich.id = 'hauptinhalt';
		document.body.append(bereich);
		let stand = gerollt;
		const hoechstens = () => Math.max(0, bereich.childElementCount * 100 - 500);
		Object.defineProperty(bereich, 'scrollTop', {
			get: () => (stand = Math.min(stand, hoechstens())),
			set: (wert) => (stand = Math.min(wert, hoechstens()))
		});
		if (gerollt) bereich.append(...Array.from({ length: 30 }, () => document.createElement('p')));

		const zustand = $state({ offen, liste: 'a', zeilen: 30 });
		const beende = $effect.root(() => {
			rollstandBehalten(() => zustand.offen, ablage ? undefined : () => zustand.liste, ablage);
			$effect.pre(() => {
				const anzahl = zustand.offen ? 20 : zustand.zeilen;
				bereich.replaceChildren(
					...Array.from({ length: anzahl }, () => document.createElement('p'))
				);
			});
		});
		flushSync();
		aufraeumen.push(beende, () => bereich.remove());
		return {
			bereich,
			beende,
			/** @param {Partial<typeof zustand>} neu */
			async zeige(neu) {
				Object.assign(zustand, neu);
				flushSync();
				await new Promise((weiter) => setTimeout(weiter));
			}
		};
	}

	it('beginnt in der Einzelansicht oben und steht danach wieder in der Liste, wo sie stand', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		expect(bereich.scrollTop).toBe(0);

		bereich.scrollTop = 700;
		await zeige({ offen: false });
		expect(bereich.scrollTop).toBe(1800);
	});

	it('wartet auf eine Liste, die beim Zurückkommen erst lädt', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, zeilen: 1 });
		expect(bereich.scrollTop).toBe(0);

		await zeige({ zeilen: 30 });
		expect(bereich.scrollTop).toBe(1800);
	});

	it.each(['wheel', 'touchstart', 'pointerdown', 'keydown'])(
		'lässt stehen, wer beim Warten selbst weitermacht (%s)',
		async (art) => {
			const { bereich, zeige } = seite();
			bereich.scrollTop = 1800;
			await zeige({ offen: true });
			await zeige({ offen: false, zeilen: 1 });
			bereich.dispatchEvent(new Event(art));
			await zeige({ zeilen: 30 });
			expect(bereich.scrollTop).toBe(0);
		}
	);

	it('rollt nur einmal: Danach gilt, wohin jemand rollt, auch wenn die Liste nachlädt', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false });
		bereich.scrollTop = 300;
		await zeige({ zeilen: 31 });
		expect(bereich.scrollTop).toBe(300);
	});

	it('zeigt das Ende, wenn die Liste kürzer geworden ist', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, zeilen: 10 });
		expect(bereich.scrollTop).toBe(500);
	});

	it('rollt nicht in einer anderen Liste als der, aus der die Einzelansicht aufging', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, liste: 'b' });
		expect(bereich.scrollTop).toBe(0);
	});

	it('lässt die nächste Seite in Ruhe, wenn jemand vor dem Laden weitergeht', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, zeilen: 1 });
		await zeige({ liste: 'b', zeilen: 30 });
		expect(bereich.scrollTop).toBe(0);
	});

	it('merkt sich beim nächsten Öffnen die neue Stelle', async () => {
		const { bereich, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, liste: 'b' });
		bereich.scrollTop = 400;
		await zeige({ offen: true });
		await zeige({ offen: false });
		expect(bereich.scrollTop).toBe(400);
	});

	it('endet mit dem Bauteil: Die nächste Seite beginnt, wo sie will', async () => {
		const { bereich, beende, zeige } = seite();
		bereich.scrollTop = 1800;
		await zeige({ offen: true });
		await zeige({ offen: false, zeilen: 1 });
		beende();
		bereich.append(...Array.from({ length: 40 }, () => document.createElement('p')));
		await new Promise((weiter) => setTimeout(weiter));
		expect(bereich.scrollTop).toBe(0);
	});

	// Aus der Bestellung geht die Buchakte auf und baut die Bestellhistorie ab: Danach steht die
	// Bestellung wieder offen da, und der nächste Schritt zurück führt an die alte Stelle der Liste.
	it('findet die Stelle auch wieder, wenn die Einzelansicht das Bauteil überlebt', async () => {
		const ablage = $state({ stand: 0 });
		const vorher = seite({ ablage });
		vorher.bereich.scrollTop = 1800;
		await vorher.zeige({ offen: true });
		vorher.beende();
		vorher.bereich.remove();

		const { bereich, zeige } = seite({ offen: true, ablage, gerollt: 700 });
		expect(bereich.scrollTop, 'die Einzelansicht beginnt oben').toBe(0);
		bereich.scrollTop = 300;
		await zeige({ offen: false });
		expect(bereich.scrollTop).toBe(1800);
	});

	it('tut ohne Hauptbereich nichts', () => {
		const zustand = $state({ offen: false });
		const beende = $effect.root(() => rollstandBehalten(() => zustand.offen));
		flushSync();
		zustand.offen = true;
		expect(() => flushSync()).not.toThrow();
		beende();
	});
});

import { describe, it, expect, vi } from 'vitest';
import { tastaturNavigation } from './tastaturNavigation.js';

/** @param {HTMLElement} node @param {string} key */
function taste(node, key) {
	node.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
}

// Bestands-Durchgang 10.09.2026: Die Aktion führte einen EIGENEN Index und setzte ihn nur
// zurück, wenn das Dropdown schloss. Kamen beim Weitertippen neue Treffer, setzte der
// Store seinen Index auf -1 (nichts markiert), das Dropdown blieb offen — die Aktion stand
// weiter auf dem alten Index. Enter öffnete dann den zweiten Schüler der NEUEN Liste,
// obwohl nichts markiert war, und die folgenden Buchscans liefen auf dessen Konto.
// Der markierte Index hat seitdem EINE Quelle: den Store.

/**
 * Der Aufrufer hält die Lage wie der Store der Theke: Was onIndexChange meldet, steht beim
 * nächsten Tastendruck darin.
 * @param {{ totalItems: number, isOpen?: boolean, selectedIndex?: number }} anfang
 */
function aufrufer({ totalItems, isOpen = true, selectedIndex = -1 }) {
	const node = document.createElement('input');
	const lage = {
		totalItems,
		isOpen,
		selectedIndex,
		onSelect: vi.fn(),
		onIndexChange: vi.fn((/** @type {number} */ i) => {
			lage.selectedIndex = i;
		}),
		onEscape: vi.fn()
	};
	return { node, lage, baueAb: tastaturNavigation(() => lage)(node) };
}

describe('tastaturNavigation', () => {
	it('Enter nach einer neuen Trefferliste wählt nichts, was nicht markiert ist', () => {
		const { node, lage, baueAb } = aufrufer({ totalItems: 5 });
		const { onSelect, onIndexChange } = lage;

		taste(node, 'ArrowDown');
		taste(node, 'ArrowDown');
		expect(onIndexChange).toHaveBeenLastCalledWith(1);

		// Neue Treffer: Der Store setzt auf -1, das Dropdown bleibt offen.
		Object.assign(lage, { totalItems: 4, selectedIndex: -1 });
		taste(node, 'Enter');
		expect(onSelect).not.toHaveBeenCalled();

		// Der nächste Pfeil beginnt oben, nicht beim alten Index.
		taste(node, 'ArrowDown');
		expect(onIndexChange).toHaveBeenLastCalledWith(0);
		baueAb();
	});

	it('Pfeil hoch geht zurück und vom Anfang ans Ende; andere Tasten bewegen nichts', () => {
		const { node, lage, baueAb } = aufrufer({ totalItems: 3, selectedIndex: 1 });
		const { onSelect, onIndexChange, onEscape } = lage;

		taste(node, 'ArrowUp');
		expect(onIndexChange).toHaveBeenLastCalledWith(0);
		taste(node, 'ArrowUp');
		expect(onIndexChange).toHaveBeenLastCalledWith(2);

		onIndexChange.mockClear();
		taste(node, 'a');
		expect(onIndexChange).not.toHaveBeenCalled();

		taste(node, 'Enter');
		expect(onSelect).toHaveBeenCalledWith(2);
		taste(node, 'Escape');
		expect(onEscape).toHaveBeenCalledOnce();
		baueAb();
	});

	// CI 11.09.2026: Jeder Pfeil plante einen Scroll-Timer, destroy räumte ihn nicht. Endete
	// die Testdatei vor Ablauf der 10 ms, lief er ohne jsdom — „document is not defined",
	// der ganze Lauf rot, obwohl alle Tests grün waren. Im Browser lief er nach dem Abbau
	// ins Leere.
	it('räumt den Scroll-Timer beim Abbau', () => {
		vi.useFakeTimers();
		try {
			const { node, baueAb } = aufrufer({ totalItems: 3 });
			taste(node, 'ArrowDown');
			taste(node, 'ArrowDown');
			expect(vi.getTimerCount(), 'ein Timer, nicht einer je Pfeil').toBe(1);
			baueAb();
			expect(vi.getTimerCount()).toBe(0);
		} finally {
			vi.useRealTimers();
		}
	});
});

// Bei geschlossener Liste gehören Pfeile und Enter dem Feld: Ein Pfeil markierte sonst unsichtbar
// einen Eintrag, und das Enter des nächsten Scans nähme ihn.
describe('tastaturNavigation: geschlossene Liste', () => {
	it('die Pfeile bewegen nichts, und Enter wählt nichts', () => {
		const { node, lage, baueAb } = aufrufer({ totalItems: 3, isOpen: false });

		taste(node, 'ArrowDown');
		taste(node, 'Enter');

		expect(lage.onIndexChange).not.toHaveBeenCalled();
		expect(lage.onSelect).not.toHaveBeenCalled();
		baueAb();
	});
});

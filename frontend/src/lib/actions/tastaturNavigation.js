/**
 * @typedef {Object} KeyboardNavParams
 * @property {number} totalItems
 * @property {boolean} isOpen
 * @property {number} selectedIndex Der markierte Index des Aufrufers (Store), -1 für keinen.
 * @property {function(number): void} onSelect
 * @property {function(number): void} onIndexChange
 * @property {function(): void} onEscape
 */

/**
 * `{@attach tastaturNavigation(() => ({ … }))}` — Pfeile, Enter und Escape in einer Trefferliste.
 *
 * Der markierte Index gehört dem Aufrufer: Mit einem zweiten hier stünde nach neuen Treffern
 * der Store auf -1 (nichts markiert), dieser aber auf dem alten, und Enter öffnete an der Theke
 * einen Schüler, der nicht markiert ist. Deshalb wird die Lage bei jedem Tastendruck neu gelesen.
 *
 * @param {() => KeyboardNavParams} lage
 * @returns {(node: HTMLElement) => () => void}
 */
export function tastaturNavigation(lage) {
	return (node) => {
		// Ein Timer, nicht einer je Pfeil: Der nächste Pfeil ersetzt den offenen, der Abbau räumt
		// ihn. Sonst liefe er nach dem Abbau weiter.
		/** @type {ReturnType<typeof setTimeout> | undefined} */
		let scrollTimer;

		/** @param {number} index */
		function markiere(index) {
			lage().onIndexChange(index);
			clearTimeout(scrollTimer);
			scrollTimer = setTimeout(() => {
				const el = document.getElementById(`dropdown-item-${lage().selectedIndex}`);
				if (el) el.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
			}, 10);
		}

		/** @param {KeyboardEvent} e */
		function beiTaste(e) {
			const { totalItems, isOpen, selectedIndex, onSelect, onEscape } = lage();
			if (!isOpen || totalItems === 0) return;

			if (e.key === 'ArrowDown') {
				e.preventDefault();
				markiere((selectedIndex + 1) % totalItems);
			} else if (e.key === 'ArrowUp') {
				e.preventDefault();
				markiere(selectedIndex <= 0 ? totalItems - 1 : selectedIndex - 1);
			} else if (e.key === 'Enter' && selectedIndex >= 0) {
				e.preventDefault();
				onSelect(selectedIndex);
			} else if (e.key === 'Escape') {
				onEscape();
			}
		}

		node.addEventListener('keydown', beiTaste);
		return () => {
			clearTimeout(scrollTimer);
			node.removeEventListener('keydown', beiTaste);
		};
	};
}

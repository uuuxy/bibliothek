// Langer Druck mit dem Finger. M3, Selection: „To select an item and enter selection mode, long
// press the item“. Dauer und Spielraum sind die von Android (ViewConfiguration: 400 ms, 8 dp).
const DAUER_MS = 400;
const SPIELRAUM_PX = 8;

/**
 * `{@attach langerDruck(() => tat)}` — führt nach einem langen Druck mit dem Finger die Tat aus;
 * ohne Tat geschieht nichts. Der Klick beim Loslassen und das Kontextmenü des Browsers entfallen:
 * Beides öffnete sonst, was gerade ausgewählt wurde.
 *
 * Die Tat wird erst beim Druck geholt. Stünde sie selbst im `{@attach}`, hinge ihr Wechsel alles
 * neu ein, und der Klick zu einem laufenden Druck käme durch.
 * @param {() => (() => void) | undefined} holeTat
 * @returns {(el: HTMLElement) => () => void}
 */
export function langerDruck(holeTat) {
	return (el) => {
		/** @type {ReturnType<typeof setTimeout> | undefined} */
		let uhr;
		let x = 0;
		let y = 0;
		let gedrueckt = false;

		const halt = () => {
			clearTimeout(uhr);
			uhr = undefined;
		};
		const ausloesen = () => {
			halt();
			gedrueckt = true;
			holeTat()?.();
		};
		/** @param {PointerEvent} e */
		const druck = (e) => {
			halt();
			gedrueckt = false;
			if (!holeTat() || e.pointerType !== 'touch' || !e.isPrimary) return;
			[x, y] = [e.clientX, e.clientY];
			uhr = setTimeout(ausloesen, DAUER_MS);
		};
		/** @param {PointerEvent} e Wer den Finger verschiebt, rollt die Seite. */
		const bewegt = (e) => {
			if (Math.hypot(e.clientX - x, e.clientY - y) > SPIELRAUM_PX) halt();
		};
		/** @param {Event} e Der Browser kann das Menü vor Ablauf der Zeit öffnen. */
		const menue = (e) => {
			if (uhr !== undefined) ausloesen();
			if (gedrueckt) e.preventDefault();
		};
		/** @param {MouseEvent} e Ein Klick ohne Zeiger (Tastatur, Programm) trägt detail 0 und bleibt. */
		const klick = (e) => {
			if (!gedrueckt || e.detail === 0) return;
			gedrueckt = false;
			e.preventDefault();
			e.stopPropagation();
		};

		/** @type {[string, (e: any) => void][]} */
		const hoerer = [
			['pointerdown', druck],
			['pointermove', bewegt],
			['pointerup', halt],
			['pointercancel', halt],
			['contextmenu', menue],
			['click', klick]
		];
		for (const [art, f] of hoerer) el.addEventListener(art, f, true);

		return () => {
			halt();
			for (const [art, f] of hoerer) el.removeEventListener(art, f, true);
		};
	};
}

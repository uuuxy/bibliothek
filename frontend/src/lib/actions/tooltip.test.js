import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { initTooltips } from './tooltip.js';

// Die Sprechblase hängt an document.body, nicht an ihrem Ziel. Verschwindet das Ziel unter
// dem ruhenden Zeiger — die Theke leert sich, der Sperrbildschirm kommt —, meldet der
// Browser kein Verlassen, und die Blase stünde ohne ihr Ziel da.
describe('Sprechblase: geht mit ihrem Ziel', () => {
	/** @type {() => void} */
	let abmelden;
	/** @type {ReturnType<typeof vi.fn>} */
	let zeigen;
	/** @type {ReturnType<typeof vi.fn>} */
	let verstecken;

	beforeEach(() => {
		vi.useFakeTimers();
		// jsdom kennt die Popover-API nicht; gezählt wird, was die Blase von ihr verlangt.
		zeigen = vi.fn();
		verstecken = vi.fn();
		Object.assign(HTMLElement.prototype, { showPopover: zeigen, hidePopover: verstecken });
		document.body.innerHTML =
			'<div id="rahmen"><table><tbody><tr id="zeile"><td><span id="titel" data-tip="Tintenherz · Funke · 5896">Tintenherz</span></td></tr></tbody></table></div>';
		abmelden = initTooltips();
	});
	afterEach(() => {
		abmelden();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	/** Zeigt auf den Titel und wartet die Verzögerung ab. */
	function zeigeAufTitel() {
		document.getElementById('titel')?.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
		vi.advanceTimersByTime(200);
		expect(zeigen).toHaveBeenCalledTimes(1);
		verstecken.mockClear();
	}

	it('die Zeile wird entfernt: die Blase schließt', async () => {
		zeigeAufTitel();
		document.getElementById('zeile')?.remove();
		await Promise.resolve();
		expect(verstecken).toHaveBeenCalled();
	});

	it('die Anwendung wird ausgeblendet (hidden, inert): die Blase schließt', async () => {
		zeigeAufTitel();
		document.getElementById('rahmen')?.setAttribute('hidden', '');
		await Promise.resolve();
		expect(verstecken).toHaveBeenCalled();
	});

	it('ändert sich nebenan etwas, bleibt sie stehen', async () => {
		zeigeAufTitel();
		document.body.appendChild(document.createElement('p'));
		await Promise.resolve();
		expect(verstecken).not.toHaveBeenCalled();
	});

	it('ein Ziel, das beim Ablauf der Verzögerung schon fort ist, bekommt keine Blase', () => {
		const titel = document.getElementById('titel');
		titel?.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
		document.getElementById('zeile')?.remove();
		vi.advanceTimersByTime(200);
		expect(zeigen).not.toHaveBeenCalled();
	});
});

// Wer sich mit der Tastatur durchtabbt, sieht die Beschriftung sofort. Ein Ziel ohne Beschriftung
// bekommt keine und wirft auch nichts.
describe('Sprechblase: Tastaturfokus', () => {
	/** @type {() => void} */
	let abmelden;
	/** @type {ReturnType<typeof vi.fn>} */
	let zeigen;

	beforeEach(() => {
		vi.useFakeTimers();
		zeigen = vi.fn();
		Object.assign(HTMLElement.prototype, { showPopover: zeigen, hidePopover: vi.fn() });
		document.body.innerHTML =
			'<button id="mit" data-tip="Exemplar löschen">x</button><button id="ohne">Speichern</button>';
		abmelden = initTooltips();
	});
	afterEach(() => {
		abmelden();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it('zeigt die Beschriftung ohne Verzögerung', () => {
		document.getElementById('mit')?.focus();

		expect(zeigen).toHaveBeenCalledTimes(1);
	});

	it('ein Fokus ohne Tastatur, etwa vom Dialog nach einem Mausklick, bekommt keine Blase', () => {
		const knopf = /** @type {HTMLElement} */ (document.getElementById('mit'));
		vi.spyOn(knopf, 'matches').mockImplementation(
			(s) => s !== ':focus-visible' && Element.prototype.matches.call(knopf, s)
		);

		knopf.focus();

		expect(zeigen).not.toHaveBeenCalled();
	});

	it('ein Ziel ohne Beschriftung bleibt ohne Blase und ohne Fehler', () => {
		/** @type {unknown[]} */
		const fehler = [];
		const merke = (/** @type {ErrorEvent} */ e) => fehler.push(e.error);
		window.addEventListener('error', merke);

		document.getElementById('ohne')?.focus();

		window.removeEventListener('error', merke);
		expect(fehler).toEqual([]);
		expect(zeigen).not.toHaveBeenCalled();
	});
});

// An gekürztem Text ist die Blase der Weg zum Rest; steht der Text ganz da, wiederholte sie ihn
// nur und bleibt weg. jsdom rechnet kein Layout, die Breiten setzt der Test.
describe('Sprechblase: gekürzter Text', () => {
	/** @type {() => void} */
	let abmelden;
	/** @type {ReturnType<typeof vi.fn>} */
	let zeigen;

	beforeEach(() => {
		vi.useFakeTimers();
		zeigen = vi.fn();
		Object.assign(HTMLElement.prototype, { showPopover: zeigen, hidePopover: vi.fn() });
		abmelden = initTooltips();
	});
	afterEach(() => {
		abmelden();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	/**
	 * @param {string} html
	 * @param {Record<string, [number, number]>} breiten Kennung → [sichtbare Breite, Breite des Inhalts]
	 */
	function zeigeAufTitel(html, breiten) {
		document.body.innerHTML = html;
		for (const [id, [sichtbar, inhalt]] of Object.entries(breiten)) {
			const el = /** @type {HTMLElement} */ (document.getElementById(id));
			Object.defineProperty(el, 'clientWidth', { configurable: true, value: sichtbar });
			Object.defineProperty(el, 'scrollWidth', { configurable: true, value: inhalt });
		}
		document.getElementById('titel')?.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
		vi.advanceTimersByTime(200);
	}

	it('steht der Titel ganz da, bleibt die Blase weg', () => {
		zeigeAufTitel('<span id="titel" data-tip="Tintenherz">Tintenherz</span>', {
			titel: [120, 120]
		});
		expect(zeigen).not.toHaveBeenCalled();
	});

	it('ist der Titel abgeschnitten, zeigt die Blase ihn ganz', () => {
		zeigeAufTitel('<span id="titel" data-tip="Tintenherz">Tintenherz</span>', { titel: [60, 120] });
		expect(zeigen).toHaveBeenCalledTimes(1);
	});

	it('kürzt die Zelle darüber mit Auslassungszeichen, zählt das auch', () => {
		zeigeAufTitel(
			'<div id="zelle" style="text-overflow: ellipsis"><span id="titel" data-tip="Tintenherz">Tintenherz</span></div>',
			{ zelle: [60, 120] }
		);
		expect(zeigen).toHaveBeenCalledTimes(1);
	});

	it('ein Bereich mit Bildlauf darüber schneidet nichts ab', () => {
		zeigeAufTitel(
			'<div id="bereich" style="overflow: auto"><span id="titel" data-tip="Tintenherz">Tintenherz</span></div>',
			{ bereich: [300, 900] }
		);
		expect(zeigen).not.toHaveBeenCalled();
	});

	it('sagt die Blase mehr als der Text, erscheint sie', () => {
		zeigeAufTitel('<span id="titel" data-tip="Tintenherz · Funke">Tintenherz</span>', {});
		expect(zeigen).toHaveBeenCalledTimes(1);
	});

	it('steht der Text nur für den Bildschirmleser da, erscheint sie', () => {
		zeigeAufTitel(
			'<button id="titel" data-tip="Löschen"><span id="leser" class="sr-only">Löschen</span></button>',
			{ leser: [1, 52] }
		);
		expect(zeigen).toHaveBeenCalledTimes(1);
	});
});

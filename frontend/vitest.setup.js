// Was jsdom fehlt, aber jeder Browser hat — hier einmal nachgereicht.
//
// jsdom kennt kein `scrollIntoView`. Eine Komponente, die den aktiven Eintrag sichtbar
// hält (SelectListe, tastaturNavigation), wirft damit in einem `$effect` — und zwar an der
// Zusammenfassung vorbei: Der Lauf druckt „… passed" und beendet sich trotzdem mit 1.
//
// Die Umgebung ist die richtige Stelle, nicht jede Testdatei für sich: Das hielte nur,
// solange jeder neue Test davon weiß. Wer eine Komponente rendert, soll nicht wissen
// müssen, wo jsdom Lücken hat.
import { afterAll, vi } from 'vitest';

if (!Element.prototype.scrollIntoView) {
	Element.prototype.scrollIntoView = vi.fn();
}

// jsdom kennt auch `animate` nicht: Jedes Bauteil mit `transition:` wirft sonst beim Rendern.
// Die Attrappe meldet die Animation gleich als beendet, der Übergang läuft damit durch. Was im
// Browser während des Ausblendens noch geschieht, zeigt erst eine mit Dauer
// (TitelVerwaltung.spaeteAntwort.test.js).
if (!Element.prototype.animate) {
	/** @type {any} */ (Element.prototype).animate = () => {
		/** @type {{ onfinish: (() => void) | null, cancel: () => void, currentTime: number, playState: string }} */
		const animation = { onfinish: null, cancel: () => {}, currentTime: 0, playState: 'finished' };
		queueMicrotask(() => animation.onfinish?.());
		return animation;
	};
}

// jsdom kennt auch `matchMedia` nicht; die Seitenleiste fragt damit nach der Fensterbreite.
// Die Attrappe verneint jede Abfrage. Ein Test, der eine Breite braucht, setzt seine eigene.
if (!window.matchMedia) {
	window.matchMedia = (abfrage) =>
		/** @type {any} */ (Object.assign(new EventTarget(), { matches: false, media: abfrage }));
}

// jsdom kennt auch `ResizeObserver` nicht; actions/resthoehe.js beobachtet damit, ob sich über
// einem Element etwas verschiebt. Die Attrappe beobachtet nichts: jsdom rechnet kein Layout.
if (!globalThis.ResizeObserver) {
	globalThis.ResizeObserver = class {
		observe = vi.fn();
		unobserve = vi.fn();
		disconnect = vi.fn();
	};
}

// jsdom führt keine aktiven Zeiger: Ein pointerdown aus dem Test macht seinen Zeiger nicht aktiv,
// und `setPointerCapture` wirft dann NotFoundError. Im Browser ist der Zeiger beim pointerdown
// aktiv; die Attrappe hält ihn ohne diese Prüfung fest (PassbildZuschnitt).
Element.prototype.setPointerCapture = vi.fn();

// Ein Zeitgeber, der beim Ende einer Testdatei noch aussteht, feuert nach dem Abbau von jsdom und
// greift ins Leere: „document is not defined“ färbt den ganzen Lauf rot und nennt die Testdatei, in
// der es zufällig geschah. Eine Regel je Testdatei hielte nur, solange jede davon weiß; ein Store
// kommt auch mittelbar in den Test (über uiStore.beimWechselZurTheke). Deshalb räumt die Umgebung
// nach der letzten Prüfung einer Datei alle offenen echten Zeitgeber ab.
const offeneZeitgeber = new Set();
const echtesSetTimeout = globalThis.setTimeout;
const echtesClearTimeout = globalThis.clearTimeout;
globalThis.setTimeout = /** @type {any} */ (
	(/** @type {Function} */ rueckruf, /** @type {number} */ ms, /** @type {any[]} */ ...werte) => {
		const handle = echtesSetTimeout(() => {
			offeneZeitgeber.delete(handle);
			rueckruf(...werte);
		}, ms);
		offeneZeitgeber.add(handle);
		return handle;
	}
);
globalThis.clearTimeout = /** @type {any} */ (
	(/** @type {any} */ handle) => {
		offeneZeitgeber.delete(handle);
		echtesClearTimeout(handle);
	}
);
afterAll(() => {
	for (const handle of offeneZeitgeber) echtesClearTimeout(handle);
	offeneZeitgeber.clear();
});

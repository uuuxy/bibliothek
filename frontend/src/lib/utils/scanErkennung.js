// Ein Handscanner ist eine Tastatur, die schneller tippt als ein Mensch und mit Enter endet.
// Steht der Fokus in einem Passwortfeld, ginge sein Scan als Passwort zum Server und zählte
// dort als Fehlversuch; nach fünf Scans wäre das Konto an diesem Rechner 15 Minuten gesperrt
// (internal/auth/fehlversuchsbremse.go). Erkannt wird der Scan an den Abständen der Tasten.

import { on } from 'svelte/events';

/** Ab so vielen Zeichen in Folge gilt eine schnelle Eingabe als Scan. */
export const SCAN_MINDESTZEICHEN = 6;

/**
 * Größter Abstand zwischen zwei Tasten eines Scans, das Enter eingeschlossen. Scanner tippen
 * im Abstand weniger Millisekunden; geübte Menschen brauchen je Taste das Doppelte bis
 * Vierfache dieser Grenze, und nicht sechsmal hintereinander weniger.
 */
export const SCAN_HOECHSTABSTAND_MS = 50;

// Umschalttasten begleiten Großbuchstaben und Sonderzeichen, auch beim Scanner.
const UMSCHALTTASTEN = new Set(['Shift', 'CapsLock', 'Alt', 'AltGraph', 'Control', 'Meta']);

/**
 * Ein getipptes Zeichen. Kürzel mit Strg, Alt oder Meta sind keins; ein Scanner schickt sie nicht.
 * Das keydown, mit dem Chrome ein Feld ausfüllt, hat keine Taste (key fehlt) und ist auch keins.
 * @param {KeyboardEvent} e
 */
function istZeichen(e) {
	return e.key?.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey;
}

/**
 * Zählt die Tastendrücke einer Eingabe mit und sagt beim Enter, ob ein Scanner sie getippt
 * hat. Eingefügter Text erzeugt keine Tastendrücke, vom Browser ausgefüllter höchstens ein
 * keydown ohne Taste; beides zählt nie als Scan, eine gehaltene Taste auch nicht.
 */
export function erzeugeScanErkennung() {
	let text = '';
	let letzte = 0;
	let begonnen = false;
	let gescannt = '';
	return /** @satisfies {object} */ ({
		/** Hat die letzte Taste eine neue Folge begonnen? Dann steht das Feld noch wie davor. */
		get begonnen() {
			return begonnen;
		},
		/** Was der Scan enthielt, dessen Enter zuletzt kam. */
		get gescannt() {
			return gescannt;
		},
		/**
		 * @param {KeyboardEvent} e
		 * @returns {boolean} true, wenn dieses Enter einen Scan beendet
		 */
		taste(e) {
			begonnen = false;
			if (UMSCHALTTASTEN.has(e.key)) return false;
			const schnell = e.timeStamp - letzte <= SCAN_HOECHSTABSTAND_MS;
			letzte = e.timeStamp;
			if (e.key === 'Enter') {
				const scan = text.length >= SCAN_MINDESTZEICHEN && schnell && !e.repeat;
				gescannt = scan ? text : '';
				text = '';
				return scan;
			}
			if (!istZeichen(e) || e.repeat) {
				text = '';
			} else if (schnell && text) {
				text += e.key;
			} else {
				text = e.key;
				begonnen = true;
			}
			return false;
		}
	});
}

/**
 * Hält das Enter eines Scans an, solange `gilt` ja sagt, und ruft beiScan mit der Nummer. Das Feld,
 * in das der Scanner getippt hat, steht danach wieder wie vor dem Scan; eines mit `data-nimmt-scan`
 * (eine Ausweisnummer) behält die gescannte Nummer. Für einen Zuhörer in der Capture-Phase, damit
 * das Enter abgefangen ist, bevor Feld oder Knopf es bekommen.
 *
 * Geht ein Fenster von selbst auf, während jemand scannt, hört er auf die ganze Seite: Gezählt wird
 * auch, was vor dem Aufgehen ins Feld dahinter ging, sonst gälte der Rest des Scans als getippt.
 * @param {() => boolean} gilt
 * @param {(nummer: string) => void} beiScan
 * @returns {(e: KeyboardEvent) => boolean} true, wenn die Taste angehalten ist
 */
export function erzeugeScanSchutz(gilt, beiScan) {
	const erkennung = erzeugeScanErkennung();
	/** @type {{ feld: HTMLInputElement | HTMLTextAreaElement, wert: string } | null} */
	let vorDemScan = null;
	return (e) => {
		const scan = erkennung.taste(e);
		// Beim ersten Zeichen einer Folge steht das Feld noch wie davor: Der Tastendruck kommt
		// vor dem Einsetzen.
		if (erkennung.begonnen) {
			const ziel = e.target;
			const istFeld = ziel instanceof HTMLInputElement || ziel instanceof HTMLTextAreaElement;
			vorDemScan = istFeld ? { feld: ziel, wert: ziel.value } : null;
		}
		if (!scan || !gilt()) return false;
		e.preventDefault();
		e.stopPropagation();
		if (vorDemScan?.feld.isConnected && !('nimmtScan' in vorDemScan.feld.dataset)) {
			vorDemScan.feld.value = vorDemScan.wert;
			// Die Bindung des Felds liest den Wert beim input-Ereignis.
			vorDemScan.feld.dispatchEvent(new Event('input', { bubbles: true }));
		}
		vorDemScan = null;
		beiScan(erkennung.gescannt);
		return true;
	};
}

/**
 * `{@attach scanSchutz(beiScan)}` an einer Maske, die Enter abschickt: Das Enter eines Scans schickt
 * sie nicht ab und drückt keinen Knopf darin (erzeugeScanSchutz).
 * @param {() => void} [beiScan]
 * @returns {(node: HTMLElement) => () => void}
 */
export function scanSchutz(beiScan) {
	return (node) => {
		const beiTaste = erzeugeScanSchutz(
			() => true,
			() => beiScan?.()
		);
		node.addEventListener('keydown', beiTaste, true);
		return () => node.removeEventListener('keydown', beiTaste, true);
	};
}

// Die einzeiligen Felder, aus denen Enter ein Formular abschickt (HTML Standard, 4.10.22.2
// „Implicit submission"). Mehrzeilige Felder, Kästchen und Knöpfe nutzen Enter selbst.
const EINZEILIG = new Set([
	'text',
	'search',
	'tel',
	'url',
	'email',
	'password',
	'date',
	'month',
	'week',
	'time',
	'datetime-local',
	'number'
]);

/**
 * `{@attach enterSpeichert(speichern)}` an einer Maske ohne <form>: Enter in einem einzeiligen Feld
 * speichert, wie ein Formular des Browsers es abschickte. Nimmt ein Feld Enter selbst
 * (preventDefault, etwa die ISBN-Abfrage oder ui/ChipFeld), bleibt es dabei, ebenso in einem
 * Dialog über der Maske. Das Enter am Ende eines Scans speichert nie.
 *
 * `on` statt addEventListener: Svelte hängt die onkeydown der Felder an die Wurzel der Seite.
 * Mit `on` laufen sie vor diesem Lauscher, und ihr preventDefault ist hier schon zu sehen.
 * @param {() => void} speichern
 * @returns {(node: HTMLElement) => () => void}
 */
export function enterSpeichert(speichern) {
	return (node) => {
		const erkennung = erzeugeScanErkennung();
		return on(node, 'keydown', (e) => {
			const scan = erkennung.taste(e);
			const ziel = e.target;
			if (e.key !== 'Enter' || scan || e.defaultPrevented) return;
			if (!(ziel instanceof HTMLInputElement) || !EINZEILIG.has(ziel.type)) return;
			const dialog = ziel.closest('[role="dialog"]');
			if (dialog && node.contains(dialog)) return;
			e.preventDefault();
			speichern();
		});
	};
}

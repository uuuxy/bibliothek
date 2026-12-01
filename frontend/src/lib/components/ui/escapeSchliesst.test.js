import { describe, it, expect, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { escapeSchliesst } from './escapeSchliesst.js';
import {
	ohneKommentare,
	srcRoot,
	sammleQuelldateien,
	relPfad,
	vergleicheMitBestand
} from '../../hygiene-quellen.js';

/** @param {string} key */
function taste(key) {
	window.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
}

describe('escapeSchliesst', () => {
	it('schließt bei Escape und lässt andere Tasten in Ruhe', () => {
		const zu = vi.fn();
		const a = escapeSchliesst(document.createElement('div'), zu);

		taste('Enter');
		expect(zu).not.toHaveBeenCalled();
		taste('Escape');
		expect(zu).toHaveBeenCalledTimes(1);

		a.destroy();
		taste('Escape');
		expect(zu, 'nach destroy hört der Dialog nicht mehr zu').toHaveBeenCalledTimes(1);
	});

	// Der Fall, an dem eine naive Fassung scheitert: „Gebühr wirklich stornieren?" liegt
	// über der Gebührenliste. Ein Escape ist EIN Tastendruck — es darf nicht zwei Dialoge
	// schließen und den Anwender vor einem Bildschirm zurücklassen, den er nicht verlassen
	// wollte.
	it('nur der oberste Dialog reagiert', () => {
		const unten = vi.fn();
		const oben = vi.fn();
		const u = escapeSchliesst(document.createElement('div'), unten);
		const o = escapeSchliesst(document.createElement('div'), oben);

		taste('Escape');
		expect(oben).toHaveBeenCalledTimes(1);
		expect(unten).not.toHaveBeenCalled();

		o.destroy();
		taste('Escape');
		expect(unten, 'nach dem Schließen des oberen ist der untere dran').toHaveBeenCalledTimes(1);
		u.destroy();
	});

	// Ein offenes Auswahlfeld IM Dialog verbraucht die Taste.
	//
	// Fund: `ui/Select` schließt mit Escape seine Liste und ruft
	// preventDefault. Dieser Lauscher hängt am window und kam danach trotzdem dran —
	// EIN Tastendruck schloss die Liste UND den ganzen Dialog, und die halb ausgefüllte
	// Eingabe war weg. Wer eine Auswahl wieder zuklappt, will nicht das Formular
	// verlieren.
	it('lässt den Dialog offen, wenn ein Bauteil darin die Taste schon verarbeitet hat', () => {
		const zu = vi.fn();
		const a = escapeSchliesst(document.createElement('div'), zu);

		const e = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
		e.preventDefault(); // so wie ui/Select es tut, bevor das Ereignis das window erreicht
		window.dispatchEvent(e);
		expect(zu, 'die Taste war schon verbraucht').not.toHaveBeenCalled();

		// Gegenprobe: ein unverbrauchtes Escape schließt weiterhin.
		taste('Escape');
		expect(zu).toHaveBeenCalledTimes(1);
		a.destroy();
	});

	it('nimmt einen ausgetauschten Schließweg an', () => {
		const alt = vi.fn();
		const neu = vi.fn();
		const a = escapeSchliesst(document.createElement('div'), alt);
		a.update?.(neu);

		taste('Escape');
		expect(alt).not.toHaveBeenCalled();
		expect(neu).toHaveBeenCalledTimes(1);
		a.destroy();
	});
});

// Ratsche: Wer ein Overlay baut, gibt ihm einen Tastaturweg hinaus. Am 05.09.2026 hatte
// KEINES der elf selbstgebauten Overlays einen — nur `Dialog.svelte` und, in eigener
// Handarbeit, `KlassensatzZuweisenDialog`. Beide benutzen jetzt dieselbe Aktion.
const KEIN_DIALOG = [
	// Ladeschleier über der ganzen Anwendung; er hat keinen Ausgang, er wartet.
	'src/App.svelte',
	// Der Flur-Monitor IST der Bildschirm, kein Overlay über etwas anderem.
	'src/lib/monitor/Monitor.svelte',
	// Sperrbildschirm: Escape darf ihn gerade NICHT schließen — das ist sein Zweck.
	'src/lib/components/auth/Sperrbildschirm.svelte'
];

// Zweite Form derselben Regel: Ein Bauteil, das Escape am Fenster selbst behandelt
// (`<svelte:window onkeydown>`), schließt sich, und der globale Kurzbefehl in Router.svelte
// springt zusätzlich an die Theke. preventDefault hilft dort nicht: Der Router hört auf
// demselben Ziel und ist als Erster eingehängt, er hat schon entschieden. Nur der Stapel von
// escapeSchliesst sagt es ihm vorher.
const ESCAPE_OHNE_ANSPRUCH = [
	// Der globale Kurzbefehl selbst — er IST der Empfänger, er meldet nichts weiter.
	'src/lib/Router.svelte'
];

/**
 * Nimmt das Bauteil Escape am Fenster, ohne es über escapeSchliesst anzumelden?
 *
 * Nur das FENSTER zählt hier. Ein Lauscher am Element (eine Tabellenzelle, ein Dialoginhalt)
 * kann die Weitergabe stoppen, bevor sie das Fenster erreicht — `stopPropagation` reicht dort.
 * Am Fenster selbst nützt es nichts. Ohne diese Verengung meldete die Ratsche
 * LmfPlanKlassenZelle.svelte, die Escape korrekt an der Zelle abfängt.
 *
 * Sieht nicht: einen Lauscher in einem Modul (.js) und ein Escape, das anders geschrieben ist.
 * @param {string} quelle
 */
function nimmtEscapeAmFenster(quelle) {
	const q = ohneKommentare(quelle);
	if (q.includes('escapeSchliesst') || !q.includes("'Escape'")) return false;
	const fenster = q.match(/<svelte:window\b[\s\S]*?\/>/g) ?? [];
	return (
		fenster.some((m) => m.includes('onkeydown')) || q.includes("window.addEventListener('keydown'")
	);
}

describe('Escape-Hygiene: wer die Taste am Fenster nimmt, meldet sich beim Stapel an', () => {
	it('erkennt beide Schreibweisen, auch mit preventDefault, und lässt die übrigen in Ruhe', () => {
		const handler = "(e) => { if (e.key !== 'Escape') return; offen = false; e.preventDefault(); }";
		expect(nimmtEscapeAmFenster(`<svelte:window onkeydown={${handler}} />`)).toBe(true);
		expect(
			nimmtEscapeAmFenster(`<script>const f = ${handler};</script><svelte:window onkeydown={f} />`)
		).toBe(true);
		expect(nimmtEscapeAmFenster(`window.addEventListener('keydown', ${handler});`)).toBe(true);

		expect(nimmtEscapeAmFenster(`<td onkeydown={${handler}}>`)).toBe(false);
		expect(nimmtEscapeAmFenster("<svelte:window onpointerdown={f} /> 'Escape'")).toBe(false);
		expect(
			nimmtEscapeAmFenster(`<svelte:window onkeydown={${handler}} /><div use:escapeSchliesst={z}>`)
		).toBe(false);
		expect(nimmtEscapeAmFenster("<!-- 'Escape' --><svelte:window onkeydown={f} />")).toBe(false);
	});

	it('jedes eigene Escape läuft über escapeSchliesst (oder steht begründet in der Liste)', () => {
		const ohne = sammleQuelldateien(srcRoot)
			.filter((f) => f.endsWith('.svelte'))
			.filter((f) => nimmtEscapeAmFenster(readFileSync(f, 'utf8')))
			.map(relPfad)
			.sort();

		const { neu, inzwischenSauber } = vergleicheMitBestand(ohne, ESCAPE_OHNE_ANSPRUCH);

		expect(
			neu,
			'Dieses Bauteil nimmt Escape am Fenster, ohne sich anzumelden — der globale Kurzbefehl ' +
				'feuert zusätzlich, und die Ansicht springt an die Theke. `use:escapeSchliesst` an das ' +
				'Overlay (Vorbild: designer/VorlagenGalerie.svelte).\n' +
				neu.join('\n')
		).toEqual([]);

		expect(
			inzwischenSauber,
			'Die Ausnahmeliste führt etwas, das es nicht mehr gibt oder das inzwischen meldet — austragen.'
		).toEqual([]);
	});
});

describe('Overlay-Hygiene', () => {
	it('jedes Overlay hat einen Weg mit der Tastatur hinaus', () => {
		const ohne = sammleQuelldateien(srcRoot)
			.filter((f) => f.endsWith('.svelte'))
			.filter((f) => {
				const q = readFileSync(f, 'utf8');
				return (
					q.includes('fixed inset-0') &&
					!q.includes('escapeSchliesst') &&
					!/from '.*Modal\.svelte'/.test(q)
				);
			})
			.map(relPfad)
			.sort();

		const { neu, inzwischenSauber } = vergleicheMitBestand(ohne, KEIN_DIALOG);

		expect(
			neu,
			'Neues Overlay ohne Tastaturweg hinaus. Der Klick auf den Hintergrund ist keiner. ' +
				'`use:escapeSchliesst={schliessen}` oder `Dialog.svelte` — und wenn es wirklich kein ' +
				'Dialog ist, gehört es mit Begründung in KEIN_DIALOG.\n' +
				neu.join('\n')
		).toEqual([]);

		expect(
			inzwischenSauber,
			'Die Ausnahmeliste führt etwas, das es nicht mehr gibt oder das inzwischen einen ' +
				'Tastaturweg hat — bitte austragen.'
		).toEqual([]);
	});
});

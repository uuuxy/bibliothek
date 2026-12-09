import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad, koepfe } from './hygiene-quellen.js';

// Sechste Struktur-Invariante, gleiche Bauart wie die Farb- und Symbol-Ratschen:
// Suchfelder kommen aus einem Bauteil, nicht aus der Zwischenablage.
//
// Warum es diese Ratsche gibt (10.08.2026): Zwei Bildschirme lagen nebeneinander —
// „die omnibox bei mein portal und katalog ist eine komplett andere". Gemessen stimmte das
// an sieben Werten gleichzeitig: Höhe, Radius, Fläche, Fokusfarbe, Schriftgröße,
// Platzhaltertext und Leerzustand. Nichts davon war je entschieden worden. Es war kopiert
// und dann auseinandergelaufen — zehn Fundstellen, keine zwei gleich.
//
// Zwei Bauteile, weil es zwei Rollen gibt:
//   * components/ui/Suchpille.svelte — 48 px, rund, gefüllt. Das Werkzeug einer ganzen
//     Seite (Kiosk, Medienkatalog, Portal, OPAC). Bewusst neben der Control-Skala.
//   * components/ui/Suchfeld.svelte  — 36 px, eckig. Steht IN einer Werkzeugleiste neben
//     Knöpfen und Auswahlfeldern und teilt deren Grundlinie.

/**
 * Ein <input> oder ui/Feld gilt als Suchfeld, wenn es `type="search"` trägt oder sein
 * Platzhalter oder aria-label nach Suchen oder Filtern klingt — und es kein Ankreuzfeld, Datum
 * oder Zahlenfeld ist.
 *
 * Text und Typ, denn jedes allein sieht nur einen Teil: Die Hälfte der ersten Fundstellen stand
 * auf `type="text"`, und ein Feld mit `type="search"` braucht kein Wort vom Suchen. ui/Feld zählt
 * mit, weil das Suchfeld im Portal eines war und nur deshalb ungesehen blieb. Den Kopf liest
 * koepfe() bis zu seinem „>“, auch hinter onclick={() => …}.
 *
 * Der erste Anlauf suchte nach der Silbe „uch" und fing damit drei Felder, die nichts mit
 * Suche zu tun haben: „Buch auswählen" (ein Ankreuzfeld), „z. B. BIB Jugendbuch" und
 * „braucht es dringend für Referat". Ein Detektor mit Fehltreffern ist schlimmer als
 * keiner — man gewöhnt sich an rote Meldungen und liest sie irgendwann nicht mehr.
 */
const KEIN_TEXTFELD = /\btype="(?:checkbox|radio|date|number|file|hidden|color|range)"/;
const SUCHTEXT = /\b(?:placeholder|aria-label|etikett)="[^"]*(?:[Ss]uch|[Ff]ilter)[^"]*"/;

/** Die Köpfe der Suchfelder einer Quelle. @param {string} quelle */
const suchfelder = (quelle) =>
	['input', 'Feld']
		.flatMap((tag) => koepfe(quelle, tag))
		.filter((k) => !KEIN_TEXTFELD.test(k) && (/\btype="search"/.test(k) || SUCHTEXT.test(k)));

// ── Ratsche ─────────────────────────────────────────────────────────────────
// Diese Zahl darf NUR sinken. Wer eine Fundstelle auf ein Bauteil umstellt, trägt den
// neuen Stand hier ein — der Test sagt einem die Zahl.
//
// Seit dem 11.08.2026 steht sie auf NULL: Es gibt im ganzen Projekt kein handgebautes
// Suchfeld mehr. Ab hier ist die Ratsche keine Schuldenliste mehr, sondern eine Regel —
// wer eines hinzufügt, sieht sofort Rot.
const HANDGEBAUT_BESTAND = 0;

/**
 * Bewusste Ausnahmen. Jede braucht einen Grund, den das Bauteil nicht ausdrücken kann —
 * „sonst ist es rot" zählt nicht.
 */
// Die Kiosk-Omnibox taucht hier gar nicht auf: Ihr Platzhalter ist ein Ausdruck
// (`placeholder={isActive ? … : …}`), kein Literal. Sie ist trotzdem kein blinder Fleck —
// e2e/suchpille-einheitlich.spec.js misst sie im Browser gegen die Pille.
/** @type {{ datei: string, grund: string }[]} */
const AUSNAHMEN = [];

/** Zählt handgebaute Suchfelder je Datei. */
function zaehleProDatei() {
	/** @type {{ datei: string, treffer: number }[]} */
	const out = [];
	for (const f of sammleQuelldateien(srcRoot)) {
		const pfad = relPfad(f);
		if (AUSNAHMEN.some((a) => a.datei === pfad)) continue;
		// Die Bauteile selbst enthalten naturgemäß ein solches <input>.
		if (pfad.endsWith('ui/Suchpille.svelte') || pfad.endsWith('ui/Suchfeld.svelte')) continue;

		const treffer = suchfelder(readFileSync(f, 'utf8')).length;
		if (treffer > 0) out.push({ datei: pfad, treffer });
	}
	return out.sort((a, b) => b.treffer - a.treffer);
}

describe('Suchfeld-Hygiene', () => {
	it('baut keine neuen Suchfelder von Hand (sie kommen aus Suchpille/Suchfeld)', () => {
		const proDatei = zaehleProDatei();
		const summe = proDatei.reduce((n, e) => n + e.treffer, 0);
		const liste = proDatei.map((e) => `  ${String(e.treffer).padStart(3)}  ${e.datei}`).join('\n');

		expect(
			summe,
			`Neue handgebaute Suchfelder: ${summe} statt ${HANDGEBAUT_BESTAND}.\n` +
				`Suchfelder kommen aus einem Bauteil:\n` +
				`  Werkzeug der Seite (48 px, Pille)   components/ui/Suchpille.svelte\n` +
				`  Feld in einer Werkzeugleiste (36 px) components/ui/Suchfeld.svelte\n` +
				`Offene Fundstellen:\n${liste}`
		).toBeLessThanOrEqual(HANDGEBAUT_BESTAND);

		expect(
			summe,
			`${HANDGEBAUT_BESTAND - summe} Fundstelle(n) sind umgestellt — danke.\n` +
				`Bitte HANDGEBAUT_BESTAND in dieser Datei auf ${summe} setzen, damit die Ratsche greift.`
		).toBe(HANDGEBAUT_BESTAND);
	});

	it('erkennt ein handgebautes Suchfeld und verwechselt es nicht mit anderen Feldern', () => {
		// Gegenprobe am DETEKTOR, nicht am Bestand.
		//
		// Der erste Anlauf prüfte, ob die beiden Bauteile selbst dem Muster entsprechen —
		// sie tun es nicht, denn dort steht `placeholder={platzhalter}` als Bindung und kein
		// Literal. Genau richtig fürs Zählen, als Gegenprobe aber unbrauchbar. Und eine
		// Gegenprobe an einer echten Fundstelle veraltet, sobald diese umgestellt wird.
		// Also feste Beispiele, die unabhängig vom Zustand des Baums gelten.
		const trefferMuss = [
			'<input type="search" placeholder="Schüler suchen …" />',
			'<input type="text" aria-label="Klasse suchen" bind:value={q} />',
			'<input\n\ttype="text"\n\tplaceholder="In 12 Titeln filtern …"\n/>', // mehrzeilig
			'<input oninput={(e) => (q = e.target.value)} placeholder="Schüler suchen" />',
			'<Feld type="search" placeholder="Titel, ISBN, Autor oder Fach" bind:value={q} />',
			'<Feld etikett="Klasse" placeholder="Klasse filtern" />'
		];
		for (const beispiel of trefferMuss) {
			expect(suchfelder(beispiel).length, `nicht erkannt: ${beispiel}`).toBe(1);
		}

		// Die drei Fehltreffer des ersten Anlaufs stehen hier als feste Beispiele: Sie sollen
		// nie wieder durchrutschen, auch wenn die echten Fundstellen einmal verschwinden.
		const trefferDarfNicht = [
			'<input type="text" placeholder="Vorname" />',
			'<input type="date" aria-label="Rückgabedatum" />',
			'<input type="checkbox" aria-label="Buch auswählen" />',
			'<input type="text" placeholder="z. B. BIB Jugendbuch" />',
			'<input type="text" placeholder="z.B. Braucht es dringend für Referat" />',
			'<textarea placeholder="Notiz zur Suche"></textarea>', // kein <input>
			'<Feld type="text" etikett="Vorname" placeholder="z. B. Lena" />',
			'<Feld type="date" etikett="Rückgabe" aria-label="Rückgabe suchen" />',
			'<Feldgruppe placeholder="Suche" />' // ein anderes Bauteil
		];
		for (const beispiel of trefferDarfNicht) {
			expect(suchfelder(beispiel).length, `fälschlich erkannt: ${beispiel}`).toBe(0);
		}
	});
});

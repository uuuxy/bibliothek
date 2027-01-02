// Geometrie des Monatsverlaufs in Einheiten der viewBox (1 Einheit = 1 CSS-Pixel): Achse,
// Balkenpaare und die Linie des Vorjahrs. Reine Rechnung, damit die Komponente nur zeichnet.

/** @typedef {{ monat: string, ausleihen: number, rueckgaben: number, ausleihen_vorjahr: number }} TrendPunkt */

const MONATE_KURZ = 'Jan Feb Mär Apr Mai Jun Jul Aug Sep Okt Nov Dez'.split(' ');
/** @param {string} ym  "2026-07" → "Jul" */
export const monatKurz = (ym) => MONATE_KURZ[Number(ym.split('-')[1]) - 1] ?? ym;
/** @param {string} ym  "2026-07" → "2026" */
export const jahr = (ym) => ym.split('-')[0];

export const M = { top: 10, right: 8, bottom: 22, left: 44 };
/** Platz für einen Monatsnamen samt Abstand zum nächsten (11 px Schrift). */
const NAME_BREIT = 26;

/** „Schöne" Schrittweite (1/2/5·10ⁿ), nie unter 1: Ausleihen sind ganze Zahlen. @param {number} max */
function niceStep(max) {
	const raw = max / 4;
	const pow = Math.pow(10, Math.floor(Math.log10(raw)));
	const n = raw / pow;
	const schritt = [1, 2, 5].find((s) => n <= s) ?? 10;
	return Math.max(1, schritt * pow);
}

/**
 * Die Achse reicht auch über die Linie des Vorjahrs, sonst liefe sie oben aus der Fläche.
 * @param {TrendPunkt[]} daten @param {number} VBW @param {number} VBH
 */
export function verlaufGeometrie(daten, VBW, VBH) {
	const plotW = Math.max(1, VBW - M.left - M.right);
	const plotH = Math.max(1, VBH - M.top - M.bottom);
	const baselineY = M.top + plotH;
	const maxVal = Math.max(
		1,
		...daten.flatMap((d) => [d.ausleihen, d.rueckgaben, d.ausleihen_vorjahr])
	);
	const step = niceStep(maxVal);
	const yMax = Math.ceil(maxVal / step) * step;
	const y = (/** @type {number} */ v) => baselineY - (v / yMax) * plotH;

	const yTicks = [];
	for (let v = 0; v <= yMax + 1e-9; v += step) yTicks.push({ val: v, y: y(v) });

	const groupW = plotW / (daten.length || 1);
	const barW = Math.min(18, groupW * 0.22);
	const gap = 3; // 2px+ Surface-Gap zwischen benachbarten Balken (Mark-Spec)
	const pairW = barW * 2 + gap;
	// Ist ein Monat schmaler als sein Name, steht nur jeder zweite oder dritte da, der jüngste immer
	// (Material, Data visualization: „Don’t overload the chart with numerous axis labels“).
	const namenSchritt = Math.ceil(NAME_BREIT / groupW);
	const groups = daten.map((d, i) => {
		const cx = M.left + groupW * (i + 0.5);
		const x1 = cx - pairW / 2;
		const yA = y(d.ausleihen);
		const yR = y(d.rueckgaben);
		return {
			i,
			...d,
			cx,
			groupX: M.left + groupW * i,
			groupW,
			mitName: (daten.length - 1 - i) % namenSchritt === 0,
			barA: { x: x1, y: yA, h: baselineY - yA, w: barW },
			barR: { x: x1 + barW + gap, y: yR, h: baselineY - yR, w: barW },
			vorjahrY: y(d.ausleihen_vorjahr)
		};
	});
	return { plotW, plotH, baselineY, yTicks, groups };
}

/**
 * Linke Kante der Einblendung: mittig über dem Monat, am Rand aber ganz in der Fläche. Mittig über
 * dem letzten Monat ragte sie rechts hinaus.
 * @param {number} cx Mitte des Monats @param {number} breite der Einblendung @param {number} flaeche Breite der Fläche
 */
export const einblendungLinks = (cx, breite, flaeche) =>
	Math.max(0, Math.min(cx - breite / 2, flaeche - breite));

/** Balken mit nur oben gerundeten Ecken, an der Baseline verankert (Mark-Spec). */
export function barPath(/** @type {{x:number,y:number,w:number,h:number}} */ b) {
	if (b.h <= 0.5) return ''; // Nullwert → nichts zeichnen
	const r = Math.min(2.5, b.w / 2, b.h);
	const bottom = b.y + b.h;
	return `M${b.x},${bottom} L${b.x},${b.y + r} Q${b.x},${b.y} ${b.x + r},${b.y} L${b.x + b.w - r},${b.y} Q${b.x + b.w},${b.y} ${b.x + b.w},${b.y + r} L${b.x + b.w},${bottom} Z`;
}

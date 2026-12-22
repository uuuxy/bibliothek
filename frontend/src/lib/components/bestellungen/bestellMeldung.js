// Was „Bestellung auslösen“ sagt: vorher die Rückfrage mit dem, was hinausgeht, danach die Meldung.
// Je Topf geht eine Bestellung hinaus, gemeldet wird in einer Snackbar für alle, weil eine zweite
// die erste ersetzte.
import { anzahlText, formatEuro, verbindeSaetze } from '../../utils/format.js';

/** Höchstens drei Töpfe, also höchstens drei Mails. @type {Record<number, string>} */
export const ZAHLWORT = { 2: 'zwei', 3: 'drei' };

/**
 * Die Rückfrage vor dem Senden. Die Mail an den Händler lässt sich nicht zurückholen; das Fenster
 * nennt deshalb in Zeilen die Adresse, an die sie geht, den Topf, die Exemplare und die Summe, bei
 * mehreren Töpfen je Topf eine Zeile, denn je Topf geht eine Mail hinaus (M3 Dialogs: „Basic
 * dialogs can give people the ability to provide confirmation of a choice before committing to
 * it“). Ohne Preiserfassung fehlt die Summe wie in der Zusammenfassung.
 * @param {{ selectedSupplier: { name: string, email: string } | null, gruppen: { label: string, menge: number, netto: number }[], total: number, totalQty: number, preiseErfassen: boolean }} stand
 * @returns {import('../../stores/bestaetigung.svelte.js').Rueckfrage}
 */
export function bestellFrage({
	selectedSupplier: lieferant,
	gruppen,
	total,
	totalQty,
	preiseErfassen
}) {
	const an = { name: 'An', wert: lieferant?.email ?? '' };
	if (gruppen.length > 1) {
		const zahl = ZAHLWORT[gruppen.length] ?? String(gruppen.length);
		return {
			titel: `Bestellungen an ${lieferant?.name} senden?`,
			text: `${zahl[0].toUpperCase()}${zahl.slice(1)} Mails, je Topf eine`,
			zeilen: [
				an,
				...gruppen.map((g) => {
					const exemplare = anzahlText(g.menge, 'Exemplar', 'Exemplare');
					return {
						name: g.label,
						wert: preiseErfassen ? `${exemplare} · ${formatEuro(g.netto)}` : exemplare
					};
				})
			],
			aktion: 'Bestellungen senden'
		};
	}
	return {
		titel: `Bestellung an ${lieferant?.name} senden?`,
		zeilen: [
			an,
			{ name: 'Topf', wert: gruppen[0]?.label ?? '' },
			{ name: 'Umfang', wert: anzahlText(totalQty, 'Exemplar', 'Exemplare') },
			...(preiseErfassen ? [{ name: 'Summe', wert: formatEuro(total) }] : [])
		],
		aktion: 'Bestellung senden'
	};
}

/**
 * Der Satz zur Bestellung eines Topfs: was der Server meldet und, wenn er sie nennt, die Zahl der
 * reservierten Barcodes.
 * @param {string} topf @param {string | undefined} meldung @param {number | undefined} menge
 */
export function topfSatz(topf, meldung, menge) {
	const info = menge == null ? '' : `${anzahlText(menge, 'Barcode', 'Barcodes')} reserviert`;
	return `${topf}: ${verbindeSaetze(meldung ?? 'Bestellung ausgelöst', info)}`;
}

/**
 * Die Sätze aller Töpfe in einer Meldung. Gingen mehrere Bestellungen hinaus, steht ihre
 * Gesamtzahl vorn: Sonst hält man die Zahl des ersten Topfs für die der ganzen Bestellung.
 * @param {{ satz: string, menge?: number }[]} meldungen
 */
export function bestellMeldung(meldungen) {
	const mengen = meldungen.flatMap((m) => m.menge ?? []);
	const summe = mengen.reduce((a, b) => a + b, 0);
	const gesamt = mengen.length > 1 ? `${anzahlText(summe, 'Exemplar', 'Exemplare')} bestellt` : '';
	return verbindeSaetze(gesamt, ...meldungen.map((m) => m.satz));
}

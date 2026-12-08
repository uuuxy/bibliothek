// utils/zettelDruck.js
// Gerüst für Zettel: je Eintrag ein Blatt, das auf dem zurückgelegten Stapel liegt. Oben groß,
// für wen der Stapel ist, darunter das Buch und die Angaben. Wie listenDruck.js maskiert das
// Gerüst jede Einsetzstelle selbst; gedruckt wird über dessen druckeDokument.

import { escapeHtml } from './escapeHtml.js';

const STIL = `
  body { font-family: system-ui, -apple-system, sans-serif; margin: 0; color: #1e293b; }
  section { break-after: page; }
  section:last-child { break-after: auto; }
  h1 { font-size: 3.5rem; line-height: 1.1; margin: 0 0 1.5rem 0; overflow-wrap: anywhere; }
  p { font-size: 1.25rem; margin: 0 0 0.5rem 0; overflow-wrap: anywhere; }
  p.titel { font-size: 1.75rem; font-weight: 600; margin-bottom: 1rem; }
  @media print { @page { margin: 1.5cm; } }
`;

/**
 * @typedef {{ gross: string, titel: string, zeilen: string[] }} Zettel
 *   `gross` steht oben (die Klasse), `titel` darunter; leere Zeilen fallen weg.
 */

/** @param {Zettel} zettel */
function blattHtml({ gross, titel, zeilen }) {
	const rest = zeilen
		.filter(Boolean)
		.map((z) => `\n    <p>${escapeHtml(z)}</p>`)
		.join('');
	return `
  <section>
    <h1>${escapeHtml(gross)}</h1>
    <p class="titel">${escapeHtml(titel)}</p>${rest}
  </section>`;
}

/**
 * @param {{ fenstertitel: string, zettel: Zettel[] }} druck
 * @returns {string} Vollständiges HTML-Dokument, ein Blatt je Zettel
 */
export function baueZettelDruckHtml({ fenstertitel, zettel }) {
	return `<!DOCTYPE html>
<html>
<head>
  <title>${escapeHtml(fenstertitel)}</title>
  <style>${STIL}</style>
</head>
<body>${zettel.map(blattHtml).join('')}
</body>
</html>`;
}

/**
 * „Angefragt von Frau Muster am …“: wer den Stapel wollte und seit wann.
 * @param {string} verb „Angefragt" oder „Gemeldet"
 * @param {string | undefined} von
 * @param {string | undefined} datum schon als Text
 */
export function werUndWann(verb, von, datum) {
	if (!von && !datum) return '';
	return [verb, von ? `von ${von}` : '', datum ? `am ${datum}` : ''].filter(Boolean).join(' ');
}

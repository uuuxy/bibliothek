// utils/zettelDruck.js
// Was auf den Zetteln der zurückgelegten Stapel gleich lautet, ob für einen Klassensatz oder eine
// Meldung.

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

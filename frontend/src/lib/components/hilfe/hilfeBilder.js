/**
 * @file hilfeBilder.js
 * Die Bilder der Hilfe unter ihrem Namen aus den Texten. Vite gibt jeder Datei einen Prüfwert im
 * Namen, deshalb führt kein fester Pfad zu ihnen.
 */
import bildmasse from './bildmasse.json';

/** @type {Record<string, string>} */
const adressen = import.meta.glob('./bilder/*.webp', {
	eager: true,
	query: '?url',
	import: 'default'
});

/** @param {string} name */
export const bildAdresse = (name) => adressen[`./bilder/${name}.webp`];

/**
 * Breite und Höhe eines Zeilenbilds in CSS-Pixeln; aufgenommen ist es doppelt so fein.
 * @param {string} name
 * @returns {{ width: number, height: number }}
 */
export function zeilenbildMasse(name) {
	const [width, height] = /** @type {Record<string, number[]>} */ (bildmasse)[name];
	return { width, height };
}

import { rechteBeschreibungen } from '../benutzer/rechteKategorien.js';

/**
 * Die Rechte, mit denen die Zeile „Hilfe“ in der Seitenleiste steht: jedes. „Erste Schritte“ und
 * „Suchen und finden“ sind für alle da, wer die Zeile sieht, findet dahinter also nie eine leere
 * Seite.
 *
 * Eigene Datei: menue.js läuft auch in den Browser-Tests, und die laden keine Texte.
 */
export const HILFE_RECHTE = rechteBeschreibungen.flatMap((g) => g.items.map((i) => i.key));

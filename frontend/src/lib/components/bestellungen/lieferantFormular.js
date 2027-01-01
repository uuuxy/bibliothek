/**
 * Das Fenster eines Lieferanten (LieferantDialog.svelte): der Stand beim Öffnen in den Namen der
 * Anfrage. Was sich seitdem geändert hat, liefert utils/geaendert.js.
 */

/**
 * Ein neuer Lieferant. Die Sätze sind die Vorgaben der Spalten nachlass_land und
 * nachlass_schultraeger (Migration 212): So ist jeder Satz vor dem Anlegen zu sehen.
 */
export const leererLieferant = () => ({
	name: '',
	email: '',
	customerNumber: '',
	ist_hauptlieferant: false,
	kundennummer_schultraeger: '',
	nachlass_land: /** @type {number | null} */ (12),
	nachlass_schultraeger: /** @type {number | null} */ (10)
});

/**
 * Der Stand eines vorhandenen Lieferanten.
 * @param {import('../../stores/bestellStore.svelte.js').Supplier} lieferant
 */
export function lieferantStand(lieferant) {
	return {
		name: lieferant.name,
		email: lieferant.email,
		customerNumber: lieferant.customerNumber,
		ist_hauptlieferant: lieferant.ist_hauptlieferant ?? false,
		kundennummer_schultraeger: lieferant.kundennummer_schultraeger ?? '',
		nachlass_land: lieferant.nachlass_land ?? null,
		nachlass_schultraeger: lieferant.nachlass_schultraeger ?? null
	};
}

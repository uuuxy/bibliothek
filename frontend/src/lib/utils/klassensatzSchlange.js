/**
 * Die Warteschlange der Klassensatz-Reservierungen. Reservieren sperrt keinen Bestand; wer
 * denselben Titel will, stellt sich an. Einer Reservierung bleibt deshalb, was verfügbar ist,
 * abzüglich der offenen Reservierungen desselben Titels vor ihr. Verfügbar ist weniger, als im Regal
 * steht: Bücher, die Schüler vorgemerkt haben, zählt der Server nicht mit. Portal, Liste der Bücherei
 * und Druckblatt rechnen hier, damit „reicht“ überall dasselbe heißt.
 */

/**
 * Was nach den Reservierungen davor frei bleibt; null, wenn der Bestand unbekannt ist.
 * @param {number | null | undefined} verfuegbar
 * @param {{ anzahl?: number }[]} davor
 * @returns {number | null}
 */
export function freiNachSchlange(verfuegbar, davor) {
	if (verfuegbar == null) return null;
	return Math.max(0, verfuegbar - summeDerSchlange(davor));
}

/**
 * Wie viele Exemplare die Reservierungen zusammen wollen.
 * @param {{ anzahl?: number }[]} davor
 */
export function summeDerSchlange(davor) {
	return davor.reduce((summe, o) => summe + (o.anzahl ?? 0), 0);
}

/**
 * Zu jeder offenen Reservierung die offenen desselben Titels vor ihr, nach Kennung. Die Liste
 * kommt in der Reihenfolge der Warteschlange, die älteste zuerst.
 * @template {{ id: string, titel_id: string }} R
 * @param {R[]} offene
 * @returns {Map<string, R[]>}
 */
export function vorgaengerJeReservierung(offene) {
	/** @type {Map<string, R[]>} */
	const jeTitel = new Map();
	/** @type {Map<string, R[]>} */
	const davor = new Map();
	for (const r of offene) {
		const vorher = jeTitel.get(r.titel_id) ?? [];
		davor.set(r.id, vorher);
		jeTitel.set(r.titel_id, [...vorher, r]);
	}
	return davor;
}

/**
 * Der Chip einer Zeile in der Liste der Bücherei: grün, wenn der Satz nach den Reservierungen
 * davor vollständig da ist, sonst rot mit dem, was bleibt. Wer davor steht, steht im
 * Text und nicht nur in der Sprechblase.
 * @param {{ anzahl: number, verfuegbar?: number | null }} r
 * @param {{ klasse: string, anzahl?: number }[]} davor
 * @returns {{ text: string, ton: string, tip?: string } | undefined}
 */
export function verfuegbarChip(r, davor) {
	const frei = freiNachSchlange(r.verfuegbar, davor);
	if (frei == null) return undefined;
	if (davor.length === 0) {
		return frei >= r.anzahl
			? { text: `${frei} verfügbar`, ton: 'erfolg' }
			: {
					text: `nur ${frei} verfügbar`,
					ton: 'fehler',
					tip: 'Regal-Blick: verliehene, für Schüler reservierte, bestellte oder ausgesonderte Exemplare fehlen gerade'
				};
	}
	const nach = `frei nach ${davor.map((o) => o.klasse).join(', ')}`;
	const tip = `Verfügbar ${r.verfuegbar}, davor reserviert ${summeDerSchlange(davor)}`;
	return frei >= r.anzahl
		? { text: `${frei} ${nach}`, ton: 'erfolg', tip }
		: { text: `nur ${frei} ${nach}`, ton: 'fehler', tip };
}

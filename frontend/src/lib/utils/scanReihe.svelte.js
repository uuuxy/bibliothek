/**
 * Die Reihe der Scans eines Bildschirms, der ein Buch nach dem anderen aufnimmt (Inventur,
 * Bücherstapel). Ein Handscanner wartet nicht auf die Antwort des Servers: Was eintrifft, solange ein
 * Scan unterwegs ist, kommt danach dran. Verworfen fehlte das Buch, ohne dass es jemand merkt.
 *
 * Die Theke hat ihre eigene (stores/omniboxReihe.svelte.js): Sie hält nach einem Scan an, der nicht
 * glatt durchging, sonst gingen die nächsten Bücher an den falschen Leser.
 * @param {(barcode: string) => Promise<void>} bucheScan meldet einen Fehler selbst und wirft nicht
 */
export function erzeugeScanReihe(bucheScan) {
	/** @type {string[]} */
	const wartend = [];
	let laeuft = $state(false);
	let gebucht = Promise.resolve();

	return /** @satisfies {object} */ ({
		/** Ist gerade ein Scan am Server? */
		get laeuft() {
			return laeuft;
		},
		/** Löst sich auf, sobald kein Scan mehr unterwegs oder eingereiht ist. */
		get gebucht() {
			return gebucht;
		},
		/**
		 * Reiht den Scan ein und bucht die Reihe ab, einen nach dem anderen.
		 * @param {string} barcode
		 * @param {Function} [danach] sobald die Reihe leer ist
		 */
		reiheEin(barcode, danach) {
			wartend.push(barcode);
			if (laeuft) return gebucht;
			laeuft = true;
			gebucht = (async () => {
				try {
					while (wartend.length > 0) await bucheScan(/** @type {string} */ (wartend.shift()));
				} finally {
					laeuft = false;
					danach?.();
				}
			})();
			return gebucht;
		},
		/** Nimmt aus der Reihe, was noch nicht am Server ist. */
		verwirf() {
			wartend.length = 0;
		}
	});
}

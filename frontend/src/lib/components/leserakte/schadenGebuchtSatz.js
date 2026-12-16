// Ganze Sätze statt zusammengesetzter Teile: Die Satzzeichen prüft frontend-hygiene-satzzeichen.
// Je Sache drei Fälle: Es entsteht eine Forderung, keine beim Kollegium, keine bei 0 €.
const SAETZE = {
	buch: {
		forderung:
			'Verlust oder Schaden gebucht. Die Forderung steht unter „Gebühren & Schäden“; der Bescheid ist ein eigener Schritt.',
		kollegium:
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Eine Forderung entsteht bei einem Kollegen nicht.',
		ohneBetrag:
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.'
	},
	geraetVerloren: {
		forderung:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Die Forderung steht unter „Gebühren & Schäden“.',
		kollegium:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Eine Forderung entsteht bei einem Kollegen nicht.',
		ohneBetrag:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Mit 0 € entsteht keine Forderung.'
	},
	geraetDefekt: {
		forderung:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Die Forderung steht unter „Gebühren & Schäden“.',
		kollegium:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Eine Forderung entsteht bei einem Kollegen nicht.',
		ohneBetrag:
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Mit 0 € entsteht keine Forderung.'
	}
};
const GESUCHT = 'Als gesucht gemeldet. Das Buch steht unter „Meldungen“ und wird nicht gemahnt.';

/**
 * Der Satz nach „Verlust oder Schaden melden“: was gebucht ist und wo die Forderung steht, bei
 * „gesucht“, wo das Buch steht. Ein Gerät bleibt in der Geräteverwaltung, beschädigt als defekt,
 * verloren als verloren; einen Bescheid gibt es dafür nicht (internal/repository/schaden_geraet.go).
 * @param {{ ohneForderung?: boolean, ist_geraet?: boolean }} ausleihe
 * @param {string} art 'nicht_zurueckgegeben', 'beschaedigt' oder 'gesucht'
 * @param {number} betrag der gemeldete Betrag; 0 € heißt keine Forderung (repository.SchadensAbfragen.Melde)
 */
export function schadenGebuchtSatz(ausleihe, art, betrag) {
	if (art === 'gesucht') return GESUCHT;
	return SAETZE[sache(ausleihe, art)][fall(ausleihe, betrag)];
}

/**
 * @param {{ ist_geraet?: boolean }} ausleihe
 * @param {string} art
 */
function sache(ausleihe, art) {
	if (!ausleihe.ist_geraet) return 'buch';
	return art === 'beschaedigt' ? 'geraetDefekt' : 'geraetVerloren';
}

/**
 * @param {{ ohneForderung?: boolean }} ausleihe
 * @param {number} betrag
 */
function fall(ausleihe, betrag) {
	if (ausleihe.ohneForderung) return 'kollegium';
	return betrag === 0 ? 'ohneBetrag' : 'forderung';
}

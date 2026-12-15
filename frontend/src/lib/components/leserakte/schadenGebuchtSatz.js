// Ganze Sätze statt zusammengesetzter Teile: Die Satzzeichen prüft frontend-hygiene-satzzeichen.
const SAETZE = {
	geraetVerloren:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Die Forderung steht unter „Gebühren & Schäden“.',
	geraetDefekt:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Die Forderung steht unter „Gebühren & Schäden“.',
	geraetVerlorenKollegium:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Eine Forderung entsteht bei einem Kollegen nicht.',
	geraetDefektKollegium:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Eine Forderung entsteht bei einem Kollegen nicht.',
	buchKollegium:
		'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Eine Forderung entsteht bei einem Kollegen nicht.',
	geraetVerlorenOhneBetrag:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Mit 0 € entsteht keine Forderung.',
	geraetDefektOhneBetrag:
		'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als defekt. Mit 0 € entsteht keine Forderung.',
	buchOhneBetrag:
		'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.',
	buch: 'Verlust oder Schaden gebucht. Die Forderung steht unter „Gebühren & Schäden“; der Bescheid ist ein eigener Schritt.',
	gesucht: 'Als gesucht gemeldet. Das Buch steht unter „Meldungen“ und wird nicht gemahnt.'
};

/**
 * Der Satz nach „Verlust oder Schaden melden“: was gebucht ist und wo die Forderung steht, bei
 * „gesucht“, wo das Buch steht. Ein Gerät bleibt in der Geräteverwaltung, beschädigt als defekt,
 * verloren als verloren; einen Bescheid gibt es dafür nicht (internal/repository/schaden_geraet.go).
 * @param {{ ohneForderung?: boolean, ist_geraet?: boolean }} ausleihe
 * @param {string} art 'nicht_zurueckgegeben', 'beschaedigt' oder 'gesucht'
 * @param {number} betrag der gemeldete Betrag; 0 € heißt keine Forderung (repository.SchadensAbfragen.Melde)
 */
export function schadenGebuchtSatz(ausleihe, art, betrag) {
	if (art === 'gesucht') return SAETZE.gesucht;
	const ohneBetrag = !ausleihe.ohneForderung && betrag === 0;
	if (ausleihe.ist_geraet) {
		const defekt = art === 'beschaedigt';
		if (ausleihe.ohneForderung)
			return defekt ? SAETZE.geraetDefektKollegium : SAETZE.geraetVerlorenKollegium;
		if (ohneBetrag) return defekt ? SAETZE.geraetDefektOhneBetrag : SAETZE.geraetVerlorenOhneBetrag;
		return defekt ? SAETZE.geraetDefekt : SAETZE.geraetVerloren;
	}
	if (ausleihe.ohneForderung) return SAETZE.buchKollegium;
	return ohneBetrag ? SAETZE.buchOhneBetrag : SAETZE.buch;
}

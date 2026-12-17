/**
 * Liegt der Brief noch bei der Schule — ist also hier etwas zu tun oder abzuwarten?
 *
 * Offen (Frist läuft oder abgelaufen) und die Rückgabe nach der Übergabe zählen; ein
 * übergebener Brief liegt bei der Aufsicht, ein erledigter ist bezahlt oder storniert.
 * Dieselbe Frage entscheidet die Zahl am Reiter „Schadensersatz".
 *
 * @param {any} b Bescheid, wie ihn die API liefert
 * @returns {boolean}
 */
export function liegtBeiDerSchule(b) {
	return !!(b.rueckgabe_nach_uebergabe || b.status === 'offen');
}

/**
 * Der Zustand eines Schadensersatz-Bescheids als Angaben für einen StatusChip.
 *
 * Eine Stelle für beide Anzeigen: die Arbeitsliste im Mahnwesen (BescheideTabelle) und
 * die Schülerakte (LeserBescheideKarte). Bei zwei Abschriften derselben fünf Fälle sagte
 * die Liste irgendwann „übergeben" und die Akte noch „offen", bei einem Brief, der Geld
 * fordert.
 *
 * Die Reihenfolge ist Absicht: Die Rückgabe nach der Übergabe schlägt alles, weil sie eine
 * Handlung verlangt (die Aufsicht ist zu informieren). Jeder Zustand nennt im Tipp den
 * nächsten Schritt; ein bloßes „offen" sagt nicht, was danach kommt.
 *
 * `rang` ordnet die Spalte „Stand“ nach Dringlichkeit: Was eine Handlung verlangt, steht vorn.
 *
 * @param {any} b Bescheid, wie ihn die API liefert
 * @param {(iso: string) => string} datum Formatierer für das Übergabedatum
 * @returns {{ton: 'warten'|'neutral'|'erfolg'|'fehler', text: string, rang: number, icon?: any, tip?: string, detail?: string}}
 */
export function bescheidStatus(b, datum) {
	if (b.rueckgabe_nach_uebergabe) {
		return {
			ton: 'warten',
			icon: 'warning',
			text: 'Rückgabe nach Übergabe',
			rang: 0,
			tip: 'Das Buch kam zurück, nachdem der Fall abgegeben war, die Aufsicht ist zu informieren'
		};
	}
	if (b.status === 'uebergeben') {
		return {
			ton: 'neutral',
			text: 'übergeben',
			rang: 3,
			detail: b.uebergeben_am ? datum(b.uebergeben_am) : undefined,
			tip: 'Der Fall liegt bei der Aufsicht; die Schule veranlasst nichts mehr'
		};
	}
	if (b.status === 'erledigt') {
		return { ton: 'erfolg', icon: 'check_circle', text: 'erledigt', rang: 4 };
	}
	if (b.frist_abgelaufen) {
		return {
			ton: 'fehler',
			icon: 'warning',
			text: 'Frist abgelaufen',
			rang: 1,
			tip: 'Original und Buchungsbeleg gehen jetzt an die Aufsicht'
		};
	}
	return {
		ton: 'warten',
		text: 'Frist läuft',
		rang: 2,
		tip: 'Zahlung oder Rückgabe abwarten. Nach der Frist: an die Aufsicht übergeben.'
	};
}

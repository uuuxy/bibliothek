import { describe, it, expect } from 'vitest';
import { ausAusleihenOhneEintrag, vorauswahlAusGruppe } from './klassensatzVorauswahl.js';

// Der Dialog speichert überschreibend (aendereKlassensaetze löscht und schreibt neu). Wäre
// ein aus den Ausleihen abgeleiteter Titel vorgewählt, machte der erste Klick auf
// Speichern ihn dauerhaft — ohne dass jemand ihn der Klasse zugeordnet hätte.
describe('Vorauswahl im Dialog „Bücher verwalten"', () => {
	const gruppe = {
		className: '05A',
		books: [
			{ id: 1, quelle: 'hand' },
			{ id: 2, quelle: 'ausleihe' },
			{ id: 3, quelle: 'hand' },
			{ id: 4, quelle: 'ausleihe' }
		]
	};

	it('wählt nur handgepflegte Titel vor', () => {
		expect([...vorauswahlAusGruppe(gruppe)]).toEqual([1, 3]);
	});

	it('behandelt einen Titel ohne Quelle als handgepflegt (Altbestand vor 05.09.2026)', () => {
		expect([...vorauswahlAusGruppe({ books: [{ id: 7 }] })]).toEqual([7]);
	});

	it('kommt mit fehlender Gruppe und leerer Liste zurecht', () => {
		expect(vorauswahlAusGruppe(null).size).toBe(0);
		expect(vorauswahlAusGruppe({ books: [] }).size).toBe(0);
	});
});

// Die Bücher aus den Ausleihen stehen in der Auswahl mit, nur ohne Kreuz; gespeichert werden sie
// nicht. Die Zahl oben zählt sie mit, deshalb darf keins doppelt stehen.
describe('Bücher aus den Ausleihen in der Auswahl', () => {
	const gruppe = {
		className: '07B',
		books: [
			{ id: 1, quelle: 'hand' },
			{ id: 2, quelle: 'ausleihe' },
			{ id: 3, quelle: 'ausleihe' }
		]
	};

	it('stehen mit, solange sie nicht eingetragen sind', () => {
		const ids = ausAusleihenOhneEintrag(gruppe, ['07B'], new Set([1])).map((b) => b.id);
		expect(ids).toEqual([2, 3]);
	});

	it('ein angeklicktes steht nur noch als eingetragenes', () => {
		const ids = ausAusleihenOhneEintrag(gruppe, ['07B'], new Set([1, 3])).map((b) => b.id);
		expect(ids).toEqual([2]);
	});

	it('gehören nicht zur Auswahl, wenn die Klasse nicht mehr Zielklasse ist', () => {
		expect(ausAusleihenOhneEintrag(gruppe, ['07C'], new Set())).toEqual([]);
	});

	it('gibt es beim Anlegen nicht', () => {
		expect(ausAusleihenOhneEintrag(null, ['07B'], new Set())).toEqual([]);
	});
});

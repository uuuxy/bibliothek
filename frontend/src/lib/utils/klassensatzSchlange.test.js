import { describe, expect, it } from 'vitest';
import {
	freiNachSchlange,
	verfuegbarChip,
	vorgaengerJeReservierung
} from './klassensatzSchlange.js';

describe('klassensatzSchlange', () => {
	// 104 im Regal, die 11t4 will 95, danach die 10a 30; dazwischen ein anderer Titel.
	const offene = [
		{ id: 'a', titel_id: 't1', klasse: '11t4', anzahl: 95, verfuegbar: 104 },
		{ id: 'x', titel_id: 't2', klasse: '5b', anzahl: 20, verfuegbar: 25 },
		{ id: 'b', titel_id: 't1', klasse: '10a', anzahl: 30, verfuegbar: 104 }
	];
	const davor = vorgaengerJeReservierung(offene);

	it('zieht nur die offenen Reservierungen desselben Titels davor ab', () => {
		expect(davor.get('a')).toEqual([]);
		expect(davor.get('x')).toEqual([]);
		expect(davor.get('b')?.map((o) => o.klasse)).toEqual(['11t4']);
		expect(freiNachSchlange(104, davor.get('b') ?? [])).toBe(9);
	});

	it('färbt die zweite Reservierung rot, wenn die erste den Bestand braucht', () => {
		expect(verfuegbarChip(offene[0], davor.get('a') ?? [])).toEqual({
			text: '104 verfügbar',
			ton: 'erfolg'
		});
		expect(verfuegbarChip(offene[2], davor.get('b') ?? [])).toEqual({
			text: 'nur 9 frei nach 11t4',
			ton: 'fehler',
			tip: 'Verfügbar 104, davor reserviert 95'
		});
	});

	it('bleibt grün, wenn nach den Reservierungen davor genug im Regal steht', () => {
		expect(
			verfuegbarChip({ anzahl: 5, verfuegbar: 104 }, [{ klasse: '11t4', anzahl: 95 }])
		).toEqual({
			text: '9 frei nach 11t4',
			ton: 'erfolg',
			tip: 'Verfügbar 104, davor reserviert 95'
		});
	});

	it('zählt nie unter null und kennt einen fehlenden Bestand', () => {
		expect(freiNachSchlange(10, [{ anzahl: 8 }, { anzahl: 8 }])).toBe(0);
		expect(
			verfuegbarChip({ anzahl: 5, verfuegbar: 104 }, [
				{ klasse: '11t4', anzahl: 95 },
				{ klasse: '10a', anzahl: 30 }
			])
		).toEqual({
			text: 'nur 0 frei nach 11t4, 10a',
			ton: 'fehler',
			tip: 'Verfügbar 104, davor reserviert 125'
		});
		expect(freiNachSchlange(null, [])).toBeNull();
		expect(verfuegbarChip({ anzahl: 5, verfuegbar: null }, [])).toBeUndefined();
	});

	it('nennt ohne Reservierungen davor den Regal-Blick wie bisher', () => {
		expect(verfuegbarChip({ anzahl: 30, verfuegbar: 20 }, [])).toEqual({
			text: 'nur 20 verfügbar',
			ton: 'fehler',
			tip: 'Regal-Blick: verliehene, für Schüler reservierte, bestellte oder ausgesonderte Exemplare fehlen gerade'
		});
	});
});

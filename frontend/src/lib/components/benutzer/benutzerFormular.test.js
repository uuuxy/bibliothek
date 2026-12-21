import { describe, it, expect } from 'vitest';
import {
	leeresBenutzerFormular,
	benutzerFormularAus,
	benutzerNutzlast,
	AUSWAHLEN,
	angeboten
} from './benutzerFormular.js';

// Das Formular führt ein Konto: Name, E-Mail, Rolle, aktiv — und die Ausweisnummer, die in
// die Leserzeile geschrieben wird. Das Feld „Personenart" ist mit Migration 125 gefallen;
// wer jemand ist, steht an seiner Leserzeile und gehört in die Leserdatei.
describe('benutzerFormular', () => {
	it('ein neues Formular ist ein Mitarbeiter-Konto ohne Ausweis', () => {
		const form = leeresBenutzerFormular();
		expect(form.rolle).toBe('mitarbeiter');
		expect(form.aktiv).toBe(true);
		expect(form.barcode_id).toBe('');
	});

	// Das Formular darf keine Personenart mehr führen: Ein übrig gebliebenes Feld ginge als
	// unbekannter Schlüssel an den Server und wäre dort still wirkungslos.
	it('führt keine Personenart mehr — weder leer noch aus einem alten Konto', () => {
		expect(leeresBenutzerFormular()).not.toHaveProperty('personenart');
		expect(
			benutzerFormularAus({
				id: '1',
				vorname: 'L',
				nachname: 'V',
				email: 'l@x',
				rolle: 'kollegium',
				aktiv: true,
				personenart: 'liv'
			})
		).not.toHaveProperty('personenart');
		expect(benutzerNutzlast(leeresBenutzerFormular())).not.toHaveProperty('personenart');
	});

	it('übernimmt ein Konto; eine fehlende Ausweisnummer wird zum leeren Feld', () => {
		const ohne = benutzerFormularAus({
			id: '2',
			vorname: 'M',
			nachname: 'A',
			email: 'm@x',
			rolle: 'mitarbeiter',
			aktiv: false,
			barcode_id: null
		});
		expect(ohne.barcode_id).toBe('');
		expect(ohne.aktiv).toBe(false);
	});

	it('schickt die Ausweisnummer mit und nie die id oder den Stand vom Öffnen', () => {
		const neu = benutzerNutzlast({
			...leeresBenutzerFormular(),
			barcode_id: 'A-7',
			vorname: 'A',
			nachname: 'B',
			email: 'a@b'
		});
		expect(neu).toHaveProperty('barcode_id', 'A-7');
		expect(neu).not.toHaveProperty('id');

		const form = benutzerFormularAus({
			id: 'x',
			vorname: 'A',
			nachname: 'B',
			email: 'a@b',
			rolle: 'helfer',
			aktiv: true
		});
		form.barcode_id = 'A-8';
		const vorhanden = benutzerNutzlast(form);
		expect(vorhanden).toEqual({ barcode_id: 'A-8' });
		expect(vorhanden).not.toHaveProperty('geladen');
	});
	// Die Maske füllt sich aus der Zeile der Liste; die lädt beim Öffnen der Seite. Schickte das
	// Speichern jedes Feld zurück, schriebe es den alten Stand über das, was ein anderer Platz
	// inzwischen geändert hat: die Rolle, „aktiv", die Ausweisnummer aus der Leserakte.
	describe('ein vorhandenes Konto', () => {
		const konto = {
			id: '7',
			vorname: 'Gerda',
			nachname: 'Genannt',
			email: 'gerda@x',
			rolle: 'mitarbeiter',
			aktiv: true,
			barcode_id: 'A-10001'
		};

		it('schickt nur die Felder, die seit dem Öffnen geändert wurden', () => {
			const form = benutzerFormularAus(konto);
			form.vorname = 'Gerdi';
			expect(benutzerNutzlast(form)).toEqual({ vorname: 'Gerdi' });

			form.aktiv = false;
			form.barcode_id = '';
			expect(benutzerNutzlast(form)).toEqual({ vorname: 'Gerdi', aktiv: false, barcode_id: '' });
		});

		// „Zuständig für“ ist eine Liste, die der Dialog beim Ändern ersetzt: dieselbe Auswahl ist
		// keine Änderung, eine andere geht ganz mit.
		it('schickt „Zuständig für“ nur, wenn sich die Auswahl geändert hat', () => {
			const form = benutzerFormularAus({ ...konto, zustaendig: ['buecherei', 'lernmittel'] });
			form.zustaendig = ['buecherei'];
			form.zustaendig = ['buecherei', 'lernmittel'];
			expect(benutzerNutzlast(form)).toEqual({});
			form.zustaendig = ['lernmittel'];
			expect(benutzerNutzlast(form)).toEqual({ zustaendig: ['lernmittel'] });
		});

		it('ein Konto ohne Angabe ist für alle Bereiche zuständig', () => {
			expect(benutzerFormularAus(konto).zustaendig).toEqual([
				'buecherei',
				'lernmittel',
				'oberstufe'
			]);
		});

		it('schickt nichts, wenn nichts geändert wurde, auch nach Hin und Zurück', () => {
			const form = benutzerFormularAus(konto);
			expect(benutzerNutzlast(form)).toEqual({});
			form.rolle = 'helfer';
			form.rolle = 'mitarbeiter';
			expect(benutzerNutzlast(form)).toEqual({});
		});

		it('liest in einer geänderten Nummer ein ß hinter der Vorsilbe als Bindestrich', () => {
			const form = benutzerFormularAus(konto);
			form.barcode_id = 'Aß10007';
			expect(benutzerNutzlast(form)).toEqual({ barcode_id: 'A-10007' });
		});

		it('schickt eine unberührte Nummer nicht mit, auch wenn sie anders geschrieben ist', () => {
			const form = benutzerFormularAus({ ...konto, barcode_id: 'a-10001' });
			form.vorname = 'Gerdi';
			expect(benutzerNutzlast(form)).toEqual({ vorname: 'Gerdi' });
		});

		it('weigert sich ohne den Stand vom Öffnen: Sonst gälte jedes Feld als geändert', () => {
			expect(() => benutzerNutzlast({ ...leeresBenutzerFormular(), id: '7' })).toThrow(
				/Stand vom Öffnen/
			);
		});
	});

	it('ein neues Konto schickt eine gescannte Nummer so, wie die Theke sie liest', () => {
		const form = { ...leeresBenutzerFormular(), vorname: 'N', barcode_id: 'Aß10007' };
		expect(benutzerNutzlast(form).barcode_id).toBe('A-10007');
	});

	it('ein neues Konto schickt alle Felder', () => {
		const form = { ...leeresBenutzerFormular(), vorname: 'N', nachname: 'K', email: 'n@k' };
		expect(benutzerNutzlast(form)).toEqual({
			barcode_id: '',
			vorname: 'N',
			nachname: 'K',
			email: 'n@k',
			rolle: 'mitarbeiter',
			aktiv: true,
			anmeldeverfahren: 'imap',
			ldap_kennung: '',
			zustaendig: ['buecherei', 'lernmittel', 'oberstufe']
		});
	});

	// Verfahren und Kennung gehen zusammen an den Server: Eine Kennung allein lehnt er ab, denn ob
	// das Konto LDAP ist, wüsste er sonst nicht.
	it('schickt Anmeldeverfahren und LDAP-Kennung zusammen', () => {
		const imap = benutzerFormularAus({
			id: 'i',
			vorname: 'A',
			nachname: 'B',
			email: 'a@b',
			rolle: 'helfer',
			aktiv: true
		});
		imap.anmeldeverfahren = 'ldap';
		imap.ldap_kennung = 'abeh';
		expect(benutzerNutzlast(imap)).toEqual({ anmeldeverfahren: 'ldap', ldap_kennung: 'abeh' });

		const ldap = benutzerFormularAus({
			id: 'l',
			vorname: 'A',
			nachname: 'B',
			email: 'a@b',
			rolle: 'helfer',
			aktiv: true,
			anmeldeverfahren: 'ldap',
			ldap_kennung: 'abeh'
		});
		ldap.ldap_kennung = 'abeh2';
		expect(benutzerNutzlast(ldap)).toEqual({ anmeldeverfahren: 'ldap', ldap_kennung: 'abeh2' });

		// Zurück zu IMAP: Die Kennung geht leer mit, ein Rest aus dem Feld nicht.
		ldap.anmeldeverfahren = 'imap';
		expect(benutzerNutzlast(ldap)).toEqual({ anmeldeverfahren: 'imap', ldap_kennung: '' });
	});
});

// Die Rolle Administrator vergibt nur ein Administrator (admin_schutz.go, pruefeAdminVergabe).
// Wer manage_users ohne die Rolle hat, sieht sie abgeschaltet, nicht entfernt (M3 Menus).
describe('angeboten', () => {
	const [rolle, verfahren] = AUSWAHLEN;
	const admin = (/** @type {any} */ bearbeiter) =>
		angeboten(rolle, bearbeiter).find((o) => o.value === 'admin');

	it('schaltet die Rolle Administrator für Nicht-Administratoren ab und sagt warum', () => {
		expect(admin({ rolle: 'leitung' })).toMatchObject({
			disabled: true,
			zusatz: 'vergibt nur ein Administrator'
		});
		expect(angeboten(rolle, { rolle: 'leitung' }).filter((o) => 'disabled' in o)).toHaveLength(1);
	});

	it('lässt sie einem Administrator offen und die anderen Felder unberührt', () => {
		expect(admin({ rolle: 'admin' })).not.toHaveProperty('disabled');
		expect(angeboten(verfahren, { rolle: 'leitung' })).toBe(verfahren.options);
	});
});

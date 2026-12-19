import { describe, it, expect } from 'vitest';
import { render, fireEvent, cleanup } from '@testing-library/svelte';
import LeserakteFelder from './LeserakteFelder.svelte';
import { LESER_ARTEN } from './leserArt.js';

// EINE Maske für jeden Leser.
//
// Der erste Bau blendete die Felder je nach Art ein und aus: Ein Kollege bekam vier
// Felder weniger und einen anderen Abschnittstitel. Absprache vom 16.09.2026, beim Blick
// darauf: „warum eine andere maske als bei schülern? das ist doch schon wieder viel zu
// kompliziert." Zwingend ist nur, was die Datenbank verbietet oder was fachlich falsch
// wäre — nicht, was mir vorsichtig erschien.
//
// Dieser Test prüft die FORM, nicht die Werte: dieselben Felder, an derselben Stelle, in
// derselben Reihenfolge. Verschlossen (disabled) darf etwas sein, verschwinden nicht; nur die
// zwei Felder des Zugangs fehlen beim Schüler, denn er bekommt keinen.
// Ein Render-Test ist hier richtig und kein Quelltext-Vergleich: Die Frage ist, was am
// Ende im Browser steht, und ein `{#if}` mehr fiele in einer Quelltext-Prüfung nicht auf.
describe('Leser-Maske hat für jeden dieselbe Form', () => {
	/** @param {string} art */
	const formular = (art) => ({
		vorname: 'Testkind',
		nachname: 'Beispiel',
		art,
		geburtsdatum: '',
		lusd_id: '',
		klasse: '',
		barcode_id: '',
		abgaenger_jahr: '',
		strasse: '',
		hausnummer: '',
		plz: '',
		ort: '',
		eltern_email: '',
		telefon: '',
		bemerkung: '',
		email: ''
	});

	/** Die ids der verschlossenen Felder, sortiert. @param {string} art @returns {string[]} */
	function verschlossen(art) {
		const screen = render(LeserakteFelder, { eingaben: formular(art) });
		return [...screen.container.querySelectorAll('input, textarea, [role="combobox"]')]
			.filter((e) => /** @type {HTMLInputElement} */ (e).disabled)
			.map((e) => e.id)
			.sort();
	}

	/** @param {string} art @returns {string[]} */
	function felderVon(art) {
		const screen = render(LeserakteFelder, { eingaben: formular(art) });
		// Seit dem 30.09.2026 ist die Klasse ein Auswahlfeld (Knopf mit role="combobox").
		return [...screen.container.querySelectorAll('input, textarea, [role="combobox"]')]
			.map((e) => e.id || e.getAttribute('value') || '')
			.filter(Boolean);
	}

	const ZUGANG = ['schul_email', 'ldap_kennung'];
	// Die Felder des Zugangs je Art: die Schul-E-Mail, wo ein Zugang dazugehört, die LDAP-Kennung,
	// wo er über den Verzeichnisdienst geht. U-plus meldet sich am Mailserver an.
	/** @type {Record<string, string[]>} */
	const ZUGANG_JE_ART = {
		schueler: [],
		lehrkraft: ZUGANG,
		liv: ZUGANG,
		praktikum: [],
		sekretariat: ZUGANG,
		uplus: ['schul_email'],
		fachbereich: []
	};

	it('zeigt jedem dieselben Felder und dazu die des Zugangs, die zu seiner Art gehören', () => {
		const schueler = felderVon('schueler');
		for (const art of LESER_ARTEN) {
			const felder = felderVon(art);
			expect(
				felder.filter((f) => !ZUGANG.includes(f)),
				`Felder bei art=${art}`
			).toEqual(schueler);
			expect(
				felder.filter((f) => ZUGANG.includes(f)),
				`Zugang bei art=${art}`
			).toEqual(ZUGANG_JE_ART[art]);
		}
	});

	it('nennt die Abschnitte für jeden gleich', () => {
		for (const art of LESER_ARTEN) {
			const text = render(LeserakteFelder, { eingaben: formular(art) }).container.textContent ?? '';
			expect(text, `Abschnitte bei art=${art}`).toContain('Persönliche Daten');
			expect(text).toContain('Schuldaten');
			expect(text).toContain('Kontaktdaten');
		}
	});

	// Die Ausnahmen, und warum es genau diese sind:
	//   klasse/abgangsjahr — „eine klasse muss ja keinem lehrer/liv zugeordnet werden"
	//   lusd_id            — chk_leser_lusd_anonymisierung_nur_schueler verbietet sie
	//   eltern_email       — ein Kollege hat keine Eltern. Offen wäre dieses Feld die
	//                        Falle, in die seine SCHUL-Adresse wandert: Bis zum 16.09.2026
	//                        war es das einzige E-Mail-Feld der Maske, mit dem Platzhalter
	//                        „eltern@schule.de", auch in der Akte einer Lehrkraft.
	//   strasse/hausnummer/plz/ort — für das Kollegium führt das Programm keine Anschrift
	//                        (chk_leser_anschrift_nur_schueler).
	//   ldap_kennung       — öffnet ein Konto wie die Schul-Adresse und wird in der
	//                        Benutzerverwaltung geändert (ARCHITEKTUR A30); offen ist sie nur
	//                        bei „Leser anlegen“, mit Konto steht sie hier lesbar.
	// Verschlossen heisst hier disabled: sichtbar an derselben Stelle, aber nicht zu füllen.
	const VERSCHLOSSEN_IM_KOLLEGIUM = [
		'abgangsjahr',
		'eltern_email',
		'hausnummer',
		'klasse',
		'ldap_kennung',
		'lusd_id',
		'ort',
		'plz',
		'strasse'
	];
	it('verschliesst dem Kollegen Klasse, Abgangsjahr, LUSD-ID, Anschrift, Eltern-Adresse und LDAP-Kennung — mehr nicht', () => {
		expect(verschlossen('lehrkraft')).toEqual(VERSCHLOSSEN_IM_KOLLEGIUM);
	});

	// Ein ehemaliger Kollege hat ein Abgangsjahr, aber keine Klasse: Der Satz am verschlossenen Feld
	// nennt dann die Stelle, an der es sich ändern lässt.
	it('sagt am Abgangsjahr eines ehemaligen Kollegen, wo es zu ändern ist', () => {
		const eingaben = formular('lehrkraft');
		const aktiv = render(LeserakteFelder, { eingaben });
		expect(aktiv.getByText('Gehört zur Klasse')).toBeTruthy();
		aktiv.unmount();

		const ehemalig = render(LeserakteFelder, { eingaben: { ...eingaben, abgaenger_jahr: '2026' } });
		expect(ehemalig.getByText('In der Akte änderbar')).toBeTruthy();
		expect(ehemalig.queryByText('Gehört zur Klasse')).toBeNull();
	});

	// Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal", U-plus keine LDAP-Kennung:
	// Was ihnen nicht zusteht, fehlt, statt verschlossen dazustehen. Sekretariat steht wie eine
	// Lehrkraft.
	it('verschliesst Praktikum, Fachbereich und U-plus, was jedem Kollegen verschlossen ist, ohne die LDAP-Kennung', () => {
		const ohneKennung = VERSCHLOSSEN_IM_KOLLEGIUM.filter((f) => f !== 'ldap_kennung');
		for (const art of ['praktikum', 'fachbereich', 'uplus']) {
			expect(verschlossen(art), `art=${art}`).toEqual(ohneKennung);
		}
		expect(verschlossen('sekretariat')).toEqual(verschlossen('lehrkraft'));
	});

	// Besteht schon ein Konto (etwa nach dem Zusammenführen mit einer Selbstanmeldung), zeigt die
	// Akte, was daran steht, auch bei einer Art ohne Zugang: die Adresse immer, die LDAP-Kennung,
	// wenn das Konto eine trägt.
	it('zeigt ein vorhandenes Konto auch bei einer Art ohne Zugang', () => {
		/** @param {string} art @param {string} ldap_kennung @returns {string[]} */
		const zugangMitKonto = (art, ldap_kennung) => {
			const { container } = render(LeserakteFelder, {
				eingaben: { ...formular(art), email: 'person@schule.invalid', ldap_kennung },
				kontoVorhanden: true
			});
			return ZUGANG.filter((id) => container.querySelector(`#${id}`)?.hasAttribute('readonly'));
		};
		expect(zugangMitKonto('praktikum', 'PrK')).toEqual(ZUGANG);
		expect(zugangMitKonto('praktikum', '')).toEqual(['schul_email']);
		expect(zugangMitKonto('uplus', 'UpK')).toEqual(ZUGANG);
		expect(zugangMitKonto('uplus', '')).toEqual(['schul_email']);
		expect(zugangMitKonto('lehrkraft', '')).toEqual(ZUGANG);
	});

	// Die Gegenrichtung: Dem Schüler ist nichts verschlossen, und die zwei Felder des Zugangs,
	// Schul-Adresse und LDAP-Kennung, fehlen ganz. Sie sind keine Kontaktfelder, sondern das
	// Konto, und das bekommt ein Schüler nie: „Ein Schüler bekommt kein Konto und keine
	// E-Mail-Adresse" weist auch der Server ab (pruefeSchulEmail). Ein gesperrtes Feld dafür
	// erklärte in seiner Maske nichts.
	it('zeigt dem Schüler die Felder des Zugangs nicht und verschliesst ihm nichts', () => {
		expect(felderVon('schueler').filter((f) => ZUGANG.includes(f))).toEqual([]);
		expect(verschlossen('schueler')).toEqual([]);
	});

	// Die Art selbst: Die Grenze zum Schüler ist in BEIDE Richtungen zu, und zwar als
	// abgeschalteter Eintrag statt als fehlender. Wer die Liste öffnet, soll sehen, dass es
	// die anderen Arten gibt und dass sie hier nicht offen stehen. Seit dem 30.09.2026 eine
	// Auswahlliste mit sieben Einträgen statt drei Knöpfen.
	it('sperrt die Schüler-Wahl beim Kollegen und die Kollegen-Wahl beim Schüler', async () => {
		/** @param {string} art */
		async function eintraege(art) {
			// Die Liste hängt am Dokument, nicht am Container: vorher aufräumen, sonst fände die
			// Abfrage die Liste der ersten Maske ein zweites Mal.
			cleanup();
			const screen = render(LeserakteFelder, { eingaben: formular(art) });
			await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
			return [...screen.getByRole('listbox').querySelectorAll('[role="option"]')].map((o) => ({
				text: o.textContent?.trim(),
				zu: o.getAttribute('aria-disabled') === 'true'
			}));
		}

		const beimKollegen = await eintraege('lehrkraft');
		expect(beimKollegen, 'alle sieben Arten stehen da').toHaveLength(7);
		expect(beimKollegen.filter((e) => e.zu).map((e) => e.text)).toEqual(['Schüler']);

		const beimSchueler = await eintraege('schueler');
		expect(beimSchueler).toHaveLength(7);
		expect(beimSchueler.filter((e) => !e.zu).map((e) => e.text)).toEqual(['Schüler']);
	});
});

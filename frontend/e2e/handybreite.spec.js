// Gate: In Handybreite (360 px) ist jede Seite zu lesen und zu bedienen. Kein Knopf liegt auf
// Text, kein Text ragt aus seinem Knopf oder seiner Karte, keine Beschriftung bricht im Knopf um,
// keine Zahl ist gekürzt, im Feld steht ISBN, Datum und Zahl ganz da, und keine Seite ist breiter
// als das Fenster.
//
// Material 3, App bars: „Don’t truncate the headline text.“ Buttons: „Don’t truncate or wrap label
// text. It should always be fully visible on a single line.“ Gemessen wird im Browser, weil die
// Lage erst beim Layout entsteht: auf jeder Seite der Navigation, in jedem Reiter und in den
// Masken „Leser anlegen“, „Leser bearbeiten“ und „Titel anlegen“.
import { test, expect } from '@playwright/test';
import {
	gehZu,
	oeffneSchuelerProfil,
	querySQL,
	raeumtNachJedemFallAuf,
	scanneWieScanner,
	seedSQL,
	uiLogin,
	uniqueSuffix
} from './helpers.js';
import { SEITEN } from './seiten.js';
import { beobachteDatenanfragen, warteAufInhalt } from './messhilfe.js';
import { isbnFormen } from '../src/lib/utils/isbnFormen.js';

// Höher als ein Handy: Was verdeckt ist, sieht die Messung nur im Fenster.
const FENSTER = { width: 360, height: 1600 };

/**
 * Die Zahl der sichtbaren Textstellen und die Funde. Läuft im Browser.
 */
const MESSE = () => {
	const haupt = document.querySelector('#hauptinhalt');
	/** @type {Set<string>} */
	const funde = new Set();
	let gemessen = 0;
	if (!haupt) return { gemessen, funde: [] };
	const kurz = (/** @type {string | null | undefined} */ t) =>
		`„${(t ?? '').trim().replace(/\s+/g, ' ').slice(0, 50)}“`;
	const stil = (/** @type {Element} */ e) => getComputedStyle(e);
	const rollt = (/** @type {Element} */ e) =>
		e !== haupt && /auto|scroll/.test(stil(e).overflowX) && e.scrollWidth > e.clientWidth + 1;
	const umrandet = (/** @type {Element} */ e) =>
		e.tagName === 'BUTTON' ||
		(parseFloat(stil(e).borderLeftWidth) > 0 && parseFloat(stil(e).borderRightWidth) > 0);

	/**
	 * Was von einer Textzeile zu sehen ist und der nächste Kasten um sie; nichts, wenn sie in einer
	 * Liste steht, die sich quer rollen lässt.
	 * @param {Element} el @param {DOMRect} zeile
	 */
	const sichtbar = (el, zeile) => {
		let { left, right } = zeile;
		/** @type {Element | null} */
		let kasten = null;
		for (let a = /** @type {Element | null} */ (el); a && a !== haupt; a = a.parentElement) {
			if (rollt(a)) return null;
			if (!kasten && umrandet(a)) kasten = a;
			if (stil(a).overflowX !== 'visible') {
				left = Math.max(left, a.getBoundingClientRect().left);
				right = Math.min(right, a.getBoundingClientRect().right);
			}
		}
		return { left, right, kasten };
	};

	/** Der fremde Knopf, der an dieser Stelle über dem Text liegt. */
	const fremderKnopf = (
		/** @type {Element} */ el,
		/** @type {number} */ x,
		/** @type {number} */ y
	) => {
		const oben = document.elementFromPoint(x, y);
		if (!oben || oben.contains(el) || el.contains(oben)) return null;
		const knopf = oben.closest('button, a, [role="button"]');
		// Die Fläche einer Karte zum Anklicken hat keinen eigenen Text und deckt nichts zu.
		if (!knopf || knopf.contains(el) || !(knopf.textContent ?? '').trim()) return null;
		// Die Leiste für markierte Zeilen schwebt mit Absicht über der Liste.
		for (let a = /** @type {Element | null} */ (knopf); a && a !== haupt; a = a.parentElement)
			if (/sticky|fixed/.test(stil(a).position)) return null;
		return knopf;
	};

	/** Nur für Vorleseprogramme (sr-only), auch mit einer Breite davor. */
	const nurVorgelesen = (/** @type {Element | null} */ el) => {
		for (let a = el; a && a !== haupt; a = a.parentElement)
			if (stil(a).clipPath === 'inset(50%)') return true;
		return false;
	};

	/** Ein Name, der länger ist als die Zeile, darf umbrechen: Der Knopf füllt sie und wächst mit. */
	const hatZeileFuerSich = (/** @type {Element} */ knopf) => {
		const um = /** @type {Element} */ (knopf.parentElement);
		const platz =
			um.clientWidth - parseFloat(stil(um).paddingLeft) - parseFloat(stil(um).paddingRight);
		const { width, height } = knopf.getBoundingClientRect();
		return height > 40 && width > platz - 1;
	};

	const texte = document.createTreeWalker(haupt, NodeFilter.SHOW_TEXT);
	while (texte.nextNode()) {
		const text = texte.currentNode;
		const el = text.parentElement;
		if (!el || !text.textContent?.trim() || el.closest('svg, [aria-hidden="true"]')) continue;
		if (!el.checkVisibility({ visibilityProperty: true, opacityProperty: true })) continue;
		if (nurVorgelesen(el)) continue;
		const wort = kurz(text.textContent);
		if (
			stil(el).textOverflow === 'ellipsis' &&
			el.scrollWidth > el.clientWidth + 1 &&
			/^[\d.,\s%€]+$/.test(text.textContent)
		)
			funde.add(`die Zahl ${wort} ist gekürzt`);
		const bereich = document.createRange();
		bereich.selectNodeContents(text);
		const zeilen = [...bereich.getClientRects()].filter((z) => z.width >= 6 && z.height >= 6);
		// Ein Name zum Anklicken hat keinen Innenabstand und darf umbrechen.
		const knopf = el.closest('button');
		if (
			knopf &&
			parseFloat(stil(knopf).paddingLeft) > 0 &&
			!hatZeileFuerSich(knopf) &&
			new Set(zeilen.map((z) => Math.round(z.top))).size > 1
		)
			funde.add(`${wort} bricht im Knopf um`);
		for (const zeile of zeilen) {
			const s = sichtbar(el, zeile);
			if (!s) continue;
			if (zeile.width > 24 && s.right - s.left < 12) funde.add(`${wort} ist nicht zu sehen`);
			if (s.right - s.left < 6) continue;
			gemessen++;
			const k = s.kasten?.getBoundingClientRect();
			const raus = k ? Math.round(Math.max(s.right - k.right, k.left - s.left)) : 0;
			if (raus > 1) funde.add(`${wort} ragt ${raus} px aus dem Kasten`);
			const y = zeile.top + zeile.height / 2;
			for (const anteil of [0.15, 0.5, 0.85]) {
				const ueber = fremderKnopf(el, s.left + (s.right - s.left) * anteil, y);
				if (ueber) funde.add(`${wort} liegt unter ${kurz(ueber.textContent)}`);
			}
		}
	}

	// Nur kurze Werte wie ISBN, Datum und Zahl: Einen langen Satz liest man im Feld durch Rollen.
	const stift = /** @type {CanvasRenderingContext2D} */ (
		document.createElement('canvas').getContext('2d')
	);
	for (const feld of haupt.querySelectorAll('input:not([type=checkbox], [type=radio])')) {
		const { value: wert } = /** @type {HTMLInputElement} */ (feld);
		const { width } = feld.getBoundingClientRect();
		if (!wert || wert.length > 13 || width < 24 || !feld.checkVisibility()) continue;
		const f = stil(feld);
		stift.font = `${f.fontWeight} ${f.fontSize} ${f.fontFamily}`;
		const rand = [f.paddingLeft, f.paddingRight, f.borderLeftWidth, f.borderRightWidth];
		const platz = rand.reduce((rest, mass) => rest - parseFloat(mass), width);
		const breite = stift.measureText(wert).width + wert.length * (parseFloat(f.letterSpacing) || 0);
		if (breite > platz + 1) funde.add(`im Feld ist ${kurz(wert)} abgeschnitten`);
	}

	// Eine sichtbare Tabelle darf breiter sein als das Fenster, dann rollt man die Seite quer.
	const zuBreit = haupt.scrollWidth - haupt.clientWidth;
	const rand = haupt.getBoundingClientRect().left + haupt.clientWidth;
	const wegenTabelle = [...haupt.querySelectorAll('table:not(.sr-only, .sr-only *)')].some((t) => {
		let a = t.parentElement;
		while (a && a !== haupt && stil(a).overflowX === 'visible') a = a.parentElement;
		return a === haupt && t.getBoundingClientRect().right > rand + 1;
	});
	if (zuBreit > 1 && !wegenTabelle)
		funde.add(`die Seite ist ${zuBreit} px breiter als das Fenster`);
	return { gemessen, funde: [...funde] };
};

/**
 * Misst eine Ansicht, sobald sie steht, und sammelt die Funde.
 * @param {import('@playwright/test').Page} page
 */
function messung(page) {
	const anfragen = beobachteDatenanfragen(page);
	const zaehle = async () => (await page.evaluate(MESSE)).gemessen;
	const stand = { gemessen: 0, ansichten: 0, funde: /** @type {string[]} */ ([]) };
	/** @param {string} wo */
	const pruefe = async (wo) => {
		await warteAufInhalt(anfragen, zaehle).catch((err) => {
			throw new Error(`${wo}: ${err.message}`, { cause: err });
		});
		const m = await page.evaluate(MESSE);
		stand.gemessen += m.gemessen;
		stand.ansichten++;
		stand.funde.push(...m.funde.map((f) => `${wo}: ${f}`));
	};
	return { stand, pruefe };
}

/** @param {string[]} funde */
const keineFunde = (funde) =>
	expect(
		funde,
		'In Handybreite nicht zu lesen oder nicht zu bedienen.\n' +
			'Behebung: Die Zeile umbrechen lassen (flex-wrap) oder unter 600 px untereinander stellen ' +
			'(max-sm:, sm:flex-row).\n\n' +
			funde.join('\n')
	).toEqual([]);

const angelegt = raeumtNachJedemFallAuf(test);

test.beforeEach(({ page }) => page.setViewportSize(FENSTER));

test('In Handybreite liegt kein Knopf auf Text, und nichts ragt hinaus (360 px)', async ({
	page
}) => {
	test.setTimeout(300_000);
	const s = uniqueSuffix();
	const vorname = `Handy${s}`;
	// Ein Gerät je Zustand, ein Paar für „Vielleicht doppelt“ und ein Name über zwei Zeilen.
	seedSQL(`
		INSERT INTO geraete (modellname, barcode_id, zubehoer, zustand_notiz, ist_ausleihbar) VALUES
			('Laptop ${s}', 'G-HB1-${s}', 'Netzteil, Tasche', '', true),
			('Beamer ${s}', 'G-HB2-${s}', 'Kabel, Fernbedienung', 'Lampe defekt', false);
		INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr)
		SELECT 'S-HB' || n || '-${s}', '${vorname}', name, '08a', 'schueler', DATE '2013-06-06',
			EXTRACT(YEAR FROM CURRENT_DATE)::int + 3
		FROM (VALUES (1, 'Sonnenschein'), (2, 'Sonnenschein-Weidenbach')) v (n, name);
	`);
	const { stand, pruefe } = messung(page);

	try {
		await uiLogin(page);
		for (const [seite, pfad] of SEITEN) {
			await gehZu(page, pfad);
			await pruefe(seite);
			// „Berichte“ nur mit den zwei Reitern aus seiten.js; warum, steht dort.
			if (pfad === '/bestellberichte' || pfad === '/statistiken') continue;
			const reiter = page.locator('#hauptinhalt').getByRole('tab');
			for (let i = 1; i < (await reiter.count()); i++) {
				const name = (await reiter.nth(i).innerText()).split('\n')[0].trim();
				await reiter.nth(i).click();
				await pruefe(`${seite} → ${name}`);
			}
		}

		await gehZu(page, '/medienkatalog');
		await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
		await page.getByRole('button', { name: 'Titel anlegen' }).click();
		await expect(page.getByRole('group', { name: 'Art des Buchs' })).toBeVisible();
		await pruefe('Titel anlegen');

		await gehZu(page, '/schuelerdatei');
		await page.getByRole('button', { name: 'Leser anlegen' }).click();
		await expect(page.locator('#ort')).toBeVisible();
		await pruefe('Leser anlegen');

		await oeffneSchuelerProfil(page, `${vorname} Sonnenschein-Weidenbach`);
		await page.getByRole('tab', { name: 'Stammdaten & Adresse' }).click();
		await page.getByRole('button', { name: 'Bearbeiten' }).click();
		await expect(page.locator('#ort')).toBeVisible();
		await pruefe('Leser bearbeiten');
	} finally {
		seedSQL(`
			DELETE FROM geraete WHERE barcode_id LIKE 'G-HB_-${s}';
			DELETE FROM leser WHERE vorname = '${vorname}';
		`);
	}

	// Selbstschutz: Bricht eine Navigation oder ein Reiter, misst der Test still nichts mehr.
	expect(stand.ansichten, 'Der Test hat fast keine Reiter gefunden.').toBeGreaterThan(40);
	expect(stand.gemessen, 'Der Test hat fast keinen Text gefunden.').toBeGreaterThan(400);
	keineFunde(stand.funde);
});

// Die Abgänger stehen nur von Mai bis Juli in der Liste, und ein gespeicherter Entwurf änderte den
// Plan für die Tests danach: Beides kommt aus einer gestellten Antwort.
test('Auch mit Abgängern und einem Entwurf des LMF-Plans ist alles zu lesen (360 px)', async ({
	page
}) => {
	const abgaenger = [1, 2].map((n) => ({
		id: `00000000-0000-4000-8000-00000000000${n}`,
		vorname: 'Mia',
		nachname: n === 1 ? 'Sommer' : 'Winter',
		klasse: '10R1',
		barcode_id: `S-HB${n}`,
		offene_buecher: 3,
		ueberfaellig: 1
	}));
	await page.route('**/api/abgaenger', (route) =>
		route.fulfill({
			json: { abgaenger, fenster: { offen: true, von: '2027-05-01', bis: '2027-07-31' } }
		})
	);
	const plan = {
		id: '00000000-0000-4000-8000-000000000009',
		art: 'rueckgabe',
		erster_tag: '2027-06-14',
		startstunde: 1,
		letzter_tag: '2027-06-24',
		letzte_stunde: 4,
		stunden_je_tag: 6,
		freie_tage: [],
		veroeffentlicht_am: null,
		aktualisiert_am: '2027-06-01T08:00:00Z'
	};
	await page.route('**/api/lmf-plan/rueckgabe', async (route) => {
		const antwort = await route.fetch();
		const json = { ...(await antwort.json()), plan, zeilen: [], ausgelassen: [], vorbei: false };
		await route.fulfill({ response: antwort, json });
	});
	const { stand, pruefe } = messung(page);
	await uiLogin(page);
	await gehZu(page, '/abgaenger');
	await expect(page.getByText('2 Abgänger', { exact: true })).toBeVisible();
	await pruefe('Abgänger mit Liste');
	await gehZu(page, '/schuljahr');
	await expect(page.getByRole('button', { name: 'Veröffentlichen' })).toBeVisible();
	await pruefe('LMF-Plan als Entwurf');
	keineFunde(stand.funde);
});

test('In Leserakte, Buchakte und unter markierten Zeilen ist alles zu lesen (360 px)', async ({
	page
}) => {
	const s = uniqueSuffix();
	const ausweis = `S-HB3-${s}`;
	const titel = `Handbreites Lehrwerk für die ganze Mittelstufe ${s}`;
	const isbn = isbnFormen(`3${String(Date.now()).slice(-8)}0`)[1];
	const buch = querySQL(
		`INSERT INTO buecher_titel (titel, isbn, listenpreis, ist_lernmittel)
		 VALUES ('${titel}', '${isbn}', 24.50, true) RETURNING id`
	).split('\n')[0];
	angelegt.titel.push(titel);
	const leser = querySQL(
		`INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr)
		 VALUES ('${ausweis}', 'Handy${s}', 'Ausleiher', '08a', 'schueler', DATE '2013-06-06',
			EXTRACT(YEAR FROM CURRENT_DATE)::int + 3) RETURNING id`
	).split('\n')[0];
	angelegt.leser.push(leser);
	seedSQL(`
		INSERT INTO buecher_exemplare (titel_id, barcode_id)
			VALUES ('${buch}', 'B-HB1-${s}'), ('${buch}', 'B-HB2-${s}');
		INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
			SELECT id, '${leser}', CURRENT_DATE + 20 FROM buecher_exemplare WHERE barcode_id = 'B-HB1-${s}';
		INSERT INTO schadensfaelle (schueler_id, exemplar_id, beschreibung, betrag)
			SELECT '${leser}', id, 'Einband gerissen', 12.50 FROM buecher_exemplare WHERE barcode_id = 'B-HB2-${s}';
	`);
	const { stand, pruefe } = messung(page);
	const haupt = page.locator('#hauptinhalt');
	const markiere = async () => {
		await haupt
			.getByRole('checkbox', { name: / auswählen$/ })
			.nth(1)
			.check();
		await expect(haupt.getByText('1 ausgewählt')).toBeVisible();
	};
	await uiLogin(page);

	await gehZu(page, '/kiosk');
	await scanneWieScanner(page, ausweis);
	await expect(haupt.getByRole('table', { name: 'Ausleihen' }).getByText(titel)).toBeVisible();
	await pruefe('Leserakte');
	await haupt.getByRole('tab', { name: /^Gebühren/ }).click();
	await expect(haupt.getByRole('button', { name: 'Stornieren' })).toBeVisible();
	await pruefe('Leserakte → Gebühren');

	await gehZu(page, `/medienkatalog/buch/${buch}`);
	await expect(haupt.getByText('08a')).toBeVisible();
	await pruefe('Buchakte');
	await haupt.getByRole('tab', { name: /^Exemplare/ }).click();
	await markiere();
	await pruefe('Buchakte → Exemplare, eins markiert');
	await haupt.getByRole('button', { name: 'Titel bearbeiten' }).click();
	await expect(haupt.getByRole('button', { name: 'Exemplar löschen' })).toHaveCount(2);
	await pruefe('Titel bearbeiten');

	await gehZu(page, '/schuelerdatei');
	await markiere();
	await pruefe('Leserdatei, einer markiert');
	await gehZu(page, '/medienkatalog');
	await page.getByRole('tab', { name: 'Titel-Verwaltung' }).click();
	await markiere();
	await pruefe('Titel-Verwaltung, einer markiert');
	keineFunde(stand.funde);
});

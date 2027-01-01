// Gate: Alle Suchpillen sehen gleich aus, und die Hero-Felder haben beim Betreten Fokus.
//
// Absprache vom 10.08.2026: „die omnibox bei mein portal und katalog ist eine komplett andere,
// es fehlt auch der fokus". Er hatte recht, und zwar an sieben Messwerten gleichzeitig —
// Höhe (48 gegen 42/58), Radius (Pille gegen 12 px), Fläche, Rahmen, Fokusfarbe,
// Schriftgröße und Platzhaltertext („… suchen …" gegen „… eingeben …"). Ursache waren
// drei Kopien derselben Bauart, die auseinandergelaufen sind.
//
// Warum gemessen und nicht gegrept: Genau diese Werte stehen als Utility-Klassen in vier
// Dateien. Ein Grep zählt Namen, aber niemand liest Namen — man sieht 48 px gegen 58 px.
//
// Warum der Fokus NICHT mit fill() geprüft wird: locator.fill() fokussiert das Feld
// implizit und macht damit jeden Fokusfehler unsichtbar. Genau daran ist im Kiosk schon
// einmal ein Scanner-Problem vorbeigelaufen. Hier wird blind getippt — wie ein Scanner es
// tut — und danach nachgesehen, wo die Zeichen gelandet sind.
import { test, expect } from '@playwright/test';
import { uiLogin, gehZu, querySQL, seedSQL, bewegungVorbei } from './helpers.js';

/** Räumt nach dem Test weg, was er angelegt hat; über die Kennung, nicht über die Adresse. */
let aufraeumen = () => {};
test.afterEach(() => {
	aufraeumen();
	aufraeumen = () => {};
});

/**
 * Die Bildschirme, auf denen eine Suchpille steht; `oeffne` nennt den Reiter, in dem sie steht.
 * @type {{ name: string, pfad: string, id: string, oeffne?: string }[]}
 */
const PILLEN = [
	{ name: 'Kiosk (Omnibox)', pfad: '/kiosk', id: 'omnibox-input' },
	{ name: 'Medienkatalog', pfad: '/medienkatalog', id: 'katalog-suchfeld' },
	{ name: 'Mein Portal', pfad: '/kollegium-portal', id: 'portal-suchfeld' },
	// Eine Suche je Verwaltungsseite, überall dieselbe Pille (Absprache vom 04.09.2026: „eine
	// Leiste … es soll gleich aussehen"). Vorher trugen diese Seiten das 36-px-Suchfeld
	// im Werkzeugbalken, weil darüber noch die globale Suchleiste stand.
	{ name: 'Leserdatei', pfad: '/schuelerdatei', id: 'schuelerdatei-suchfeld' },
	{ name: 'Mahnwesen', pfad: '/mahnwesen', id: 'mahnwesen-suchfeld' },
	{ name: 'Klassensätze', pfad: '/schulklassen', id: 'klassensaetze-suchfeld' },
	{
		name: 'Mein Portal › Klassensätze',
		pfad: '/kollegium-portal',
		id: 'klassensaetze-suchfeld',
		oeffne: 'Klassensätze'
	},
	{
		name: 'Mein Portal › Schulbücher',
		pfad: '/kollegium-portal',
		id: 'schulbuecher-suche',
		oeffne: 'Schulbücher'
	},
	{ name: 'Benutzer & Rechte', pfad: '/berechtigungen', id: 'benutzer-suchfeld' },
	{ name: 'Signaturen', pfad: '/systematik', id: 'signaturen-suchfeld' },
	{ name: 'Schlagworte', pfad: '/systematik', id: 'schlagworte-suchfeld', oeffne: 'Schlagworte' },
	{ name: 'Abgänger', pfad: '/abgaenger', id: 'abgaenger-suchfeld' }
];

/**
 * Der öffentliche OPAC steht bewusst getrennt: Er liegt vor jeder Anmeldung, und die
 * angemeldete Sitzung würde /katalog gar nicht erst so ausliefern (siehe
 * katalog-pfadkollision.spec.js). Gemessen wird er mit denselben Werten.
 */
const OPAC = { name: 'Öffentlicher Katalog', pfad: '/katalog', id: 'opac-suchfeld' };

/** Die Felder, die beim Betreten der Seite den Fokus tragen MÜSSEN. */
const MIT_FOKUS = [
	{ name: 'Mein Portal', pfad: '/kollegium-portal', id: 'portal-suchfeld', anmelden: true },
	{ name: 'Kiosk (Omnibox)', pfad: '/kiosk', id: 'omnibox-input', anmelden: true },
	{ name: 'Öffentlicher Katalog', pfad: OPAC.pfad, id: OPAC.id, anmelden: false }
];

/**
 * Liest die Werte, die den sichtbaren Unterschied ausmachen — vom Feld UND von der
 * Pille, in der es sitzt. Die Pille trägt Fläche, Rahmen und Radius, das Feld die
 * Schrift; ein Vergleich nur des einen oder anderen ginge an der Sache vorbei.
 */
const MESSEN = (/** @type {string} */ id) => {
	const feld = document.getElementById(id);
	if (!feld) return null;
	const pille = feld.parentElement;
	if (!pille) return null;
	const p = getComputedStyle(pille);
	const f = getComputedStyle(feld);
	return {
		hoehe: Math.round(pille.getBoundingClientRect().height),
		radius: p.borderRadius,
		flaeche: p.backgroundColor,
		rahmenbreite: p.borderTopWidth,
		// Die FARBE des Randes, nicht nur seine Breite.
		//
		// Bis zum 11.08.2026 verglich dieser Test nur borderTopWidth. Eine Pille mit rotem
		// statt blauem Fokusrand wäre also durchgegangen — und genau daran kam beim
		// Nebeneinanderlegen zweier Bildschirme der Zweifel auf („da fehlt die blaue Linie").
		// Ein Gate, das die auffälligste Eigenschaft nicht misst, beantwortet die Frage
		// nicht, für die es gebaut wurde.
		randfarbe: p.borderTopColor,
		// Der Fokusring liegt als box-shadow an (Tailwinds ring-*), nicht als border.
		ring: p.boxShadow,
		schriftgroesse: f.fontSize,
		textfarbe: f.color
	};
};

/**
 * Zwei gleiche Messungen genügen nicht: Zeichnet der Browser unter Last dazwischen kein Bild, steht die
 * Überblendung still, und beide zeigen noch das Feld ohne Fokus.
 */
const blendeVorbei = (/** @type {import('@playwright/test').Page} */ page, id) =>
	bewegungVorbei(page.locator(`#${id}`).locator('..'));

/**
 * Misst eine Pille im FOKUSSIERTEN Zustand.
 *
 * Zwei Anläufe, zwei Lehren:
 *
 * 1. Ohne jede Vorbereitung misst man Animationen. Portal und OPAC ziehen den Fokus beim
 *    Betreten, `focus-within` blendet die Fläche über 200 ms nach Weiß, und gemessen
 *    wurden zwei Zwischenbilder derselben Überblendung (rgb(247,246,249) gegen
 *    rgb(242,241,245)) — ein Unterschied, den es nicht gab.
 *
 * 2. Der naheliegende Ausweg „blur() und im Ruhezustand messen" funktioniert hier NICHT.
 *    Die Kiosk-Omnibox holt sich den Fokus per Effekt zurück, sobald sie ihn verliert —
 *    absichtlich, sie ist ein Scanner-Terminal. Die Messung fiel dort mal auf den
 *    ruhenden, mal auf den fokussierten Zustand und war damit von der Tagesform abhängig.
 *
 * Deshalb wird der Zustand gemessen, den JEDE Pille zuverlässig einnehmen kann: Feld
 * fokussieren, warten bis nichts mehr überblendet und zwei Messungen gleich sind. Höhe,
 * Radius, Rahmen, Schriftgröße und Textfarbe hängen ohnehin nicht am Fokus — genau die
 * Werte, an denen Portal, OPAC und Katalog auseinanderliefen. Die ruhende Füllfarbe deckt
 * die Ratsche in src/lib/frontend-hygiene-suchfelder.test.js ab: Wer sie ändern wollte,
 * müsste das Bauteil anfassen.
 */
async function fokussiertMessen(/** @type {import('@playwright/test').Page} */ page, id) {
	const traegtFokus = () =>
		page.evaluate((/** @type {string} */ feldId) => document.activeElement?.id === feldId, id);

	let vorher = null;
	for (let i = 0; i < 20; i++) {
		// Eine Messung zählt nur, wenn das Feld den Fokus davor und danach trägt. Nimmt ihn
		// etwas auf der Seite weg, wären zwei gleiche Messungen sonst zwei Messungen ohne Fokus.
		if (!(await traegtFokus())) {
			await page.focus(`#${id}`);
			vorher = null;
		}
		await blendeVorbei(page, id);
		const jetzt = await page.evaluate(MESSEN, id);
		if (await traegtFokus()) {
			if (vorher && JSON.stringify(vorher) === JSON.stringify(jetzt)) return jetzt;
			vorher = jetzt;
		} else {
			vorher = null;
		}
		await page.waitForTimeout(50);
	}
	return vorher;
}

test('Jede Suchpille hat dieselben Maße, Farben und Schriftgröße', async ({ page }) => {
	await uiLogin(page);

	/** @type {{name: string, werte: any}[]} */
	const gemessen = [];
	for (const { name, pfad, id, oeffne } of PILLEN) {
		await page.goto(pfad);
		if (oeffne) await page.getByRole('tab', { name: oeffne }).click();
		await page.locator(`#${id}`).waitFor();
		const werte = await fokussiertMessen(page, id);
		expect(werte, `${name}: Pille nicht messbar`).not.toBeNull();
		gemessen.push({ name, werte });
	}

	// Der öffentliche OPAC kommt ohne Anmeldung — deshalb ein eigener Kontext, aber
	// dieselbe Messung. Er war eine der beiden Stellen, die nebeneinandergelegt wurden.
	await page.context().clearCookies();
	await page.goto(OPAC.pfad);
	await page.locator(`#${OPAC.id}`).waitFor();
	const opacWerte = await fokussiertMessen(page, OPAC.id);
	expect(opacWerte, 'OPAC: Pille nicht messbar').not.toBeNull();
	gemessen.push({ name: OPAC.name, werte: opacWerte });

	// Gegenprobe gegen einen stillen Nulllauf: Ohne sie wäre der Test auch grün, wenn
	// die Schleife nie etwas gefunden hätte.
	expect(
		gemessen,
		'Nicht jede Pille wurde gemessen — die Schleife lief teilweise leer'
	).toHaveLength(PILLEN.length + 1);

	const [erste, ...weitere] = gemessen;
	for (const p of weitere) {
		expect(
			p.werte,
			`„${p.name}" weicht von „${erste.name}" ab.\n` +
				`  ${erste.name}: ${JSON.stringify(erste.werte)}\n` +
				`  ${p.name}: ${JSON.stringify(p.werte)}\n` +
				`Suchfelder kommen aus components/ui/Suchpille.svelte — eine eigene Fassung ` +
				`läuft davon weg, wie es zwischen Portal, OPAC und Medienkatalog passiert ist.`
		).toEqual(erste.werte);
	}

	// Und die Pille ist wirklich eine Pille (M3: volle Rundung), nicht das 12-px-Rechteck
	// eines Formularfeldes. Ohne diese Zusage wären auch drei gleich FALSCHE Felder grün.
	expect(Math.round(parseFloat(erste.werte.radius))).toBeGreaterThanOrEqual(24);
	expect(erste.werte.hoehe).toBe(48);
});

/**
 * Läuft im Browser: wie weit die Pille über ihren Kasten hinaus zeichnet (Ring außen, Umriss)
 * und wie viel Platz je Seite bis zum nächsten Vorfahren bleibt, der abschneidet. Ein
 * Rollbereich schneidet an seiner Innenkante ab, was übersteht.
 */
const RAHMEN_UND_PLATZ = (/** @type {string} */ id) => {
	const pille = document.getElementById(id)?.parentElement;
	if (!pille) return null;
	const stil = getComputedStyle(pille);
	let aussen = 0;
	let innen = 0;
	const schichten = stil.boxShadow === 'none' ? [] : stil.boxShadow.split(/,(?![^(]*\))/);
	for (const schicht of schichten) {
		const kanaele = ((schicht.match(/rgba?\([^)]*\)/) || [''])[0].match(/[\d.]+/g) || []).map(
			parseFloat
		);
		if (kanaele.length === 4 && kanaele[3] === 0) continue;
		const masse = (schicht.replace(/rgba?\([^)]*\)/g, '').match(/-?[\d.]+px/g) || []).map(
			parseFloat
		);
		const breite = (masse[2] ?? 0) + (masse[3] ?? 0); // Weichzeichnung + Ausdehnung
		if (schicht.includes('inset')) innen = Math.max(innen, breite);
		else aussen = Math.max(aussen, breite);
	}
	if (stil.outlineStyle !== 'none') {
		aussen = Math.max(
			aussen,
			parseFloat(stil.outlineWidth) + Math.max(0, parseFloat(stil.outlineOffset))
		);
	}
	const p = pille.getBoundingClientRect();
	const platz = { oben: Infinity, unten: Infinity, links: Infinity, rechts: Infinity };
	for (let v = pille.parentElement; v; v = v.parentElement) {
		const s = getComputedStyle(v);
		const r = v.getBoundingClientRect();
		const links = r.left + v.clientLeft;
		const oben = r.top + v.clientTop;
		if (s.overflowX !== 'visible') {
			platz.links = Math.min(platz.links, p.left - links);
			platz.rechts = Math.min(platz.rechts, links + v.clientWidth - p.right);
		}
		if (s.overflowY !== 'visible') {
			platz.oben = Math.min(platz.oben, p.top - oben);
			platz.unten = Math.min(platz.unten, oben + v.clientHeight - p.bottom);
		}
	}
	return { aussen, innen, rahmen: parseFloat(stil.borderTopWidth), platz };
};

// Der Fokusrahmen ist 2 px stark: 1 px Rand und 1 px Ring. Die Pille sitzt bündig an der Kante
// des Rollbereichs; ein Ring außen fehlt dort, und unten steht die Linie doppelt so stark wie
// an den übrigen Seiten. Geprüft wird, ob alles, was außen gezeichnet wird, Platz hat.
test('Der Fokusrahmen jeder Suchpille ist an allen vier Seiten ganz zu sehen', async ({ page }) => {
	await uiLogin(page);

	/** @type {string[]} */
	const abgeschnitten = [];
	let gemessen = 0;
	const messe = async (/** @type {(typeof PILLEN)[number]} */ pille) => {
		await page.goto(pille.pfad);
		if (pille.oeffne) await page.getByRole('tab', { name: pille.oeffne }).click();
		await page.locator(`#${pille.id}`).waitFor();
		await fokussiertMessen(page, pille.id);
		// Ohne diese Zusage wäre der Test auch grün, wenn der Ring ganz fehlte. Der Ring
		// blendet über 200 ms ein, und fokussiertMessen sieht ihn nicht: Die Messung wartet,
		// bis er in voller Stärke steht. Fehlt er, läuft die Frist ab.
		await expect
			.poll(
				async () => {
					const w = await page.evaluate(RAHMEN_UND_PLATZ, pille.id);
					return w ? w.rahmen + w.innen + w.aussen : null;
				},
				{ message: `${pille.name}: Der Fokusrahmen ist 2 px stark (Rand und Ring).` }
			)
			.toBe(2);
		const werte = await page.evaluate(RAHMEN_UND_PLATZ, pille.id);
		expect(werte, `${pille.name}: Pille nicht messbar`).not.toBeNull();
		gemessen++;
		for (const [seite, platz] of Object.entries(werte.platz)) {
			if (platz < werte.aussen) {
				abgeschnitten.push(
					`  ${pille.name}, ${seite}: ${werte.aussen} px außen, ${platz} px Platz`
				);
			}
		}
	};
	for (const pille of PILLEN) await messe(pille);
	// Der öffentliche Katalog kommt ohne Anmeldung, wie im Vergleich darüber.
	await page.context().clearCookies();
	await messe(OPAC);

	expect(gemessen, 'Nicht jede Pille wurde gemessen').toBe(PILLEN.length + 1);
	expect(
		abgeschnitten.join('\n'),
		`Der Fokusrahmen wird abgeschnitten:\n${abgeschnitten.join('\n')}\n` +
			`Der Ring gehört nach innen (ring-inset in ui/Suchpille.svelte und Omnibox.svelte).`
	).toBe('');
});

test('Im Ruhezustand sind die Pillen gefüllt und randlos — nicht dauerhaft im Fokus-Aussehen', async ({
	page
}) => {
	await uiLogin(page);

	// Hier stehen nur Seiten, deren Pille den Fokus NICHT von selbst nimmt — und diese Liste
	// ist am 11.08.2026 von zwei auf einen Eintrag geschrumpft, weil der zweite eine
	// Falschaussage war:
	//
	// Der Kiosk fehlte schon immer bewusst. Seine Omnibox holt sich den Fokus per Effekt
	// zurück, sobald sie ihn verliert — sie ist ein Scanner-Terminal, ein verlorener Fokus
	// wäre ein verlorener Scan. Sie steht deshalb DAUERHAFT im Fokus-Aussehen.
	//
	// „Mein Portal" stand hier zu Unrecht. Die Pille dort trägt `autofokus`
	// (KollegiumPortal.svelte) und nimmt sich den Fokus beim Mounten. Der Test kam trotzdem
	// durch, weil er sich mit `document.activeElement.blur()` erst den Zustand herstellte,
	// den er messen wollte — einen, den kein Nutzer je zu Gesicht bekommt. Der
	// blaue Rand ist auf der Produktion aufgefallen, während dieses Gate grün war. Gemessen am
	// laufenden Stack:
	//
	//   Medienkatalog  Fläche rgb(241,240,244)  Rand transparent      Fokus: nein
	//   Mein Portal    Fläche rgb(255,255,255)  Rand rgb(0,97,164)    Fokus: JA
	//
	// Das `blur()` ist deshalb ersatzlos weg: Was gemessen wird, muss der Zustand beim
	// Laden sein. Für das Portal steht die Zusage jetzt im Test darunter — als das, was sie
	// ist, nämlich Absicht.
	// Der Medienkatalog ist am 18.09.2026 aus dieser Liste gewandert: Seine Pille trägt
	// seitdem `autofokus`, damit ein Handscanner dort ohne Mausklick trifft (gemessen
	// vorher: Fokus auf <body>, blind Getipptes landete nirgends). Die Zusage dafür steht
	// als eigener Test unten — dieselbe Form wie beim Portal. Damit dieses Gate nicht
	// stumm wird, messen hier jetzt zwei Seiten, deren Pille weiterhin ruht.
	const RUHIG = [
		{ name: 'Mahnwesen', pfad: '/mahnwesen', id: 'mahnwesen-suchfeld' },
		{ name: 'Signaturen', pfad: '/systematik', id: 'signaturen-suchfeld' }
	];

	for (const { name, pfad, id } of RUHIG) {
		await gehZu(page, pfad);
		await page.locator(`#${id}`).waitFor();

		// Auf einen stabilen Wert warten: focus-within blendet über 200 ms um.
		let vorher = null;
		let werte = null;
		for (let i = 0; i < 20; i++) {
			await blendeVorbei(page, id);
			werte = await page.evaluate(MESSEN, id);
			if (vorher && JSON.stringify(vorher) === JSON.stringify(werte)) break;
			vorher = werte;
			await page.waitForTimeout(50);
		}

		expect(werte.flaeche, `${name}: im Ruhezustand gefüllt, nicht weiß`).not.toBe(
			'rgb(255, 255, 255)'
		);
		expect(werte.randfarbe, `${name}: im Ruhezustand randlos`).toBe('rgba(0, 0, 0, 0)');
	}
});

// Die Gegenprobe zum Test darüber — und der Grund, warum „Mein Portal" dort nicht mehr steht.
//
// Die Pille im Portal sieht beim Laden anders aus als im Medienkatalog, und das ist kein
// Designbruch, sondern ein Zustand: Die Seite hat genau eine Funktion (suchen, um einen
// Klassensatz zu reservieren), deshalb trägt ihre Suchpille `autofokus`. Wer den Fokus
// bekommt, wird weiß und blau umrandet — dasselbe Bauteil, andere Lage.
//
// Dieser Test hält das als ABSICHT fest. Nimmt jemand `autofokus` heraus, wird er rot und
// erzwingt die Entscheidung, statt sie stillschweigend zu kippen.
test('Mein Portal nimmt den Fokus beim Laden — und trägt deshalb bewusst das Fokus-Aussehen', async ({
	page
}) => {
	await uiLogin(page);
	await gehZu(page, '/kollegium-portal');
	await page.locator('#portal-suchfeld').waitFor();

	// Ohne Zutun — kein Klick, kein focus(). Genau darin liegt der Unterschied zum
	// Medienkatalog, und genau das hat der alte Test mit seinem blur() zugedeckt.
	await expect(
		page.locator('#portal-suchfeld'),
		'die Portal-Suchpille holt sich den Fokus selbst (autofokus in KollegiumPortal.svelte)'
	).toBeFocused();

	let vorher = null;
	let werte = null;
	for (let i = 0; i < 20; i++) {
		await blendeVorbei(page, 'portal-suchfeld');
		werte = await page.evaluate(MESSEN, 'portal-suchfeld');
		if (vorher && JSON.stringify(vorher) === JSON.stringify(werte)) break;
		vorher = werte;
		await page.waitForTimeout(50);
	}

	// Bewusst als Gegensatz zum Ruhezustand formuliert und nicht als Palettenwert: WELCHES
	// Blau der Fokusrand trägt, prüft der Vergleichstest weiter oben für alle Pillen
	// gemeinsam. Hier zählt nur, dass diese Pille beim Laden im Fokus-Aussehen steht.
	expect(werte.flaeche, 'im Fokus weiß, nicht gefüllt').toBe('rgb(255, 255, 255)');
	expect(werte.randfarbe, 'im Fokus umrandet, nicht randlos').not.toBe('rgba(0, 0, 0, 0)');
});

for (const { name, pfad, id, anmelden } of MIT_FOKUS) {
	test(`${name}: die Suchpille hat beim Betreten den Fokus`, async ({ page }) => {
		if (anmelden) await uiLogin(page);
		await page.goto(pfad);
		await page.locator(`#${id}`).waitFor();

		// Erst: Bekommt das Feld den Fokus überhaupt, ohne dass jemand hinklickt?
		//
		// Die Frist ist bewusst großzügig. Gemessen am 10.08.2026 zieht der Kiosk den
		// Fokus 35–60 ms nach dem Rendern (Omnibox.svelte holt ihn über ein
		// setTimeout(…, 50), weil dort kein Element-Ref gebunden ist). Das ist für einen
		// Menschen unbemerkbar; die Eigenschaft, um die es geht, ist „das Feld nimmt den
		// ersten Anschlag" und nicht „innerhalb von N Millisekunden". Eine knappe Frist
		// machte den Test auf einem ausgelasteten CI-Rechner flatterig, ohne mehr zu
		// beweisen — bleibt der Fokus GANZ aus, läuft sie ohnehin ab.
		await expect
			.poll(() => page.evaluate(() => document.activeElement?.id ?? ''), { timeout: 2000 })
			.toBe(id);

		// Dann: blind tippen, ohne vorher irgendwo hinzuklicken — so verhält sich ein
		// Barcode-Scanner. Das ist nicht dieselbe Frage wie oben: Zwischen Fokus und
		// erstem Zeichen kann ihn etwas anderes wieder an sich ziehen, und dann ist der
		// Scan verloren, ohne dass jemand eine Fehlermeldung sieht.
		await page.keyboard.type('9783');

		const wo = await page.evaluate(() => ({
			id: document.activeElement?.id ?? '',
			wert: /** @type {HTMLInputElement} */ (document.activeElement)?.value ?? ''
		}));

		expect(
			wo.id,
			`Der erste Anschlag ging ins Leere — er landete bei „${wo.id || '(nichts)'}" statt in #${id}.`
		).toBe(id);
		expect(wo.wert).toContain('9783');
	});
}

/**
 * Die Seiten, auf denen die Startlinie gilt: eine Verwaltungsseite mit einer Suchpille.
 *
 * Der OPAC steht bewusst NICHT hier: eine oeffentliche Seite mit eigenem Kopf. Sein
 * AUSSEHEN misst der Test oben mit, seine Position ist eine andere Frage. Die Theke steht
 * seit dem 01.10.2026 hier: Ihre Leiste begann 32 px tiefer als auf den anderen Seiten.
 *
 * `reiter` sagt, ob ueber der Suche ein Reiterband steht. Das ist die EINZIGE Sache, die
 * dort stehen darf.
 */
const STARTLINIE = [
	{ name: 'Kiosk (Omnibox)', pfad: '/kiosk', id: 'omnibox-input', reiter: false },
	{ name: 'Medienkatalog', pfad: '/medienkatalog', id: 'katalog-suchfeld', reiter: true },
	{ name: 'Leserdatei', pfad: '/schuelerdatei', id: 'schuelerdatei-suchfeld', reiter: true },
	{
		name: 'Leserdatei › Ehemalige',
		pfad: '/schuelerdatei',
		id: 'ehemalige-suchfeld',
		reiter: true,
		oeffne: 'Ehemalige'
	},
	{ name: 'Mahnwesen', pfad: '/mahnwesen', id: 'mahnwesen-suchfeld', reiter: true },
	{ name: 'Mein Portal', pfad: '/kollegium-portal', id: 'portal-suchfeld', reiter: true },
	{ name: 'Benutzer & Rechte', pfad: '/berechtigungen', id: 'benutzer-suchfeld', reiter: true },
	{ name: 'Klassensätze', pfad: '/schulklassen', id: 'klassensaetze-suchfeld', reiter: false },
	{
		name: 'Mein Portal › Klassensätze',
		pfad: '/kollegium-portal',
		id: 'klassensaetze-suchfeld',
		reiter: true,
		oeffne: 'Klassensätze'
	},
	{
		name: 'Mein Portal › Schulbücher',
		pfad: '/kollegium-portal',
		id: 'schulbuecher-suche',
		reiter: true,
		oeffne: 'Schulbücher'
	},
	{ name: 'Signaturen', pfad: '/systematik', id: 'signaturen-suchfeld', reiter: true },
	{
		name: 'Schlagworte',
		pfad: '/systematik',
		id: 'schlagworte-suchfeld',
		reiter: true,
		oeffne: 'Schlagworte'
	},
	{ name: 'Abgänger', pfad: '/abgaenger', id: 'abgaenger-suchfeld', reiter: false }
];

/**
 * Misst, wo die Pille beginnt und was ueber ihr steht.
 *
 * Bezugspunkt ist die Oberkante des inneren `<main>` — der Arbeitsflaeche, in die der
 * Router die Seite stellt. Die aeussere Polsterung sitzt davor in App.svelte und ist fuer
 * alle Seiten dieselbe; sie darf die Messung nicht mitbewegen.
 *
 * „Darueber" heisst: sichtbar, kein Vorfahre der Pille (eine Huelle zaehlt nicht) und mit
 * der Unterkante ueber der Pillen-Oberkante. Von geschachtelten Treffern zaehlt nur der
 * aeusserste — sonst meldete eine Knopfzeile sich als sechs Funde.
 */
const STARTLINIE_MESSEN = (/** @type {string} */ id) => {
	const feld = document.getElementById(id);
	if (!feld) return null;
	const pille = feld.parentElement;
	const flaeche = feld.closest('main');
	if (!pille || !flaeche) return null;
	const p = pille.getBoundingClientRect();
	const f = flaeche.getBoundingClientRect();
	/** @type {{el: Element, wie: string}[]} */
	const drueber = [];
	for (const el of flaeche.querySelectorAll('*')) {
		if (el.contains(pille)) continue;
		const r = el.getBoundingClientRect();
		if (r.width === 0 || r.height === 0) continue;
		// sr-only (die unsichtbare Seitenüberschrift aus Hauptbereich.svelte; Tailwind v4:
		// clip-path inset(50%), 1×1 px): nur für Screenreader — steht nicht „über" der Pille.
		if (getComputedStyle(el).clipPath === 'inset(50%)') continue;
		if (r.bottom > p.top + 1) continue;
		if (drueber.some((d) => d.el.contains(el))) continue;
		drueber.push({
			el,
			wie:
				`${el.getAttribute('role') || el.tagName.toLowerCase()} ` +
				`(${Math.round(r.height)} px, „${(el.textContent || '').trim().slice(0, 40)}")`
		});
	}
	return {
		start: Math.round(p.top - f.top),
		drueber: drueber.map((d) => d.wie),
		rollen: drueber.map((d) => d.el.getAttribute('role') || d.el.tagName.toLowerCase())
	};
};

test('Die Suchpille beginnt auf jeder Seite an derselben Startlinie', async ({ page }) => {
	// Absprache vom 04.09.2026 an zwei Bildschirmfotos: „hier ist die Suchleiste immer an
	// anderen Positionen … ich empfinde es an dieser Stelle als Stilbruch."
	//
	// Er hatte recht, und das Gate darueber konnte es nicht sehen: Es misst Hoehe, Radius,
	// Flaeche, Rahmen, Schrift und Farbe — also wie die Pille AUSSIEHT, nicht wo sie
	// STEHT. Das Mahnwesen fuellte als einzige von sechzehn Routen den `aktionen`-Slot von
	// Seitenrahmen; seine Knopfzeile stand ueber den Reitern und schob die Pille 84 px nach
	// unten. Signaturen und Benutzer & Rechte trugen je einen Erklaersatz darueber.
	//
	// Die Hausordnung, die hier zugesichert wird (und die Material 3 so vorgibt — die
	// Suchleiste ist „a persistent and prominent search field at the top of the screen"
	// und nimmt den Platz der App-Leiste ein, Reiter sitzen „at the top of the content
	// pane under an app bar"): Ueber der Suche steht ein Reiterband oder nichts. Keine
	// Knopfzeile, kein Erklaersatz, keine Werkzeugleiste.
	//
	// Warum kein fester Pixelwert zugesichert wird: Gefragt ist Gleichheit, nicht eine
	// Zahl. Ein Wert aus dem Test heraus waere beim naechsten Schriftwechsel falsch, ohne
	// dass irgendetwas kaputt waere.
	//
	// Eine wartende Zugangsanfrage gehört dazu: Ihre Zeile stand über der Pille von „Benutzer &
	// Rechte", und ohne Anfrage in den Testdaten sah dieser Test das nicht.
	const [konto, leser] = querySQL(
		`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, zugang_beantragt_am)
		 VALUES ('Probe', 'Startlinie', 'probe.startlinie@test.local', 'kollegium', false, now())
		 RETURNING id || '|' || leser_id`
	)
		.split('\n')[0] // psql hängt „INSERT 0 1" an
		.split('|');
	aufraeumen = () =>
		seedSQL(`DELETE FROM benutzer WHERE id = '${konto}'; DELETE FROM leser WHERE id = '${leser}';`);
	await uiLogin(page);

	/** @type {{name: string, reiter: boolean, werte: any}[]} */
	const gemessen = [];
	for (const { name, pfad, id, reiter, oeffne } of STARTLINIE) {
		await gehZu(page, pfad);
		if (oeffne) await page.getByRole('tab', { name: oeffne }).click();
		await page.locator(`#${id}`).waitFor();
		// Die Reiter des Mahnwesens kommen erst mit den Daten; vorher stünde die Pille zu hoch.
		if (reiter) await page.locator('main [role=tablist]').first().waitFor();
		// Reiterzahlen und Listen laden nach und aendern die Hoehe des Bandes nicht,
		// aber Ladeplatzhalter darueber koennten es. Auf Ruhe warten.
		let vorher = null;
		let werte = null;
		for (let i = 0; i < 20; i++) {
			werte = await page.evaluate(STARTLINIE_MESSEN, id);
			if (vorher && JSON.stringify(vorher) === JSON.stringify(werte)) break;
			vorher = werte;
			await page.waitForTimeout(100);
		}
		expect(werte, `${name}: Pille nicht messbar`).not.toBeNull();
		gemessen.push({ name, reiter, werte });
	}

	// Gegenprobe gegen den stillen Nulllauf.
	expect(
		gemessen,
		'Nicht jede Seite wurde gemessen — die Schleife lief teilweise leer'
	).toHaveLength(STARTLINIE.length);

	// 1. Ueber der Pille steht ein Reiterband oder nichts.
	for (const s of gemessen) {
		expect(
			s.werte.rollen,
			`Über der Suchpille von „${s.name}" steht etwas, das dort nicht hingehört:\n` +
				s.werte.drueber.map((/** @type {string} */ d) => `  • ${d}`).join('\n') +
				`\nErlaubt ist dort ${s.reiter ? 'genau ein Reiterband' : 'nichts'}. ` +
				`Knopfzeilen und Erklärsätze stehen UNTER der Pille ` +
				`(Vorbild: SchuelerdateiLeiste, MahnwesenSuchleiste, Signaturen).`
		).toEqual(s.reiter ? ['tablist'] : []);
	}

	// 2. Seiten mit Reiterband beginnen alle an derselben Linie, Seiten ohne bei null.
	const mitReiter = gemessen.filter((s) => s.reiter);
	const ohneReiter = gemessen.filter((s) => !s.reiter);
	expect(mitReiter.length, 'Keine Seite mit Reiterband gemessen').toBeGreaterThan(1);
	expect(ohneReiter.length, 'Keine Seite ohne Reiterband gemessen').toBeGreaterThan(1);

	for (const s of ohneReiter) {
		expect(
			s.werte.start,
			`„${s.name}" hat kein Reiterband — die Pille muss dann das erste Element sein.`
		).toBe(0);
	}

	const linie = mitReiter[0];
	for (const s of mitReiter.slice(1)) {
		expect(
			s.werte.start,
			`„${s.name}" beginnt bei ${s.werte.start} px, „${linie.name}" bei ${linie.werte.start} px. ` +
				`Beide tragen ein Reiterband — der Abstand Reiter→Pille ist im Haus derselbe ` +
				`(gap-6 der Hülle + mt-4 der Suchzeile).`
		).toBe(linie.werte.start);
	}
});

// Dieselbe Zusage wie für „Mein Portal", für die Seiten, an denen seit dem 18.09.2026
// gescannt wird: Medienkatalog, Leserdatei und die Titelsuche der Bestellungen.
//
// Der Grund ist nicht Gestaltung, sondern ein gemessener Verlust: Ein Handscanner tippt in
// das FOKUSSIERTE Element. Ohne Autofokus lag der Fokus dort auf <body>, ein Scan ging
// spurlos verloren — kein Fehler, keine Meldung, nur nichts. Dass die Pille dadurch beim
// Laden weiß und blau umrandet ist, ist der Preis und ausdrücklich gewollt.
//
// Nimmt jemand `autofokus` heraus, wird dieser Test rot und erzwingt die Entscheidung,
// statt sie stillschweigend zu kippen.
test('Die Scanner-Seiten nehmen den Fokus beim Laden — damit der erste Scan nicht verloren geht', async ({
	page
}) => {
	await uiLogin(page);
	const SCANNER = [
		{ name: 'Medienkatalog', pfad: '/medienkatalog', id: 'katalog-suchfeld' },
		{ name: 'Leserdatei', pfad: '/schuelerdatei', id: 'schuelerdatei-suchfeld' },
		{ name: 'Bestellungen (Titelsuche)', pfad: '/bestellungen', id: 'book' }
	];
	for (const { name, pfad, id } of SCANNER) {
		await gehZu(page, pfad);
		await page.locator(`#${id}`).waitFor();
		await expect(
			page.locator(`#${id}`),
			`${name}: Suchfeld hat beim Laden den Fokus`
		).toBeFocused();

		// Der eigentliche Beweis: blind tippen, wie es der Scanner tut.
		await page.keyboard.type('E2E-SCAN-1');
		await expect(page.locator(`#${id}`), `${name}: blind Getipptes landet im Feld`).toHaveValue(
			'E2E-SCAN-1'
		);
	}
});

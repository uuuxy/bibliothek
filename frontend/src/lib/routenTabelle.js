/**
 * @file routenTabelle.js
 * Die Zuordnung Bildschirm → Adresse, eine Quelle für Routing-Effekt und popstate: Fehlt ein
 * Bildschirm in einer von zwei Kopien, wird seine Adresse nie gesetzt und nach einem
 * Neuladen nicht wiederhergestellt. Eine Tabelle ist Daten und gehört nicht in eine
 * Komponente.
 *
 * `media_catalog` liegt auf /medienkatalog und nicht auf dem Pfad des öffentlichen OPAC:
 * Beanspruchten beide denselben, landete ein angemeldeter Benutzer nach F5 im öffentlichen
 * Katalog, und die UI-Gates (control-hoehen, icon-trefferflaechen) vermäßen still den OPAC.
 *
 * Die Buchakte steht nicht hier: Ihr Pfad trägt die Kennung des Titels (routenAnwenden.js).
 *
 * @type {Record<string, string>}
 */
export const pfadJeBildschirm = {
	anfragen: '/anfragen',
	settings: '/einstellungen',
	inventory: '/inventur',
	students_dir: '/schuelerdatei',
	schulklassen: '/schulklassen',
	orders: '/bestellungen',
	media_catalog: '/medienkatalog',
	berichte: '/berichte',
	stats_detail: '/statistiken/renner',
	graduates: '/abgaenger',
	schuljahr: '/schuljahr',
	systematik: '/systematik',
	mahnwesen: '/mahnwesen',
	kollegium_portal: '/kollegium-portal',
	'system-logs': '/system-logs',
	berechtigungen: '/berechtigungen',
	'druck-center': '/druck-center',
	hilfe: '/hilfe',
	kiosk: '/kiosk'
};

// Unteransichten ohne eigenen Menüpunkt erben die Regel ihrer Elternansicht, die Detailseite der
// Statistik die ihres Reiters unter „Berichte“ (menue.js, erlaubteBildschirme). Ganz ohne
// Prüfung öffneten sich /medienkatalog/buch/{id} und /statistiken/renner über die URL-Zeile
// jedem angemeldeten Benutzer; Daten flössen keine (die Endpunkte antworten mit 403), aber
// eine Lehrkraft landete auf einer leeren, defekt wirkenden Seite statt in ihrem Portal.
/** @type {Record<string, string>} */
export const unteransichtBrauchtBildschirm = {
	book_detail: 'media_catalog',
	stats_detail: 'statistiken'
};

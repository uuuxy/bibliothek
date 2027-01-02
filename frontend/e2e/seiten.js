// Die Seiten der Navigation (src/lib/routenTabelle.js) für die messenden Gates.
//
// „Berichte“ ohne Zugangs- und Abgangsbuch, über die Adresse des Reiters „Bestellberichte“: Die Liste
// der Bücher ist am Entwicklungsrechner 67.000 Zeilen lang, und schon das erste Messen dauert dort
// länger als das Warten auf Ruhe. Symbolknöpfe und Textfelder stehen dort nur im Rahmen der
// Anwendung und im Zeitraum (zwei Datumsfelder fester Breite).
export const SEITEN = /** @type {const} */ ([
	['Ausleihe', '/kiosk'],
	['Anfragen', '/anfragen'],
	['Medienkatalog', '/medienkatalog'],
	['Druck-Center', '/druck-center'],
	['Klassensätze', '/schulklassen'],
	['Leserdatei', '/schuelerdatei'],
	['Mahnwesen', '/mahnwesen'],
	['Abgänger', '/abgaenger'],
	['Bestellungen', '/bestellungen'],
	['Inventur', '/inventur'],
	['Statistiken', '/statistiken'],
	['Berichte', '/bestellberichte'],
	['System-Logs', '/system-logs'],
	['Schuljahreswechsel', '/schuljahr'],
	['Systematik & Schlagworte', '/systematik'],
	['Benutzer & Rechte', '/berechtigungen'],
	['Einstellungen', '/einstellungen'],
	['Mein Portal', '/kollegium-portal'],
	['Hilfe', '/hilfe']
]);

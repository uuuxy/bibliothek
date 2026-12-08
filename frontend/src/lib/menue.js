import { BERICHTE_RECHTE, BERICHTE_REITER } from './components/berichte/berichteReiter.js';
import { DRUCK_RECHTE } from './components/etiketten/druckCenterReiter.js';
import { unteransichtBrauchtBildschirm } from './routenTabelle.js';

/**
 * @typedef {Object} MenuItem
 * @property {string} id
 * @property {string} label
 * @property {string} icon
 * @property {string} [permission]
 * @property {string[]} [permissions] - EINES davon genügt (Sammelpunkt wie „Einstellungen").
 * @property {string[]} [roles]
 * @property {boolean} [jedesKonto] - sichtbar für jedes angemeldete Konto, auch ganz ohne Recht
 */

/**
 * Prüft ein einzelnes Recht. Die EINE Stelle, an der die Regel steht: Admin darf
 * alles, sonst entscheidet die Rechteliste aus role_permissions ('*' = alles).
 *
 * Bewusst geteilt mit darfSehen — eine Ansicht, die ihre Rechteprüfung selbst
 * nachbaut, weicht beim nächsten Rollen-Feinschliff still von der Navigation ab:
 * Der Menüpunkt wäre dann sichtbar und die Aktion darin gesperrt, oder umgekehrt.
 *
 * @param {any} currentUser
 * @param {string} permission
 * @returns {boolean}
 */
export function hatRecht(currentUser, permission) {
	if (!currentUser) return false;
	if ((currentUser.rolle || '').toLowerCase() === 'admin') return true;
	const perms = currentUser.permissions || [];
	return perms.includes('*') || perms.includes(permission);
}

/**
 * Ob der Menüpunkt für diesen Benutzer sichtbar ist.
 * @param {MenuItem} item
 * @param {any} currentUser
 * @returns {boolean}
 */
export function darfSehen(item, currentUser) {
	if (!currentUser || item.jedesKonto) return !!currentUser;
	const r = (currentUser.rolle || '').toLowerCase();

	// Admin hat implizit alle Rechte, und zwar vor allen Sonderregeln: Sonst gälte die
	// Portal-Ausnahme darunter auch für Admins, und sie fänden die Klassensatz-Reservierung
	// nicht, obwohl das Backend sie hineinlässt.
	if (r === 'admin') return true;

	// Eine roles-Liste schränkt ein, sie ist keine Alternative zur Rechteprüfung, und sie gilt
	// auch für Punkte mit permission: Sonst sähe jede Rolle, der ein Admin das Recht eines
	// Punkts erteilt, auch einen Punkt, den roles auf Admins begrenzt.
	if (item.roles && !item.roles.includes(r)) return false;

	// Sammelpunkt: sichtbar, sobald EINE der genannten Türen dahinter offen ist.
	if (item.permissions) return item.permissions.some((p) => hatRecht(currentUser, p));

	return !!item.permission && hatRecht(currentUser, item.permission);
}

/**
 * Die Tab-IDs, die dieser Benutzer laut Navigation öffnen darf, und die Reiter von „Berichte“, die
 * er öffnen darf: Die Detailseite der Statistik erbt die Regel ihres Reiters, nicht die des
 * Menüpunkts, den auch die Rechte der Bücher und der Bestellungen öffnen.
 * @param {any} currentUser
 * @returns {Set<string>}
 */
export function erlaubteBildschirme(currentUser) {
	const menuepunkte = menueGruppen.flatMap((g) => g.items).filter((i) => darfSehen(i, currentUser));
	const reiter = BERICHTE_REITER.filter((r) => hatRecht(currentUser, r.recht));
	return new Set([...menuepunkte, ...reiter].map((x) => x.id));
}

/**
 * Darf dieser Bildschirm NICHT geöffnet werden? Beantwortet dieselbe Frage wie darfSehen,
 * nur für einen Tab statt für einen Menüpunkt — bewusst hier und nicht im Router, damit es
 * nicht wieder zwei Definitionen davon gibt, was eine Rolle erreichen darf.
 *
 * @param {string} tab
 * @param {Set<string>} erlaubt Ergebnis von erlaubteBildschirme
 * @returns {boolean}
 */
export function bildschirmGesperrt(tab, erlaubt) {
	const elternBildschirm = unteransichtBrauchtBildschirm[tab];
	if (elternBildschirm) return !erlaubt.has(elternBildschirm);

	const menuepunkte = new Set(menueGruppen.flatMap((g) => g.items).map((i) => i.id));
	return menuepunkte.has(tab) && !erlaubt.has(tab);
}

/**
 * Titel eines Bildschirms für die (unsichtbare) Seitenüberschrift im Router — aus dem
 * Menü, damit es nicht zwei Listen von Bildschirmnamen gibt. Unteransichten, die kein
 * Menüpunkt sind, stehen hier mit eigenem Namen.
 * @param {string} tab
 * @returns {string}
 */
export function bildschirmTitel(tab) {
	for (const g of menueGruppen) for (const i of g.items) if (i.id === tab) return i.label;
	return { book_detail: 'Buchakte', stats_detail: 'Statistik im Detail' }[tab] ?? 'Bibliothek';
}

/** @type {{ name: string, items: MenuItem[] }[]} */
export const menueGruppen = [
	{
		name: 'Theke',
		items: [{ id: 'kiosk', label: 'Ausleihe', icon: 'kiosk', permission: 'perform_actions' }]
	},
	{
		name: 'Bibliothek',
		items: [
			{ id: 'media_catalog', label: 'Medienkatalog', icon: 'catalog', permission: 'view_books' },
			{ id: 'druck-center', label: 'Druck-Center', icon: 'printer', permissions: DRUCK_RECHTE },
			{
				// view_books, nicht manage_users: Wer den Bestand sehen darf, sieht auch die
				// Klassensätze, auch die Bibliotheks-Helfer. Die Verwaltungsaktionen darin
				// hängen an edit_books, geprüft in KlassenUebersicht.
				id: 'schulklassen',
				// „Klassensätze“ statt „Schulklassen“: Die Seite zeigt Bücher je Klasse, keine
				// Klassen. Route und id bleiben.
				label: 'Klassensätze',
				icon: 'identification',
				permission: 'view_books'
			}
		]
	},
	{
		name: 'Verwaltung',
		items: [
			// „Leserdatei", nicht „Schülerdatei": Seit Migration 125 stehen Schüler und
			// Kollegium in einer Tabelle, und die Liste zeigt beide. Das Recht bleibt
			// view_students — es ist dasselbe Verzeichnis, nur vollständig.
			{ id: 'students_dir', label: 'Leserdatei', icon: 'users', permission: 'view_students' },
			{
				// Unter Verwaltung, nicht an der Theke: Mahnen ist Schülerarbeit, keine
				// Thekenarbeit. view_students wie die Mahnliste (/api/mahnwesen): Mit einem
				// anderen Recht als seine Route sähe, wer mahnen darf, den Punkt nicht. Geprüft
				// in internal/api/rechte_paritaet_test.go.
				id: 'mahnwesen',
				label: 'Mahnwesen',
				icon: 'bell',
				permission: 'view_students'
			},
			{ id: 'graduates', label: 'Abgänger', icon: 'academic-cap', permission: 'view_graduates' },
			{ id: 'orders', label: 'Bestellungen', icon: 'shopping-bag', permission: 'view_orders' },
			{ id: 'inventory', label: 'Inventur', icon: 'clipboard', permission: 'inventory_scan' },
			// Die Auswertungen, die nichts ändern: Zugangsbuch, Abgangsbuch, Bestellberichte und
			// Statistiken. Hier und nicht unter „System“: Die Gruppe ist beim Laden zugeklappt
			// (Seitenleiste.svelte), und ihr Name kündigt weder Zahl noch Nachweis an.
			{ id: 'berichte', label: 'Berichte', icon: 'file-text', permissions: BERICHTE_RECHTE }
		]
	},
	{
		name: 'System',
		items: [
			{ id: 'system-logs', label: 'System-Logs', icon: 'shield', permission: 'audit_logs' },
			{
				// „Schuljahreswechsel" = der LMF-Plan: Rückgabe- und Ausgabetermine je Klasse, ein-
				// bis zweimal im Jahr gebraucht, deshalb unter System und nicht dauerhaft im
				// Bibliotheks-Menü. Ein eigenes Recht, nicht edit_books: Wer Bücher pflegt, plant
				// nicht von selbst die Termine; das Kollegium liest den Plan im Portal.
				id: 'schuljahr',
				label: 'Schuljahreswechsel',
				icon: 'calendar',
				permission: 'edit_lmf_plan'
			},
			{
				// Drei Listen, ein paar Mal im Jahr gepflegt, mit eigenem Recht statt edit_books; was ihre
				// Reiter verlangen: Systematik.svelte.
				id: 'systematik',
				label: 'Systematik & Schlagworte',
				icon: 'label',
				permission: 'edit_systematik'
			},
			{
				// Ein eigener Punkt, nicht ein Reiter der Einstellungen: Auf die Rechte-Verwaltung
				// zeigt die Drift-Warnung der Betriebsbereitschaft. Kein roles: ['admin']: Ein
				// Rollen-Pin neben dem Recht machte das Recht zum Schalter ohne Wirkung.
				id: 'berechtigungen',
				label: 'Benutzer & Rechte',
				icon: 'key',
				permission: 'manage_users'
			},
			{
				// Ein Sammelpunkt: Die Kategorien dahinter hängen an verschiedenen Rechten
				// (kategorien.js), etwa LMF-Aktionen an edit_lmf_plan. Öffnete nur manage_settings die
				// Tür, hätten Mitarbeiter mit import_students Rechte ohne Tür; die Liste spiegelt
				// deshalb kategorien.js (Gate: menue.test.js).
				id: 'settings',
				label: 'Einstellungen',
				icon: 'cog',
				permissions: [
					'manage_settings',
					'edit_lmf_plan',
					'import_export_books',
					'import_students',
					'manage_students_admin',
					// Lieferanten-Kategorie; Schreiben verlangt create_orders.
					'create_orders'
				]
			}
		]
	},
	{
		name: '', // Eine Überschrift gruppiert Ziele, über „Mein Portal“ stünde sie über einem allein.
		items: [
			{
				// Am Recht, nicht an der Rolle: Eine Lehrkraft, die in Bibliothek oder LMF mitarbeitet
				// und deshalb als Mitarbeiter angelegt ist, soll das Portal finden, in das der Server
				// sie (create_reservations) hineinlässt. Wer reservieren darf, sieht die Tür.
				id: 'kollegium_portal',
				label: 'Mein Portal',
				icon: 'book',
				permission: 'create_reservations'
			},
			// Ganz unten (M1, Help & feedback: „Place ‚Help‘ as the last item“), bei jedem Konto.
			{ id: 'hilfe', label: 'Hilfe', icon: 'help', jedesKonto: true }
		]
	}
];

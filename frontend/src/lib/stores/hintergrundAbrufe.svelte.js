// Hintergrund-Abrufe einer angemeldeten Sitzung: Badges (Reservierungen, offene
// Etiketten) und die Offline-Warteschlange des Kiosks.
//
// Jeder Abruf hängt am Recht seiner Route, nicht an der Rolle: So bekommt ein Helfer mit
// handle_requests sein Reservierungs-Badge, und ein Helfer ohne das Recht sammelt nicht alle
// 30 s einen 403.
import { hatRecht } from '../menue.js';
import { uiStore } from './uiStore.svelte.js';
import { offlineSync } from './offlineSync.svelte.js';
import { nachbuchMeldungen } from './nachbuchMeldungen.svelte.js';

/**
 * @param {any} user  authStore.currentUser
 * @returns {() => void} räumt Timer und Abos wieder ab
 */
export function starteHintergrundAbrufe(user) {
	/** @type {ReturnType<typeof setInterval>[]} */
	const timer = [];
	/** @type {(() => void)[]} */
	const enden = [];
	if (hatRecht(user, 'perform_actions')) {
		enden.push(
			offlineSync.init(), // POST /api/action/nachbuchen
			// GET /api/action/nachbuch-meldungen/anzahl — die Zahl fürs Band, ohne Personenbezug.
			// Aktuell bleibt sie über die SSE-Leitung; ein Zeitgeber wäre ein zweiter Takt für
			// dieselbe Zahl. Das Abo endet wie die Zeitgeber mit der Anmeldung.
			nachbuchMeldungen.init()
		);
	}
	// Vier Zahlen speisen das Badge an „Bestellungen", jede mit dem Recht ihrer Route.
	if (hatRecht(user, 'manage_vormerkungen')) {
		// GET /api/vormerkungen/zuruecklegen/anzahl
		uiStore.fetchZurueckzulegen();
		timer.push(setInterval(() => uiStore.fetchZurueckzulegen(), 30_000));
		// GET /api/vormerkungen/nicht-abgeholt/anzahl
		uiStore.fetchZurueckzustellen();
		timer.push(setInterval(() => uiStore.fetchZurueckzustellen(), 30_000));
	}
	if (hatRecht(user, 'handle_requests')) {
		// GET /api/reservierungen/klassensatz/anzahl
		uiStore.fetchPendingReservierungen();
		timer.push(setInterval(() => uiStore.fetchPendingReservierungen(), 30_000));
	}
	if (hatRecht(user, 'handle_reports')) {
		// GET /api/anliegen/anzahl
		uiStore.fetchOffeneAnliegen();
		timer.push(setInterval(() => uiStore.fetchOffeneAnliegen(), 30_000));
	}
	if (hatRecht(user, 'edit_copies')) {
		// GET /api/exemplare/etiketten-offen/anzahl — speist das Badge an „Druck-Center".
		// Seltener als die Reservierungen: Das Druck-Center holt die Zahl beim Öffnen und nach
		// jedem Druck selbst, dieser Takt hält nur die Seitenleiste nach.
		uiStore.fetchOffeneEtiketten();
		timer.push(setInterval(() => uiStore.fetchOffeneEtiketten(), 120_000));
	}
	return () => {
		for (const t of timer) clearInterval(t);
		for (const ende of enden) ende();
		// Die Zahlen an der Seitenleiste gehören der Anmeldung, die sie abgerufen hat: Ein Konto
		// ohne das Recht sähe sonst die des vorigen.
		uiStore.zurueckzulegen = 0;
		uiStore.zurueckzustellen = 0;
		uiStore.pendingReservierungen = 0;
		uiStore.offeneAnliegen = 0;
		uiStore.offeneEtiketten = 0;
	};
}

// apiFetch.js — der Weg jeder Anfrage an das Backend: Die Cookies gehen immer mit, schreibende
// Anfragen (POST, PUT, PATCH, DELETE) tragen das Token aus dem Cookie csrf_token als
// X-CSRF-Token, und die Meldung einer abgelehnten Anfrage liest leseApiFehler.

/**
 * Reads the global CSRF token from the `csrf_token` cookie.
 * Returns an empty string if the cookie is missing (e.g. first request).
 * @returns {string}
 */
function readCsrfToken() {
	if (typeof document === 'undefined') return '';
	const entries = document.cookie ? document.cookie.split('; ') : [];
	for (const entry of entries) {
		if (entry.startsWith('csrf_token=')) {
			return decodeURIComponent(entry.slice('csrf_token='.length));
		}
	}
	return '';
}

/** HTTP methods that require CSRF token validation */
const MUTATION_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

// Fristen für Aufrufe, hinter denen der Server in der Anfrage Mail verschickt. Der Versand hat
// eigene Fristen (internal/mailservice/versand.go: 10 s Verbindung, 60 s Sitzung). Gäbe die Oberfläche
// vorher auf, sähe niemand die Antwort, und der zweite Versuch träfe eine Arbeit, die schon
// geschehen ist. Welche Aufrufe eine der beiden tragen müssen, hält internal/api/mail_routen_frist_test.go.
export const FRIST_MAILVERSAND_MS = 90000;
// Der Sammelversand öffnet je Klasse eine Sitzung: die Frist der Uploads.
export const FRIST_SAMMELVERSAND_MS = 300000;

/** @type {Promise<string> | null} Laufender Bootstrap — verhindert parallele Doppel-Requests */
let csrfBootstrap = null;

/**
 * Liefert das CSRF-Token und holt es beim allerersten Mal vom Bootstrap-Endpoint.
 * Ohne das lief die erste Mutation direkt nach dem Login ohne Token in einen 403
 * (Cookie wird sonst erst durch irgendein vorheriges API-GET gesetzt).
 * @returns {Promise<string>}
 */
async function ensureCsrfToken() {
	const existing = readCsrfToken();
	if (existing) return existing;

	csrfBootstrap ??= holeTrotzBremse('/api/csrf-token', { credentials: 'include' })
		.then(async (res) => {
			if (!res.ok) return '';
			const daten = await res.json();
			return daten.csrf_token || '';
		})
		.catch(() => '')
		.finally(() => {
			csrfBootstrap = null;
		});

	const fetched = await csrfBootstrap;
	return readCsrfToken() || fetched;
}

/**
 * Drop-in replacement for `fetch()` with automatic CSRF and credentials.
 *
 * @param {string | URL} url - The URL to fetch
 * @param {RequestInit & { timeoutMs?: number }} [options] - Fetch-Optionen; timeoutMs überschreibt das Default-Timeout
 * @returns {Promise<Response>}
 */
export async function apiFetch(url, options = {}) {
	options.credentials = 'include';

	const method = (options.method || 'GET').toUpperCase();

	// Inject CSRF header on mutating requests
	if (MUTATION_METHODS.has(method)) {
		const token = await ensureCsrfToken();
		if (token) {
			options.headers = {
				.../** @type {Record<string, string>} */ (options.headers),
				'X-CSRF-Token': token
			};
		}
	}

	// Datei-Uploads laufen lange (die Paketdatei aus der bisherigen Bibliothekssoftware hat Megabytes): 5 Minuten, abgestimmt auf
	// Caddys response_header_timeout. Eine eigene Frist setzt der Aufrufer mit options.timeoutMs.
	const isUpload = typeof FormData !== 'undefined' && options.body instanceof FormData;
	let defaultTimeout = 15000;
	if (isUpload) {
		defaultTimeout = 300000;
	} else if (MUTATION_METHODS.has(method)) {
		defaultTimeout = 10000;
	}
	const timeoutMs = options.timeoutMs ?? defaultTimeout;
	delete options.timeoutMs;
	const controller = new AbortController();
	const id = setTimeout(() => controller.abort(), timeoutMs);

	// Ein Signal des Aufrufers wird durch das der Frist ersetzt.
	options.signal = controller.signal;

	try {
		const response = await holeTrotzBremse(url, options);
		clearTimeout(id);
		meldeSitzungsverlust(url, response.status);
		programmstand.merkeAus(response);
		return response;
	} catch (error) {
		clearTimeout(id);
		if (error instanceof Error && error.name === 'AbortError') {
			throw new Error('Der Server hat nicht rechtzeitig geantwortet');
		}
		// Ohne Antwort wirft fetch einen TypeError mit englischem Text des Browsers („Load failed").
		if (error instanceof TypeError)
			throw new Error('Keine Verbindung zum Server', { cause: error });
		throw error;
	}
}

/**
 * apiClient provides convenience methods for common API operations.
 * It automatically serializes objects to JSON and sets the Content-Type header.
 */
export const apiClient = {
	get(url, options = {}) {
		return apiFetch(url, { ...options, method: 'GET' });
	},
	post(url, daten, options = {}) {
		return apiFetch(url, {
			...options,
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
				...options.headers
			},
			body: JSON.stringify(daten)
		});
	},
	put(url, daten, options = {}) {
		return apiFetch(url, {
			...options,
			method: 'PUT',
			headers: {
				'Content-Type': 'application/json',
				...options.headers
			},
			body: JSON.stringify(daten)
		});
	},
	delete(url, options = {}) {
		return apiFetch(url, { ...options, method: 'DELETE' });
	},
	patch(url, daten, options = {}) {
		return apiFetch(url, {
			...options,
			method: 'PATCH',
			headers: {
				'Content-Type': 'application/json',
				...options.headers
			},
			body: JSON.stringify(daten)
		});
	}
};

import { snackbars } from './stores/snackbars.svelte.js';
import { programmstand } from './stores/programmstand.svelte.js';
import { holeTrotzBremse } from './utils/anfrageBremse.js';

/**
 * Die Meldung einer abgelehnten Anfrage samt den übrigen Angaben ihrer Antwort (ein 409 nennt
 * etwa den vorhandenen Titel). Das Backend antwortet mit `{"error": "..."}`
 * (apierrors.schreibeFehlerJSON); nur hier wird das ausgepackt, damit kein roher JSON-Text in
 * einem Toast landet und keine Stelle eine eigene Regel hat (frontend-hygiene-helfer.test.js).
 * Ein Rumpf ohne solches JSON ist selbst die Meldung, ein leerer ergibt die Vorgabe.
 * @param {Response} res
 * @param {string} [vorgabe] ohne Angabe „Fehler <Status>"
 * @returns {Promise<{ meldung: string, daten: any }>} daten: der Rumpf als JSON, sonst null
 */
export async function leseApiFehlerMitDaten(res, vorgabe = `Fehler ${res.status}`) {
	let body = '';
	try {
		body = await res.text();
	} catch {
		return { meldung: vorgabe, daten: null };
	}
	if (!body) return { meldung: vorgabe, daten: null };
	try {
		const daten = JSON.parse(body);
		const msg = daten?.error ?? daten?.message;
		return { meldung: typeof msg === 'string' && msg.trim() ? msg : body, daten };
	} catch {
		return { meldung: body, daten: null };
	}
}

/** Nur die Meldung (leseApiFehlerMitDaten). @param {Response} res @param {string} [vorgabe] */
export async function leseApiFehler(res, vorgabe) {
	return (await leseApiFehlerMitDaten(res, vorgabe)).meldung;
}

// Markiert den Fehler als „dem Nutzer bereits gezeigt". Ohne das legen Aufrufer in ihrem
// catch-Block gern noch einen generischen Toast („Fehler beim Speichern") obendrauf, der die
// Meldung mit der Ursache verdeckt. Die Aufrufer der Hüllen darunter melden selbst nichts.
/** @param {Error} err @param {number} [status] der Antwort @returns {never} */
function zeigeUndWirf(err, status) {
	snackbars.addToast(err.message, 'error');
	throw Object.assign(err, { handled: true, status });
}

async function werteAntwortAus(res) {
	if (!res.ok) zeigeUndWirf(new Error(await leseApiFehler(res)), res.status);
	if (res.status === 204) return null;
	const text = await res.text();
	if (!text) return null;
	try {
		return JSON.parse(text);
	} catch {
		return text;
	}
}

/**
 * apiFetch für die Hüllen: Auch ein Fehler ohne Antwort (kein Netz, Frist abgelaufen) erscheint
 * als Meldung, wie die Ablehnung des Servers.
 * @param {string} url @param {RequestInit & { timeoutMs?: number }} options
 */
const hole = (url, options) => apiFetch(url, options).catch(zeigeUndWirf).then(werteAntwortAus);

/** @param {string} method @param {any} daten @param {RequestInit} options */
const mitJson = (method, daten, options) => ({
	...options,
	method,
	headers: { 'Content-Type': 'application/json', ...options.headers },
	body: daten ? JSON.stringify(daten) : undefined
});

export async function apiGet(url, options = {}) {
	return hole(url, { ...options, method: 'GET' });
}

export async function apiPost(url, daten, options = {}) {
	return hole(url, mitJson('POST', daten, options));
}

export async function apiPut(url, daten, options = {}) {
	return hole(url, mitJson('PUT', daten, options));
}

export async function apiDelete(url, options = {}) {
	return hole(url, { ...options, method: 'DELETE' });
}

// ── Zentraler Sitzungsverlust-Haken ─────────────────────────────────────────
//
// Ohne ihn scheitert nach Ablauf der 12h-Sitzung jeder Baustein einzeln: Ein Badge, das
// im 30-Sekunden-Takt fragt, läuft in ein 401, die Konsole läuft voll, und die Seite
// wirkt kaputt statt abgemeldet. Der Haken ist eine Registrierung, kein Import:
// authStore importiert apiFetch, die Gegenrichtung wäre ein Zyklus.
//
// Ausgenommen sind die Pfade, deren 401 kein Sitzungsverlust ist: die
// Auth-Endpunkte selbst (dort ist 401 die reguläre Antwort auf "nicht/nicht
// mehr angemeldet") und alles Öffentliche.

/** @type {(() => void) | null} */
let sitzungAbgelaufenHandler = null;

/** @param {() => void} handler */
export function registriereSitzungAbgelaufenHandler(handler) {
	sitzungAbgelaufenHandler = handler;
}

const SITZUNG_AUSNAHMEN = ['/api/auth/', '/api/csrf-token', '/api/public/'];

// 423 heißt: Die Anmeldung gilt, ist aber gesperrt, nach Inaktivität in einem anderen Fenster
// oder 10 Stunden nach der Passworteingabe. Dann kommt der Sperrbildschirm, keine Abmeldung.
/** @type {(() => void) | null} */
let sitzungGesperrtHandler = null;

/** @param {() => void} handler */
export function registriereSitzungGesperrtHandler(handler) {
	sitzungGesperrtHandler = handler;
}

/** @param {string | URL} url @param {number} status */
function meldeSitzungsverlust(url, status) {
	if (status !== 401 && status !== 423) return;
	const pfad = String(url);
	if (!pfad.startsWith('/api/')) return;
	if (SITZUNG_AUSNAHMEN.some((a) => pfad.startsWith(a))) return;
	if (status === 401) sitzungAbgelaufenHandler?.();
	else sitzungGesperrtHandler?.();
}

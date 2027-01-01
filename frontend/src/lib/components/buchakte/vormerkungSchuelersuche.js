// Schülersuche des Vormerkungs-Reiters, über die Schülerdatei (GET /api/schueler?q=, Recht
// view_students) und nicht über die Theken-Suche GET /api/search (perform_actions): Der
// Reiter hat mit der Theke nichts zu tun, und ohne perform_actions meldete die Suche sonst
// nur „Suche nicht möglich". Die Schülerdatei sucht mit derselben Bedingung (Name, Barcode,
// Klasse; repository.leserSuchBedingung) und lässt Abgänger weg, für die nichts mehr
// vorgemerkt wird.
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { normalisiereScan } from '../../utils/scanEinordnen.js';
import { erzeugeSucheBeimTippen } from '../../utils/sucheBeimTippen.svelte.js';

// So viele zeigt der Reiter, wie die Theke; die Schülerdatei kappt eine Suche nicht (sie ist eine Liste).
export const MAX_TREFFER = 10;

export const erzeugeSchuelersuche = () =>
	erzeugeSucheBeimTippen(async (q) => {
		const res = await apiFetch(`/api/schueler?q=${encodeURIComponent(q)}`);
		if (!res.ok) return { treffer: [], fehler: await leseApiFehler(res) };
		const liste = await res.json();
		const treffer = (Array.isArray(liste) ? liste : []).map((s) => ({
			id: s.id,
			title: `${s.vorname} ${s.nachname}`,
			subtitle: [s.klasse, s.barcode_id].filter(Boolean).join(' · ')
		}));
		return { treffer, fehler: '' };
	}, normalisiereScan);

<script>
	/**
	 * @component Zugangsanfragen
	 * Offene Zugangsanfragen aus der Selbstanmeldung (Migration 086), als Zeile über der
	 * Benutzertabelle: Als grauer Punkt „Inaktiv" zwischen 160 Kollegiumszeilen sähe niemand
	 * den Antrag, und niemand schaltet frei, was niemand sieht. Eigene Datei, weil
	 * Konten.svelte an der Dateigrößen-Ratsche steht.
	 *
	 * Die Zeile warnt vor demselben Fehler aus zwei Quellen: Beide Male steht die Person schon
	 * in der Leserdatei, und die Freischaltung würde einen zweiten Eintrag festschreiben
	 * (Ausweis und Ausleihen am ersten, die Anmeldung am zweiten):
	 *
	 *  1. Treffer aus der bisherigen Bibliothekssoftware: Eine aus der bisherigen Bibliothekssoftware übernommene Lehrkraft hat nur eine
	 *     Platzhalter-Adresse (internal/altsoftware/schreiber_personen.go: …@altsoftware.invalid).
	 *     Der Server verbindet mit Absicht nicht über den Namen
	 *     (internal/auth/selbstanmeldung_altsoftware_pg_test.go).
	 *  2. Leserzeile ohne Konto: ein Kollege, der vor der Schul-E-Mail-Pflicht von Hand
	 *     eingetragen wurde. Ihn findet die Selbstanmeldung nicht, und in `konten` steht er
	 *     auch nicht. Gesucht wird er deshalb dort, wo er steht: über die Kandidatensuche des
	 *     Zusammenführens, von der Leserzeile des Antrags aus (die der Wächter
	 *     trg_benutzer_hat_leserzeile als Kollegen anlegt; die Suche liefert nur Kollegium).
	 *
	 * Zuordnen statt löschen: Das Konto zieht auf den vorhandenen Eintrag um, die Zeile des
	 * Wächters geht darin auf (internal/repository/zugangsanfrage_zuordnen_pg_test.go). Die Anfrage zu
	 * löschen und die Adresse am vorhandenen Eintrag nachzutragen, hinterließe die Leserzeile
	 * des Wächters als Waise, ohne Konto und ohne Ausweis: genau den Doppeleintrag, vor dem
	 * die Zeile warnt.
	 *
	 * @prop {any[]} konten - die geladene Benutzerliste (/api/benutzer)
	 * @prop {() => any} onZugeordnet - Liste neu laden, nachdem zwei Einträge einer wurden
	 */
	import { apiFetch } from '../../apiFetch.js';
	import { ordneZu } from './zugangsanfrageZuordnen.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { kompakt } from '../../utils/suchnorm.js';
	import Button from '../ui/Button.svelte';

	/** @type {{ konten: any[], onZugeordnet?: () => any }} */
	let { konten, onZugeordnet } = $props();

	const ALTSOFTWARE_PLATZHALTER = '@altsoftware.invalid';

	// Zusammenführen hängt am Recht merge_students (internal/api/routen_leser.go). Ohne das
	// Recht bleibt der Hinweis stehen, aber ohne Knopf — der Server lehnte ihn mit 403 ab.
	const darfZuordnen = $derived(hatRecht(authStore.currentUser, 'merge_students'));

	// Der Knopf braucht BEIDE Kennungen. Fehlt eine, bleibt die WARNUNG trotzdem stehen:
	// Die Dublette ist dann genauso da, nur von Hand aufzulösen — ein stilles Verschwinden
	// des Hinweises wäre der schlechtere Ausgang.
	/** @param {{ zielID: string, quelleID: string }} d */
	const istZuordenbar = (d) => Boolean(d.zielID && d.quelleID);

	const anfragen = $derived(konten.filter((u) => !u.aktiv && u.zugang_beantragt_am));
	const namen = $derived(
		anfragen.map((u) => `${u.vorname} ${u.nachname}`.trim() || u.email).join(', ')
	);

	// Namen vergleicht dieselbe Form wie die Suche am Server: Die Selbstanmeldung rät den Namen
	// aus der Adresse („oevermann“), in der Leserdatei steht „Övermann“.
	/** @param {any} a @param {any} u */
	const gleicherName = (a, u) =>
		kompakt(u.vorname) === kompakt(a.vorname) && kompakt(u.nachname) === kompakt(a.nachname);

	// Beide Quellen führen zur selben Handlung, also tragen sie dieselbe Form: `zielID`
	// ist der vorhandene Eintrag (er BLEIBT, mit Ausweis und Büchern), `quelleID` die
	// Leserzeile des Antrags (sie geht darin auf). Die Richtung ist der Kern — verkehrt
	// herum verschwände der Eintrag mit Ausweis und Büchern, und der aus der Adresse
	// geratene Name bliebe übrig.
	const trefferAusListe = $derived(
		anfragen.flatMap((a) =>
			konten
				.filter(
					(u) =>
						(u.email ?? '').trim().toLowerCase().endsWith(ALTSOFTWARE_PLATZHALTER) &&
						gleicherName(a, u)
				)
				.map((u) => ({
					schluessel: `lit|${a.id}|${u.id}`,
					name: `${a.vorname} ${a.nachname}`.trim(),
					ausweis: u.barcode_id || '',
					herkunft: 'steht schon aus der Übernahme im Bestand',
					zielID: u.leser_id || '',
					quelleID: a.leser_id || ''
				}))
		)
	);

	/** @type {{ schluessel: string, name: string, ausweis: string, herkunft: string, zielID: string, quelleID: string }[]} */
	let ohneKonto = $state([]);

	/** @type {string} */
	let laeuft = $state('');
	/** @type {string} */
	let fehler = $state('');

	const dubletten = $derived([...trefferAusListe, ...ohneKonto]);

	// Die Suche braucht das Recht merge_students, sonst lehnt der Server sie mit 403 ab. Wer es
	// nicht hat (eine Leitung etwa), fragt deshalb nicht und sieht nur, was in `konten` steht.
	$effect(() => {
		const offen = anfragen;
		if (offen.length === 0 || !darfZuordnen) {
			ohneKonto = [];
			return;
		}
		// Die Kandidatensuche nennt jeden Kollegen; wer ein Konto hat, ist nicht „ohne Zugang“
		// (der aus der bisherigen Bibliothekssoftware steht schon in trefferAusListe).
		const mitKonto = new Set(konten.map((u) => u.leser_id).filter(Boolean));
		let verworfen = false;
		(async () => {
			/** @type {typeof ohneKonto} */
			const gefunden = [];
			for (const a of offen) {
				if (!a.leser_id || !a.nachname) continue;
				try {
					const res = await apiFetch(
						`/api/schueler/${a.leser_id}/zusammenfuehren-kandidaten?q=${encodeURIComponent(a.nachname)}`
					);
					if (!res.ok) continue;
					for (const k of (await res.json()) ?? []) {
						if (!mitKonto.has(k.id) && gleicherName(a, k)) {
							gefunden.push({
								schluessel: `ohne|${a.id}|${k.id}`,
								name: `${a.vorname} ${a.nachname}`.trim(),
								ausweis: k.barcode_id || '',
								herkunft: 'steht schon in der Leserdatei, bisher ohne Zugang',
								zielID: k.id,
								quelleID: a.leser_id
							});
						}
					}
				} catch {
					// Netzwerkfehler: Die Freischaltung selbst hängt nicht daran.
				}
			}
			if (!verworfen) ohneKonto = gefunden;
		})();
		return () => {
			verworfen = true;
		};
	});

	/** @param {(typeof dubletten)[number]} d */
	async function zuordnen(d) {
		laeuft = d.schluessel;
		fehler = await ordneZu(d.zielID, d.quelleID);
		laeuft = '';
		if (fehler) return;
		// Die Trefferliste stammt aus einer Suche VOR dem Zusammenführen — eine ihrer
		// beiden Zeilen gibt es jetzt nicht mehr. Leeren, statt sie stehen zu lassen:
		// Der $effect füllt sie neu, sobald die Benutzerliste nachgeladen ist.
		ohneKonto = [];
		await onZugeordnet?.();
	}
</script>

{#if anfragen.length > 0}
	<p
		class="mb-4 rounded-sm bg-secondary-container px-4 py-3 text-sm text-on-secondary-container"
		role="status"
	>
		<strong>{anfragen.length} Zugangsanfrage{anfragen.length === 1 ? '' : 'n'}</strong>
		aus der Selbstanmeldung {anfragen.length === 1 ? 'wartet' : 'warten'} auf Freischaltung:
		{namen}. Person prüfen, dann „Bearbeiten“ → Aktiv.
		{#each dubletten as d (d.schluessel)}
			<span class="mt-2 flex flex-wrap items-center gap-2">
				<span>
					{d.name}
					{d.herkunft}{d.ausweis ? `, Ausweis ${d.ausweis}` : ''}:
					{#if darfZuordnen && istZuordenbar(d)}
						Beide Einträge gehören zusammen; dann hängen Ausweis, Ausleihen und Anmeldung an einem.
					{:else}
						Beide Einträge gehören zusammen. Wer Einträge zusammenführen darf, kann daraus einen
						machen, sonst hat die Person zwei.
					{/if}
				</span>
				{#if darfZuordnen && istZuordenbar(d)}
					<Button
						variant="secondary"
						size="sm"
						disabled={laeuft !== ''}
						onclick={() => zuordnen(d)}
					>
						{laeuft === d.schluessel ? 'Wird zugeordnet …' : 'Das ist dieselbe Person'}
					</Button>
				{/if}
			</span>
		{/each}
		{#if fehler}
			<span class="mt-2 block text-error text-body-medium-emphasized">{fehler}</span>
		{/if}
	</p>
{/if}

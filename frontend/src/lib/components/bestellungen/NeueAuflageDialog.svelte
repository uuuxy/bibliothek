<!-- @component NeueAuflageDialog — „Neue Auflage bestellen" aus einer Zeile des
     Bestellbedarfs. Der Vorschlag entsteht beim Nachbestellen, das Ja gibt der Besteller. Er
     geht von der Zeile aus, also von einem konkreten Buch: Die ISBN der neuen Auflage holt den
     Titel über
     dieselbe Tür wie die Titelsuche (POST /api/buecher/aus-isbn — aus dem Katalog oder neu aus
     der DNB), der Dialog zeigt ihn, und erst „Zuordnen und bestellen" fasst zusammen
     (POST …/neue-auflage, create_orders, internal/repository/auflagen.go) und legt ihn in den Warenkorb.

     Material 3, Dialogs: höchstens zwei Aktionen, die bestätigende gesperrt, bis es etwas zu
     bestätigen gibt; die abbrechende nie. -->
<script>
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

	/** @type {{ zeile: any | null, onschliessen: () => void, onbestellt: (titel: any, menge: any) => void }} */
	let { zeile, onschliessen, onbestellt } = $props();

	let isbn = $state('');
	/** Der Titel zur eingegebenen ISBN (Antwort von aus-isbn) — der Vorschlag. @type {any | null} */
	let gefunden = $state(null);
	let laeuft = $state(false);
	// Was die Suche zur ISBN sagt, steht unter dem Feld (M3 Dialogs: „Errors about the dialog fields
	// should always appear inline where they occur“); scheitert das Zuordnen, sagt es ein eigener
	// Dialog.
	let fehler = $state('');

	const offen = $derived(zeile !== null);
	// Schon Teil dieses Buchs? Dann gibt es nichts zuzuordnen — die Zeile selbst oder eine
	// Auflage aus ihrer Aufschlüsselung.
	const schonDabei = $derived(
		gefunden !== null &&
			(gefunden.titel_id === zeile?.id ||
				(zeile?.auflagen ?? []).some((/** @type {any} */ a) => a.id === gefunden.titel_id))
	);

	$effect(() => {
		if (offen) leeren();
		return leeren;
	});

	function leeren() {
		isbn = '';
		gefunden = null;
		laeuft = false;
		fehler = '';
	}

	// Der Vorschlag gilt der Nummer, nach der gesucht wurde: Unter einer geänderten ordnete der
	// Knopf sonst das vorige Buch zu.
	function verwirfVorschlag() {
		gefunden = null;
		fehler = '';
	}

	/** @param {string} [code] */
	async function suchen(code) {
		const wert = (code ?? isbn).trim();
		if (!wert || laeuft) return;
		isbn = wert;
		laeuft = true;
		verwirfVorschlag();
		// Nach „Abbrechen“ gehört die Antwort nicht mehr in den Dialog, auch nicht in den der
		// nächsten Zeile, und sein Knopf bleibt gesperrt, solange dessen eigene Anfrage läuft.
		const lauf = anfrage.beginne();
		const gilt = () => lauf.nochOffen() && isbn.trim() === wert;
		try {
			const res = await apiClient.post('/api/buecher/aus-isbn', { isbn: wert });
			const antwort = res.ok ? await res.json() : await leseApiFehler(res);
			if (!gilt()) return;
			if (res.ok) gefunden = antwort;
			else fehler = antwort;
		} catch (err) {
			// Ob die Anfrage ankam, sagt ein Netzfehler nicht; ein Titel, den sie angelegt hat,
			// findet der zweite Versuch über die ISBN (internal/api/katalog/isbn_zu_titel.go).
			if (gilt()) fehler = fehlertext(err);
		} finally {
			if (lauf.nochOffen()) laeuft = false;
		}
	}

	const anfrage = erzeugeDialogAnfrage(() => offen);

	async function zuordnen() {
		if (!gefunden || schonDabei || laeuft || !zeile) return;
		laeuft = true;
		// „Abbrechen“ leert Vorschlag und Zeile, während die Anfrage läuft; ihre Antwort gilt diesen.
		const titel = gefunden;
		const alt = zeile;
		const lauf = anfrage.beginne();
		try {
			// Die neue Auflage eines Schulbuchs ist ein Schulbuch. Ein eben aus der DNB angelegter
			// Titel ist es noch nicht, und zusammengefasst werden nur Lernmittel.
			if (!titel.ist_lernmittel) {
				const lm = await apiClient.put(`/api/buecher/titel/${titel.titel_id}/lernmittel`, {
					ist_lernmittel: true
				});
				if (!lm.ok) return lauf.scheitert(await leseApiFehler(lm), 'Nicht zugeordnet', zuordnen);
			}
			const res = await apiClient.post(`/api/buecher/titel/${alt.id}/neue-auflage`, {
				titel_id: titel.titel_id
			});
			if (!res.ok) return lauf.scheitert(await leseApiFehler(res), 'Nicht zugeordnet', zuordnen);
			snackbars.addToast(
				`„${titel.titel}“ als neue Auflage zugeordnet und in den Warenkorb gelegt`,
				'success'
			);
			onbestellt({ ...titel, id: titel.titel_id, ist_lernmittel: true }, alt.fehlen);
			if (lauf.nochOffen()) onschliessen();
		} catch (err) {
			// Ob die Zuordnung ankam, sagt ein Netzfehler nicht. Ein zweiter Versuch ordnet nichts
			// doppelt zu (repository.verbindeWerke), in den Warenkorb kommt der Titel erst danach.
			lauf.scheitert(fehlertext(err), 'Nicht zugeordnet', zuordnen);
		} finally {
			if (lauf.nochOffen()) laeuft = false;
		}
	}
</script>

<Dialog open={offen} onclose={onschliessen} size="2xl" beschriftetDurch="neue-auflage-titel">
	{#snippet header()}
		<h3 id="neue-auflage-titel" class="dialog-titel">Neue Auflage bestellen</h3>
	{/snippet}
	<div class="space-y-5 px-6 py-6 text-on-surface">
		<p class="text-sm text-on-surface-variant">
			Für „{zeile?.titel}“ gibt es eine neue Auflage? Die ISBN der neuen Auflage eingeben oder
			scannen. Sie wird als Auflage desselben Buchs zugeordnet und kommt in den Warenkorb.
		</p>

		<form
			class="space-y-2"
			data-nimmt-scan
			{@attach scanSchutz(() => suchen())}
			onsubmit={(e) => {
				e.preventDefault();
				suchen();
			}}
		>
			<Suchfeld
				bind:wert={isbn}
				platzhalter="ISBN eingeben oder scannen …"
				etikett="ISBN der neuen Auflage"
				kamera
				onscan={(code) => suchen(code)}
				oninput={verwirfVorschlag}
				autofokus
			/>
			{#if fehler}
				<p role="alert" class="text-body-small-emphasized text-error">{fehler}</p>
			{/if}
		</form>

		{#if gefunden}
			<!-- Der Titel vorn: Hier wird geprüft, ob die ISBN das richtige Buch getroffen hat. Auflage
			     und Jahr kennt die Antwort von aus-isbn nicht. -->
			<div class="rounded-lg border border-outline-variant p-3">
				<p class="truncate text-sm text-on-surface">{gefunden.titel}</p>
				<p class="truncate text-xs text-on-surface-variant">
					{[gefunden.isbn, gefunden.verlag].filter(Boolean).join(' · ')}
				</p>
			</div>
			{#if schonDabei}
				<p class="text-sm text-on-surface-variant">
					Dieser Titel gehört schon zu diesem Buch, er lässt sich mit dem Plus der Zeile bestellen
				</p>
			{:else if !gefunden.ist_lernmittel}
				<p class="text-sm text-on-surface-variant">
					Er wird wie die bisherige Auflage als Lernmittel geführt
				</p>
			{/if}
		{/if}
	</div>

	<div class="flex justify-end gap-2 px-6 pb-6">
		<Button variant="ghost" onclick={onschliessen}>Abbrechen</Button>
		{#if gefunden}
			<Button onclick={zuordnen} disabled={schonDabei || laeuft}>
				{laeuft ? 'Wird zugeordnet …' : 'Zuordnen und bestellen'}
			</Button>
		{:else}
			<Button onclick={() => suchen()} disabled={!isbn.trim() || laeuft}>
				{laeuft ? 'Wird gesucht …' : 'Suchen'}
			</Button>
		{/if}
	</div>
</Dialog>

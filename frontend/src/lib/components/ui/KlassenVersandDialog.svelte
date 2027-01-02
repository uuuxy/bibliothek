<script>
	import { untrack } from 'svelte';
	import Icon from './Icon.svelte';
	import Dialog from './Dialog.svelte';
	import Button from './Button.svelte';
	import Kaestchen from './Kaestchen.svelte';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import Feld from './Feld.svelte';
	import { anzahlText } from '../../utils/format.js';

	/**
	 * KlassenVersandDialog — Türsteher vor jedem klassenweisen Massenversand.
	 *
	 * Zwei Aufrufer teilen ihn sich: der Mahnlauf („Alle anmahnen") und die
	 * Abgänger-Kontoauszüge. Beide stellen dieselbe Frage — welche Klassen, und
	 * gehen die Anhänge an die Klassenleitungen oder ausnahmsweise an eine einzelne
	 * Adresse (Vertretung, Sekretariat, Probelauf). Nur die Wörter unterscheiden
	 * sich, deshalb sind sie Props und nicht zwei Komponenten: Die gefährliche
	 * Mechanik darunter (Reset beim Wiederöffnen, gesperrter Versand ohne Auswahl)
	 * darf es nur einmal geben.
	 *
	 * @type {{
	 *   open: boolean,
	 *   titel: string,
	 *   beschreibung: string,
	 *   aktion: string,
	 *   hinweis: string,
	 *   variant?: 'primary' | 'danger-solid',
	 *   klassen?: Array<{ klasse: string, lehrer_email?: string, schueler?: unknown[] }>,
	 *   vorwahl?: string,
	 *   onclose: () => void,
	 *   onconfirm: (auswahl: { klassen: string[], overrideEmail: string }) => void
	 * }}
	 */
	let {
		open,
		titel,
		beschreibung,
		aktion,
		hinweis,
		// Rot ist eine Warnung, keine Dekoration. Der Mahnlauf trägt sie zu Recht
		// (Eskalation gegenüber Schülern); ein Kontoauszug an die Klassenleitung ist
		// Routine — dort wäre Rot ein Fehlalarm, der die Farbe entwertet.
		variant = 'primary',
		klassen = [],
		vorwahl = '',
		onclose,
		onconfirm
	} = $props();

	let ausgewaehlt = $state(/** @type {string[]} */ ([]));
	let overrideEmail = $state('');

	// Der Dialog bleibt gemountet, der State überlebt also das Schließen: ohne Reset
	// trägt der nächste Lauf die Abwahl und die Fremdadresse des vorigen mit —
	// und verschickt dann still an jemand anderen als angezeigt. Ist auf der Seite eine
	// Klasse gewählt (vorwahl), steht nur sie vorgehakt; die übrigen bleiben ankreuzbar.
	//
	// `klassen` wird bewusst untracked gelesen. Sonst würde ein Refetch des Stores bei
	// offenem Dialog (Polling, Rückkehr aus dem Offline-Sync) die gerade getroffene
	// Auswahl wieder auf „alle" zurückwerfen.
	const vorgehakt = () => klassen.map((k) => k.klasse).filter((k) => !vorwahl || k === vorwahl);
	$effect(() => {
		if (open) {
			ausgewaehlt = untrack(vorgehakt);
			overrideEmail = '';
		}
	});

	/** @param {string} klasse */
	function toggle(klasse) {
		ausgewaehlt = ausgewaehlt.includes(klasse)
			? ausgewaehlt.filter((k) => k !== klasse)
			: [...ausgewaehlt, klasse];
	}

	// Fällt eine Klasse beim Nachladen weg, gilt sie auch nicht mehr als gewählt: Gezählt und
	// verschickt wird, was dasteht.
	const gewaehlt = $derived(klassen.filter((k) => ausgewaehlt.includes(k.klasse)));
	const alleGewaehlt = $derived(klassen.length > 0 && gewaehlt.length === klassen.length);

	// Eine vertippte Adresse würde den kompletten Lauf ins Leere schicken, ohne dass
	// jemand es merkt — der Versand bleibt deshalb gesperrt, bis sie plausibel ist.
	//
	// Erlaubt sind ZWEI Formen: der blosse Namensteil („mueller") und die vollständige
	// Adresse („extern@schulamt.hessen.de"). Alle Dienstadressen der Schule liegen auf
	// derselben Domäne; sie jedes Mal mitzutippen ist nur Fehlerquelle. Ergänzt wird
	// serverseitig aus SELBSTANMELDUNG_DOMAIN — die Domäne steht bewusst nirgends im
	// Frontend, sonst wäre sie beim nächsten Domänenwechsel falsch.
	const emailGetrimmt = $derived(overrideEmail.trim());
	const emailOk = $derived(
		emailGetrimmt === '' ||
			/^[^\s@]+$/.test(emailGetrimmt) ||
			/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(emailGetrimmt)
	);

	const absendbar = $derived(gewaehlt.length > 0 && emailOk);

	/** @param {{ klasse: string, schueler?: unknown[] }} k */
	const anzahlSchueler = (k) => k.schueler?.length ?? 0;
	const ausgewaehlteSchueler = $derived(gewaehlt.reduce((n, k) => n + anzahlSchueler(k), 0));
</script>

<Dialog {open} {onclose} size="lg">
	{#snippet header()}
		<h3 class="dialog-titel">{titel}</h3>
	{/snippet}

	<div class="p-6 space-y-5">
		<div class="space-y-2" {@attach mehrfachauswahl}>
			<p class="text-sm text-on-surface-variant">{beschreibung}</p>
			<!-- Das Kästchen für alle steht über den Kästchen der Zeilen (M3, Checkbox: „A parent
			     checkbox allows for easy selection or deselection of all items“). -->
			<div class="px-3 py-1">
				<Kaestchen
					data-auswahl-alle
					etikett="Alle auswählen"
					checked={alleGewaehlt}
					indeterminate={gewaehlt.length > 0 && !alleGewaehlt}
					disabled={klassen.length === 0}
					onchange={() => (ausgewaehlt = alleGewaehlt ? [] : klassen.map((k) => k.klasse))}
				/>
			</div>

			<!-- Jede Zeile nennt, was verschickt wird (Klasse, Umfang) und wohin: Die Adresse
			     lässt sich so prüfen, ohne die Einstellungen zu öffnen. -->
			<div
				class="max-h-64 overflow-y-auto border border-outline-variant rounded-lg divide-y divide-outline-variant"
			>
				{#each klassen as k (k.klasse)}
					{const ziel = $derived(emailGetrimmt || k.lehrer_email)}
					<label class="m3-state flex items-center gap-3 px-3 py-3 cursor-pointer text-sm">
						<Kaestchen checked={ausgewaehlt.includes(k.klasse)} onchange={() => toggle(k.klasse)} />
						<span class="w-16 shrink-0 text-on-surface text-body-medium-emphasized">
							{k.klasse}
						</span>
						<span class="w-20 shrink-0 text-xs text-on-surface-variant">
							{anzahlSchueler(k)} Schüler
						</span>

						<!-- Die Adresse ist die Hauptinformation der Zeile: Sie beantwortet
						     „geht das an die richtige Person?" — deshalb bekommt sie den Platz
						     und wird nur am Ende gekürzt (title zeigt sie vollständig). -->
						{#if ziel}
							<span
								class="min-w-0 flex-1 truncate text-right text-xs {emailGetrimmt
									? 'font-medium text-primary'
									: 'text-on-surface-variant'}"
								data-tip={ziel}
							>
								{ziel}
							</span>
						{:else}
							<!-- Ohne Adresse überspringt der Server die Klasse still — das gehört
							     vor den Versand, nicht in die Ergebnismeldung danach. -->
							<span class="min-w-0 flex-1 text-right text-xs font-medium text-warning">
								keine E-Mail hinterlegt
							</span>
						{/if}
					</label>
				{:else}
					<p class="p-3 text-sm text-on-surface-variant">Keine Klassen vorhanden</p>
				{/each}
			</div>

			<!-- Umfang in einer Zeile: „5 Klassen senden" allein verrät nicht, wie viele
			     Menschen das betrifft. -->
			<p class="text-xs text-on-surface-variant">
				{gewaehlt.length} von {anzahlText(klassen.length, 'Klasse', 'Klassen')} · {ausgewaehlteSchueler}
				Schüler
			</p>
		</div>

		<Feld
			id="versand-override-email"
			etikett="Alternative Empfänger-E-Mail"
			inputmode="email"
			autocomplete="off"
			bind:value={overrideEmail}
			placeholder="z. B. mueller"
			ungueltig={!emailOk}
			hint={emailOk ? hinweis : 'Keine gültige Adresse: Name oder vollständige E-Mail'}
		/>
	</div>

	<div class="flex flex-wrap-reverse justify-end gap-2 px-6 pb-6">
		<Button variant="ghost" onclick={onclose}>Abbrechen</Button>
		<Button
			{variant}
			disabled={!absendbar}
			onclick={() =>
				onconfirm({ klassen: gewaehlt.map((k) => k.klasse), overrideEmail: emailGetrimmt })}
		>
			<Icon name="mail" />
			{gewaehlt.length}
			{gewaehlt.length === 1 ? 'Klasse' : 'Klassen'}
			{aktion}
		</Button>
	</div>
</Dialog>

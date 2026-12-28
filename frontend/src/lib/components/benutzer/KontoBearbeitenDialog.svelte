<script>
	import { tick } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Switch from '../ui/Switch.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { AUSWAHLEN, BEREICHE, angeboten } from './benutzerFormular.js';
	import { authStore } from '../../stores/authStore.svelte.js';

	/**
	 * @typedef {Object} Props
	 * @property {boolean} open
	 * @property {() => void} onclose
	 * @property {boolean} istAenderung
	 * @property {any} formular
	 * @property {boolean} speichert
	 * @property {{ feld: string, meldung: string, wert: any } | null} feldFehler
	 * @property {(e: SubmitEvent) => void} speichereKonto
	 */
	/** @type {Props} */
	let {
		open,
		onclose,
		istAenderung,
		formular = $bindable(),
		speichert,
		feldFehler,
		speichereKonto
	} = $props();

	// Lehnt der Server eine Angabe ab, steht sein Satz an ihrem Feld, bis die Angabe sich ändert,
	// und der Fokus geht dorthin (M3 Dialogs: „Errors about the dialog fields should always appear
	// inline where they occur“). Jedes Feld trägt seinen Schlüssel als id; was kein Feld hier
	// betrifft, zeigt Konten.svelte als eigenen Dialog.
	/** @param {string} feld */
	const meldungAn = (feld) =>
		feldFehler?.feld === feld && formular[feld] === feldFehler.wert ? feldFehler.meldung : '';
	$effect(() => {
		const id = feldFehler?.feld;
		if (id) tick().then(() => document.getElementById(id)?.focus());
	});

	// Die Rolle sagt, was das Konto darf, die Bereiche, aus welchem Bestand es Klassensätze
	// und Meldungen sieht, wie in Googles Admin-Konsole Rolle und Zuweisung. Die Liste wird
	// ersetzt, nicht verändert: Der Stand vom Öffnen teilt sich sonst mit ihr dasselbe Feld.
	/** @param {string} wert @param {boolean} an */
	function setzeBereich(wert, an) {
		formular.zustaendig = BEREICHE.map((b) => b.wert).filter((w) =>
			w === wert ? an : formular.zustaendig.includes(w)
		);
	}

	// Ein fehlender Bereich steht an den Kästchen, geprüft vor dem Senden. Der Dialog bleibt
	// eingehängt, darum gilt „verlangt“ je Öffnen.
	let verlangt = $state(false);
	const bereichFehlt = $derived(verlangt && formular.zustaendig.length === 0);
	const bereichFarbe = $derived(bereichFehlt ? 'text-error' : 'text-on-surface-variant');
	$effect(() => {
		if (!open) verlangt = false;
	});

	/** @param {SubmitEvent} e */
	async function pruefeUndSpeichere(e) {
		if (formular.zustaendig.length > 0) return speichereKonto(e);
		e.preventDefault();
		verlangt = true;
		await tick();
		document.getElementById(`bereich-${BEREICHE[0].wert}`)?.focus();
	}
</script>

<Dialog {open} {onclose} size="md" beschriftetDurch="benutzer-formular-titel">
	{#snippet header()}
		<h3 id="benutzer-formular-titel" class="dialog-titel">
			{istAenderung ? 'Benutzer bearbeiten' : 'Benutzer anlegen'}
		</h3>
	{/snippet}
	<!-- Ein Scan in ein Feld hinge sich an dessen Text, und sein Enter speicherte ihn. Nur die
	     Ausweisnummer nimmt ihn an; gespeichert wird auch sie erst mit dem Knopf. -->
	<form onsubmit={pruefeUndSpeichere} {@attach scanSchutz()} class="p-6 space-y-4">
		<Pflichthinweis />
		<div class="grid grid-cols-2 gap-4">
			{#each [['vorname', 'Vorname'], ['nachname', 'Nachname']] as [id, etikett] (id)}
				<Feld
					{id}
					{etikett}
					bind:value={formular[id]}
					required
					ungueltig={!!meldungAn(id)}
					hint={meldungAn(id)}
				/>
			{/each}
		</div>
		<!-- M3, Text fields: „replace supporting text with error text“. -->
		<Feld
			id="email"
			etikett="E-Mail Adresse"
			type="email"
			bind:value={formular.email}
			required
			ungueltig={!!meldungAn('email')}
			hint={meldungAn('email')}
		/>
		<Feld
			id="barcode_id"
			etikett="Ausweisnummer"
			bind:value={formular.barcode_id}
			data-nimmt-scan
			ungueltig={!!meldungAn('barcode_id')}
			hint={meldungAn('barcode_id') || 'Leeres Feld: Das Programm vergibt die nächste freie Nummer'}
		/>
		{#each AUSWAHLEN as auswahl (auswahl.id)}
			<div class="space-y-1.5">
				<label for={auswahl.id} class="block text-sm font-medium text-on-surface-variant">
					{auswahl.label}
				</label>
				<Select
					id={auswahl.id}
					bind:value={formular[auswahl.id]}
					options={angeboten(auswahl, authStore.currentUser)}
				/>
				{#if meldungAn(auswahl.id)}
					<p role="alert" class="text-xs text-error">{meldungAn(auswahl.id)}</p>
				{/if}
			</div>
		{/each}
		{#if formular.anmeldeverfahren === 'ldap'}
			<Feld
				id="ldap_kennung"
				etikett="LDAP-Kennung"
				bind:value={formular.ldap_kennung}
				required
				autocapitalize="none"
				spellcheck="false"
				ungueltig={!!meldungAn('ldap_kennung')}
				hint={meldungAn('ldap_kennung') ||
					'Der Name, mit dem sich die Person anmeldet, etwa ihr Kürzel'}
			/>
		{/if}
		<!-- M3, Checkbox: „Use checkboxes to select multiple related options in a list.“ Jede Zeile
		     48 px hoch wie in MailZweiterAbsender: die Trefferfläche eines Kästchens. -->
		<div
			role="group"
			aria-labelledby="benutzer-zustaendig"
			aria-describedby="benutzer-zustaendig-hinweis"
			class="flex flex-col"
		>
			<span id="benutzer-zustaendig" class="text-sm {bereichFarbe}">
				Sieht Klassensatz-Reservierungen und Meldungen für
			</span>
			{#each BEREICHE as bereich (bereich.wert)}
				<Kaestchen
					id="bereich-{bereich.wert}"
					class="min-h-12"
					etikett={bereich.name}
					checked={formular.zustaendig.includes(bereich.wert)}
					ungueltig={bereichFehlt}
					onchange={(e) => setzeBereich(bereich.wert, e.currentTarget.checked)}
				/>
			{/each}
			<!-- Die Meldung tritt an die Stelle des Hinweises wie bei ui/Feld; als neues Element mit
			     role="alert" liest ein Bildschirmleser sie vor. -->
			{#if bereichFehlt}
				<p id="benutzer-zustaendig-hinweis" role="alert" class="text-xs text-error">
					Mindestens einen Bereich wählen
				</p>
			{:else}
				<p id="benutzer-zustaendig-hinweis" class="text-xs text-on-surface-variant">
					Gilt sofort, auch für Einträge, die schon da sind. Ausleihe und Katalog ändern sich nicht.
				</p>
			{/if}
		</div>
		{#if istAenderung}
			<div class="flex items-center gap-3 py-1.5">
				<Switch id="aktiv" bind:checked={formular.aktiv} etikett="Benutzerkonto ist aktiv" />
				<label
					for="aktiv"
					class="cursor-pointer text-body-medium-emphasized text-on-surface-variant"
				>
					Benutzerkonto ist aktiv
				</label>
			</div>
			{#if meldungAn('aktiv')}
				<p role="alert" class="text-xs text-error">{meldungAn('aktiv')}</p>
			{/if}
		{/if}
		<div class="flex items-center justify-end gap-2 pt-2">
			<Button variant="ghost" type="button" onclick={onclose}>Abbrechen</Button>
			<Button type="submit" disabled={speichert}>
				{#if speichert}<Ladekreis size="sm" farbe="aktuell" />{/if}
				Speichern
			</Button>
		</div>
	</form>
</Dialog>

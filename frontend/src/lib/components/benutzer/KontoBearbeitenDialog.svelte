<script>
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Switch from '../ui/Switch.svelte';
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { ROLLEN_AUSWAHL } from './benutzerRollen.js';

	/**
	 * @typedef {Object} Props
	 * @property {boolean} open
	 * @property {() => void} onclose
	 * @property {boolean} istAenderung
	 * @property {any} formular
	 * @property {boolean} speichert
	 * @property {string | null} fehler
	 * @property {(e: SubmitEvent) => void} speichereKonto
	 */
	/** @type {Props} */
	let {
		open,
		onclose,
		istAenderung,
		formular = $bindable(),
		speichert,
		fehler,
		speichereKonto
	} = $props();

	// Die Rolle sagt, was jemand darf — mehr entscheidet dieses Formular nicht. Das Feld
	// „Personenart" ist mit Migration 125 weggefallen: Wer jemand ist, steht an seiner
	// Leserzeile und gehört in die Leserdatei.
	// Dazu, welcher Server das Passwort prüft. Die LDAP-Kennung öffnet das Konto wie die E-Mail;
	// ohne sie findet der Verzeichnisdienst den Eintrag nicht.
	const ANMELDEVERFAHREN = [
		{ value: 'imap', label: 'Mailserver der Schule (IMAP)' },
		{ value: 'ldap', label: 'Verzeichnisdienst (LDAP)' }
	];
	const AUSWAHLEN = [
		{ id: 'rolle', label: 'Benutzer-Rolle', options: ROLLEN_AUSWAHL },
		{ id: 'anmeldeverfahren', label: 'Anmeldung über', options: ANMELDEVERFAHREN }
	];
</script>

<Dialog {open} {onclose} size="md" beschriftetDurch="benutzer-formular-titel">
	{#snippet header()}
		<h3 id="benutzer-formular-titel" class="dialog-titel">
			{istAenderung ? 'Benutzer bearbeiten' : 'Benutzer anlegen'}
		</h3>
	{/snippet}
	<!-- Ein Scan in ein Feld hinge sich an dessen Text, und sein Enter speicherte ihn. Nur die
	     Ausweisnummer nimmt ihn an; gespeichert wird auch sie erst mit dem Knopf. -->
	<form onsubmit={speichereKonto} use:scanSchutz class="p-6 space-y-4">
		<Pflichthinweis />
		{#if fehler}
			<div
				role="alert"
				class="flex animate-slide-up items-center gap-2 rounded-xl bg-error-container px-4 py-3 text-sm text-on-error-container"
			>
				<Icon name="warning" />
				<span>{fehler}</span>
			</div>
		{/if}
		<div class="grid grid-cols-2 gap-4">
			<Feld id="vorname" etikett="Vorname" bind:value={formular.vorname} required />
			<Feld id="nachname" etikett="Nachname" bind:value={formular.nachname} required />
		</div>
		<Feld id="email" etikett="E-Mail Adresse" type="email" bind:value={formular.email} required />
		<Feld
			id="barcode_id"
			etikett="Ausweisnummer"
			bind:value={formular.barcode_id}
			data-nimmt-scan
			hint="Leeres Feld: Das Programm vergibt die nächste freie Nummer"
		/>
		{#each AUSWAHLEN as auswahl (auswahl.id)}
			<div class="space-y-1.5">
				<label for={auswahl.id} class="block text-sm font-medium text-on-surface-variant">
					{auswahl.label}
				</label>
				<Select id={auswahl.id} bind:value={formular[auswahl.id]} options={auswahl.options} />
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
				hint="Der Name, mit dem sich die Person anmeldet, etwa ihr Kürzel"
			/>
		{/if}
		{#if istAenderung}
			<div class="flex items-center gap-3 py-1.5">
				<Switch
					id="benutzer-aktiv"
					bind:checked={formular.aktiv}
					etikett="Benutzerkonto ist aktiv"
				/>
				<label
					for="benutzer-aktiv"
					class="cursor-pointer text-body-medium-emphasized text-on-surface-variant"
				>
					Benutzerkonto ist aktiv
				</label>
			</div>
		{/if}
		<div class="flex items-center justify-end gap-2 pt-2">
			<Button variant="secondary" type="button" onclick={onclose}>Abbrechen</Button>
			<Button type="submit" disabled={speichert}>
				{#if speichert}<Ladekreis size="sm" farbe="aktuell" />{/if}
				Speichern
			</Button>
		</div>
	</form>
</Dialog>

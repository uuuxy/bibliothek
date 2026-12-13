<script>
	/**
	 * @component MailKategorie
	 * Alles zum Mailversand an einem Ort: der Server, über den verschickt wird, der Abgleich der
	 * Adressen mit dem Webmail und die Vorlagen, die verschickt werden.
	 *
	 * Jeder Teil speichert selbst, deshalb trägt die Kategorie keinen eigenen Knopf. Server und
	 * Webmail folgen manage_settings, die Vorlagen edit_mail_templates (routen_system.go).
	 */
	import KategorieRahmen from '../KategorieRahmen.svelte';
	import MailEinstellungen from '../../admin/MailEinstellungen.svelte';
	import AdressabgleichEinstellungen from '../../admin/AdressabgleichEinstellungen.svelte';
	import MailVorlagen from '../MailVorlagen.svelte';
	import { authStore } from '../../../stores/authStore.svelte.js';
	import { hatRecht } from '../../../menue.js';

	const darfServer = $derived(hatRecht(authStore.currentUser, 'manage_settings'));
	const darfVorlagen = $derived(hatRecht(authStore.currentUser, 'edit_mail_templates'));
</script>

{#snippet zugangsdaten()}
	<p>
		Die Zugangsdaten kommen aus der Datenbank, nicht aus der .env. Die Datei füllt sie beim ersten
		Start nur vor. Wer eine Störung sucht, sieht sich also diese Seite an.
	</p>
{/snippet}

<KategorieRahmen
	titel="Mail"
	kurz="Der Postausgang der Schule und die Texte, die er verschickt"
	mehr={darfServer ? zugangsdaten : undefined}
>
	<div class="flex flex-col gap-10">
		{#if darfServer}
			<MailEinstellungen />
			<AdressabgleichEinstellungen />
		{/if}
		{#if darfVorlagen}
			<div class="flex flex-col gap-6">
				<div class="flex flex-col gap-1">
					<h3 class="text-title-medium text-on-surface">Mail-Vorlagen</h3>
					<p class="text-sm text-on-surface-variant">
						Texte für den gedruckten Eltern-Mahnbrief und die Bestellmail an den Händler
					</p>
				</div>
				<MailVorlagen />
			</div>
		{/if}
	</div>
</KategorieRahmen>

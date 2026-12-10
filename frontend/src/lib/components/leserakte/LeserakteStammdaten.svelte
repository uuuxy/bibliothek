<script>
	/**
	 * @type {{
	 *   leser: any,
	 *   darfZusammenfuehren?: boolean,
	 *   onMerged?: (zielId: string, vonId: string) => void
	 * }}
	 */
	let { leser, darfZusammenfuehren = false, onMerged = () => {} } = $props();

	import SchuelerZusammenfuehren from '../leser/SchuelerZusammenfuehren.svelte';
	import { istKollegium, leserArtText } from '../leser/leserArt.js';
	import Icon from '../ui/Icon.svelte';
	import { formatDatum } from '../../utils/format.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';

	const kollege = $derived(istKollegium(leser));
	// Ohne das Recht hat das Konto den Menüpunkt nicht; der Hinweis nennt dann, was ihn öffnet.
	const darfKonten = $derived(hatRecht(authStore.currentUser, 'manage_users'));

	function formatDate(dateString) {
		return formatDatum(dateString) || 'Keine Angabe';
	}
</script>

<!-- Eine Ansicht für jeden Leser, dieselbe Regel wie im Formular: Ein Feld, das man füllen,
     aber nicht lesen kann, ist schlechter als eines, das leer dasteht.

     Die Ausweisnummer steht nicht hier: Sie steht schon auf der Karte links
     (LeserakteKopf.svelte), samt Hinweis, wenn noch keine vergeben ist. „Bearbeiten“ steht dort
     beim Konto-Status, erreichbar aus jedem Reiter. -->
<div class="w-full pt-2 animate-fade-in space-y-8">
	<!-- Keine eigene Überschrift: Der Reiter darüber heißt schon „Stammdaten & Adresse“. -->
	<div class="grid grid-cols-1 md:grid-cols-2 gap-8">
		<div class="space-y-6">
			<!-- Die Art ist bei jedem die erste Auskunft: Die Leserdatei führt Schüler, LiV und
			     Lehrkräfte in einer Tabelle. -->
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Art</p>
				<p class="text-on-surface text-body-large-emphasized">{leserArtText(leser.art)}</p>
			</div>
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Geburtsdatum</p>
				<p class="text-on-surface text-body-large-emphasized">{formatDate(leser.geburtsdatum)}</p>
			</div>
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">LUSD-ID</p>
				<p class="text-on-surface text-body-large-emphasized">{leser.lusd_id || 'Keine Angabe'}</p>
			</div>
		</div>

		<div class="space-y-6">
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Postanschrift</p>
				<!-- Jedes Feld der Anschrift ist freiwillig: Fehlt die Straße, stehen PLZ und Ort allein da. -->
				{#if leser.strasse || leser.hausnummer || leser.plz || leser.ort}
					{#if leser.strasse || leser.hausnummer}
						<p class="text-on-surface text-body-large-emphasized">
							{leser.strasse}
							{leser.hausnummer}
						</p>
					{/if}
					{#if leser.plz || leser.ort}
						<p class="text-on-surface text-body-large-emphasized">{leser.plz} {leser.ort}</p>
					{/if}
				{:else}
					<p class="text-on-surface-variant italic text-sm">Keine Adresse hinterlegt</p>
				{/if}
			</div>
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Eltern E-Mail</p>
				{#if leser.eltern_email}
					<!-- Kodiert bis auf das @: Sonst deutete das Mailprogramm ? und & in der Adresse als
					     Felder der Mail (weitere Empfänger, Betreff, Text). -->
					<a
						href="mailto:{encodeURIComponent(leser.eltern_email).replaceAll('%40', '@')}"
						class="text-primary hover:underline text-body-large-emphasized"
					>
						{leser.eltern_email}
					</a>
				{:else}
					<p class="text-on-surface-variant italic text-sm">Keine E-Mail hinterlegt</p>
				{/if}
			</div>
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Telefon</p>
				{#if leser.telefon}
					<p class="text-on-surface text-body-large-emphasized">{leser.telefon}</p>
				{:else}
					<p class="text-on-surface-variant italic text-sm">Kein Telefon hinterlegt</p>
				{/if}
			</div>
			<div>
				<p class="text-xs font-medium text-on-surface-variant mb-1">Bemerkung</p>
				{#if leser.bemerkung}
					<p class="text-on-surface text-body-large-emphasized whitespace-pre-line">
						{leser.bemerkung}
					</p>
				{:else}
					<p class="text-on-surface-variant italic text-sm">Keine Bemerkung hinterlegt</p>
				{/if}
			</div>
		</div>
	</div>

	<!-- Was am KONTO hängt, steht nicht hier: Die Anmeldung erkennt eine Person an ihrer
	     E-Mail-Adresse, und die wird an genau einer Stelle gepflegt. Der Hinweis gilt nur
	     dem Kollegium — ein Schüler hat kein Konto, ihm sagte der Satz nichts. -->
	{#if kollege}
		<div
			class="flex items-start gap-3 rounded-xl border border-outline-variant px-4 py-3 text-sm text-on-surface-variant"
		>
			<Icon name="info" class="text-outline" />
			<p>
				<span class="text-body-medium-emphasized">E-Mail-Adresse, Rolle und Freischaltung</span>
				stehen nicht hier, sondern in
				<span class="text-body-medium-emphasized">Benutzer &amp; Rechte</span>. Die Anmeldung
				erkennt eine Person an ihrer E-Mail-Adresse, darum wird sie an genau einer Stelle gepflegt.
				{#if !darfKonten}Die Pflege dort braucht das Recht „Benutzer & Rechte verwalten“.{/if}
			</p>
		</div>
	{/if}
</div>

<!-- Zusammenführen: Admin-Recht, unumkehrbar, deshalb hier unten bei den Stammdaten,
     nicht zwischen den Dokument-Knöpfen. Dialog und Suche bringt der Abschnitt mit. Auch
     beim Kollegium: Ein Kollege, der von Hand eingetragen wurde und sich später selbst
     anmeldet, steht sonst zweimal da (Recht merge_students, ab Werk Admin und Leitung).
     Außerhalb der Fläche, die sich einblendet: Sie bildet eine eigene Ebene, und der Dialog
     darin läge unter den Knöpfen der Gefahrenzone, die nach ihr kommt. -->
{#if darfZusammenfuehren}
	<SchuelerZusammenfuehren {leser} {onMerged} />
{/if}

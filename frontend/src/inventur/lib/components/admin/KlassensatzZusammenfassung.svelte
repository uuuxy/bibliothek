<script>
	import Button from '../../../../lib/components/ui/Button.svelte';
	import BuchCover from '../../../../lib/components/ui/BuchCover.svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import StatusChip from '../../../../lib/components/ui/StatusChip.svelte';
	import { ausAusleihenOhneEintrag } from './klassensatzVorauswahl.js';
	let {
		gewaehlteKlassen = [],
		gewaehlteKennungen = new Set(),
		gewaehlteTitel = [],
		// Der Klassensatz, den „Bücher verwalten“ geöffnet hat; leer beim Anlegen.
		gruppe = null,
		speichert = false,
		istAenderung = false,
		onToggleBook = () => {},
		onsave = () => {},
		// Abbrechen steht in derselben Aktionszeile wie Speichern (M3-Dialog: rechts
		// ausgerichtet, Textknopf vor gefülltem Knopf).
		oncancel = () => {}
	} = $props();

	const ausAusleihen = $derived(
		ausAusleihenOhneEintrag(gruppe, gewaehlteKlassen, gewaehlteKennungen)
	);
</script>

<!-- M3 Lists: „A list item can include supporting text below the label text.“ Ein Buch aus den
     Ausleihen trägt die Zeile seiner Kachel und kein Kreuz: Eingetragen ist es nicht. -->
{#snippet zeile(/** @type {any} */ book, /** @type {boolean} */ ausAusleihe)}
	<div class="flex items-center gap-3.5 p-2 rounded-xl group">
		<!-- Der Titel steht daneben, das Bild ist Schmuck. -->
		<BuchCover
			coverUrl={book.coverUrl}
			isbn={book.isbn}
			titel={book.title}
			groesse="liste"
			dekorativ
		/>
		<div class="grow min-w-0">
			<p class="font-medium text-on-surface truncate leading-tight">{book.title}</p>
			{#if ausAusleihe}
				<p class="text-xs text-on-surface-variant truncate">
					aus Ausleihen · {book.leser} Leser
				</p>
			{/if}
		</div>
		{#if !ausAusleihe}
			<Button
				variant="symbol"
				size="sm"
				loeschen
				onclick={() => onToggleBook(book.id)}
				data-tip="Buch entfernen"
				aria-label="Buch entfernen"
			>
				<Icon name="close" />
			</Button>
		{/if}
	</div>
{/snippet}

<div
	class="px-4 sm:px-6 py-4 sm:py-6 border-b border-outline-variant flex items-center justify-between"
>
	<h3 class="text-xl text-on-surface">Auswahl</h3>
	<StatusChip text={String(gewaehlteKennungen.size + ausAusleihen.length)} />
</div>

<div class="flex-1 overflow-y-auto p-4 space-y-2">
	{#if gewaehlteTitel.length === 0 && ausAusleihen.length === 0}
		<div
			class="h-full flex flex-col items-center justify-center text-center p-8 text-on-surface-variant"
		>
			<Icon name="table" class="mb-4" />
			<p class="text-sm font-medium">Deine Auswahl ist noch leer</p>
		</div>
	{:else}
		{#each gewaehlteTitel as book (book.id)}
			{@render zeile(book, false)}
		{/each}
		{#each ausAusleihen as book (book.id)}
			{@render zeile(book, true)}
		{/each}
	{/if}
</div>

<!-- Aktionszeile nach M3: rechtsbündig, Textknopf (verwerfen) vor gefülltem Knopf
     (bestätigen), Beschriftung in Satzschreibung. -->
<footer
	class="flex flex-wrap-reverse items-center justify-end gap-2 border-t border-outline-variant bg-surface-container-lowest p-4 sm:p-6"
>
	<Button variant="ghost" onclick={() => oncancel()}>Abbrechen</Button>
	<Button
		disabled={gewaehlteKlassen.length === 0 ||
			(!istAenderung && gewaehlteKennungen.size === 0) ||
			speichert}
		onclick={(e) => onsave(e)}
	>
		<Icon name="save" />
		<!-- Kurz halten: In der 340 px schmalen Spalte bräche „Auswahl speichern" auf zwei
		     Zeilen um. Was gespeichert wird, sagt die Überschrift des Dialogs. -->
		<span class="whitespace-nowrap">{speichert ? 'Wird gespeichert …' : 'Speichern'}</span>
	</Button>
</footer>

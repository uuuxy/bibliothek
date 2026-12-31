<!-- @component SeitenleisteZiele — die Navigationsziele der Seitenleiste, nach Gruppen.

     Eigene Datei: Die Seitenleiste trägt Breite, Aufklappen und Fuß, diese Datei die Ziele.
     `zu` heißt eingeklappt gewählt, `schmal` heißt zu sehen sind nur die Symbole; über dem
     Inhalt aufgeklappt ist die Leiste zu, aber nicht schmal. `nachWahl` klappt sie dann
     wieder ein: Die Maus steht nach dem Klick noch auf ihr, der Inhalt soll frei sein. -->
<script>
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { menueGruppen, darfSehen } from '../../menue.js';
	import Icon from '../ui/Icon.svelte';
	import NavIcon from './NavIcon.svelte';
	import Zaehlerpille from '../ui/Zaehlerpille.svelte';

	/** @type {{ zu: boolean, schmal: boolean, nachWahl: () => void }} */
	let { zu, schmal, nachWahl } = $props();

	let systemOpen = $state(false);
	// Liegt die angezeigte Seite in der Gruppe „System", ist sie offen: Der ausgewählte Eintrag
	// soll zu sehen sein, auch in der schmalen Leiste.
	const systemZiele = menueGruppen.find((g) => g.name === 'System')?.items.map((i) => i.id) ?? [];
	$effect(() => {
		if (systemZiele.includes(uiStore.activeTab)) systemOpen = true;
	});

	// Höhe und Polsterung einer Zeile, für die Ziele und den Eintrag „System" gleich: Über dem
	// Inhalt behält die Zeile die Höhe der schmalen Leiste, damit unter der Maus nichts rückt;
	// pl-2 setzt die Mitte des 24-px-Icons auf dieselben 32 px wie in der schmalen Leiste.
	const zeile = $derived(
		schmal ? 'justify-center px-0 py-2.5' : zu ? 'gap-3 pr-3 pl-2 py-2.5' : 'gap-3 px-3 py-2'
	);

	/** @param {string} id */
	function navigiere(id) {
		uiStore.activeTab = id;
		uiStore.selectedBook = null;
		nachWahl();
	}

	/**
	 * Wartende Arbeit je Navigationsziel. In M3 ist genau das die Aufgabe eines Badges: am
	 * Ziel anzeigen, dass dort etwas liegt. Ein Banner, wie M2 es hatte, kennt M3 nicht mehr.
	 * @param {string} id
	 */
	function wartendeArbeit(id) {
		if (id === 'anfragen')
			return (
				uiStore.zurueckzulegen +
				uiStore.zurueckzustellen +
				uiStore.pendingReservierungen +
				uiStore.offeneAnliegen
			);
		if (id === 'druck-center') return uiStore.offeneEtiketten;
		return 0;
	}
</script>

<!-- Ein Navigationsziel. Als Snippet, weil die System-Gruppe und alle anderen Gruppen
     dasselbe Markup brauchen.

     Der ausgewählte Eintrag trägt secondary-container, nicht die Primärfarbe: In M3
     markiert der secondary-container eine Auswahl — Menüeintrag, Navigationsziel,
     Filterchip (styles/rollen.css).

     rounded-full statt rounded-xl aus demselben Grund wie beim Button: In M3 ist das
     Navigationsziel eine Pille. Über dem Inhalt aufgeklappt behält der Eintrag Höhe und
     Symbol der schmalen Leiste, damit unter der Maus nichts verrutscht. -->
{#snippet navItem(/** @type {any} */ item)}
	<button
		onclick={() => navigiere(item.id)}
		class="relative flex w-full items-center rounded-full transition-colors
			{zeile}
			{uiStore.activeTab === item.id
			? 'text-label-large-prominent bg-secondary-container text-on-secondary-container'
			: 'text-label-large text-on-surface-variant hover:text-on-surface focus-visible:text-on-surface active:text-on-surface [--welle-farbe:var(--color-on-secondary-container)] cursor-pointer'}"
		title={item.label}
		aria-current={uiStore.activeTab === item.id ? 'page' : undefined}
	>
		<NavIcon name={item.icon} aktiv={uiStore.activeTab === item.id} />
		{#if !schmal}
			<span class="animate-fade-in flex-1 whitespace-nowrap text-left">{item.label}</span>
			<Zaehlerpille anzahl={wartendeArbeit(item.id)} alsText klasse="ml-auto" />
			<!-- Eingeklappt bleibt nur der Punkt: M3 nennt das „small badge" (Specs: „Small badge size
			     (HxW) 6dp"); er sagt „hier liegt etwas", ohne Zahl in einer 40-px-Pille. -->
		{:else if wartendeArbeit(item.id) > 0}
			<span class="bg-error absolute top-0.5 right-0.5 h-1.5 w-1.5 rounded-full"></span>
		{/if}
	</button>
{/snippet}

<!-- Wie bei Gmail steht jede Zeile in allen Zuständen auf derselben Höhe: Die Überschrift einer
     Gruppe behält ihre Zeile auch in der schmalen Leiste, dort leer, und „System" ist ein Eintrag
     wie Gmails „Mehr", schmal nur der Pfeil. So rückt beim Aufklappen unter der Maus nichts. -->
<nav class="space-y-6 px-3 py-6">
	{#each menueGruppen as group (group.name)}
		{#if group.items.some((item) => darfSehen(item, authStore.currentUser))}
			<div class="space-y-1">
				{#if group.name === 'System'}
					<button
						onclick={() => (systemOpen = !systemOpen)}
						class="text-on-surface-variant hover:text-on-surface focus-visible:text-on-surface active:text-on-surface [--welle-farbe:var(--color-on-secondary-container)] flex w-full cursor-pointer items-center rounded-full text-label-large transition-colors {zeile}"
						aria-label={group.name}
						aria-expanded={systemOpen}
						aria-controls="seitenleiste-system"
					>
						<Icon
							name="expand_more"
							groesse={24}
							class="transition-transform duration-200 {systemOpen ? 'rotate-180' : ''}"
						/>
						{#if !schmal}
							<span class="animate-fade-in flex-1 whitespace-nowrap text-left">{group.name}</span>
						{/if}
					</button>
					{#if systemOpen}
						<div id="seitenleiste-system" class="animate-fade-in space-y-1">
							{#each group.items as item (item.id)}
								{#if darfSehen(item, authStore.currentUser)}
									{@render navItem(item)}
								{/if}
							{/each}
						</div>
					{/if}
				{:else}
					<!-- Sektions-Überschrift in der M3-Form: title-small auf on-surface-variant
					     (Material Components Android, NavigationView: `subheaderTextAppearance` =
					     `textAppearanceTitleSmall`, `subheaderColor` = `colorOnSurfaceVariant`).
					     Schmal bleibt die Zeile leer, wie bei Gmail die Zeile „Labels". -->
					{#if group.name}
						<span
							class="text-on-surface-variant mb-2 block h-5 px-3 text-body-medium-emphasized whitespace-nowrap"
						>
							{#if !schmal}<span class="animate-fade-in">{group.name}</span>{/if}
						</span>
					{/if}
					{#each group.items as item (item.id)}
						{#if darfSehen(item, authStore.currentUser)}
							{@render navItem(item)}
						{/if}
					{/each}
				{/if}
			</div>
		{/if}
	{/each}
</nav>

<script>
	import { melde } from '../../../inventur/lib/store.svelte.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import BuchakteAusleiher from './BuchakteAusleiher.svelte';
	import BuchakteExemplare from './BuchakteExemplare.svelte';
	import BuchakteHistorie from './BuchakteHistorie.svelte';
	import BuchakteVormerkungen from './BuchakteVormerkungen.svelte';
	import BuchakteKopf from './BuchakteKopf.svelte';
	import { useBuchakte } from './useBuchakte.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { nenneFehlende } from '../../utils/aktenTeile.js';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { untrack } from 'svelte';

	/**
	 * zurueck: wohin der Pfeil führt, hinter „Zurück“.
	 * @type {{ titelId: string | null, onBack: () => void, zurueck?: string }}
	 */
	let { titelId, onBack, zurueck = 'zum Katalog' } = $props();

	const akte = useBuchakte();

	// Die Aktionen der Akte hängen am Recht — vorher sah jeder „Titel bearbeiten" und
	// „Gesamten Titel löschen", auch wer beides nicht durfte (Knopf → 403).
	const darfBearbeiten = $derived(hatRecht(authStore.currentUser, 'edit_books'));
	const darfLoeschen = $derived(hatRecht(authStore.currentUser, 'delete_books'));
	// Eine Zahl, die niemand kennt, steht nicht im Kopf: Scheitert der Abruf einer Liste, wäre
	// eine 0 eine Aussage über den Bestand, die niemand geprüft hat.
	/** @param {string} name */
	const fehlt = (name) => akte.fehlendeListen.some((l) => l.name === name);
	// Die Reiter tragen keine Zahl: Ein Zähler am Reiter meldet etwas, das beim Ansehen verschwindet
	// (M3 Tabs, Badges). Bestand und Ausleiher nennt der Kopf als Text.
	const reiter = $derived([
		...(akte.darfPersonen ? [{ id: 'ausleiher', label: 'Ausleiher' }] : []),
		{ id: 'exemplare', label: 'Exemplare' },
		...(akte.darfVormerken ? [{ id: 'vormerkungen', label: 'Reservierungen' }] : []),
		...(akte.darfPersonen ? [{ id: 'historie', label: 'Historie' }] : [])
	]);
	// Ein Reiter, der nicht dasteht, zeigt auch nichts: Das Recht kann beim Entsperren fehlen.
	const aktiv = $derived(
		reiter.some((r) => r.id === akte.aktiverReiter) ? akte.aktiverReiter : 'exemplare'
	);

	// Der Effekt hängt an genau einer Sache, der Titel-ID. untrack sorgt dafür, dass nichts,
	// was ladeAlles unterwegs liest (appState.selectedBook, sein eigener Zustand), zum Auslöser
	// dieses Effekts wird; sonst läuft die Akte in einer Endlosschleife, bis Svelte sie
	// abbricht (siehe useBuchakte).
	$effect(() => {
		const id = titelId;
		if (id) untrack(() => akte.ladeAlles(id));
	});

	// Was aus der Akte noch unterwegs ist, kommt womöglich erst an, wenn sie einen anderen Titel zeigt
	// oder zu ist. Das Löschen führt dann nicht zurück, und ein Reiter lädt den anderen nicht neu.
	const anfrage = erzeugeDialogAnfrage(() => true);
	function loesche() {
		const id = titelId;
		const { nochOffen } = anfrage.beginne();
		return akte.loescheTitel(melde, onBack, () => nochOffen() && id === titelId);
	}
	const ladeNeu = async (/** @type {string} */ id) => id === titelId && akte.ladeAlles(id);
</script>

<Seitenrahmen>
	<!-- M3, App bars: „A back arrow, which returns to the previous screen", als Symbolknopf in
	     64 dp Höhe. Den Titel trägt der Kopf der Akte darunter wie in Gmail der Betreff unter
	     der Leiste; in der Leiste dürfte er nicht abgeschnitten werden („Don't truncate"). -->
	<div class="flex h-16 items-center">
		<Button
			variant="symbol"
			class="-ml-1.5"
			aria-label="Zurück {zurueck}"
			data-tip="Zurück {zurueck}"
			onclick={onBack}
		>
			<Icon name="arrow_back" />
		</Button>
	</div>

	{#if akte.laedt}
		<div class="flex justify-center items-center py-32">
			<Ladekreis etikett="Titel lädt" size="lg" />
		</div>
	{:else if akte.buch}
		<BuchakteKopf
			titel={akte.buch}
			ausleiher={akte.darfPersonen && !fehlt('Ausleiher') ? akte.ausleiher : undefined}
			exemplare={fehlt('Exemplare') ? undefined : akte.exemplare}
			onEdit={darfBearbeiten ? akte.bearbeiteTitel : undefined}
			onDelete={darfLoeschen ? loesche : undefined}
		/>

		{#if akte.fehlendeListen.length > 0}
			<p class="text-body-medium-emphasized text-error" role="alert">
				Nicht geladen: {nenneFehlende(akte.fehlendeListen)}. Diese Reiter sind leer, weil der Abruf
				gescheitert ist und nicht, weil nichts da wäre.
				<Button variant="ghost" size="sm" onclick={() => titelId && akte.ladeAlles(titelId)}>
					Erneut versuchen
				</Button>
			</p>
		{/if}

		<!-- M3 (Tabs): „Tabs organize groups of related content"; ein einzelner Bereich ist keine
		     Gruppe, und sein Reiter schaltete nichts um. -->
		{#if reiter.length > 1}
			<Reiter
				etikett="Bereiche der Buchakte"
				{reiter}
				{aktiv}
				onwahl={(id) => (akte.aktiverReiter = id)}
			/>
		{/if}

		<!-- Tab Content -->
		<div class="w-full">
			{#if aktiv === 'ausleiher'}
				<BuchakteAusleiher ausleiher={akte.ausleiher} titel={akte.buch} {onBack} />
			{:else if aktiv === 'exemplare'}
				<BuchakteExemplare bind:exemplare={akte.exemplare} titel={akte.buch} ladeAlles={ladeNeu} />
			{:else if aktiv === 'historie'}
				<BuchakteHistorie verlauf={akte.verlauf} />
			{:else if aktiv === 'vormerkungen'}
				<BuchakteVormerkungen
					bind:vormerkungen={akte.vormerkungen}
					titel={akte.buch}
					ladeAlles={ladeNeu}
				/>
			{/if}
		</div>
	{:else if akte.kopfFehler}
		<!-- „Nicht gefunden" wäre hier eine Aussage über den Bestand. Der Abruf ist
		     gescheitert — den Titel gibt es womöglich, es kam nur nichts an. -->
		<LadeFehler
			onerneut={() => titelId && akte.ladeAlles(titelId)}
			titel="Titel nicht geladen"
			text={akte.kopfFehler}
		/>
	{:else}
		<div class="py-24 flex flex-col items-center text-on-surface-variant gap-3">
			<Icon name="sentiment_dissatisfied" groesse={48} />
			<p class="text-body-large-emphasized">Buch nicht gefunden</p>
			<button
				onclick={onBack}
				class="text-primary text-body-medium-emphasized hover:underline cursor-pointer"
			>
				Zurück {zurueck}
			</button>
		</div>
	{/if}
</Seitenrahmen>

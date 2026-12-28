<script>
	import Button from '../ui/Button.svelte';
	import Suchfeld from '../ui/Suchfeld.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Icon from '../ui/Icon.svelte';
	import { etikettenStore } from '../../stores/etiketten.svelte.js';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import EtikettBarcodeSchritt from './EtikettBarcodeSchritt.svelte';
	import EtikettLayoutOptionen from './EtikettLayoutOptionen.svelte';
	import Select from '../ui/Select.svelte';
	import { klassenLadefehler } from '../leser/klassenVorschlaege.svelte.js';
	import EtikettFachBereich from './EtikettFachBereich.svelte';
	import { anzahlText } from '../../utils/format.js';
</script>

{#snippet oder()}
	<div class="relative flex py-1 items-center">
		<div class="grow border-t border-outline-variant"></div>
		<span class="mx-3 shrink text-xs font-medium text-on-surface-variant">ODER</span>
		<div class="grow border-t border-outline-variant"></div>
	</div>
{/snippet}

<!-- Die drei Schritte sind eine Maske: höchstens 44rem breit (max-w-maske), damit Suchfeld und
     Auswahlfelder auch im breiten Fenster eine Kante behalten. -->
<div class="md:col-span-7 max-w-maske space-y-6 text-left">
	{#if (druckWarteschlange.copies?.length ?? 0) > 0}
		{const anzahl = $derived(druckWarteschlange.copies?.length ?? 0)}
		<div
			class="animate-fade-in space-y-4 border-l-2 border-primary bg-primary-container/50 p-4 text-left text-on-primary-container"
		>
			<div class="flex items-start gap-2.5">
				<Icon name="print" />
				<div>
					<h3 class="text-title-medium">Aktiver Druckauftrag</h3>
					<p class="mt-1 text-sm leading-relaxed font-medium">
						<!-- Ohne Herkunft: Die Übergabe kommt aus dem Wareneingang, dem Nachdruck oder
						     der Buchakte — „aus der freigegebenen Lieferung" stimmte nur für den ersten. -->
						{anzahlText(anzahl, 'Etikett', 'Etiketten')} zum Drucken übernommen
					</p>
				</div>
			</div>
			<Button
				variant="secondary"
				class="w-full sm:w-auto"
				onclick={etikettenStore.leereDruckauftrag}
			>
				Anderes Buch wählen
			</Button>
		</div>
	{:else}
		<!-- Step 1: Selection -->
		<div class="space-y-4 border-b border-outline-variant py-5">
			<h3 class="text-title-medium text-on-surface-variant">
				1. Titel, Klassensatz, Fach oder Nummern wählen
			</h3>

			<!-- Tab selector for search vs class set -->
			<div class="space-y-3">
				<!-- Autocomplete search -->
				<div class="space-y-1.5">
					<span class="block text-xs font-medium text-on-surface-variant">
						Titel im Katalog suchen
					</span>
					<!-- Suchfeld-Rolle (Autocomplete), Spinner im nachlaufend-Snippet. -->
					<Suchfeld
						bind:wert={etikettenStore.suche}
						oninput={etikettenStore.verarbeiteSuche}
						platzhalter="Titel, Autor oder ISBN eingeben …"
						etikett="Titel im Katalog suchen"
					>
						{#snippet nachlaufend()}
							{#if etikettenStore.sucht}
								<Ladekreis etikett="Suche läuft" size="sm" />
							{/if}
						{/snippet}
					</Suchfeld>

					{#if etikettenStore.treffer.length > 0}
						<div class="relative">
							<div
								class="absolute right-0 left-0 z-20 mt-1 max-h-48 overflow-y-auto rounded-sm bg-surface-container shadow-level2"
							>
								{#each etikettenStore.treffer as r, _i (_i)}
									<button
										onclick={() => etikettenStore.waehleTitel(r)}
										class="flex w-full cursor-pointer flex-col gap-0.5 px-3.5 py-2.5 text-left"
									>
										<span class="text-body-small-emphasized text-on-surface">{r.titel}</span>
										<span class="text-label-small text-on-surface-variant">
											{r.autor || 'Unbekannt'} · {r.verlag || 'Kein Verlag'}
										</span>
									</button>
								{/each}
							</div>
						</div>
					{/if}
				</div>

				{@render oder()}

				<!-- Class Selection -->
				<div class="grid grid-cols-2 gap-3">
					<div class="space-y-1.5">
						<span class="block text-xs font-medium text-on-surface-variant">Aus Klasse laden</span>
						<Select
							bind:value={etikettenStore.gewaehlteKlasse}
							options={etikettenStore.klassen.map((/** @type {any} */ g) => ({
								value: g.className,
								label: g.className
							}))}
							onchange={() => etikettenStore.wechsleKlasse()}
							placeholder="Klasse wählen"
							aria-label="Aus Klasse laden"
						/>
						{#if etikettenStore.klassenFehler}
							<span role="alert" class="text-xs text-error">
								{klassenLadefehler(etikettenStore.klassenFehler)}
							</span>
						{/if}
					</div>

					<div class="space-y-1.5">
						<span class="block text-xs font-medium text-on-surface-variant">Buch aus Klasse</span>
						<Select
							disabled={!etikettenStore.gewaehlteKlasse}
							options={etikettenStore.klassenTitel.map((/** @type {any} */ b) => ({
								value: String(b.id),
								label: b.title
							}))}
							onchange={(/** @type {string} */ id) => {
								const buch = etikettenStore.klassenTitel.find(
									(/** @type {any} */ b) => String(b.id) === id
								);
								if (buch) {
									etikettenStore.waehleTitel({
										id: String(buch.id),
										titel: buch.title,
										autor: buch.author
									});
								}
							}}
							placeholder="Buch wählen"
							aria-label="Buch aus Klasse"
						/>
					</div>
				</div>

				{@render oder()}
				<EtikettFachBereich />
			</div>
		</div>

		<EtikettBarcodeSchritt />
	{/if}

	<EtikettLayoutOptionen />
</div>

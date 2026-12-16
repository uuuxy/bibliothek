<!-- @component EtikettLayoutOptionen — Schritt 3 des Druck-Centers: Wie das Blatt
     bedruckt wird (Format, Startfeld auf angebrochenen Bögen, Aufdruck). Steht
     getrennt, weil es die einzige Gruppe ist, die nichts über den INHALT der Etiketten
     sagt. -->
<script>
	import { druckeinstellungen } from '../../stores/etikettenDruckeinstellungen.svelte.js';
	import Select from '../ui/Select.svelte';
	import Feld from '../ui/Feld.svelte';
	import { BUCH_ETIKETT_FORMATE, etikettFormat } from './etikettformate.js';
	import { SIGNATUR_SCHRIFT } from './etikettenDruck.js';
	// Die Signatur für den Buchrücken steht auf denselben Bögen wie der Strichcode, allein oder
	// hinter dem Code desselben Exemplars, wie in der bisherigen Bibliothekssoftware.
	const AUFDRUCK = [
		// Der Wert heißt 'code39', gedruckt wird Code 128 (internal/pkg/strichcode). Der gespeicherte
		// Wert bleibt, weil er in den Ausweis-Layouts steht; die Beschriftung sagt, was
		// tatsächlich herauskommt.
		{ value: 'code39', label: 'Strichcode', zusatz: 'Code 128' },
		{ value: 'qr', label: 'QR-Code' },
		{ value: 'signatur', label: 'Signatur für den Buchrücken' },
		{ value: 'code39+signatur', label: 'Strichcode und Signatur' },
		{ value: 'qr+signatur', label: 'QR-Code und Signatur' }
	];
	const HINWEIS = {
		signatur: 'In der Mitte des Etiketts, zum Umkleben um den Buchrücken',
		'code39+signatur': 'Je Exemplar erst der Strichcode, im Feld dahinter die Signatur',
		'qr+signatur': 'Je Exemplar erst der QR-Code, im Feld dahinter die Signatur'
	};
	// Das große Lernmittel-Etikett hat ein festes Raster und immer den Strichcode: Startfeld und
	// Aufdruck entfallen, statt wirkungslos stehen zu bleiben.
	const grossesEtikett = $derived(
		etikettFormat(druckeinstellungen.formatId).ohneStartfeld === true
	);
	const hinweis = $derived(HINWEIS[/** @type {keyof HINWEIS} */ (druckeinstellungen.aufdruck)]);
</script>

<div class="py-5 space-y-4 border-b border-outline-variant">
	<h3 class="text-title-medium text-on-surface-variant">3. Druckeinstellungen</h3>

	<div class="space-y-3.5">
		<div class="space-y-1.5">
			<span class="text-xs font-medium text-on-surface-variant block">Etikettenformat</span>
			<Select
				bind:value={druckeinstellungen.formatId}
				options={BUCH_ETIKETT_FORMATE}
				aria-label="Etikettenformat"
			/>
			{#if grossesEtikett}
				<p class="text-xs text-on-surface-variant mt-1">Zum Ausschneiden</p>
			{/if}
		</div>

		{#if !grossesEtikett}
			<div class="space-y-1.5">
				<span class="text-xs font-medium text-on-surface-variant block">
					Startposition auf dem A4-Bogen
				</span>
				<div class="flex items-center gap-2">
					<Feld
						type="number"
						min="1"
						max={druckeinstellungen.felderJeBogen}
						bind:value={druckeinstellungen.startFeld}
						aria-label="Startposition auf dem A4-Bogen"
						feld="w-24"
					/>
					<span class="text-label-small text-on-surface-variant">
						max. {druckeinstellungen.felderJeBogen}
					</span>
				</div>
				<p class="text-xs text-on-surface-variant mt-1">
					Rückt nach jedem Druck auf das nächste freie Feld; für einen neuen Bogen 1 eintragen
				</p>
			</div>

			<div class="space-y-1.5">
				<span class="text-xs font-medium text-on-surface-variant block">Aufdruck</span>
				<Select bind:value={druckeinstellungen.aufdruck} options={AUFDRUCK} aria-label="Aufdruck" />
				{#if hinweis}
					<p class="text-xs text-on-surface-variant mt-1">{hinweis}</p>
				{/if}
			</div>

			{#if hinweis}
				<!-- Einheit als Suffix im Feld (M3, Text fields: „Text fields can contain suffix text
				     such as unit of measurement"). -->
				<div class="space-y-1.5">
					<span class="text-xs font-medium text-on-surface-variant block">
						Schriftgröße der Signatur
					</span>
					<Feld
						type="number"
						min={SIGNATUR_SCHRIFT.kleinste}
						max={SIGNATUR_SCHRIFT.groesste}
						bind:value={druckeinstellungen.signaturSchrift}
						aria-label="Schriftgröße der Signatur"
						feld="w-24"
					>
						{#snippet nachlaufend()}
							<span class="text-sm text-on-surface-variant">pt</span>
						{/snippet}
					</Feld>
					<p class="text-xs text-on-surface-variant mt-1">
						Passt die Signatur nicht aufs Etikett, steht sie kleiner
					</p>
				</div>
			{/if}
		{/if}
	</div>
</div>

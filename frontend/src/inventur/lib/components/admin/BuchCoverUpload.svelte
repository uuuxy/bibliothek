<script>
	import BuchCover from '../../../../lib/components/ui/BuchCover.svelte';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';

	let { formular = $bindable(), onCoverUpload, onCoverNeuHolen } = $props();
	/** @type {HTMLInputElement|null} */
	let fileInput = $state(null);
	let holtCover = $state(false);

	async function coverNeuHolen() {
		if (holtCover) return;
		holtCover = true;
		try {
			await onCoverNeuHolen?.();
		} finally {
			holtCover = false;
		}
	}

	/** @param {Event} e */
	function beiDateiwahl(e) {
		onCoverUpload(e);
		// Die Datei ist übergeben. Bliebe sie im Feld, meldeten Chromium und WebKit bei derselben
		// Datei kein change: Nach einem gescheiterten Hochladen ging der zweite Versuch nicht hinaus.
		if (fileInput) fileInput.value = '';
	}
</script>

<div class="flex flex-col items-center">
	<!-- Füllt die rechte Spalte der Maske. Wo die Spalte beim Scrollen stehen bleibt (ab lg),
	     richtet sich die Höhe nach dem Fenster: Sie lässt 24rem für Kopf, Abstände und die
	     Knöpfe darunter, damit die Spalte ganz im Bild bleibt. -->
	<div
		class="group relative mb-4 aspect-2/3 w-full overflow-hidden rounded-lg bg-surface-container-low lg:h-[clamp(8rem,calc(100vh-24rem),24rem)] lg:w-auto lg:max-w-full"
	>
		{#if formular.coverUrl}
			<!-- Nur das gespeicherte Cover: Die Maske zeigt, was am Titel liegt, nicht einen Ersatz. -->
			<BuchCover
				coverUrl={formular.coverUrl}
				isbn={formular.isbn}
				titel={formular.title}
				fach={formular.subject}
				groesse="kachel"
				klasse="h-full"
				nurGespeichert
			/>
		{:else if formular.id}
			<!-- Erst nach dem ersten Speichern: Davor steht unten schon „Erst speichern, dann
			     Bild hochladen", und zwei Texte übereinander wären einer zu viel. -->
			<div class="w-full h-full flex items-center justify-center text-on-surface-variant">
				Kein Bild
			</div>
		{/if}

		<!-- Ein Hinweis, kein Bedienelement: Unter dem Cover steht „Cover ändern". Als Knopf über
		     dem ganzen Bild war er unsichtbar per Tab erreichbar, und ein Tipp auf das Bild
		     öffnete den Dateidialog. -->
		{#if formular.id}
			<div
				class="pointer-events-none absolute inset-0 flex items-center justify-center bg-scrim/32 opacity-0 transition-opacity group-hover:opacity-100"
				aria-hidden="true"
			>
				<span
					class="flex h-12 w-12 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container"
				>
					<Icon name="photo_camera" groesse={24} />
				</span>
			</div>
		{:else}
			<div
				class="absolute inset-0 flex items-center justify-center text-center p-2 text-xs text-on-surface-variant"
			>
				Erst speichern, dann Bild hochladen
			</div>
		{/if}
	</div>
	{#if formular.id}
		<input
			id="cover-upload-drawer"
			type="file"
			hidden
			bind:this={fileInput}
			onchange={beiDateiwahl}
			accept="image/*"
		/>
		<!-- Zwei Aktionen niedrigster Priorität unter dem Bild: M3 Buttons, „Text style":
		     „The text button style should be used for the lowest priority actions,
		     especially when presenting multiple options." Beide über das gemeinsame Bauteil
		     (ghost), statt einer eigenen Farbe je Knopf. -->
		<div class="flex flex-wrap justify-center gap-1">
			<Button variant="ghost" size="sm" onclick={() => fileInput?.click()}>Cover ändern</Button>
			{#if onCoverNeuHolen}
				<Button variant="ghost" size="sm" disabled={holtCover} onclick={coverNeuHolen}>
					{holtCover ? 'Wird geholt …' : 'Cover neu holen'}
				</Button>
			{/if}
		</div>
	{/if}
</div>

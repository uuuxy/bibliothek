<script>
	import { apiClient, leseApiFehler } from '../../../../lib/apiFetch.js';
	import { erzeugeDialogAnfrage } from '../../../../lib/components/ui/dialogAnfrage.svelte.js';
	import { vorauswahlAusGruppe } from './klassensatzVorauswahl.js';
	import { erstelleTitelListe } from '../../titelListe.svelte.js';
	import { onMount } from 'svelte';
	import KlassensatzKlassenwahl from './KlassensatzKlassenwahl.svelte';
	import KlassensatzTitelRaster from './KlassensatzTitelRaster.svelte';
	import KlassensatzZusammenfassung from './KlassensatzZusammenfassung.svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import Dialog from '../../../../lib/components/ui/Dialog.svelte';

	/**
	 * @type {{
	 *   isOpen?: boolean,
	 *   onClose?: (event?: MouseEvent) => void,
	 *   onSaved?: (res: { classes: string[], count: number }) => void,
	 *   initialGroup?: any,
	 *   vorhandeneGruppen?: any[]
	 * }}
	 */
	let {
		isOpen = true,
		onClose = () => {},
		onSaved = () => {},
		initialGroup = null,
		vorhandeneGruppen = []
	} = $props();

	let gewaehlteKlassen = $state(/** @type {string[]} */ ([]));
	let gewaehlteKennungen = $state(/** @type {Set<number>} */ (new Set()));
	// Dieselbe Liste wie im Medienkatalog: Wer von dort kommt, sieht die Bücher sofort
	// (titelListe.svelte.js).
	const buecher = erstelleTitelListe(() => 'mit');
	let speichert = $state(false);

	onMount(async () => {
		if (initialGroup) {
			gewaehlteKlassen = [initialGroup.className];
			// Nur Handgepflegtes vorgewählt (Regel samt Begründung: klassensatzVorauswahl.js).
			gewaehlteKennungen = vorauswahlAusGruppe(initialGroup);
		}

		await buecher.lade();
	});

	// Die Liste kennt nur Titel mit einem Exemplar im Bestand. Ein Titel des Klassensatzes ohne
	// Exemplar zählt trotzdem und wird mitgespeichert; er steht deshalb mit den Angaben aus dem
	// Klassensatz da, sonst nennte der Zähler Bücher, die niemand sieht und entfernen kann.
	const gewaehlteTitel = $derived.by(() => {
		const ausListe = buecher.buecher.filter((/** @type {any} */ b) => gewaehlteKennungen.has(b.id));
		const gezeigt = new Set(ausListe.map((/** @type {any} */ b) => b.id));
		const ausSatz = (initialGroup?.books ?? []).filter(
			(/** @type {any} */ b) => gewaehlteKennungen.has(b.id) && !gezeigt.has(b.id)
		);
		return [...ausListe, ...ausSatz];
	});

	// „Bücher verwalten" ersetzt: aendereKlassensaetze löscht die Zuweisungen aller Zielklassen und
	// schreibt danach die Auswahl hinein (internal/repository/klassensaetze.go). Wer zu 05F1 noch 06A2
	// dazunimmt, löscht deren Satz; die Warnung unten nennt die betroffenen Klassen. „Klassensatz
	// anlegen" ergänzt nur (OrdneTitelKlassenZu) und ersetzt nichts.
	const ueberschriebeneKlassen = $derived(
		gewaehlteKlassen
			.filter((/** @type {string} */ name) => initialGroup && name !== initialGroup.className)
			.map((/** @type {string} */ name) =>
				vorhandeneGruppen.find((/** @type {any} */ g) => g.className === name)
			)
			.filter((/** @type {any} */ g) => g && g.books?.length > 0)
	);

	// Aufzählung im Skript statt im Markup: {#each} bräuchte für Komma und „und" Mustaches mit
	// reinen Zeichenketten, und die lehnt ESLint ab (svelte/no-useless-mustaches).
	const ueberschriebenText = $derived.by(() => {
		const teile = ueberschriebeneKlassen.map(
			(/** @type {any} */ g) =>
				`${g.className} mit ${g.books.length} ${g.books.length === 1 ? 'Buch' : 'Büchern'}`
		);
		if (teile.length === 0) return '';
		const liste =
			teile.length === 1 ? teile[0] : `${teile.slice(0, -1).join(', ')} und ${teile.at(-1)}`;
		return teile.length === 1
			? `${liste} hat bereits einen Klassensatz. Beim Speichern wird er durch die Auswahl hier ersetzt.`
			: `${liste} haben bereits einen Klassensatz. Beim Speichern werden sie durch die Auswahl hier ersetzt.`;
	});

	/**
	 * @param {number} id
	 */
	function schalteTitel(id) {
		if (gewaehlteKennungen.has(id)) {
			gewaehlteKennungen = new Set([...gewaehlteKennungen].filter((bId) => bId !== id));
		} else {
			gewaehlteKennungen = new Set([...gewaehlteKennungen, id]);
		}
	}

	const anfrage = erzeugeDialogAnfrage(() => isOpen);
	async function speichereZuweisungen() {
		if (gewaehlteKlassen.length === 0) return;
		if (!initialGroup && gewaehlteKennungen.size === 0) return;

		speichert = true;
		const lauf = anfrage.beginne();
		const klassen = gewaehlteKlassen.join(', ');
		try {
			const endpoint = initialGroup ? '/api/admin/class-books' : '/api/admin/class-books/add';
			const res = await apiClient.post(endpoint, {
				classNames: gewaehlteKlassen,
				bookIds: Array.from(gewaehlteKennungen),
				oldClassName: initialGroup ? initialGroup.className : undefined
			});

			if (res.ok) {
				lauf.erfolg(`Buchliste von ${klassen} gespeichert`);
				onSaved({
					classes: gewaehlteKlassen,
					count: gewaehlteKennungen.size
				});
				if (lauf.nochOffen()) onClose();
			} else {
				const text = await leseApiFehler(res, 'Zuweisung nicht gespeichert');
				lauf.scheitert(text, 'Nicht gespeichert', speichereZuweisungen);
			}
		} catch {
			const text = 'Netzwerkfehler beim Speichern der Zuweisung';
			lauf.scheitert(text, 'Nicht gespeichert', speichereZuweisungen);
		} finally {
			speichert = false;
		}
	}
</script>

{#if isOpen}
	<!-- Dialog.svelte in Größe „voll" (M3 full-screen dialog) stellt Hintergrund, Fokusfalle,
	     Escape und Hintergrundklick; die zweispaltige Arbeitsfläche samt eigenem
	     Schließen-Knopf ist Inhalt. -->
	<Dialog open={true} onclose={() => onClose()} size="voll" beschriftetDurch="zuweisung-titel">
		<div
			class="h-full p-4 sm:p-6 lg:p-8 flex flex-col lg:flex-row gap-6 lg:gap-8 relative overflow-hidden"
		>
			<!-- Left Content Area -->
			<div class="grow flex flex-col gap-4 sm:gap-6 relative z-10 w-full overflow-hidden">
				<div class="shrink-0">
					<h2 id="zuweisung-titel" class="dialog-titel-vollbild">Klasse & Bücher zuweisen</h2>
					<p class="mt-1 text-sm text-on-surface-variant">
						Wähle Zielklassen und die entsprechenden Schulbücher aus
					</p>
				</div>

				<div class="flex-1 overflow-y-auto pr-4 pb-4">
					<KlassensatzKlassenwahl bind:gewaehlteKlassen {vorhandeneGruppen} />

					{#if ueberschriebeneKlassen.length > 0}
						<!-- Warnung statt Verbot: Meist ist es gewollt (ein Jahrgang bekommt denselben
						     Satz). Es darf nur nicht unbemerkt passieren. -->
						<div
							class="mb-4 flex items-start gap-2.5 rounded-xl bg-warning-container px-4 py-3 text-sm text-on-warning-container"
						>
							<Icon name="warning" class="mt-0.5" />
							<p>{ueberschriebenText}</p>
						</div>
					{/if}

					<KlassensatzTitelRaster
						titelListe={buecher.buecher}
						buecherFehler={!!buecher.ladefehler}
						bind:gewaehlteKennungen
					/>
				</div>
			</div>

			<!-- Right Seitenleiste Area -->
			<aside
				class="w-full lg:w-85 flex-none lg:shrink-0 flex flex-col gap-4 relative z-10 border-t lg:border-t-0 lg:border-l border-outline-variant pt-4 lg:pt-0 lg:pl-8 h-[40dvh] lg:h-auto"
			>
				<KlassensatzZusammenfassung
					{gewaehlteKlassen}
					{gewaehlteKennungen}
					{gewaehlteTitel}
					gruppe={initialGroup}
					{speichert}
					istAenderung={!!initialGroup}
					onToggleBook={schalteTitel}
					onsave={speichereZuweisungen}
					oncancel={onClose}
				/>
			</aside>

			<button
				aria-label="Schließen"
				data-tip="Schließen"
				onclick={onClose}
				class="icon-btn absolute top-4 sm:top-6 right-4 sm:right-6 z-20 text-on-surface-variant"
			>
				<Icon name="close" />
			</button>
		</div>
	</Dialog>
{/if}

<!-- @component SchadenMeldenDialog — Verlust oder Schaden an einem entliehenen Buch melden.

     Ebene „darueber": Der Dialog öffnet aus der Schülerakte heraus, die selbst ein Overlay
     ist; auf der Grundebene läge er unsichtbar dahinter. -->
<script>
	import { tick } from 'svelte';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Radio from '../ui/Radio.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { erzeugeSchadenEingabe } from './schadenEingabe.svelte.js';
	import SchadenFelder from './SchadenFelder.svelte';
	import SchadenMeldenHinweis from './SchadenMeldenHinweis.svelte';

	/** onSubmit liefert den Grund, wenn die Meldung scheiterte.
	 *  @type {{ ausleihe: any, onCancel: () => void, onSubmit: (grund: string, betrag: number, art: string) => Promise<string> | void, isSubmitting?: boolean }} */
	let { ausleihe, onCancel, onSubmit, isSubmitting } = $props();

	// Die Fallgruppe steht im Bescheid an die Eltern (welches Kästchen, ob Rückgabe
	// verlangt wird) — deshalb eine Wahl, kein Rückschluss aus dem Freitext. „gesucht“ ist keine
	// Fallgruppe: Die Ausleihe bleibt, es entsteht keine Forderung, also auch kein Betrag.
	let art = $state('nicht_zurueckgegeben');
	// `ausleihe.ohneForderung` setzt useLeserakte beim Öffnen (oeffneSchaden), damit die
	// Entscheidung an einer Stelle steht.
	const eingabe = erzeugeSchadenEingabe(
		() => ausleihe,
		() => art
	);
	// Der Knopf bleibt bedienbar: Fehlt Grund oder Betrag, nennt der Klick das Feld, wie in
	// BuchFormular (ARCHITEKTUR, „Felder und Eingabe“).
	let verlangt = $state(false);

	const anfrage = erzeugeDialogAnfrage(() => !!ausleihe);
	async function melde() {
		verlangt = true;
		if (eingabe.grundFehlt || eingabe.betragFehlt) {
			await tick();
			document.getElementById(eingabe.grundFehlt ? 'damage-reason' : 'damage-amount')?.focus();
			return;
		}
		const lauf = anfrage.beginne();
		const fehler = await onSubmit(eingabe.grund, eingabe.gemeldeterBetrag, art);
		if (fehler) lauf.scheitert(fehler, 'Nicht gemeldet', melde);
	}
</script>

{#if ausleihe}
	<Dialog open={true} onclose={onCancel} ebene="darueber" beschriftetDurch="schaden-titel">
		<div class="p-6">
			<h3 id="schaden-titel" class="dialog-titel mb-2">Verlust oder Schaden melden</h3>
			<SchadenMeldenHinweis {ausleihe} {art} {eingabe} />

			<div class="space-y-4">
				<Pflichthinweis />
				<fieldset class="space-y-2">
					<legend class="text-title-small text-on-surface">Was ist passiert?</legend>
					<Radio
						bind:group={art}
						value="nicht_zurueckgegeben"
						etikett="Verloren, nicht zurückgegeben"
					/>
					<Radio bind:group={art} value="beschaedigt" etikett="Beschädigt zurückgegeben" />
					<!-- Gesucht wird ein Buch; ein Gerät führt die Geräteverwaltung. Die Vorgabe „Verloren“
					     passt hier nicht und weicht der eigenen Notiz. -->
					{#if !eingabe.geraet}
						<Radio
							bind:group={art}
							value="gesucht"
							etikett="Laut {eingabe.ohneForderung
								? 'Ausleiher'
								: 'Schüler'} zurückgegeben, nicht gefunden"
							onchange={() => eingabe.grund === 'Verloren' && (eingabe.grund = '')}
						/>
					{/if}
				</fieldset>
				<SchadenFelder {eingabe} {verlangt} />
				<div class="flex flex-wrap-reverse gap-3 justify-end pt-4">
					<Button variant="ghost" onclick={onCancel}>Abbrechen</Button>
					<!-- Rot nur, wo die Ausleihe endet; die Suche bucht nichts (M3 Buttons). -->
					<Button
						variant={art === 'gesucht' ? 'primary' : 'danger-solid'}
						onclick={melde}
						disabled={isSubmitting || eingabe.wartet}
					>
						{isSubmitting ? 'Wird gemeldet …' : 'Melden'}
					</Button>
				</div>
			</div>
		</div>
	</Dialog>
{/if}

<!-- @component Buecherstapel — der Reiter „Bücherstapel“ des Medienkatalogs: Bücher nacheinander
     scannen, auch von verschiedenen Titeln, und zusammen umstellen oder löschen. Die Tabelle ist die der
     Titel-Verwaltung, die Leiste mit ihren Dialogen die der Buchakte (buchakte/ExemplarAuswahlLeiste). -->
<script>
	import ExemplarAuswahlLeiste from '../buchakte/ExemplarAuswahlLeiste.svelte';
	import {
		frageGrundFuerExemplare,
		loescheExemplareMitGrund
	} from '../buchakte/exemplareLoeschen.js';
	import { exemplarZahlen } from '../buchakte/exemplarStatus.js';
	import BuchCover from '../ui/BuchCover.svelte';
	import Button from '../ui/Button.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import { tasteInsScanfeld } from '../omnibox/scanOhneFokus.js';
	import { mehrfachauswahl } from '../../actions/mehrfachauswahl.js';
	import { hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
	import { buecherstapel as stapel } from '../../stores/buecherstapel.svelte.js';
	import { leerlaufSperre } from '../../stores/leerlaufSperre.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { anzahlText } from '../../utils/format.js';
	import { erzeugeScanSchutz } from '../../utils/scanErkennung.js';
	import { kuerzelDesBuchs } from '../../utils/signaturen.js';

	const SCANFELD = 'buecherstapel-scan';
	const { auswahl } = stapel;

	let eingabe = $state('');
	/** Der offene Dialog der Leiste. @type {'signatur' | 'standort' | 'eigentum' | null} */
	let dialog = $state(null);
	const markiert = $derived(stapel.buecher.filter((b) => auswahl.enthaelt(b.id)));

	// Exemplare eines Titels bekommen wie in der Buchakte eine Signatur für alle. Gehören sie zu
	// verschiedenen, wechselt das Regal, und jedes Buch behält sein Kürzel.
	const titel = $derived.by(() => {
		const [erstes] = markiert;
		if (!erstes || markiert.some((b) => b.titel_id !== erstes.titel_id)) return null;
		return { signatur: erstes.titel_signatur, author: erstes.autor, title: erstes.titel };
	});
	const kuerzel = $derived(
		titel ? undefined : Object.fromEntries(markiert.map((b) => [b.id, kuerzelDesBuchs(b)]))
	);

	// Wie an der Theke: Nach einem Klick auf ein Kästchen oder einen Knopf geht der nächste Scan trotzdem
	// ins Feld, und in einem offenen Fenster drückt er keinen Knopf. Den Scan am Sperrbildschirm
	// beantwortet die Sperre, auch wenn dahinter ein Fenster offen steht.
	$effect(() => {
		const haeltAn = erzeugeScanSchutz(
			() => !leerlaufSperre.gesperrt && (!!dialog || !!bestaetigungStore.anfrage),
			stapel.scanInsFenster
		);
		/** @param {KeyboardEvent} e */
		const beiTaste = (e) => {
			if (!haeltAn(e)) tasteInsScanfeld(e, () => true, SCANFELD);
		};
		window.addEventListener('keydown', beiTaste, true);
		return () => window.removeEventListener('keydown', beiTaste, true);
	});

	/** @param {string} nummer */
	function nimmAuf(nummer) {
		eingabe = '';
		stapel.scanne(nummer);
	}

	// Ohne Rückfrage, weil sich der Schritt zurücknehmen lässt. Der Knopf verschwindet mit der Liste, und
	// der Fokus fiele auf den Anfang der Seite; als Nächstes wird gescannt.
	function leere() {
		const legeZurueck = stapel.leere();
		snackbars.addToast('Stapel geleert', 'success', { label: 'Rückgängig', onClick: legeZurueck });
		document.getElementById(SCANFELD)?.focus();
	}

	let loescht = $state(false);
	async function loesche() {
		const ids = markiert.map((b) => b.id);
		const grund = await frageGrundFuerExemplare(
			markiert.map((b) => b.barcode),
			exemplarZahlen(markiert).bestellt
		);
		if (!grund) return;
		loescht = true;
		stapel.entferne(await loescheExemplareMitGrund(ids, grund));
		loescht = false;
	}
</script>

<!-- Was man nur liest, steht als Text; wo nichts steht, ein Strich. -->
{#snippet angabe(/** @type {string} */ wert)}
	{#if wert}{wert}{:else}<span class="text-on-surface-variant">–</span>{/if}
{/snippet}

<div class="w-full">
	<!-- Beim Scrollen bleibt das Feld stehen wie das der Theke: Rollte es mit, stünde bei zwanzig Büchern
	     keins mehr im Fenster, und der nächste Scan fiele ins Leere. -->
	<form
		class="sticky top-0 z-30 bg-surface-container-lowest py-4"
		onsubmit={(e) => {
			e.preventDefault();
			nimmAuf(eingabe);
		}}
	>
		<Suchpille
			kamera
			autofokus
			onscan={nimmAuf}
			id={SCANFELD}
			bind:wert={eingabe}
			platzhalter="Bücher nacheinander scannen …"
			etikett="Bücher nacheinander scannen"
		/>
	</form>

	{#if stapel.buecher.length > 0}
		<div class="flex items-center justify-between gap-3 border-b border-outline-variant pb-4">
			<h2 class="text-lg text-on-surface">
				{anzahlText(stapel.buecher.length, 'Buch', 'Bücher')}
			</h2>
			<Button variant="ghost" onclick={leere}>Stapel leeren</Button>
		</div>
		<div class="overflow-x-auto" {@attach mehrfachauswahl}>
			<Tabelle beschriftung="Gescannte Bücher">
				<thead>
					<tr>
						<th class="w-10">
							<Kaestchen
								data-auswahl-alle
								aria-label="Alle Bücher auswählen"
								checked={auswahl.alleGewaehlt(stapel.buecher)}
								indeterminate={auswahl.anzahl > 0 && !auswahl.alleGewaehlt(stapel.buecher)}
								onclick={() => auswahl.alleUmschalten(stapel.buecher)}
							/>
						</th>
						<th class="w-20">Cover</th>
						<th>Titel</th>
						<th>Nummer</th>
						<th>Signatur</th>
						<th>Standort</th>
					</tr>
				</thead>
				<tbody>
					{#each stapel.buecher as buch (buch.id)}
						{const gewaehlt = $derived(auswahl.enthaelt(buch.id))}
						<tr aria-selected={gewaehlt}>
							<td>
								<Kaestchen
									aria-label="Exemplar {aufgedruckteNummer(buch.barcode)} auswählen"
									checked={gewaehlt}
									onchange={() => auswahl.umschalten(buch.id)}
								/>
							</td>
							<!-- Der Titel steht in der Nachbarzelle; das Cover sagt ihn kein zweites Mal an. -->
							<td>
								<BuchCover
									coverUrl={buch.cover_url}
									isbn={buch.isbn}
									titel={buch.titel}
									groesse="liste"
									dekorativ
								/>
							</td>
							<td>
								<div class="text-body-medium-emphasized">{buch.titel}</div>
								<div class="text-on-surface-variant">{buch.autor}</div>
							</td>
							<td class="whitespace-nowrap">{aufgedruckteNummer(buch.barcode)}</td>
							<td>{@render angabe(buch.signatur)}</td>
							<td>{@render angabe(buch.standort)}</td>
						</tr>
					{/each}
				</tbody>
			</Tabelle>
		</div>
	{/if}

	<ExemplarAuswahlLeiste
		bind:offen={dialog}
		markiert={markiert.map((b) => b.id)}
		alleMarkiert={auswahl.alleGewaehlt(stapel.buecher)}
		{titel}
		{kuerzel}
		darfBearbeiten={hatRecht(authStore.currentUser, 'edit_copies')}
		darfLoeschen={hatRecht(authStore.currentUser, 'delete_copies')}
		loeschtAlle={loescht}
		onalle={() => auswahl.alleUmschalten(stapel.buecher)}
		onleeren={auswahl.leeren}
		onloeschen={loesche}
		onGeaendert={stapel.uebernimm}
	/>
</div>

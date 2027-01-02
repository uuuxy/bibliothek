<script>
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung, ordne } from '../ui/TabelleSortierKopf.svelte';
	import Icon from '../ui/Icon.svelte';
	import AusleiheRueckgabe from './AusleiheRueckgabe.svelte';
	import ZeilenBild from '../ui/ZeilenBild.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import GesuchtChip from '../buchakte/GesuchtChip.svelte';
	import { istUeberfaellig } from '../../utils/ueberfaellig.js';
	import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
	import { verlaengereAusleihe, verlaengertAusleihe } from '../../utils/ausleiheVerlaengern.js';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';

	/** @type {{ ausleihen: any[], onReturnClick?: (barcode: string) => void, onDamageClick?: (book: any) => void }} */
	let { ausleihen = [], onReturnClick = undefined, onDamageClick = undefined } = $props();

	// Ohne gewählte Spalte bleibt die Ordnung des Servers, die jüngste Ausleihe zuerst. Eine
	// Dauerleihe hat keine Frist und steht beim Aufsteigen hinten.
	/** @param {any} b */
	const frist = (b) => (b.ist_dauerleihe ? Infinity : Date.parse(b.rueckgabe_frist) || Infinity);
	/** @type {Record<string, (a: any, b: any) => number>} */
	const SPALTE = {
		titel: (a, b) => ORDNUNG.compare(a.titel ?? '', b.titel ?? ''),
		rueckgabe: (a, b) => frist(a) - frist(b)
	};
	let sortierung = $state.raw({ spalte: '', absteigend: false });
	const geordnet = $derived(ordne(ausleihen, sortierung, SPALTE, SPALTE.titel));
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));

	const darfFristAendern = $derived(schuelerRechte(authStore.currentUser).frist);

	/** @param {any} book */
	async function verlaengere(book) {
		const daten = await verlaengereAusleihe(book.ausleihe_id || book.id, book.rueckgabe_frist);
		const frist = daten?.neues_rueckgabe_datum ?? daten?.rueckgabe_frist;
		if (frist) book.rueckgabe_frist = frist;
	}

	// Im schmalen Behälter steht der Titel über Rückgabe und Aktion: Daneben bliebe ihm keine Breite.
	const ZEILE = '@max-md:flex @max-md:flex-wrap @max-md:border-b @max-md:border-outline-variant';
	const ZELLE = '@max-md:content-center @max-md:border-b-0! @max-md:px-0!';
</script>

<!-- Eine Zeile je Buch (M3 Lists: „If the text doesn't fit on one line, it can wrap or be
     truncated"; „Lists can also show more or less content as they scale up and down in
     size"). Ein Schüler hat acht bis achtzehn Bücher: Der Titel bekommt die Breite, die die
     übrigen Spalten nicht brauchen; die Nummer des Exemplars bekommt ihre Spalte erst, wenn
     die Liste breit genug ist. Autor und Nummer stehen beim Zeigen auf dem Titel.
     Ohne eigenen Scrollkasten; gescrollt wird die Akte. -->
<div class="@container">
	<Tabelle beschriftung="Ausleihen">
		<thead>
			<tr class={ZEILE}>
				<TabelleSortierKopf
					{sortierung}
					{onsortiere}
					spalte="titel"
					text="Titel"
					class="w-full {ZELLE}"
				/>
				<th class="hidden @4xl:table-cell">Barcode</th>
				<TabelleSortierKopf
					{sortierung}
					{onsortiere}
					spalte="rueckgabe"
					text="Rückgabe"
					class="grow {ZELLE}"
				/>
				<th class="text-right {ZELLE}">Aktion</th>
			</tr>
		</thead>
		<tbody>
			{#each geordnet as book (book.id || book.barcode_id || Math.random())}
				<!-- Dauerleihe (Kollegium): keine Frist, nie überfällig — wie in der Sperr-Automatik. -->
				{const ueberfaellig = $derived(istUeberfaellig(book))}
				{const ausleiheId = $derived(book.ausleihe_id || book.id)}
				{const nummer = $derived(aufgedruckteNummer(book.barcode_id))}
				<tr class={ZEILE}>
					<!-- max-w-0 mit w-full: Die Zelle nimmt den Rest der Breite, und der Titel kürzt
					     sich, statt die Tabelle zu weiten. -->
					<td class="w-full max-w-0 @max-md:max-w-none {ZELLE}">
						<div class="flex items-center gap-3">
							<!-- Ein Gerät hat kein Cover: Es zeigt das Symbol der Geräteverwaltung. -->
							<ZeilenBild
								titel={book.titel}
								coverUrl={book.cover_url || ''}
								isbn={book.isbn || ''}
								symbol={book.ist_geraet ? 'devices' : ''}
							/>
							<!-- Abgeschnitten statt überlappend: Reicht die Breite nicht einmal für das
							     Kennzeichen, ragt es nicht in die Spalte daneben. -->
							<div
								class="flex min-w-0 items-center gap-3 overflow-hidden @max-md:flex-wrap @max-md:gap-y-1"
							>
								<span
									class="min-w-0 truncate text-body-medium-emphasized @max-md:whitespace-normal"
									data-tip={[book.titel, book.autor, nummer].filter(Boolean).join(' · ')}
								>
									{book.titel}
								</span>
								<!-- Die Sprechblase ist für Vorleseprogramme stumm; die Nummer steht hier nur,
								     solange ihre Spalte fehlt. -->
								<span class="sr-only">
									{#if book.autor}, {book.autor}{/if}<span class="@4xl:hidden">
										, Barcode {nummer}
									</span>
								</span>
								<!-- Lernmittel kommt aus dem Feld (Migration 093), nicht aus dem Titeltext. -->
								{#if book.ist_lernmittel}
									<StatusChip text="Lernmittel" />
								{/if}
								{#if book.gesucht_seit}
									<GesuchtChip seit={book.gesucht_seit} />
								{/if}
							</div>
						</div>
					</td>
					<td class="hidden whitespace-nowrap tabular-nums @4xl:table-cell">{nummer}</td>
					<td class="grow whitespace-nowrap {ZELLE}">
						<AusleiheRueckgabe ausleihe={book} {ueberfaellig} darfAendern={darfFristAendern} />
					</td>
					<!-- Symbole ohne Text: Die Spalte bleibt schmal, die Sprechblase nennt die Aktion,
					     und nach dem Klick sagt die Meldung, was geschehen ist. -->
					<td class="text-right whitespace-nowrap {ZELLE}">
						<div class="flex items-center justify-end gap-1">
							<!-- Eine Dauerleihe hat keine Frist, die sich verlängern ließe. -->
							{#if darfFristAendern && !book.ist_dauerleihe}
								<button
									type="button"
									class="icon-btn text-primary disabled:cursor-default disabled:text-on-surface/38"
									data-einmal
									onclick={() => verlaengere(book)}
									disabled={verlaengertAusleihe.has(ausleiheId)}
									data-tip="Um die Standard-Leihfrist verlängern"
									aria-label="Ausleihe verlängern"
								>
									{#if verlaengertAusleihe.has(ausleiheId)}
										<Ladekreis size="sm" farbe="aktuell" />
									{:else}
										<Icon name="calendar_add_on" />
									{/if}
								</button>
							{/if}
							<!-- Auch am Gerät: Es wird ausgesondert, die Ausleihe endet (SchadenMeldenDialog). -->
							{#if onDamageClick}
								<button
									type="button"
									class="icon-btn text-error"
									onclick={() => onDamageClick(book)}
									data-tip="Verlust oder Schaden melden"
									aria-label="Verlust oder Schaden melden"
								>
									<Icon name="warning" />
								</button>
							{/if}
							{#if onReturnClick}
								<button
									type="button"
									class="icon-btn text-success"
									onclick={() => onReturnClick(book.barcode_id)}
									data-tip={book.ist_geraet ? 'Gerät zurückgeben' : 'Buch zurückgeben'}
									aria-label={book.ist_geraet ? 'Gerät zurückgeben' : 'Buch zurückgeben'}
								>
									<Icon name="undo" />
								</button>
							{/if}
						</div>
					</td>
				</tr>
			{/each}
		</tbody>
	</Tabelle>
</div>

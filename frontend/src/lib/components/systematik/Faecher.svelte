<!-- @component Faecher — der Reiter „Fächer“ unter „Systematik & Schlagworte“: die Auswahl, aus der
     das Buchformular das Fach eines Titels nimmt; Inventur und Statistik filtern danach. Im Code
     heißen sie Sachgruppen (/api/systematics). -->
<script>
	import { onMount } from 'svelte';
	// apiPost, apiPut und apiDelete werfen im Fehlerfall und haben die Meldung des Servers dann schon
	// gezeigt. Ein zweiter Toast im catch verdeckte den Grund („Dieses Fach gibt es schon").
	import { apiDelete, apiGet, apiPost, apiPut } from '../../apiFetch.js';
	import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { anzahlText } from '../../utils/format.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import Button from '../ui/Button.svelte';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Feld from '../ui/Feld.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Tabelle from '../ui/Tabelle.svelte';

	/** @typedef {{ id: string, bezeichnung: string }} Fach */

	let faecher = $state.raw(/** @type {Fach[]} */ ([]));
	let laedt = $state(true);
	let ladefehler = $state('');
	// Anlegen mit leerem Fach, Umbenennen mit dem der Zeile; null = zu.
	let auftrag = $state.raw(/** @type {Fach | null} */ (null));
	let name = $derived(auftrag?.bezeichnung ?? '');
	let sendet = $state(false);
	let verlangt = $state(false);
	// Das Fach, dessen Löschen läuft; ein zweiter Auftrag vor der Antwort ginge ins Leere.
	let loescht = $state(/** @type {string | null} */ (null));

	const neu = $derived(auftrag?.id === '');
	const fehlt = $derived(verlangt && !name.trim());

	// Der Grund eines gescheiterten Abrufs steht nur an der Stelle der leeren Liste.
	async function lade() {
		ladefehler = '';
		try {
			faecher = (await apiGet('/api/systematics')) || [];
		} catch (e) {
			ladefehler = fehlertext(e);
		} finally {
			laedt = false;
		}
	}
	onMount(lade);

	async function speichere() {
		if (!auftrag) return;
		sendet = true;
		try {
			const daten = { bezeichnung: name.trim() };
			if (neu) {
				await apiPost('/api/systematics', daten);
				snackbars.addToast('Fach angelegt', 'success');
			} else {
				// Der Name zieht an den Büchern mit (buecher_titel.subject).
				const mit = (await apiPut(`/api/systematics/${auftrag.id}`, daten))?.titel_mitgezogen ?? 0;
				const auch = mit > 0 ? `, auch an ${anzahlText(mit, 'Buch', 'Büchern')}` : '';
				snackbars.addToast(`Fach umbenannt${auch}`, 'success');
			}
			auftrag = null;
			await lade();
		} catch {
			/* Meldung kam bereits; der Dialog bleibt offen. */
		} finally {
			sendet = false;
		}
	}

	/** @param {Fach} fach */
	async function loesche(fach) {
		if (loescht || !(await loeschenBestaetigen(`Fach „${fach.bezeichnung}“ löschen?`))) return;
		loescht = fach.id;
		try {
			await apiDelete(`/api/systematics/${fach.id}`);
			await lade();
			snackbars.addToast('Fach gelöscht', 'success');
		} catch {
			/* Meldung kam bereits, etwa „hängt noch an Büchern“. */
		} finally {
			loescht = null;
		}
	}
</script>

<div class="space-y-4 pt-2">
	{#if laedt}
		<div class="flex justify-center py-16"><Ladekreis size="lg" verzoegert /></div>
	{:else if ladefehler && faecher.length === 0}
		<LadeFehler titel="Fächer nicht geladen" text={ladefehler} onerneut={lade} />
	{:else}
		<div class="flex flex-wrap items-center gap-2 sm:gap-3">
			<h2 class="shrink-0 text-lg text-on-surface">
				{anzahlText(faecher.length, 'Fach', 'Fächer')}
			</h2>
			<Button onclick={() => (auftrag = { id: '', bezeichnung: '' })}>
				<Icon name="add" />
				Fach anlegen
			</Button>
		</div>

		{#if faecher.length === 0}
			<SuchZustand symbol="book" titel="Noch kein Fach angelegt" />
		{:else}
			<div class="max-w-maske overflow-x-auto">
				<Tabelle beschriftung="Fächer">
					<thead>
						<tr>
							<th>Fach</th>
							<th class="text-right">Aktion</th>
						</tr>
					</thead>
					<tbody>
						{#each faecher as fach (fach.id)}
							<tr>
								<td>{fach.bezeichnung}</td>
								<!-- Symbolknöpfe mit Sprechblase wie in den Zeilen von Gmail und Drive; 16 px
								     Abstand, damit sich die Trefferflächen nicht berühren. -->
								<td class="text-right whitespace-nowrap">
									<div class="inline-flex items-center gap-4">
										<Button
											variant="symbol"
											size="sm"
											onclick={() => (auftrag = fach)}
											data-tip="Umbenennen"
											aria-label="„{fach.bezeichnung}“ umbenennen"
										>
											<Icon name="edit" />
										</Button>
										<Button
											variant="symbol"
											size="sm"
											loeschen
											onclick={() => loesche(fach)}
											disabled={loescht !== null}
											data-tip="Löschen"
											aria-label="„{fach.bezeichnung}“ löschen"
										>
											{#if loescht === fach.id}
												<Ladekreis size="sm" farbe="aktuell" />
											{:else}
												<Icon name="delete" />
											{/if}
										</Button>
									</div>
								</td>
							</tr>
						{/each}
					</tbody>
				</Tabelle>
			</div>
		{/if}
	{/if}
</div>

<EingabeDialog
	open={auftrag !== null}
	titel={neu ? 'Fach anlegen' : `„${auftrag?.bezeichnung ?? ''}“ umbenennen`}
	aktion={neu ? 'Anlegen' : 'Umbenennen'}
	gueltig={!!name.trim()}
	gesperrt={sendet || (!neu && name.trim() === auftrag?.bezeichnung)}
	bind:verlangt
	onclose={() => (auftrag = null)}
	onbestaetigen={speichere}
>
	<Pflichthinweis />
	<Feld
		id="fach-name"
		etikett="Name"
		aria-required="true"
		bind:value={name}
		ungueltig={fehlt}
		hint={fehlt ? 'Bitte einen Namen eintragen' : ''}
	/>
</EingabeDialog>

<script>
	// Theken-Auskunft, der eine zweckgebundene Leseweg ins Prüfprotokoll: Ein Buch liegt auf
	// der Theke, sein Exemplar ist längst gelöscht; wem gehörte es? Der Server sucht den
	// Barcode in Bestand und Audit-Snapshots und protokolliert jeden Abruf selbst, deshalb
	// steht der Hinweis dazu sichtbar über dem Feld, nicht im Kleingedruckten. Recht:
	// audit_details, ab Werk nur Admin.
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { normalisiereScan } from '../../utils/scanEinordnen.js';
	import { gescannteNummer } from '../../utils/altsoftwareEtikett.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import Tabelle from '../ui/Tabelle.svelte';
	import Feld from '../ui/Feld.svelte';
	import Button from '../ui/Button.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import Icon from '../ui/Icon.svelte';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { formatZeitpunkt } from '../../utils/format.js';

	let barcode = $state('');
	/** @type {{ barcode: string, exemplare: any[], ereignisse: any[] } | null} */
	let auskunft = $state.raw(null);
	/** @type {string|null} */
	let fehler = $state(null);
	let laedt = $state(false);

	const statusChip = {
		im_bestand: { ton: 'erfolg', text: 'Im Bestand' },
		// Wie in der Buchakte (exemplarStatus.js): Bestellt ist kein Fehler.
		bestellt: { ton: 'neutral', text: 'Bestellt' },
		ausgesondert: { ton: 'warten', text: 'Ausgesondert' },
		geloescht: { ton: 'fehler', text: 'Gelöscht, nur noch im Protokoll' }
	};
	const aktionsText = { CHECKOUT: 'Ausleihe', RETURN: 'Rückgabe' };

	// Gezeigt wird die Antwort auf die letzte Nummer: Der nächste Scan wartet nicht auf die vorige.
	let suchlauf = 0;
	/** @param {SubmitEvent} [event] */
	async function nachschlagen(event) {
		event?.preventDefault();
		const wert = normalisiereScan(barcode);
		if (!wert) return;
		const lauf = ++suchlauf;
		laedt = true;
		fehler = null;
		auskunft = null;
		try {
			const res = await apiFetch(`/api/audit/tresen-auskunft?barcode=${encodeURIComponent(wert)}`);
			if (!res.ok) throw new Error(await leseApiFehler(res, 'Auskunft fehlgeschlagen'));
			const antwort = await res.json();
			if (lauf === suchlauf) auskunft = antwort;
		} catch (err) {
			if (lauf === suchlauf) fehler = fehlertext(err);
		} finally {
			if (lauf === suchlauf) laedt = false;
		}
	}
</script>

<div class="w-full max-w-3xl space-y-6 animate-fade-in no-print">
	<div class="space-y-1">
		<h2 class="text-title-medium text-on-surface">Wem gehörte dieses Buch?</h2>
		<p class="text-sm text-on-surface-variant">
			Nennt zu einem Buch-Barcode die Ausleihen, auch bei gelöschten Exemplaren; jeder Abruf steht
			im Verwaltungsprotokoll
		</p>
	</div>

	<!-- Werkzeugleisten-Form (Feld ohne label → aria-label Pflicht, siehe Feld.svelte). -->
	<form
		onsubmit={nachschlagen}
		data-nimmt-scan
		{@attach scanSchutz(() => nachschlagen())}
		class="flex items-center gap-3"
	>
		<Feld
			bind:value={barcode}
			feld="w-72"
			aria-label="Buch-Barcode"
			maxlength={64}
			autocomplete="off"
			placeholder="Etikett scannen oder eintippen"
		>
			{#snippet vorlaufend()}<Icon name="barcode_scanner" />{/snippet}
		</Feld>
		<Button type="submit" disabled={laedt || !barcode.trim()}>
			<Icon name="search" />
			Nachschlagen
		</Button>
	</form>

	{#if fehler}
		<div
			role="alert"
			class="rounded-xl bg-error-container p-4 text-sm font-medium text-on-error-container"
		>
			{fehler}
		</div>
	{:else if auskunft}
		{#if auskunft.exemplare.length === 0}
			<div
				class="rounded-xl border border-dashed border-outline-variant p-8 text-center text-sm text-on-surface-variant"
			>
				Zum Barcode <span class="font-mono text-body-medium-emphasized">
					{gescannteNummer(auskunft.barcode)}
				</span> gibt es weder ein Exemplar noch eine Spur im Protokoll. Er war nie vergeben oder liegt
				vor der Aufbewahrungsfrist.
			</div>
		{:else}
			<div class="space-y-2">
				{#each auskunft.exemplare as exemplar, i (i)}
					<div class="flex items-center gap-3">
						<StatusChip
							ton={statusChip[exemplar.status]?.ton ?? 'neutral'}
							text={statusChip[exemplar.status]?.text ?? exemplar.status}
						/>
						<span class="text-sm font-medium text-on-surface">
							{exemplar.titel || 'Titel nicht mehr bekannt'}
						</span>
					</div>
				{/each}
			</div>

			{#if auskunft.ereignisse.length === 0}
				<p class="text-sm text-on-surface-variant">
					Keine Ausleihvorgänge im Protokoll: vergeben, aber nie verliehen, oder die Einträge liegen
					außerhalb der Aufbewahrungsfrist
				</p>
			{:else}
				<div class="overflow-x-auto">
					<Tabelle beschriftung="Ausleihvorgänge zum Exemplar">
						<thead>
							<tr>
								<th>Zeitpunkt</th>
								<th>Vorgang</th>
								<th>Entleiher</th>
								<th>Klasse</th>
								<th>Bearbeiter</th>
							</tr>
						</thead>
						<tbody>
							{#each auskunft.ereignisse as e, i (i)}
								<tr>
									<td>
										{formatZeitpunkt(e.zeitpunkt)}
									</td>
									<td class="font-medium">{aktionsText[e.aktion] ?? e.aktion}</td>
									{#if e.personenbezug_getilgt}
										<!-- Getilgt ≠ Datenfehler: Die leere Zelle bekommt eine Erklärung. -->
										<td class="italic" colspan="2">
											Personenbezug getilgt nach DSGVO-Frist oder Löschung
										</td>
									{:else}
										<td class="font-medium">{e.entleiher}</td>
										<td>{e.klasse}</td>
									{/if}
									<td>{e.bearbeiter || 'System'}</td>
								</tr>
							{/each}
						</tbody>
					</Tabelle>
				</div>
			{/if}
		{/if}
	{/if}
</div>

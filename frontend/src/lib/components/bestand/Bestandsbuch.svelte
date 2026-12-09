<!-- @component Bestandsbuch — Zugangs- und Abgangsbuch, ein Bauteil.

     Beide Bücher sind derselbe Nachweis in zwei Richtungen: Zeitraum wählen, Liste je Topf,
     Blatt zum Abheften. Zwei Bauteile wären zwei Orte für dieselben Entscheidungen.

     Abschnitte und Überschriften kommen fertig vom Server, damit Blatt und Bildschirm
     denselben Topf mit demselben Wort nennen. Der Zeitraum ebenso: Das erste Laden fragt ohne
     Datum, der Server antwortet mit seiner Vorgabe (Zugangsbuch: das vorige Schulhalbjahr,
     Abgangsbuch: das laufende; Stichtage 15.3./15.9.), und die Felder zeigen danach, was er
     gelesen hat. -->
<script>
	import { onMount } from 'svelte';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import FilterChips from '../ui/FilterChips.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import BestandsbuchAbschnitt from './BestandsbuchAbschnitt.svelte';
	import { formatZahl } from '../../utils/format.js';
	import Icon from '../ui/Icon.svelte';

	/**
	 * @type {{
	 *   pfad: string,
	 *   buchname: string,
	 *   wortSingular: string,
	 *   spalten: {kopf: string, feld: string, klasse?: string}[],
	 *   darfLogs?: boolean
	 * }}
	 */
	let { pfad, buchname, wortSingular, spalten, darfLogs = false } = $props();

	let von = $state('');
	let bis = $state('');
	let buch = $state(/** @type {any} */ (null));
	let laeuft = $state(true);
	let fehler = $state('');

	/** @typedef {{ topf: string, titel: string, exemplare: number, zeilen: any[] }} Topf */
	const abschnitte = $derived(/** @type {Topf[]} */ (buch?.abschnitte ?? []));

	// Die Töpfe stehen als Felder mit ihrer Zahl unter dem Zeitraum. Ein leerer Topf belegt
	// unten keinen Abschnitt: Dass nichts kam oder ging, sagt die Null im Feld. Ein Klick zeigt
	// einen Topf allein, und der Ausdruck folgt dieser Wahl. Das Feld trägt den Namen des Topfs
	// wie Überschrift und Blatt, auch wo er länger ist als die 20 Zeichen, die M3 für Chips nennt.
	let nurTopf = $state(/** @type {string | null} */ (null));
	const felder = $derived(
		abschnitte.map((a) => ({ wert: a.topf, text: `${a.titel} · ${formatZahl(a.exemplare)}` }))
	);
	// „Ohne Zuordnung" fehlt in einem Zeitraum ohne solche Zeilen; die Wahl darauf gilt dann nicht.
	const wahl = $derived(abschnitte.some((a) => a.topf === nurTopf) ? nurTopf : null);
	const gezeigt = $derived(
		abschnitte.filter((a) => (wahl === null ? a.zeilen.length > 0 : a.topf === wahl))
	);
	// Eine Liste mit Zeilen bleibt im Dokument und wird nur ausgeblendet: Zurückgeschaltet steht
	// sie da, wie sie verlassen wurde, mit den Zeilen, die „Mehr laden" dazugeholt hat.
	const gebaut = $derived(abschnitte.filter((a) => a.zeilen.length > 0 || a.topf === wahl));

	// Der Ausdruck nimmt den geladenen Zeitraum, nicht den in den Eingabefeldern: Wer ein Datum
	// ändert und ohne „Anzeigen" druckt, heftete sonst ein Blatt ab, dessen Zeitraum nie auf dem
	// Bildschirm stand. Vor der ersten Antwort bleibt die Adresse ohne Zeitraum; der Server
	// nimmt dann seine Vorgabe. Ein gewählter Topf geht mit, der leere Wert heißt „ohne Zuordnung“.
	const druckAdresse = $derived.by(() => {
		const abfrage = /** @type {Record<string, string>} */ ({});
		if (buch) {
			abfrage.von = String(buch.von).slice(0, 10);
			abfrage.bis = String(buch.bis).slice(0, 10);
		}
		if (wahl !== null) abfrage.topf = wahl;
		const text = new URLSearchParams(abfrage).toString();
		return `/api/bestand/${pfad}/pdf${text ? `?${text}` : ''}`;
	});

	// Was jemand in den Zeitraum tippt oder im Kalender wählt, während das Buch lädt, bleibt
	// stehen: Die Antwort füllt nur die Felder, die seit der Anfrage niemand angefasst hat.
	const angefasst = { von: false, bis: false };

	async function laden() {
		laeuft = true;
		fehler = '';
		const gesendet = { von, bis };
		angefasst.von = angefasst.bis = false;
		try {
			const adresse =
				von && bis
					? `/api/bestand/${pfad}?von=${encodeURIComponent(von)}&bis=${encodeURIComponent(bis)}`
					: `/api/bestand/${pfad}`;
			const res = await apiFetch(adresse);
			if (!res.ok) {
				fehler = await leseApiFehler(res, `Das ${buchname} konnte nicht geladen werden`);
				return;
			}
			buch = await res.json();
			if (!angefasst.von && von === gesendet.von) von = String(buch.von).slice(0, 10);
			if (!angefasst.bis && bis === gesendet.bis) bis = String(buch.bis).slice(0, 10);
		} catch (e) {
			fehler = `Das ${buchname} konnte nicht geladen werden`;
			console.error(`${buchname}:`, e);
		} finally {
			laeuft = false;
		}
	}

	onMount(laden);
</script>

{#snippet nichts()}
	<SuchZustand symbol="book" titel="Kein {wortSingular} in diesem Zeitraum" />
{/snippet}

<div class="py-6 space-y-6">
	<div class="space-y-4">
		<div class="flex flex-wrap items-start gap-4">
			<Datumsfeld
				bind:value={von}
				etikett="Von"
				class="w-44"
				oninput={() => (angefasst.von = true)}
			/>
			<Datumsfeld
				bind:value={bis}
				etikett="Bis"
				class="w-44"
				oninput={() => (angefasst.bis = true)}
			/>
			<Button variant="secondary" onclick={laden} disabled={laeuft} class="mt-6.5">Anzeigen</Button>
			<!-- Ein Link, kein Knopf: Er führt zum Blatt und lässt sich in einem neuen Reiter öffnen. -->
			<Button href={druckAdresse} class="mt-6.5 ml-auto">
				<Icon name="print" />
				Ausdrucken
			</Button>
		</div>
		{#if !laeuft && !fehler && abschnitte.length > 0}
			<FilterChips
				etikett="Nach Mittelherkunft filtern"
				optionen={felder}
				wert={wahl}
				onwahl={(topf) => (nurTopf = topf)}
			/>
		{/if}
	</div>

	{#if laeuft}
		<Ladekreis etikett="{buchname} lädt" />
	{:else if fehler}
		<LadeFehler titel="{buchname} nicht geladen" text={fehler} onerneut={laden} />
	{:else if buch}
		{#each gebaut as abschnitt (abschnitt.topf)}
			<section hidden={!gezeigt.includes(abschnitt)}>
				<BestandsbuchAbschnitt {abschnitt} {spalten} {buchname} {nichts} />
			</section>
		{/each}
		{#if gezeigt.length === 0}
			{@render nichts()}
		{/if}

		<!-- Was nicht auf der Liste steht, gehört darunter, sonst behauptet der Nachweis eine
		     Vollständigkeit, die er nicht hat. Das Feld des jeweils anderen Buchs fehlt in der
		     Antwort, und `undefined > 0` ist falsch: Der Hinweis bleibt dann weg. -->
		{#if buch.ohne_zeitpunkt > 0}
			<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
				{#if buch.ohne_zeitpunkt !== 1}
					{formatZahl(buch.ohne_zeitpunkt)} weitere Exemplare sind ausgesondert, ohne dass ein Abgangsdatum
					bekannt ist. Sie wurden vor der Einführung des Abgangsbuchs ausgebucht und lassen sich keinem
					Zeitraum zuordnen.
				{:else}
					1 weiteres Exemplar ist ausgesondert, ohne dass ein Abgangsdatum bekannt ist. Es wurde vor
					der Einführung des Abgangsbuchs ausgebucht und lässt sich keinem Zeitraum zuordnen.
				{/if}
			</p>
		{/if}
		{#if buch.aus_katalog_geloescht > 0}
			<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
				{#if buch.aus_katalog_geloescht !== 1}
					{formatZahl(buch.aus_katalog_geloescht)} Exemplare wurden in diesem Zeitraum aus dem Katalog
					gelöscht, statt ausgesondert zu werden, mit ihrem Titel oder als endgültig entfernter Verlust.
					Titel, Signatur und Abgangsgrund sind mit ihnen gelöscht worden; sie stehen deshalb in keiner
					Liste oben. Ihre Nummern sind in den System-Logs nachschlagbar.
				{:else}
					1 Exemplar wurde in diesem Zeitraum aus dem Katalog gelöscht, statt ausgesondert zu
					werden, mit seinem Titel oder als endgültig entfernter Verlust. Titel, Signatur und
					Abgangsgrund sind mit ihm gelöscht worden; es steht deshalb in keiner Liste oben. Seine
					Nummer ist in den System-Logs nachschlagbar.
				{/if}
				{darfLogs ? '' : ' Das Nachschlagen dort braucht das Recht „System-Logs einsehen“.'}
			</p>
		{/if}
		<!-- Der Satz erklärt die Liste „ohne Zuordnung"; ist sie nicht zu sehen, erklärt er nichts. -->
		{#if gezeigt.some((a) => a.topf === '' && a.zeilen.length > 0)}
			<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
				Zu den Exemplaren unter „ohne Zuordnung“ ist keine Bestellung hinterlegt: Altbestand,
				Handanlage oder Bestandskorrektur. Aus welchen Mitteln sie bezahlt wurden, ist deshalb nicht
				belegt, und ihr Zugangsdatum ist der Tag, an dem sie im Programm angelegt wurden.
			</p>
		{/if}
	{/if}
</div>

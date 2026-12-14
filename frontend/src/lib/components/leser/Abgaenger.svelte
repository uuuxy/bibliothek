<script module>
	import * as dienst from './abgaengerDienst.js';
	import { erzeugeSammelversand } from '../../stores/sammelversand.svelte.js';

	// Einmal je Modul, nicht je Seite: Nach einem Wechsel der Seite zeigt der Knopf weiter, dass
	// der Versand läuft, und ein zweiter Start wartet.
	const versand = erzeugeSammelversand(dienst.sendeKontoauszuege, () => 'Kontoauszüge versendet');
</script>

<script>
	import { onMount } from 'svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { appState, melde } from '../../../inventur/lib/store.svelte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
	import KlassenVersandDialog from '../ui/KlassenVersandDialog.svelte';
	import AbgaengerTabelle from './AbgaengerTabelle.svelte';
	import AbgaengerKopfzeile from './AbgaengerKopfzeile.svelte';
	import { abonniereNeuladen } from '../../liveEvents.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import { passtZurSuche } from '../../utils/suchnorm.js';

	/** Öffnet das Profil des Abgängers in der Schülerdatei (zentraler Request im uiStore). */
	function oeffneLeserakte(student) {
		uiStore.oeffneAkte(student.id);
	}

	/** @type {any[]} */
	let alleAbgaenger = $state([]);
	let laedt = $state(true);
	// Saisonfenster vom Server: Von Mai bis Juli zeigt die Liste die Abschlussklassen;
	// außerhalb ist sie leer, und die Tabelle erklärt warum, statt „alle entlastet" zu melden.
	let fenster = $state({ offen: true, von: '', bis: '' });
	let ladefehler = $state(/** @type {string | null} */ (null));

	// Suchwort und Klasse (leer = alle) gelten zusammen, für die Liste und den Ausdruck: Was auf dem
	// Bildschirm steht, steht auf dem Papier. In appState, weil die Leserakte die Seite abbaut.
	const filter = $derived(appState.abgaengerFilter);
	let classes = $derived(
		[...new Set(alleAbgaenger.map((/** @type {any} */ s) => s.klasse))].sort((a, b) =>
			String(a).localeCompare(String(b), 'de', { numeric: true })
		)
	);
	let gefilterteAbgaenger = $derived(
		(filter.klasse
			? alleAbgaenger.filter((/** @type {any} */ s) => s.klasse === filter.klasse)
			: alleAbgaenger
		)
			// Dieselbe Regel wie an der Theke: Akzente, Bindestriche und die Reihenfolge zählen nicht.
			.filter((/** @type {any} */ s) =>
				passtZurSuche(filter.suche, s.vorname, s.nachname, s.klasse, s.barcode_id)
			)
			.slice()
			// Dringlichkeit zuerst: überfällige oben, dann nach Anzahl offener Bücher, dann Klasse/Name.
			.sort(
				(/** @type {any} */ a, /** @type {any} */ b) =>
					b.ueberfaellig - a.ueberfaellig ||
					b.offene_buecher - a.offene_buecher ||
					String(a.klasse).localeCompare(String(b.klasse), 'de', { numeric: true }) ||
					String(a.nachname).localeCompare(String(b.nachname), 'de', { numeric: true })
			)
	);

	// Kontoauszug-Druck. Das PDF heißt intern noch /abgaenger/pdf, ist aber seit
	// Langem der Kontoauszug mit Freigabezeile — eine Seite je Abgänger.
	let drucktKontoauszuege = $state(false);

	async function druckeKontoauszuege() {
		drucktKontoauszuege = true;
		try {
			if (!(await dienst.zeigeKontoauszuege(filter.klasse, filter.suche, gefilterteAbgaenger))) {
				melde(PDF_BLOCKIERT, 'warning');
			}
		} catch (err) {
			melde(`Kontoauszüge konnten nicht erstellt werden: ${fehlertext(err)}`, 'error');
		} finally {
			drucktKontoauszuege = false;
		}
	}

	// Versand an die Klassenleitungen: je Klasse eine Mail, darin ein Kontoauszug je
	// Abgänger. Der Dialog davor ist derselbe wie beim Mahnlauf — er entscheidet, WELCHE
	// Klassen laufen und ob die Auszüge ausnahmsweise an eine einzelne Adresse gehen.
	let versandOffen = $state(false);

	// Der Dialog erwartet die Form des Mahnwesens ({ klasse, schueler, lehrer_email }),
	// damit er für beide Aufrufer derselbe bleibt. Die Abgängerliste ist flach, also
	// wird sie hier auf Klassen verdichtet.
	let klassenFuerVersand = $derived(
		classes.map((k) => {
			const schueler = alleAbgaenger.filter((/** @type {any} */ s) => s.klasse === k);
			return {
				klasse: String(k),
				schueler,
				lehrer_email: schueler[0]?.lehrer_email ?? ''
			};
		})
	);

	// Es gilt die jüngste Anfrage: Sonst stünde jemand mit erledigter Rückgabe wieder in der Liste.
	let ladeNr = 0;
	let geladen = false;

	async function ladeListe() {
		const nr = ++ladeNr;
		try {
			const antwort = await dienst.ladeAbgaenger();
			if (nr === ladeNr) {
				alleAbgaenger = antwort.abgaenger;
				fenster = antwort.fenster;
				ladefehler = null;
				geladen = true;
			}
			return true;
		} catch (err) {
			const ohneRecht = /** @type {any} */ (err)?.status === 403;
			if (nr === ladeNr) {
				// Ein fehlendes Recht ist kein gestörtes Auffrischen: Die Liste von vorhin nennt Namen.
				if (ohneRecht) {
					alleAbgaenger = [];
					geladen = false;
				}
				// Scheitert nur das Auffrischen, bleibt die Liste stehen: An ihr wird gerade gearbeitet.
				if (geladen) melde(`Die Liste wurde nicht aktualisiert: ${fehlertext(err)}`, 'error');
				else
					ladefehler = `Die Abgängerliste konnte nicht geladen werden: ${fehlertext(err)}. Ohne sie ist nicht zu sehen, wer noch Bücher hat.`;
			}
			return ohneRecht;
		} finally {
			if (nr === ladeNr) laedt = false;
		}
	}

	function erneutLaden() {
		laedt = true;
		ladeListe();
	}

	onMount(() => {
		ladeListe();

		// Live-Abgleich über die gemeinsame Leitung (liveEvents.js): Wird an einem anderen Arbeitsplatz
		// ein Buch zurückgegeben, muss der Abgänger hier von selbst aus der Liste fallen. Auch jede
		// andere Meldung ändert, was er noch hat oder was davon überfällig ist.
		return abonniereNeuladen('action', ladeListe);
	});
</script>

<Seitenrahmen>
	<AbgaengerKopfzeile
		bind:suche={appState.abgaengerFilter.suche}
		bind:klasse={appState.abgaengerFilter.klasse}
		klassen={classes}
		gesamt={alleAbgaenger.length}
		gefiltert={gefilterteAbgaenger.length}
		{laedt}
		druckLaeuft={drucktKontoauszuege}
		mailLaeuft={versand.laeuft}
		onDrucken={druckeKontoauszuege}
		onMailen={() => (versandOffen = true)}
	/>

	{#if laedt}
		<div class="py-12 flex justify-center items-center">
			<Ladekreis etikett="Abgänger laden" size="lg" />
		</div>
	{:else}
		<div class="w-full">
			<AbgaengerTabelle
				{ladefehler}
				onErneut={erneutLaden}
				zeilen={gefilterteAbgaenger}
				leer={alleAbgaenger.length === 0}
				{fenster}
				onProfil={oeffneLeserakte}
			/>
		</div>
	{/if}
</Seitenrahmen>

<!-- Auf oberster Ebene: Der Dialog ist ein Overlay und gehört nicht in die Werkzeugleiste. -->
<KlassenVersandDialog
	open={versandOffen}
	titel="Kontoauszüge versenden"
	beschreibung="Wähle die Klassen aus, deren Abgänger-Kontoauszüge an die Klassenleitung gehen sollen"
	aktion="senden"
	hinweis="Leer lassen = jede Klasse an ihre eigene Klassenleitung. Der Namensteil genügt, die Schul-Domäne wird ergänzt."
	klassen={klassenFuerVersand}
	vorwahl={filter.klasse}
	onclose={() => (versandOffen = false)}
	onconfirm={(auswahl) => {
		versandOffen = false;
		versand.sende(auswahl);
	}}
/>

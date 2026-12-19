<!-- @component LeserakteFelder — die Eingabefelder der Leserakte, eine Maske für jeden.

     Für jeden steht dasselbe an derselben Stelle. Abgeschaltet statt versteckt ist nur, was
     wirklich nicht gehen darf:

       - LUSD-ID: Die Datenbank verbietet sie einem Kollegen
         (chk_leser_lusd_anonymisierung_nur_schueler). Durch die LUSD kommen nur Schüler.
       - Klasse und Abgangsjahr: Einer Lehrkraft oder LiV ist keine Klasse zugeordnet. Das
         Abgangsjahr hängt an der Klasse, der Server leitet es aus ihr ab
         (repository.AbgaengerJahr), also gehören beide zusammen.
       - Die Art über die Schüler-Grenze: Ein Schüler bleibt Schüler.

     Die Art steht zuerst: An ihr hängt, welche Felder überhaupt leben. Die LUSD-ID steht bei den
     Schuldaten, nicht bei den persönlichen Daten: Sie ist keine Angabe über die Person,
     sondern die Kennung der Schulverwaltung. Die Ausweisnummer steht als Letztes im
     Abschnitt, denn bei einem Kollegen ist sie das einzige bediente Feld. Beim Anlegen (`neu`,
     LeserBearbeiten ohne Leser) ist jede Art wählbar; LUSD-ID und Abgangsjahr folgen danach,
     die Ausweisnummer vergibt der Server, wenn sie leer bleibt. -->
<script>
	import Feld from '../ui/Feld.svelte';
	import Datumsfeld from '../ui/Datumsfeld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Select from '../ui/Select.svelte';
	import Abschnitt from '../ui/Abschnitt.svelte';
	import LeserArtWahl from './LeserArtWahl.svelte';
	import LeserKontaktFelder from './LeserKontaktFelder.svelte';
	import { istKollegium, LESER_ARTEN } from './leserArt.js';
	import { klassenLadefehler, klassenPlatzhalter } from './klassenVorschlaege.svelte.js';

	/**
	 * `eingaben` ist der $state-Proxy aus useLeserakteFormular; gebunden werden seine Eigenschaften,
	 * deshalb kein $bindable (das verlangte beim Aufrufer ein `bind:` an einem `const`).
	 * `fehler`: der Satz je Feld unter dem Schlüssel der Anfrage; er ersetzt den Hilfetext
	 * (M3 Text fields: „replace supporting text with error text“).
	 * @type {{ eingaben: any, klassen?: string[], klassenFehler?: string, lusdVerknuepft?: boolean, kontoVorhanden?: boolean, neu?: boolean, fehler?: Record<string, string> }}
	 */
	let {
		eingaben,
		klassen = [],
		klassenFehler = '',
		lusdVerknuepft = false,
		kontoVorhanden = false,
		neu = false,
		fehler = {}
	} = $props();

	// Auswählen statt tippen: Ein Tippfehler legte sonst eine Klasse an, die es an der Schule
	// nicht gibt. Die eigene Klasse steht immer mit in der Liste, auch wenn sie dort fehlt
	// (etwa bei einem Leser im Papierkorb).
	const klassenOptionen = $derived(
		[...new Set([...klassen, eingaben.klasse].filter(Boolean))].map((k) => ({
			value: k,
			label: k
		}))
	);

	const kollege = $derived(istKollegium({ art: eingaben.art }));
	// Ein Kollege hat ein Abgangsjahr nur als Ehemaliger, geändert im Kopf der Akte (AbgangsjahrFeld).
	const jahrHint = $derived(eingaben.abgaenger_jahr ? 'In der Akte änderbar' : 'Gehört zur Klasse');

	// Die Grenze verläuft in BEIDE Richtungen: Wer Schüler ist, kann nur Schüler bleiben;
	// wer keiner ist, wird keiner. Gesperrt ist deshalb immer die jeweils andere Seite; beim
	// Anlegen ist noch nichts entschieden.
	const gesperrteArten = $derived(
		neu ? [] : kollege ? ['schueler'] : LESER_ARTEN.filter((a) => a !== 'schueler')
	);

	// Der Stern markiert, was der Server verlangt, und hängt wie die Pflicht an der Art
	// (chk_leser_schueler_pflichtfelder); sonst erführe man sie erst beim Speichern. Er kommt über
	// aria-required wie in ui/Feld: Der Screenreader hört „erforderlich“ statt „Stern“.
	const pflicht = $derived(kollege ? undefined : 'true');
</script>

<!-- Persönliche Daten und Schuldaten stehen in einer Hülle: In einem breiten Fenster sind sie die
     linke Spalte und die Kontaktdaten die rechte (LeserBearbeiten). -->
<div class="space-y-8">
	<!-- ── Persönliche Daten ──────────────────────────────── -->
	<section>
		<Abschnitt titel="Persönliche Daten" />
		<Pflichthinweis klasse="mb-4" />

		<!-- Die Art, wie bei der bisherigen Bibliothekssoftware in den Stammdaten: eine Auswahlliste (sieben Arten), im
	     selben Raster wie die Felder darunter und so breit wie eines davon. -->
		<div class="mb-4 grid grid-cols-1 gap-4 md:grid-cols-2">
			<LeserArtWahl
				id="art"
				bind:art={eingaben.art}
				gesperrt={gesperrteArten}
				hint={neu
					? undefined
					: kollege
						? 'Innerhalb des Kollegiums wechselbar. Ein Schüler kommt aus der LUSD, dorthin führt kein Weg.'
						: 'Ein Schüler kommt aus der LUSD und bleibt Schüler'}
			/>
		</div>

		<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
			<Feld
				id="vorname"
				etikett="Vorname"
				aria-required="true"
				bind:value={eingaben.vorname}
				ungueltig={!!fehler.vorname}
				hint={fehler.vorname}
			/>
			<Feld
				id="nachname"
				etikett="Nachname"
				aria-required="true"
				bind:value={eingaben.nachname}
				ungueltig={!!fehler.nachname}
				hint={fehler.nachname}
			/>
			<Datumsfeld
				id="geburtsdatum"
				etikett="Geburtsdatum"
				aria-required={pflicht}
				bind:value={eingaben.geburtsdatum}
				ungueltig={!!fehler.geburtsdatum}
				hint={fehler.geburtsdatum ||
					(kollege ? '' : 'Der Schlüssel, an dem der LUSD-Import wiedererkennt')}
			/>
		</div>
	</section>

	<!-- ── Schuldaten ─────────────────────────────────────── -->
	<section>
		<Abschnitt titel="Schuldaten" />

		<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
			<!-- Wie ui/Feld mit Beschriftung: drei Zeilen im Subgrid, damit die Nachbarn fluchten. -->
			<div class="row-span-3 grid grid-rows-subgrid gap-y-1.5">
				<label for="klasse" class="text-sm font-medium text-on-surface-variant">
					Klasse{#if pflicht}<span aria-hidden="true">*</span>{/if}
				</label>
				<Select
					id="klasse"
					bind:value={eingaben.klasse}
					options={klassenOptionen}
					placeholder={klassenPlatzhalter(klassenOptionen.length, klassenFehler)}
					disabled={kollege}
					aria-required={pflicht}
					aria-invalid={!!fehler.klasse || undefined}
				/>
				{#if fehler.klasse}
					<span role="alert" class="text-xs text-error">{fehler.klasse}</span>
				{:else if kollege}
					<span class="text-xs text-on-surface-variant">Nur ein Schüler hat eine Klasse</span>
				{:else if klassenFehler}
					<!-- Zur Wahl steht dann nur die eigene Klasse; der Fehlertext sagt, warum. -->
					<span role="alert" class="text-xs text-error">{klassenLadefehler(klassenFehler)}</span>
				{:else if !klassenOptionen.length}
					<span class="text-xs text-on-surface-variant">
						Die Klassen kommen mit dem LUSD-Abgleich
					</span>
				{/if}
			</div>
			<Feld
				id="abgangsjahr"
				etikett="Abgangsjahr"
				type="number"
				aria-required={neu ? undefined : pflicht}
				bind:value={eingaben.abgaenger_jahr}
				disabled={kollege || neu}
				hint={kollege ? jahrHint : neu ? 'Ergibt sich aus der Klasse' : undefined}
			/>
			<!-- Die LUSD-ID ist beim Schüler kontrolliert nachtragbar: nur setzbar, solange sie
		     leer ist (Waise adoptieren). Ist sie gesetzt, bleibt sie schreibgeschützt — der
		     Server lehnt Änderung und Leerung ohnehin ab. -->
			<Feld
				id="lusd_id"
				etikett="LUSD-ID"
				bind:value={eingaben.lusd_id}
				feld="font-mono"
				disabled={kollege || lusdVerknuepft || neu}
				hint={kollege
					? 'Durch die LUSD kommen nur Schüler'
					: neu
						? 'Nach dem Anlegen nachtragbar'
						: lusdVerknuepft
							? 'Bereits mit der LUSD verknüpft, Änderung nur über den Import'
							: 'Nachtragbar: verknüpft diesen Schüler mit der LUSD'}
			/>
			<Feld
				id="barcode"
				etikett="Ausweisnummer"
				aria-required={neu ? undefined : pflicht}
				bind:value={eingaben.barcode_id}
				feld="font-mono"
				ungueltig={!!fehler.barcode_id}
				hint={fehler.barcode_id || (neu ? 'Wird automatisch vergeben, wenn leer' : undefined)}
			/>

			<!-- Kein Feld für den Status: Gesperrt und ehemalig schaltet der Konto-Status im Kopf der
		     Akte um (LeserKontoStatus). -->
		</div>
	</section>
</div>

<LeserKontaktFelder {eingaben} {kontoVorhanden} {neu} {fehler} />

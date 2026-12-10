<!-- @component LeserKontaktFelder — Anschrift, die beiden E-Mail-Adressen, Telefon und Bemerkung.

     Eigene Datei, weil LeserakteFelder.svelte sonst über die 200-Zeilen-Grenze wächst
     (frontend-hygiene-dateigroesse.test.js).

     Hier stehen zwei Adressen, und sie gehören verschiedenen Personen:

       - Eltern E-Mail: die Adresse der Erziehungsberechtigten an der Leserzeile
         (leser.eltern_email). Ein Kollege hat keine Eltern — bei ihm ist das Feld
         verschlossen, wie Klasse und Abgangsjahr. Die Anschrift ebenso: Für das Kollegium
         führt das Programm keine (chk_leser_anschrift_nur_schueler).
       - Schul-E-Mail: die dienstliche Adresse am Konto (benutzer.email). Sie ist keine
         Kontaktangabe, sondern der Schlüssel: An ihr erkennt die Anmeldung (IMAP) die
         Person, und an ihr hängt der Schutz vor dem Doppeleintrag.

     Daneben die LDAP-Kennung am Konto (benutzer.ldap_kennung), etwa das Kürzel: „Leser anlegen“
     nimmt sie mit, wo ein Zugang zur Art gehört, und das Konto meldet sich dann über den
     Verzeichnisdienst an. In der Akte ist sie Anzeige; eingetragen und geändert wird sie in der
     Benutzerverwaltung (ARCHITEKTUR A30).

     Beide Felder des Zugangs stehen nur im Kollegium. Ein Schüler bekommt keinen Zugang, und ein
     gesperrtes Feld dafür erklärte in seiner Maske nichts.

     Nachtragen, nicht ändern: Steht am Konto bereits eine Adresse, ist das Feld eine
     Anzeige (readonly, damit man sie lesen und kopieren kann). Geändert wird sie in der
     Benutzerverwaltung: Sie ist die Identität des Kontos, und von zwei Türen zu demselben
     Zustand kennt nur eine die Regeln (internal/api/leser/leser_schul_email.go).

     Praktikum und Fachbereich bekommen keinen Zugang (artMitKonto): Bei ihnen
     ist das Feld verschlossen — außer ein Konto besteht schon, dann bleibt es die Anzeige. -->
<script>
	import Feld from '../ui/Feld.svelte';
	import Abschnitt from '../ui/Abschnitt.svelte';
	import { istKollegium, artMitKonto } from './leserArt.js';

	// `fehler`: der Satz je Feld wie in LeserakteFelder; beim Anlegen trifft er hier die Schul-E-Mail
	// und die LDAP-Kennung. `neu`: Die Maske legt einen Leser an (LeserBearbeiten ohne Leser).
	/** @type {{ eingaben: any, kontoVorhanden?: boolean, neu?: boolean, fehler?: Record<string, string> }} */
	let { eingaben, kontoVorhanden = false, neu = false, fehler = {} } = $props();

	const kollege = $derived(istKollegium({ art: eingaben.art }));
	// Nachtragbar ist die Adresse nur, wo ein Zugang zur Art gehört und noch keiner besteht.
	const nachtragbar = $derived(artMitKonto(eingaben.art) && !kontoVorhanden);
	// Eingeben lässt sich die Kennung nur beim Anlegen; in der Akte zeigt sie, was am Konto steht.
	const kennungEingebbar = $derived(neu && artMitKonto(eingaben.art));
	const kennungAnzeige = $derived(!neu && kontoVorhanden);
</script>

<section>
	<Abschnitt titel="Kontaktdaten" />

	<!-- EIN flaches Raster, keine Hülle: Eine <div>-Hülle spannt eine Rasterzeile, das
	     Feld braucht drei (Subgrid) — es rutscht aus der Reihe (feld-huellen.test.js). -->
	<div class="grid grid-cols-4 gap-4 md:grid-cols-8">
		<Feld
			id="strasse"
			etikett="Straße"
			class="col-span-3"
			bind:value={eingaben.strasse}
			placeholder={kollege ? '' : 'Musterstraße'}
			disabled={kollege}
			hint={kollege ? 'Gehört zum Schüler' : undefined}
		/>
		<Feld
			id="hausnummer"
			etikett="Nr."
			bind:value={eingaben.hausnummer}
			placeholder={kollege ? '' : '12a'}
			disabled={kollege}
		/>
		<Feld
			id="plz"
			etikett="PLZ"
			class="col-span-2"
			bind:value={eingaben.plz}
			placeholder={kollege ? '' : '12345'}
			maxlength={5}
			feld="font-mono"
			disabled={kollege}
		/>
		<Feld
			id="ort"
			etikett="Ort"
			class="col-span-2"
			bind:value={eingaben.ort}
			placeholder={kollege ? '' : 'Musterstadt'}
			disabled={kollege}
		/>

		{#if kollege}
			<Feld
				id="schul_email"
				etikett={nachtragbar ? 'Schul-E-Mail *' : 'Schul-E-Mail'}
				class="col-span-4"
				type="email"
				bind:value={eingaben.email}
				placeholder={nachtragbar ? 'vorname.nachname@schule.de' : ''}
				disabled={!nachtragbar && !kontoVorhanden}
				readonly={kontoVorhanden}
				ungueltig={!!fehler.email}
				hint={fehler.email ||
					(kontoVorhanden
						? 'Der Zugang besteht. Die Adresse ist die Anmeldung selbst, geändert wird sie in der Benutzerverwaltung.'
						: nachtragbar
							? 'Damit entsteht der Zugang zu „Mein Portal“. Meldet sich die Person später selbst an, findet die Anmeldung diesen Eintrag statt einen zweiten anzulegen.'
							: 'Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal“')}
			/>
			<Feld
				id="ldap_kennung"
				etikett="LDAP-Kennung"
				class="col-span-4"
				bind:value={eingaben.ldap_kennung}
				disabled={!kennungEingebbar && !kennungAnzeige}
				readonly={kennungAnzeige}
				ungueltig={!!fehler.ldap_kennung}
				hint={fehler.ldap_kennung ||
					(kennungEingebbar
						? 'Der Name, mit dem sich die Person anmeldet, etwa ihr Kürzel'
						: kennungAnzeige || nachtragbar
							? 'Wird in der Benutzerverwaltung eingetragen und geändert'
							: 'Gehört zum Zugang')}
			/>
		{/if}
		<Feld
			id="eltern_email"
			etikett="Eltern E-Mail"
			class="col-span-4"
			type="email"
			bind:value={eingaben.eltern_email}
			placeholder={kollege ? '' : 'eltern@schule.de'}
			disabled={kollege}
			hint={kollege ? 'Gehört zum Schüler' : undefined}
		/>

		<Feld
			id="telefon"
			etikett="Telefon"
			class="col-span-4"
			type="tel"
			bind:value={eingaben.telefon}
		/>
		<Feld
			id="bemerkung"
			etikett="Bemerkung"
			class="col-span-4"
			mehrzeilig
			zeilen={2}
			bind:value={eingaben.bemerkung}
		/>
	</div>
</section>

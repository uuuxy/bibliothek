<script>
	import { authStore } from '../../stores/authStore.svelte.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import logoUrl from '../../../assets/logo.png';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { holeTrotzBremse } from '../../utils/anfrageBremse.js';

	// Ein Scan im Passwortfeld ginge als Anmeldeversuch zum Server und zählte als Fehlversuch.
	function beiScan() {
		authStore.loginError = 'Scan erkannt: Bitte erst anmelden, dann scannen';
	}

	// „Anmelden" bleibt bei leerem Feld bedienbar: Der Klick nennt am Feld, was fehlt, und führt
	// dorthin. handleLogin prüft dasselbe noch einmal.
	let verlangt = $state(false);
	const emailFehlt = $derived(verlangt && !authStore.loginEmail.trim());
	const passwortFehlt = $derived(verlangt && !authStore.loginPassword);

	// Ist die Domain der Schule gesetzt, genügt der Name vor dem @; den Rest ergänzt der Server.
	// Gibt es LDAP, tippt manche Person ihren Benutzernamen, und das Feld verlangt keine Adresse.
	// Ohne Antwort bleibt das Feld bei der vollen Adresse.
	let domain = $state('');
	let ldap = $state(false);
	let schueleransicht = $state(false);
	async function ladeDomain() {
		try {
			// Weist die Anfragebremse ab, geht sie still noch einmal; sonst bliebe das Feld bei der
			// vollen Adresse, und ein Benutzername ließe sich nicht absenden.
			const res = await holeTrotzBremse('/api/auth/domain');
			if (!res.ok) return;
			const wert = await res.json();
			domain = typeof wert?.domain === 'string' ? wert.domain : '';
			ldap = wert?.ldap === true;
			schueleransicht = wert?.schueleransicht === true;
		} catch {
			domain = '';
		}
	}
	const freiesFeld = $derived(Boolean(domain) || ldap);
	const etikett = $derived(
		ldap ? 'E-Mail oder Benutzername' : domain ? 'Name oder E-Mail' : 'E-Mail'
	);
	// Ein Text unter dem Feld: Der Fehler ersetzt den Hinweis, statt unter ihm zu stehen.
	const emailHinweis = $derived.by(() => {
		if (emailFehlt) {
			if (ldap) return 'Bitte deine Schul-E-Mail oder deinen Benutzernamen eintragen';
			return domain
				? 'Bitte deinen Namen oder deine Schul-E-Mail eintragen'
				: 'Bitte deine Schul-E-Mail eintragen';
		}
		return domain ? `Der Name vor dem @ genügt, @${domain} ergänzt das Programm` : '';
	});

	/** @param {SubmitEvent} e */
	function absenden(e) {
		e.preventDefault();
		verlangt = true;
		if (!authStore.loginEmail.trim()) return document.getElementById('login-email')?.focus();
		if (!authStore.loginPassword) return document.getElementById('login-password')?.focus();
		authStore.handleLogin(e, undefined);
	}

	// Sofort und nicht nach einer Zeit: Wer in der Zwischenzeit schon im Passwortfeld steht, tippte
	// sein Passwort sonst in das E-Mail-Feld.
	$effect(() => {
		document.getElementById('login-email')?.focus();
		ladeDomain();
	});

	// Wird das Feld vom Typ email zum Typ text, setzt der Browser den Cursor an den Anfang (HTML
	// Standard, „type“): Wer schon tippt, schriebe vor seinem Text weiter.
	$effect(() => {
		const feld = document.activeElement;
		if (!freiesFeld || !(feld instanceof HTMLInputElement) || feld.id !== 'login-email') return;
		feld.setSelectionRange(feld.value.length, feld.value.length);
	});
</script>

<main class="min-h-screen flex items-center justify-center p-6 bg-surface">
	<form
		onsubmit={absenden}
		{@attach scanSchutz(beiScan)}
		class="w-full max-w-md p-8 rounded-3xl bg-surface-container-lowest shadow-level1 flex flex-col items-center space-y-6 animate-fade-in no-print"
	>
		<img src={logoUrl} alt="Bibliosys" class="w-24 h-24 object-contain" />
		<div class="text-center space-y-1.5">
			<h2 class="text-title-medium text-on-surface">Anmelden</h2>
			<p class="text-sm text-on-surface-variant">
				{ldap ? 'Mit den Zugangsdaten deiner Schule' : 'Mit den Zugangsdaten deiner Schul-E-Mail'}
			</p>
		</div>
		<!-- Die Beschriftung steht über dem Feld wie in jeder Maske: Ein Platzhalter verschwände beim
		     Tippen, und M3 verlangt „Label text should always be visible". -->
		<div class="w-full space-y-4">
			<Feld
				id="login-email"
				{etikett}
				type={freiesFeld ? 'text' : 'email'}
				autocomplete={freiesFeld ? 'username' : 'email'}
				autocapitalize="none"
				spellcheck="false"
				bind:value={authStore.loginEmail}
				ungueltig={emailFehlt}
				hint={emailHinweis}
			/>
			<Feld
				id="login-password"
				etikett="Passwort"
				type="password"
				autocomplete="current-password"
				bind:value={authStore.loginPassword}
				ungueltig={passwortFehlt}
				hint={passwortFehlt ? 'Bitte dein Passwort eintragen' : ''}
			/>
		</div>
		<Button type="submit" size="lg" disabled={authStore.isLoggingIn} class="w-full sm:w-auto">
			{#if authStore.isLoggingIn}
				<Ladekreis size="sm" farbe="aktuell" />
				Anmelden …
			{:else}
				Anmelden
			{/if}
		</Button>
		{#if authStore.loginError}
			<p role="alert" class="text-body-small-emphasized text-error animate-slide-up">
				{authStore.loginError}
			</p>
		{/if}
		{#if authStore.abmeldeHinweis}
			<!-- Bleibt stehen bis zur nächsten Anmeldung: Ein Toast wäre nach Sekunden weg, und
			     der Hinweis gilt, solange die Sitzung am Server noch nicht gesperrt ist. -->
			<p role="status" class="text-body-small-emphasized text-error text-center">
				{authStore.abmeldeHinweis}
			</p>
		{/if}
		{#if schueleransicht}
			<div class="text-center space-y-1.5">
				<Button variant="ghost" href="/katalog?schueleransicht">Schüleransicht</Button>
				<p class="text-sm text-on-surface-variant">
					Nur zur Demo, im normalen Programm nicht zu sehen. Schüler melden sich dort im Katalog an.
				</p>
			</div>
		{/if}
	</form>
</main>

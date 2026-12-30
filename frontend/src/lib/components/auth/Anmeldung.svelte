<script>
	import { authStore } from '../../stores/authStore.svelte.js';
	import AnmeldeKarte from './AnmeldeKarte.svelte';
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
	async function ladeDomain() {
		try {
			// Weist die Anfragebremse ab, geht sie still noch einmal; sonst bliebe das Feld bei der
			// vollen Adresse, und ein Benutzername ließe sich nicht absenden.
			const res = await holeTrotzBremse('/api/auth/domain');
			if (!res.ok) return;
			const wert = await res.json();
			domain = typeof wert?.domain === 'string' ? wert.domain : '';
			ldap = wert?.ldap === true;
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

<AnmeldeKarte
	untertitel={ldap
		? 'Mit den Zugangsdaten deiner Schule'
		: 'Mit den Zugangsdaten deiner Schul-E-Mail'}
	bind:name={authStore.loginEmail}
	bind:passwort={authStore.loginPassword}
	namensfeld={{
		id: 'login-email',
		etikett,
		type: freiesFeld ? 'text' : 'email',
		autocomplete: freiesFeld ? 'username' : 'email',
		ungueltig: emailFehlt,
		hint: emailHinweis
	}}
	passwortId="login-password"
	{passwortFehlt}
	laeuft={authStore.isLoggingIn}
	fehler={authStore.loginError}
	onsubmit={absenden}
	onscan={beiScan}
>
	{#if authStore.abmeldeHinweis}
		<!-- Bleibt stehen bis zur nächsten Anmeldung: Ein Toast wäre nach Sekunden weg, und
		     der Hinweis gilt, solange die Sitzung am Server noch nicht gesperrt ist. -->
		<p role="status" class="text-body-small-emphasized text-error text-center">
			{authStore.abmeldeHinweis}
		</p>
	{/if}
</AnmeldeKarte>

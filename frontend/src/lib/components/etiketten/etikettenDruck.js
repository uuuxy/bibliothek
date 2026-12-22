// Der Druck eines Bogens im Druck-Center: Auftrag schicken, PDF öffnen, Druck gegenbuchen.

import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { zeigePdf, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
import { etikettFormat, startfeldAufBogen } from './etikettformate.js';

/** @typedef {{ barcode_id?: string, titel?: string, autor?: string }} DruckEtikett */
/**
 * @typedef {{ formatId: string, startFeld: number, alsQR: boolean, alsSignatur: boolean,
 *   mitSignatur: boolean, signaturSchrift: number }} DruckBogen
 */

const JSON_KOPF = { 'Content-Type': 'application/json' };

/** Die Schriftgröße der Signatur in Punkt, wie am Server (internal/pdf/etikett_signatur.go). */
export const SIGNATUR_SCHRIFT = { vorgabe: 14, kleinste: 8, groesste: 48 };

/**
 * Der Auftrag aus den Druckeinstellungen, für Vorschau und Druck derselbe. Die Signatur steht nur
 * auf einem Bogen, allein ('signatur') oder hinter dem Code ('code39+signatur', 'qr+signatur');
 * das große Lernmittel-Etikett trägt immer den Strichcode.
 * @param {{ formatId: string, startFeld: number, aufdruck: string, signaturSchrift?: number }} einstellungen
 * @returns {DruckBogen}
 */
export function druckBogen({ formatId, startFeld, aufdruck, signaturSchrift }) {
	const aufBogen = !etikettFormat(formatId).ohneStartfeld;
	return {
		formatId,
		startFeld,
		alsQR: aufdruck.startsWith('qr'),
		alsSignatur: aufdruck === 'signatur' && aufBogen,
		mitSignatur: aufdruck.endsWith('+signatur') && aufBogen,
		signaturSchrift: schriftImRahmen(signaturSchrift)
	};
}

/**
 * Die Schriftgröße, mit der gedruckt wird: zwischen der kleinsten und der größten. Das Feld nimmt
 * auch eine andere Zahl an; wie bei der Startposition zeigen Vorschau und Druck dann dasselbe.
 * @param {number | undefined} groesse
 */
function schriftImRahmen(groesse) {
	const zahl = Number(groesse);
	if (!Number.isFinite(zahl) || zahl <= 0) return SIGNATUR_SCHRIFT.vorgabe;
	return Math.min(Math.max(zahl, SIGNATUR_SCHRIFT.kleinste), SIGNATUR_SCHRIFT.groesste);
}

/**
 * Wie viele Felder des Bogens ein Exemplar belegt: zwei, wenn hinter seinem Code die Signatur steht.
 * @param {DruckBogen} bogen
 */
export function felderJeExemplar(bogen) {
	return bogen.mitSignatur ? 2 : 1;
}

/**
 * Bucht den Druck gegen, damit die Nachdruck-Liste die Exemplare loswird.
 *
 * Gemessen wird am erzeugten PDF, nicht am Papier — mehr weiss der Browser nicht. Wer
 * den Ausdruck abbricht, findet das Exemplar über die Suche im Nachdruck wieder.
 *
 * Scheitert der Vermerk, bleibt der Druck trotzdem gültig: Das PDF ist bereits offen,
 * und ein Fehler an dieser Stelle darf ihn nicht als fehlgeschlagen erscheinen lassen.
 * Der Preis ist ein Exemplar, das erneut auf der Liste steht — harmlos gegenüber einem
 * Etikett, das niemand mehr nachdruckt. Die Warnung sagt es, sonst druckte es jemand zweimal.
 * @param {DruckEtikett[]} gedruckt
 */
async function vermerkeGedruckt(gedruckt) {
	const barcodes = gedruckt.map((l) => l.barcode_id).filter(Boolean);
	if (barcodes.length === 0) return;
	let grund = '';
	try {
		const res = await apiFetch('/api/exemplare/etiketten-gedruckt', {
			method: 'POST',
			headers: JSON_KOPF,
			body: JSON.stringify({ barcode_ids: barcodes })
		});
		// Sonst stünde an „Fehlende Etiketten“ bis zum nächsten Abruf (zwei Minuten) die alte Zahl.
		if (res.ok) uiStore.fetchOffeneEtiketten();
		else grund = await leseApiFehler(res);
	} catch (err) {
		grund = fehlertext(err);
	}
	if (!grund) return;
	snackbars.addToast(
		`Nicht als gedruckt vermerkt: ${grund.replace(/\.$/, '')}. Die Etiketten stehen weiter unter „Fehlende Etiketten“.`,
		'warning'
	);
}

/**
 * Der Auftrag an den Server für das PDF des Bogens. Die Vorschau schickt denselben Auftrag, damit
 * sie das Blatt zeigt, das gedruckt wird; merken schickt nur der Druck, dann hält der Server das
 * nächste freie Feld des Bogens fest.
 * @param {DruckBogen} bogen @param {DruckEtikett[]} etiketten @param {boolean} [merken]
 */
export function sendeBogen(bogen, etiketten, merken = false) {
	return apiFetch('/api/print/labels', {
		method: 'POST',
		headers: JSON_KOPF,
		body: JSON.stringify({
			formatId: bogen.formatId,
			startPosition: startfeldAufBogen(bogen.startFeld, bogen.formatId),
			isQR: bogen.alsQR,
			alsSignatur: bogen.alsSignatur,
			mitSignatur: bogen.mitSignatur,
			signaturSchrift: bogen.signaturSchrift,
			merken,
			items: etiketten.map((l) => ({ BarcodeID: l.barcode_id, Titel: l.titel, Autor: l.autor }))
		})
	});
}

/**
 * Druckt die Etiketten als Bogen im PDF und bucht den Druck gegen.
 * @param {DruckBogen} bogen
 * @param {DruckEtikett[]} etiketten
 * @returns {Promise<boolean>} true, wenn das PDF offen ist
 */
export async function druckeBogen(bogen, etiketten) {
	if (etiketten.length === 0) return false;
	try {
		const res = await zeigePdf(() => sendeBogen(bogen, etiketten, true));
		if (!res) {
			// Ohne offenes PDF ist nichts gedruckt; die Etiketten bleiben auf der Liste.
			snackbars.addToast(PDF_BLOCKIERT, 'warning');
		} else if (res.ok) {
			// Das Signaturetikett allein ersetzt das Etikett mit dem Strichcode nicht; das Exemplar
			// bleibt unter „Fehlende Etiketten", bis sein Strichcode gedruckt ist.
			if (!bogen.alsSignatur) await vermerkeGedruckt(etiketten);
			return true;
		} else {
			console.error('Fehler beim Erstellen des PDFs');
			snackbars.addToast(await leseApiFehler(res, 'Fehler beim Erstellen des PDFs'), 'error');
		}
	} catch (err) {
		console.error('Netzwerkfehler beim Drucken', err);
		snackbars.addToast('Fehler beim Senden der Daten', 'error');
	}
	return false;
}

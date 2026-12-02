// Nach welt.sql und welt2.sql: Einstellungen über die Tür der Anwendung, alles erfunden.
import { seite, browser, R } from './h.mjs';
const { apiPut } = await import(R + '/e2e/helpers.js');
const p = await seite('admin@schule.example');
const a = await apiPut(p, '/api/einstellungen', { oeffentliche_adresse: 'https://bibliothek.schule.example', alarm_empfaenger: 'bibliothek@schule.example', bescheid_geschaeftszeichen: 'LMF-1', bescheid_bearbeiter: 'Paula Muster', bescheid_durchwahl: '01234 5678-9', bescheid_zahlstelle: 'Musterkasse', bescheid_bankverbindung: 'DE00 0000 0000 0000 0000 00, Musterbank' });
console.log('Einstellungen', a.status(), (await a.text()).slice(0, 160));
await browser.close();

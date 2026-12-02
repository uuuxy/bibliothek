// Kleine Bilder zu einzelnen Zeilen eines Blatts.
import { rohPfad, seite, ruhe, scan, zu, still, leihe, frisch, bei, pruefe, leser, browser, balken, seedSQL } from './a.mjs';
const p = await seite('mitarbeit@schule.example'); frisch(); const alarm = (q) => q.getByRole('alertdialog');
const teil = async (loc, n) => { await loc.page().mouse.move(1168, 12); await ruhe(loc.page(), 300); await loc.screenshot({ path: rohPfad(n), animations: 'disabled' }); console.log(n, (await loc.innerText()).replace(/\s+/g, ' ')); };
seedSQL("INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag) SELECT e.id, l.id, 'Wasserschaden', 12.50 FROM buecher_exemplare e, leser l WHERE e.barcode_id='B-40014' AND l.barcode_id='S-10008';");
await scan(p, leser.max); await scan(p, 'B-40020'); await still(p); await teil(alarm(p), 'fenster-forderung'); await zu(p); await zu(p); await ruhe(p, 6200);
await scan(p, leser.mia); await scan(p, 'B-99999'); await teil(balken(p), 'balken-unbekannt'); await ruhe(p, 6500);
for (const n of ['B-99999', 'B-40004', 'B-40013']) { await p.keyboard.type(n, { delay: 0 }); await p.keyboard.press('Enter'); } await ruhe(p, 7500); await teil(balken(p), 'balken-nichtgebucht'); await scan(p, leser.mia); await zu(p);
await leihe(p, leser.mia, 'B-40004', 'B-40007', 'B-40013', 'B-40019', 'B-40025'); await still(p); await scan(p, leser.mia); await scan(p, 'B-40005'); await teil(balken(p), 'balken-limit'); await zu(p); await p.context().close();
const h = await seite('helfer@schule.example'); seedSQL(`UPDATE leser SET is_manually_blocked = true, block_reason = 'Bücher mehrfach nicht zurückgegeben' WHERE barcode_id = 'S-10006';`);
await scan(h, leser.ben); await scan(h, 'B-40021'); await still(h); await teil(alarm(h), 'fenster-helfer'); await browser.close();

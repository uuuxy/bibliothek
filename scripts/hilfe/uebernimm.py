# Aus den Aufnahmen werden Bilder und Daten der Hilfe im Programm. Aufruf: uebernimm.py <aufnahme> <components/hilfe> [name,name]
# Mit Namen kommen nur diese Karten und Strecken, etwa aus einem Gesamtlauf, dessen übrige Bilder bleiben sollen.
import json, os, sys, glob, re
from PIL import Image
A, Z, *nur = sys.argv[1:]
lies = lambda p: json.load(open(p, encoding='utf-8')) if os.path.exists(p) else {}
karten, strecken = lies(f'{A}/karten.json'), lies(f'{A}/strecken.json')
if nur:
    nur = set(nur[0].split(','))
    karten, strecken = ({k: v for k, v in d.items() if k in nur} for d in (karten, strecken))
felder, alle = lies(f'{Z}/felder.json'), lies(f'{Z}/strecken.json')
namen = set()
for f in glob.glob(f'{Z}/text/*.txt'):
    for z in open(f, encoding='utf-8'):
        m = re.match(r'@ (karte|klick) (\w+)', z)
        if m: namen.add((m[1], m[2]))
fehlt = []
def bild(n, q):
    im = Image.open(f'{A}/roh/{n}.png').convert('RGB'); im.thumbnail((1792, 10000)); im.save(f'{Z}/bilder/{n}.webp', quality=q, method=6)
neu = 0
for art, n in sorted(namen):
    if art == 'karte':
        if n in karten: felder[n] = karten[n]; bild(karten[n]['bild']['name'], 82); neu += 1
        elif n not in felder: fehlt.append(f'karte {n}')
    else:
        if n in strecken:
            alle[n] = strecken[n]; neu += 1
            for b in strecken[n]['bilder']: bild(b, 80)
        elif n not in alle: fehlt.append(f'klick {n}')
felder = {k: v for k, v in felder.items() if ('karte', k) in namen}
for d, n in ((felder, 'felder'), (alle, 'strecken')): open(f'{Z}/{n}.json', 'w', encoding='utf-8').write(json.dumps(d, ensure_ascii=False, indent='\t') + '\n')
gebraucht = {f['bild']['name'] for f in felder.values()} | {b for s in alle.values() for b in s['bilder']} | set(lies(f'{Z}/bildmasse.json'))
uebrig = [x for x in os.listdir(f'{Z}/bilder') if x[:-5] not in gebraucht]
gr = sum(os.path.getsize(f'{Z}/bilder/{x}') for x in os.listdir(f'{Z}/bilder'))
print(f'{neu} übernommen, {len(os.listdir(Z + "/bilder"))} Bilder, {gr/1e6:.1f} MB, unbenutzt: {uebrig}')
print('fehlt:', ' | '.join(fehlt) or 'nichts')

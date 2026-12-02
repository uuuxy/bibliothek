# Aus den Aufnahmen der Theke (b1.mjs bis b7.mjs, t.mjs) werden Bilder und Daten der Hilfe im Programm.
# Aufruf: uebernimm.py <Ablage>/theke <frontend/src/lib/components/hilfe>
# Übernommen wird nur, was aufgenommen ist; die übrigen Strecken, Maße und Bilder der Hilfe bleiben stehen.
import json, os, sys
from PIL import Image, ImageChops

T, Z = sys.argv[1:]
lies = lambda p, leer: json.load(open(p, encoding='utf-8')) if os.path.exists(p) else leer
da = lambda n: os.path.exists(f'{T}/roh/{n}.png')
roh = lambda n: Image.open(f'{T}/roh/{n}.png').convert('RGB')
neu, alle = lies(f'{T}/strecken.json', {}), lies(f'{Z}/strecken.json', {})
felder, masse = lies(f'{Z}/felder.json', {}), lies(f'{Z}/bildmasse.json', {})
weg = lies(f'{T}/masse-titel.json', None)
gesichert, groesse = [], 0


def sichere(im, n, q):
    global groesse
    p = f'{Z}/bilder/{n}.webp'
    im.save(p, quality=q, method=6)
    gesichert.append(n)
    groesse += os.path.getsize(p)


for name, s in neu.items():
    s['bilder'] = [b.replace('.webp', '') for b in s['bilder']]
    for b in s['bilder']:
        sichere(roh(b), b, 86)
    alle[name] = s

# t.mjs ist gelaufen: der Weg zur Titelmaske und die Ausschnitte des Formulars. Linke obere Ecke im Bild
# 1180 x 1960 (doppelte Auflösung), die Maße stehen in felder.json.
if weg is not None:
    t = alle['titelweg']
    for k, v in weg.items():
        if k != 'felder':
            t['stellen'][k].update(v)
    for n in t['bilder']:
        sichere(roh(n), n, 86)
    ecken = {'f-angaben': (286, 165), 'f-schule': (286, 990), 'f-knoepfe': (286, 92), 'f-exemplare': (286, 1682)}
    gross = roh('t5-felder')
    for f in felder.values():
        n, b, h = f['bild']['name'], f['bild']['b'], f['bild']['h']
        if n in ecken:
            x, y = ecken[n]
            sichere(gross.crop((x * 2, y * 2, (x + b) * 2, (y + h) * 2)), n, 90)

# Einzelbilder (Balken, Fenster, Zeilen): Ein Balken wird auf seinen Inhalt zugeschnitten.
for n in list(masse):
    if not da(n):
        continue
    im = roh(n)
    if n.startswith('balken'):
        bg = im.getpixel((6, 6))
        m = ImageChops.difference(im, Image.new('RGB', im.size, bg)).convert('L').point(lambda v: 255 if v > 40 else 0)
        x0, _, x1, _ = m.getbbox()
        im = im.crop((max(0, x0 - 48), 0, min(im.width, x1 + 48), im.height))
    masse[n] = [round(im.width / 2), round(im.height / 2)]
    sichere(im, n, 88)

for n, d in (('strecken', alle), ('bildmasse', masse)):
    open(f'{Z}/{n}.json', 'w', encoding='utf-8').write(json.dumps(d, ensure_ascii=False, indent='\t') + '\n')
print(len(gesichert), 'Bilder übernommen,', round(groesse / 1e6, 2), 'MB:', ' '.join(gesichert) or 'keins')

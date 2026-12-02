# Übersichtsbogen: die Aufnahmen klein nebeneinander, mit den markierten Stellen.
import json, sys, os
from PIL import Image, ImageDraw
O, namen, ziel = sys.argv[1], sys.argv[2].split(','), sys.argv[3]
K, S = [json.load(open(f'{O}/{f}')) if os.path.exists(f'{O}/{f}') else {} for f in ('karten.json', 'strecken.json')]
teile = []
def male(datei, stellen):
    im = Image.open(f'{O}/roh/{datei}.png').convert('RGB'); d = ImageDraw.Draw(im); B, H = im.size
    for n, s in enumerate(stellen): d.rectangle([s['x']*B/100, s['y']*H/100, (s['x']+s['b'])*B/100, (s['y']+s['h'])*H/100], outline=(220, 0, 90), width=max(3, B//400)); d.text((s['x']*B/100+4, s['y']*H/100+2), str(n+1), fill=(220,0,90))
    im.thumbnail((620, 620)); teile.append(im)
for n in namen:
    if n in K: male(K[n]['bild']['name'], list(K[n]['stellen'].values()))
    if n in S:
        for st in S[n]['staende']: male(S[n]['bilder'][st[1]], [S[n]['stellen'][st[2]]] if st[2] else [])
sp = 3; zeilen = [teile[i:i+sp] for i in range(0, len(teile), sp)]
B = sp*630; H = sum(max(t.height for t in z)+10 for z in zeilen)
bogen = Image.new('RGB', (B, H), (255, 255, 255)); y = 0
for z in zeilen:
    for i, t in enumerate(z): bogen.paste(t, (i*630, y))
    y += max(t.height for t in z)+10
bogen.save(ziel, quality=80); print(len(teile), 'Bilder', bogen.size)

# Erfundene Buchbilder, damit die Aufnahmen aussehen wie im Betrieb.
import sys, textwrap
from PIL import Image, ImageDraw, ImageFont
ziel=sys.argv[1]
def schrift(g):
    for p in ('/System/Library/Fonts/Supplemental/Georgia Bold.ttf','/System/Library/Fonts/Supplemental/Arial Bold.ttf'):
        try: return ImageFont.truetype(p,g)
        except OSError: pass
    return ImageFont.load_default()
for name,titel,autor,f1,f2 in [
 ('wald','Der Wald im Winter','Anna Beispiel','#2f5d50','#e8efe9'),('blau','Kommissar Blau ermittelt','Karl Muster','#1f3a5f','#f2c14e'),
 ('stern','Sternenfahrt','Lea Vorlage','#2b2d6e','#f7e7ce'),('pferd','Das Pferd am Deich','Jan Beispiel','#8a5a33','#fff4e0'),
 ('insel','Die Insel der Vögel','Mara Muster','#1d7a8c','#ffffff'),('deutsch9','Deutsch 9','Schulbuchhaus','#b23a48','#ffffff'),
 ('mathe7','Mathematik 7','Schulbuchhaus','#2a6f4e','#ffffff'),('englisch8','Englisch 8','Schulbuchhaus','#d08c1d','#ffffff'),
 ('bio5','Biologie 5/6','Schulbuchhaus','#4d7c2a','#ffffff')]:
    b=Image.new('RGB',(400,560),f1); d=ImageDraw.Draw(b)
    d.rectangle((0,430,400,560),fill=f2); d.rectangle((28,28,372,32),fill=f2)
    # Ein Wort bleibt ganz, und die breiteste Zeile endet am Rand: Die Schrift wird so weit kleiner, bis sie passt.
    y=70; zeilen=textwrap.wrap(titel,11,break_long_words=False); g=58
    while max(d.textlength(z,font=schrift(g)) for z in zeilen)>336: g-=2
    for z in zeilen: d.text((32,y),z,font=schrift(g),fill=f2); y+=72
    d.text((32,470),autor,font=schrift(34),fill=f1); b.save(f'{ziel}/muster-{name}.png')

// Die Farben, in denen die Signaturetiketten eines Fachs gedruckt werden können: die Hauptreihe
// der Palette, aus der Gmail die Farbe eines Labels wählen lässt (Gmail API, Label color: „Only
// the following predefined set of color values are allowed“), dazu Grau aus derselben Palette.
// Es sind Werte des Drucks, keine Farbrollen der Oberfläche; der Server druckt sie, wie sie hier
// stehen (internal/pdf/etikett_signatur.go).
export const ETIKETT_FARBEN = [
	{ wert: '#fb4c2f', name: 'Rot' },
	{ wert: '#ffad47', name: 'Orange' },
	{ wert: '#fad165', name: 'Gelb' },
	{ wert: '#16a766', name: 'Grün' },
	{ wert: '#43d692', name: 'Hellgrün' },
	{ wert: '#4a86e8', name: 'Blau' },
	{ wert: '#a479e2', name: 'Lila' },
	{ wert: '#f691b3', name: 'Rosa' },
	{ wert: '#999999', name: 'Grau' }
];

/** Der Name einer Etikettfarbe; ein Wert außerhalb der Palette steht für sich. @param {string} wert */
export function farbName(wert) {
	return ETIKETT_FARBEN.find((f) => f.wert === wert)?.name ?? wert;
}

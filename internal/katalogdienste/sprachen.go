package katalogdienste

import "strings"

// sprachNamen nennt zu den Codes der Quellen die deutschen Namen der Sprachen, die in einer
// Schulbibliothek vorkommen: dreistellig nach ISO 639-2/B aus der DNB, zweistellig nach ISO 639-1 aus
// Google Books. Latein heißt „Lateinisch“ wie bei den Titeln aus der bisherigen Bibliothekssoftware,
// damit eine Sprache im Katalog ein Wort hat; „latein“ findet beide.
var sprachNamen = map[string]string{
	"ger": "Deutsch", "de": "Deutsch",
	"eng": "Englisch", "en": "Englisch",
	"fre": "Französisch", "fr": "Französisch",
	"spa": "Spanisch", "es": "Spanisch",
	"lat": "Lateinisch", "la": "Lateinisch",
	"tur": "Türkisch", "tr": "Türkisch",
	"ara": "Arabisch", "ar": "Arabisch",
	"rus": "Russisch", "ru": "Russisch",
	"ukr": "Ukrainisch", "uk": "Ukrainisch",
	"ita": "Italienisch", "it": "Italienisch",
	"pol": "Polnisch", "pl": "Polnisch",
	"dan": "Dänisch", "da": "Dänisch",
	"dut": "Niederländisch", "nl": "Niederländisch",
	"gre": "Griechisch", "el": "Griechisch",
	"grc": "Altgriechisch",
	"por": "Portugiesisch", "pt": "Portugiesisch",
	"hun": "Ungarisch", "hu": "Ungarisch",
	"alb": "Albanisch", "sq": "Albanisch",
	"rum": "Rumänisch", "ro": "Rumänisch",
	"bul": "Bulgarisch", "bg": "Bulgarisch",
	"hrv": "Kroatisch", "hr": "Kroatisch",
	"srp": "Serbisch", "sr": "Serbisch",
	"bos": "Bosnisch", "bs": "Bosnisch",
	"mac": "Mazedonisch", "mk": "Mazedonisch",
	"slv": "Slowenisch", "sl": "Slowenisch",
	"slo": "Slowakisch", "sk": "Slowakisch",
	"cze": "Tschechisch", "cs": "Tschechisch",
	"swe": "Schwedisch", "sv": "Schwedisch",
	"nor": "Norwegisch", "no": "Norwegisch",
	"fin": "Finnisch", "fi": "Finnisch",
	"ice": "Isländisch", "is": "Isländisch",
	"cat": "Katalanisch", "ca": "Katalanisch",
	"kur": "Kurdisch", "ku": "Kurdisch",
	"per": "Persisch", "fa": "Persisch",
	"pus": "Paschtu", "ps": "Paschtu",
	"heb": "Hebräisch", "he": "Hebräisch",
	"arm": "Armenisch", "hy": "Armenisch",
	"geo": "Georgisch", "ka": "Georgisch",
	"hin": "Hindi", "hi": "Hindi",
	"urd": "Urdu", "ur": "Urdu",
	"vie": "Vietnamesisch", "vi": "Vietnamesisch",
	"chi": "Chinesisch", "zh": "Chinesisch",
	"jpn": "Japanisch", "ja": "Japanisch",
	"kor": "Koreanisch", "ko": "Koreanisch",
	"tir": "Tigrinya", "ti": "Tigrinya",
	"som": "Somali", "so": "Somali",
	"gmh": "Mittelhochdeutsch",
	"goh": "Althochdeutsch",
	"nds": "Niederdeutsch",
	"epo": "Esperanto", "eo": "Esperanto",
}

// spracheAusCodes liefert die Namen in der Reihenfolge der Quelle, getrennt wie am Titel
// (sprachen_normalform in schema.sql), jeden einmal. Ein Code ohne Namen bleibt weg: Er stünde sonst
// als Kürzel im Katalog.
func spracheAusCodes(codes []string) string {
	var namen []string
	gesehen := map[string]bool{}
	for _, code := range codes {
		// Google hängt an manche Sprache das Land an („pt-BR“).
		grund, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(code)), "-")
		if name := sprachNamen[grund]; name != "" && !gesehen[name] {
			gesehen[name] = true
			namen = append(namen, name)
		}
	}
	return strings.Join(namen, ", ")
}

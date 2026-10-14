package main

// stilBestand nennt je Paket, was docs/STIL.md noch nicht folgt. Ein Paket ohne Zeile ist
// fertig; die Zahlen sinken mit jedem umgestellten Paket und steigen nie.
var stilBestand = map[string]stilZahl{
	".":                      {Fach: 1, Verb: 4, Kuerzel: 0, Datei: 0, Datum: 4},
	"api":                    {Fach: 14, Verb: 15, Kuerzel: 0, Datei: 4, Datum: 25},
	"api/benutzer":           {Fach: 19, Verb: 9, Kuerzel: 0, Datei: 6, Datum: 6},
	"api/bestellung":         {Fach: 45, Verb: 17, Kuerzel: 0, Datei: 11, Datum: 6},
	"api/druck":              {Fach: 20, Verb: 6, Kuerzel: 0, Datei: 1, Datum: 4},
	"api/inventurlauf":       {Fach: 32, Verb: 6, Kuerzel: 0, Datei: 1, Datum: 0},
	"api/katalog":            {Fach: 68, Verb: 43, Kuerzel: 2, Datei: 15, Datum: 17},
	"api/lernmittel":         {Fach: 13, Verb: 7, Kuerzel: 27, Datei: 1, Datum: 7},
	"api/leser":              {Fach: 36, Verb: 22, Kuerzel: 12, Datei: 12, Datum: 23},
	"api/mahnwesen":          {Fach: 21, Verb: 13, Kuerzel: 0, Datei: 4, Datum: 6},
	"api/portal":             {Fach: 18, Verb: 11, Kuerzel: 1, Datei: 1, Datum: 5},
	"api/schaden":            {Fach: 20, Verb: 9, Kuerzel: 0, Datei: 5, Datum: 6},
	"api/system":             {Fach: 37, Verb: 15, Kuerzel: 0, Datei: 6, Datum: 4},
	"api/theke":              {Fach: 38, Verb: 11, Kuerzel: 0, Datei: 4, Datum: 12},
	"api/tuer":               {Fach: 12, Verb: 4, Kuerzel: 0, Datei: 1, Datum: 5},
	"apierrors":              {Fach: 3, Verb: 5, Kuerzel: 0, Datei: 0, Datum: 2},
	"auth":                   {Fach: 30, Verb: 10, Kuerzel: 0, Datei: 3, Datum: 13},
	"cmd/altsoftware-altbestand": {Fach: 0, Verb: 0, Kuerzel: 0, Datei: 0, Datum: 1},
	"cmd/altsoftware-import":     {Fach: 0, Verb: 0, Kuerzel: 0, Datei: 0, Datum: 1},
	"cmd/migrate":            {Fach: 1, Verb: 10, Kuerzel: 0, Datei: 0, Datum: 0},
	"cmd/seed":               {Fach: 2, Verb: 4, Kuerzel: 0, Datei: 0, Datum: 1},
	"cmd/stresstest":         {Fach: 4, Verb: 2, Kuerzel: 0, Datei: 0, Datum: 0},
	"db":                     {Fach: 5, Verb: 5, Kuerzel: 0, Datei: 0, Datum: 13},
	"inventur":               {Fach: 59, Verb: 48, Kuerzel: 1, Datei: 9, Datum: 45},
	"jobs":                   {Fach: 4, Verb: 16, Kuerzel: 0, Datei: 1, Datum: 25},
	"mailservice":            {Fach: 3, Verb: 2, Kuerzel: 0, Datei: 0, Datum: 5},
	"pdf":                    {Fach: 16, Verb: 26, Kuerzel: 3, Datei: 0, Datum: 8},
	"sse":                    {Fach: 1, Verb: 0, Kuerzel: 0, Datei: 0, Datum: 0},
}

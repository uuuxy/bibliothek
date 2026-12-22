package repository

// Die automatische Sperre der Ehemaligen hat ein Präfix und eine Uhr
// (pruefung/abgaenger_sperre_ratsche_test.go). Vier Wege machen einen Schüler zum Ehemaligen:
// der LUSD-Import (internal/lusd/anwenden.go) und die Übernahme aus der bisherigen Bibliothekssoftware (internal/altsoftware), beide
// über SperreAbgaenger, die Versetzung (schuljahreswechsel.go) und mittelbar das Zusammenführen.
// Zwei Wege heben die Sperre wieder auf, auch wenn noch ein Buch oder eine Forderung offen ist: die
// Rückkehr per Import und das Zusammenführen. Sie erkennen die Automatik am Präfix des Sperrgrunds;
// eine Sperre von Hand bleibt stehen, auch wenn jemand denselben Text eingibt. Schriebe ein Weg einen
// anderen Text, erkennte die Rückkehr ihn nicht, und der Schüler käme aktiv, aber gesperrt zurück.
const (
	AbgaengerSperrPraefix = "Automatisierte Ehemaligen-Sperre"

	// AbgaengerSperrgrund ist der Grund jedes Ehemaligen, gleich welcher Weg ihn dazu gemacht
	// hat. Er nennt keinen Zustand, der sich ändert: „wegen offener Vorgänge" stünde nach der
	// letzten Rückgabe falsch in der Akte.
	AbgaengerSperrgrund = AbgaengerSperrPraefix

	// sqlAbgaengerSperreAutomatisch ist das Prädikat, an dem SQL die Automatik erkennt.
	sqlAbgaengerSperreAutomatisch = "(NOT COALESCE(is_manually_blocked, false) AND block_reason LIKE '" + AbgaengerSperrPraefix + "%')"
)

// KlasseEhemalige ist die Klasse eines Ehemaligen, dessen letzte Klasse nicht bekannt ist: So kommt,
// wen die bisherige Bibliothekssoftware als abgegangen führt. Alle anderen behalten ihre letzte Klasse.
const KlasseEhemalige = "ABG"

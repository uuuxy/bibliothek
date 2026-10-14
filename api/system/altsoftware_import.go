package system

import (
	"bibliothek/pkg/xlsxgrenze"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"bibliothek/api/tuer"
	"bibliothek/apierrors"
	"bibliothek/auth"
	"bibliothek/internal/service"
	"bibliothek/pkg/clientip"
	"bibliothek/pkg/closeutil"
	"bibliothek/repository"

	"github.com/xuri/excelize/v2"
)

// Audit-/Log-Quellen.
const altsoftwareImportSource = "altsoftware import file"

// AltsoftwareImportResponse meldet zurück, was ein Altsoftware-Import bewegt hat. Die Zähler
// tragen omitempty, weil je nach Dateiart nur ein Teil davon gefüllt wird: Das
// Katalogisat-XML bringt Titel, die Bestands-CSV bringt Exemplare.
type AltsoftwareImportResponse struct {
	NewTitles      int    `json:"new_titles_count,omitempty"`
	ImportedCopies int    `json:"imported_copies_count,omitempty"`
	UpdatedTitles  int    `json:"updated_titles_count,omitempty"`
	Type           string `json:"type"` // "csv", "xml" or "xlsx"
}

// leseUploadInhalt begrenzt, parst und liest die hochgeladene Datei. Bei Fehler
// wird bereits geantwortet und ok=false zurückgegeben.
func (s *Tueren) leseUploadInhalt(w http.ResponseWriter, r *http.Request, maxBytes int64) (content []byte, filename string, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		apierrors.SendHTTPError(w, http.StatusBadRequest, err)
		return nil, "", false
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusBadRequest, err)
		return nil, "", false
	}
	defer closeutil.Schliesse(file, altsoftwareImportSource)

	content, err = io.ReadAll(file)
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return nil, "", false
	}
	return content, fileHeader.Filename, true
}

// istAltsoftwareXML erkennt ein MAB2-XML-Katalogisat an Endung oder Inhalt.
func istAltsoftwareXML(filename, contentStr string) bool {
	lowerName := strings.ToLower(filename)
	lowerContent := strings.ToLower(contentStr)
	return strings.HasSuffix(lowerName, ".xml") ||
		strings.Contains(lowerContent, "<?xml") ||
		strings.Contains(lowerContent, "<katalogisat")
}

// leseTabellarischeDaten liest die Zeilen aus einer XLSX- oder CSV-Datei.
func leseTabellarischeDaten(filename string, content []byte, contentStr string) (rows [][]string, isXLSX bool, err error) {
	if strings.HasSuffix(strings.ToLower(filename), ".xlsx") {
		rows, err := xlsxgrenze.LeseMappe(bytes.NewReader(content), func(f *excelize.File) ([][]string, error) {
			sheetName := f.GetSheetName(f.GetActiveSheetIndex())
			return f.GetRows(sheetName, excelize.Options{RawCellValue: true})
		})
		switch {
		case xlsxgrenze.IstUnlesbar(err):
			return nil, true, fmt.Errorf("failed to open excel file: %w", err)
		case err != nil:
			return nil, true, fmt.Errorf("failed to get excel rows: %w", err)
		}
		return rows, true, nil
	}

	reader := csv.NewReader(strings.NewReader(contentStr))
	reader.Comma = service.ImportTrennzeichen(contentStr)
	reader.LazyQuotes = true
	rows, err = reader.ReadAll()
	if err != nil {
		return nil, false, fmt.Errorf("failed to read csv content: %w", err)
	}
	return rows, false, nil
}

// importHeaderMitPflichtspalten baut die Spaltenzuordnung und prüft die
// Pflichtspalten (Titel, Barcode).
func importHeaderMitPflichtspalten(rows [][]string) (map[string]int, error) {
	if len(rows) < 1 {
		return nil, fmt.Errorf("empty file")
	}
	headerMap := service.ImportKopfzeile(rows[0])
	if _, ok := headerMap["titel"]; !ok {
		return nil, fmt.Errorf("missing required column: titel")
	}
	if _, ok := headerMap["barcode"]; !ok {
		return nil, fmt.Errorf("missing required column: barcode/exemplarnummer")
	}
	return headerMap, nil
}

// logImportAudit schreibt einen Audit-Log-Eintrag, sofern ein Nutzer im Kontext ist.
func (s *Tueren) logImportAudit(r *http.Request, aktion, details string) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		return
	}
	s.SchreibeAdminProtokoll(r.Context(), claims.UserID, aktion, clientip.AusAnfrage(r), details)
}

// verarbeiteAltsoftwareXML importiert ein MAB2-XML-Katalogisat und antwortet.
// Eine Datei, die kein Katalogisat ist (z. B. Schlagwort-/Systematik-Export),
// ist ein Nutzer-Formatfehler und wird als 400 gemeldet, nicht als 500.
func (s *Tueren) verarbeiteAltsoftwareXML(w http.ResponseWriter, r *http.Request, content []byte) {
	importSvc := service.NewImportDienst(repository.NewKatalogAbfragen(s.DB.Pool), s.DB.Pool)
	importedCount, err := importSvc.ImportiereAltsoftwareXML(r.Context(), bytes.NewReader(content))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrKeinKatalogisat) {
			status = http.StatusBadRequest
		}
		apierrors.SendHTTPError(w, status, err)
		return
	}

	s.logImportAudit(r, "ALTSOFTWARE_IMPORT", fmt.Sprintf(`{"updated_titles":%d,"type":"xml"}`, importedCount))

	// Typisierte Antwort wie CSV/XLSX (Sweep 01.09.2026, Fund A2): Vorher
	// antwortete NUR dieser Zweig mit einer losen Map — das Struct-Feld
	// UpdatedTitles wurde nirgends gesetzt, und jede Vereinheitlichung hätte
	// den Zähler still verschluckt (omitempty auf int 0 entfernt den Schlüssel,
	// das Widget zeigte "undefined bestehende Titel"). Die Zusatzschlüssel der
	// Map (imported_count, message) las kein Konsument (gegengeprüft).
	tuer.AntworteJSON(w, http.StatusOK, AltsoftwareImportResponse{
		UpdatedTitles: importedCount,
		Type:          "xml",
	})
}

// AltsoftwareImportHandler nimmt eine Altsoftware-Ausgabedatei entgegen und verzweigt anhand der
// Dateiendung auf den passenden Leser (CSV, MAB2-XML, XLSX). Die Grenze von 100 MB ist
// bewusst großzügig: Das Katalogisat der Schule liegt bei rund 14.000 Titeln.
func (s *Tueren) AltsoftwareImportHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content, filename, ok := s.leseUploadInhalt(w, r, 100<<20) // 100 MB limit
		if !ok {
			return
		}

		contentStr := string(content)
		if istAltsoftwareXML(filename, contentStr) {
			s.verarbeiteAltsoftwareXML(w, r, content)
			return
		}

		rows, isXLSX, err := leseTabellarischeDaten(filename, content, contentStr)
		if err != nil {
			apierrors.SendHTTPError(w, http.StatusBadRequest, err)
			return
		}

		headerMap, err := importHeaderMitPflichtspalten(rows)
		if err != nil {
			apierrors.SendHTTPError(w, http.StatusBadRequest, err)
			return
		}

		importSvc := service.NewImportDienst(repository.NewKatalogAbfragen(s.DB.Pool), s.DB.Pool)
		newTitlesCount, importedCopiesCount, err := importSvc.ImportiereZeilen(r.Context(), rows, headerMap)
		if err != nil {
			apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
			return
		}

		s.logImportAudit(r, "ALTSOFTWARE_IMPORT", fmt.Sprintf(`{"new_titles":%d,"imported_copies":%d}`, newTitlesCount, importedCopiesCount))

		importType := "csv"
		if isXLSX {
			importType = "xlsx"
		}

		tuer.AntworteJSON(w, http.StatusOK, AltsoftwareImportResponse{
			NewTitles:      newTitlesCount,
			ImportedCopies: importedCopiesCount,
			Type:           importType,
		})
	}
}

// BestandImportHandler verarbeitet den Upload der finalen Bestands-CSV.
//
// Er nutzt denselben robusten Pfad wie der Altsoftware-Import (Trennzeichen-Erkennung,
// namensbasiertes Spalten-Mapping, Titel-Dedup über ImportiereZeilen). Dadurch ist es
// egal, ob die Datei Komma- oder Semikolon-getrennt ist bzw. die Zustand-Spalte
// enthält — ein Formatfehler des Nutzers wird als 400 (nicht 500) gemeldet.
func (s *Tueren) BestandImportHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		apierrors.SendHTTPError(w, http.StatusBadRequest, err)
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("keine Datei hochgeladen"))
		return
	}
	defer closeutil.Schliesse(file, altsoftwareImportSource)

	if !strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".csv") {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("es werden nur CSV-Dateien akzeptiert"))
		return
	}

	content, err := io.ReadAll(file)
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}
	contentStr := string(content)

	reader := csv.NewReader(strings.NewReader(contentStr))
	reader.Comma = service.ImportTrennzeichen(contentStr)
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("CSV konnte nicht gelesen werden: %w", err))
		return
	}
	if len(rows) < 2 {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("die CSV enthält keine Datenzeilen"))
		return
	}

	headerMap := service.ImportKopfzeile(rows[0])
	if _, ok := headerMap["titel"]; !ok {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("pflichtspalte fehlt: Titel"))
		return
	}
	if _, ok := headerMap["barcode"]; !ok {
		apierrors.SendHTTPError(w, http.StatusBadRequest, fmt.Errorf("pflichtspalte fehlt: Barcode/Exemplarnummer"))
		return
	}

	bookRepo := repository.NewKatalogAbfragen(s.DB.Pool)
	importSvc := service.NewImportDienst(bookRepo, s.DB.Pool)

	newTitles, importedCopies, err := importSvc.ImportiereZeilen(r.Context(), rows, headerMap)
	if err != nil {
		apierrors.SendHTTPError(w, http.StatusInternalServerError, err)
		return
	}

	if claims, ok := auth.GetClaims(r.Context()); ok {
		details := fmt.Sprintf(`{"new_titles":%d,"imported_copies":%d}`, newTitles, importedCopies)
		s.SchreibeAdminProtokoll(r.Context(), claims.UserID, "BESTAND_IMPORT", clientip.AusAnfrage(r), details)
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]interface{}{
		"new_titles_count":      newTitles,
		"imported_copies_count": importedCopies,
		"message":               "Bestands-CSV erfolgreich importiert",
	})
}

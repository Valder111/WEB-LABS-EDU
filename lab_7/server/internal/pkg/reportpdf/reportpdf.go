package reportpdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// ASCII-only font (Helvetica). Non-ASCII runes become '?'.
func esc(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r < 127 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(' ')
		} else {
			b.WriteRune('?')
		}
	}
	return b.String()
}

// EquipmentByStatusPDF — таблица оборудования по статусам (Helvetica, только ASCII для имён статусов).
func EquipmentByStatusPDF(title string, statuses []string, counts []int) ([]byte, error) {
	if len(statuses) != len(counts) {
		return nil, fmt.Errorf("reportpdf: statuses and counts length mismatch")
	}
	if title == "" {
		title = "Equipment by status"
	}
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(esc(title), false)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 14)
	pdf.Cell(0, 8, esc(title))
	pdf.Ln(10)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, esc(fmt.Sprintf("Generated: %s", time.Now().UTC().Format(time.RFC3339))))
	pdf.Ln(8)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetFillColor(230, 230, 230)
	pdf.CellFormat(80, 8, "Status", "1", 0, "L", true, 0, "")
	pdf.CellFormat(40, 8, "Count", "1", 0, "R", true, 0, "")
	pdf.Ln(-1)
	pdf.SetFont("Helvetica", "", 11)
	fill := false
	for i := range statuses {
		f := fill
		if f {
			pdf.SetFillColor(248, 248, 248)
		}
		pdf.CellFormat(80, 7, esc(statuses[i]), "LR", 0, "L", f, 0, "")
		pdf.CellFormat(40, 7, fmt.Sprintf("%d", counts[i]), "LR", 0, "R", f, 0, "")
		pdf.Ln(-1)
		fill = !fill
	}
	pdf.CellFormat(120, 0, "", "T", 0, "C", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// LaborantLoadPDF — нагрузка по пользователям.
func LaborantLoadPDF(title string, userIDs []uint, usernames []string, doneCounts []int, cancelledCounts []int) ([]byte, error) {
	n := len(userIDs)
	if n != len(usernames) || n != len(doneCounts) || n != len(cancelledCounts) {
		return nil, fmt.Errorf("reportpdf: row slice length mismatch")
	}
	if title == "" {
		title = "Laborant workload"
	}
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(esc(title), false)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 14)
	pdf.Cell(0, 8, esc(title))
	pdf.Ln(10)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, esc(fmt.Sprintf("Generated: %s", time.Now().UTC().Format(time.RFC3339))))
	pdf.Ln(8)

	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(230, 230, 230)
	pdf.CellFormat(15, 8, "ID", "1", 0, "R", true, 0, "")
	pdf.CellFormat(60, 8, "User", "1", 0, "L", true, 0, "")
	pdf.CellFormat(35, 8, "Done", "1", 0, "R", true, 0, "")
	pdf.CellFormat(35, 8, "Cancelled", "1", 0, "R", true, 0, "")
	pdf.Ln(-1)

	pdf.SetFont("Helvetica", "", 9)
	fill := false
	for i := 0; i < n; i++ {
		f := fill
		if f {
			pdf.SetFillColor(248, 248, 248)
		}
		pdf.CellFormat(15, 6, fmt.Sprintf("%d", userIDs[i]), "LR", 0, "R", f, 0, "")
		pdf.CellFormat(60, 6, esc(usernames[i]), "LR", 0, "L", f, 0, "")
		pdf.CellFormat(35, 6, fmt.Sprintf("%d", doneCounts[i]), "LR", 0, "R", f, 0, "")
		pdf.CellFormat(35, 6, fmt.Sprintf("%d", cancelledCounts[i]), "LR", 0, "R", f, 0, "")
		pdf.Ln(-1)
		fill = !fill
	}
	pdf.CellFormat(145, 0, "", "T", 0, "C", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

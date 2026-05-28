package qrlabelpdf

import (
	"bytes"
	"fmt"
	"math"
	"strconv"

	"github.com/jung-kurt/gofpdf"
)

const (
	LabelWidthMM  = 50
	LabelHeightMM = 40
)

// LabelData — данные одной печатной этикетки.
type LabelData struct {
	InventNumber  int
	FactoryNumber string
	QRPNG         []byte
}

func inventLine(n int) string {
	return "Инв. № " + strconv.Itoa(n)
}

func factoryLine(factory string) string {
	return "Завод. № " + factory
}

// SingleLabelPDF — одна страница 50×40 мм.
func SingleLabelPDF(label LabelData) ([]byte, error) {
	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		UnitStr: "mm",
		Size:    gofpdf.SizeType{Wd: LabelWidthMM, Ht: LabelHeightMM},
	})
	pdf.SetMargins(2, 2, 2)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()
	registerDejaVu(pdf)
	if err := drawLabel(pdf, 2, 2, LabelWidthMM-4, LabelHeightMM-4, label, 0); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GridLabelsPDF — A4 с сеткой этикеток 50×40 мм.
func GridLabelsPDF(sheetTitle string, labels []LabelData) ([]byte, error) {
	if len(labels) == 0 {
		return nil, fmt.Errorf("qrlabelpdf: no labels")
	}

	const (
		pageW  = 210.0
		pageH  = 297.0
		margin = 10.0
		gap    = 2.0
		cellW  = LabelWidthMM
		cellH  = LabelHeightMM
	)
	cols := int(math.Floor((pageW - 2*margin + gap) / (cellW + gap)))
	if cols < 1 {
		cols = 1
	}
	rows := int(math.Floor((pageH - 2*margin + gap) / (cellH + gap)))
	if rows < 1 {
		rows = 1
	}
	perPage := cols * rows

	pdf := gofpdf.New("P", "mm", "A4", "")
	if sheetTitle != "" {
		pdf.SetTitle(sheetTitle, false)
	}
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, 0)
	registerDejaVu(pdf)

	for i, label := range labels {
		if i%perPage == 0 {
			pdf.AddPage()
		}
		idx := i % perPage
		col := idx % cols
		row := idx / cols
		x := margin + float64(col)*(cellW+gap)
		y := margin + float64(row)*(cellH+gap)
		if err := drawLabel(pdf, x, y, cellW, cellH, label, i); err != nil {
			return nil, fmt.Errorf("label %d: %w", i, err)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawLabel(pdf *gofpdf.Fpdf, x, y, w, h float64, label LabelData, seq int) error {
	pdf.SetDrawColor(180, 180, 180)
	pdf.Rect(x, y, w, h, "D")

	pad := 1.5
	innerX := x + pad
	innerY := y + pad
	innerW := w - 2*pad
	lineH := 4.5

	pdf.SetFont("DejaVu", "", 8)
	pdf.SetXY(innerX, innerY)
	pdf.CellFormat(innerW, lineH, inventLine(label.InventNumber), "", 1, "L", false, 0, "")

	pdf.SetXY(innerX, innerY+lineH)
	pdf.CellFormat(innerW, lineH, factoryLine(label.FactoryNumber), "", 1, "L", false, 0, "")

	qrTop := innerY + 2*lineH + 0.5
	qrSpaceH := h - (qrTop - y) - pad
	qrSize := qrSpaceH
	if qrSize > innerW {
		qrSize = innerW
	}
	if qrSize < 8 {
		qrSize = 8
	}
	qrX := innerX + (innerW-qrSize)/2

	if len(label.QRPNG) == 0 {
		return fmt.Errorf("empty QR image")
	}
	imgName := fmt.Sprintf("qr-%d-%d", label.InventNumber, seq)
	opt := gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	pdf.RegisterImageOptionsReader(imgName, opt, bytes.NewReader(label.QRPNG))
	if pdf.Err() {
		return pdf.Error()
	}
	pdf.Image(imgName, qrX, qrTop, qrSize, qrSize, false, "", 0, "")
	if pdf.Err() {
		return pdf.Error()
	}
	return nil
}

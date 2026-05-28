package qrlabelpdf

import (
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestSingleLabelPDF(t *testing.T) {
	qr, err := qrcode.Encode("http://localhost:5173/equipment/instance/1", qrcode.Medium, 128)
	if err != nil {
		t.Fatal(err)
	}
	b, err := SingleLabelPDF(LabelData{InventNumber: 1001, FactoryNumber: "", QRPNG: qr})
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 500 || b[0] != '%' {
		t.Fatalf("unexpected pdf: len=%d magic=%q", len(b), b[:min(4, len(b))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

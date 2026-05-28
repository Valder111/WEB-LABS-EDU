package qrlabelpdf

import (
	_ "embed"
	"sync"

	"github.com/jung-kurt/gofpdf"
)

//go:embed fonts/DejaVuSans.ttf
var dejaVuSansTTF []byte

var (
	fontOnce sync.Once
	fontData []byte
)

func dejaVuFontBytes() []byte {
	fontOnce.Do(func() {
		fontData = append([]byte(nil), dejaVuSansTTF...)
	})
	return fontData
}

func registerDejaVu(pdf *gofpdf.Fpdf) {
	pdf.AddUTF8FontFromBytes("DejaVu", "", dejaVuFontBytes())
	pdf.SetFont("DejaVu", "", 8)
}

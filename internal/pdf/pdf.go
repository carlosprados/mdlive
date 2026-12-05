// Package pdf writes a PDF of whole-page pictures: the screens of a
// presentation, one per page. JPEG goes in as it is (DCTDecode), so nothing
// is decoded or recompressed and the file is the pictures plus a few
// hundred bytes.
package pdf

import (
	"bytes"
	"fmt"
	"image/jpeg"
)

// Images is a PDF with one page per JPEG, each page w × h points.
func Images(pics [][]byte, w, h float64) ([]byte, error) {
	var b bytes.Buffer
	var offs []int
	obj := func(body string, stream []byte) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s", len(offs), body)
		if stream != nil {
			b.WriteString("\nstream\n")
			b.Write(stream)
			b.WriteString("\nendstream")
		}
		b.WriteString("\nendobj\n")
	}
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	// 1 catalog, 2 pages; each page then takes three: page, content, image.
	kids := ""
	for i := range pics {
		kids += fmt.Sprintf("%d 0 R ", 3+3*i)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>", nil)
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, len(pics)), nil)
	for i, pic := range pics {
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(pic))
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i+1, err)
		}
		n := 3 + 3*i
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %g %g] /Contents %d 0 R /Resources << /XObject << /I %d 0 R >> >> >>", w, h, n+1, n+2), nil)
		draw := []byte(fmt.Sprintf("q %g 0 0 %g 0 0 cm /I Do Q", w, h))
		obj(fmt.Sprintf("<< /Length %d >>", len(draw)), draw)
		obj(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>", cfg.Width, cfg.Height, len(pic)), pic)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes(), nil
}

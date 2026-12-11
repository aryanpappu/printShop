// Package ppsheet lays out passport-size (PP) photos on A4 sheets as a
// print-ready PDF: every photo exactly 35 × 45 mm, with cut marks around the
// grid, so staff print it at 100% scale and cut along the marks.
package ppsheet

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"strings"

	_ "golang.org/x/image/webp"

	"golang.org/x/image/draw"
)

// Photo size and sheet layout, in millimetres.
const (
	PhotoWidthMM  = 35.0
	PhotoHeightMM = 45.0
	gapMM         = 3.0
	columns       = 4
	topMarginMM   = 28.0
	markLengthMM  = 5.0
	markOffsetMM  = 2.0
	a4WidthMM     = 210.0
	a4HeightMM    = 297.0
	// dpi is the resolution the photo is resampled to: 35 mm is 413 pixels.
	dpi = 300
)

// PerSheetChoices are the layouts customers can pick: 8 photos (two rows)
// or 16 (four rows) on one A4 sheet.
var PerSheetChoices = []int64{8, 16}

// MaxSheets is the most sheets one order may ask for.
const MaxSheets = 10

// MaxPixels refuses photos too large to decode safely for one sheet.
const MaxPixels = 40_000_000

// ErrTooLarge means the photo has more than MaxPixels pixels.
var ErrTooLarge = errors.New("ppsheet: the photo is too large")

// Sheet describes one PP photo job.
type Sheet struct {
	// PerSheet is 8 or 16.
	PerSheet int
	// Sheets is how many A4 pages to print.
	Sheets int
	// Label is a short line printed above the grid, such as the order code.
	// Characters outside printable ASCII are left out.
	Label string
}

// Write decodes the photo (JPEG, PNG or WebP), turns it upright by its EXIF
// orientation, crops its centre to 35:45, and writes the sheets as a PDF.
func Write(w io.Writer, photo io.Reader, sheet Sheet) error {
	if sheet.PerSheet != 8 && sheet.PerSheet != 16 {
		return fmt.Errorf("ppsheet: %d photos per sheet isn't a layout", sheet.PerSheet)
	}
	if sheet.Sheets < 1 || sheet.Sheets > MaxSheets {
		return fmt.Errorf("ppsheet: %d sheets is out of range", sheet.Sheets)
	}

	data, err := io.ReadAll(io.LimitReader(photo, 64<<20))
	if err != nil {
		return fmt.Errorf("ppsheet: read photo: %w", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("ppsheet: read photo: %w", err)
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return ErrTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("ppsheet: decode photo: %w", err)
	}
	img = Orient(img, Orientation(data))

	jpegData, width, height, err := passportJPEG(img)
	if err != nil {
		return err
	}

	pdf := writePDF(jpegData, width, height, sheet)
	_, err = w.Write(pdf)

	return err
}

// passportJPEG crops the photo's centre to 35:45 and resamples it to 300 dpi
// at that size, on white where the photo is transparent.
func passportJPEG(img image.Image) ([]byte, int, int, error) {
	// 413 x 531 pixels.
	width, height := pixels(PhotoWidthMM), pixels(PhotoHeightMM)

	bounds := img.Bounds()
	crop := bounds
	// Compare aspect ratios without floats: w/h against 35/45.
	if bounds.Dx()*45 > bounds.Dy()*35 {
		cropWidth := bounds.Dy() * 35 / 45
		crop.Min.X = bounds.Min.X + (bounds.Dx()-cropWidth)/2
		crop.Max.X = crop.Min.X + cropWidth
	} else {
		cropHeight := bounds.Dx() * 45 / 35
		crop.Min.Y = bounds.Min.Y + (bounds.Dy()-cropHeight)/2
		crop.Max.Y = crop.Min.Y + cropHeight
	}
	if crop.Dx() < 1 || crop.Dy() < 1 {
		return nil, 0, 0, errors.New("ppsheet: the photo is too small")
	}

	out := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(out, out.Bounds(), img, crop, draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 92}); err != nil {
		return nil, 0, 0, fmt.Errorf("ppsheet: encode photo: %w", err)
	}

	return buf.Bytes(), width, height, nil
}

func mm(v float64) float64 { return v * 72 / 25.4 }

func pixels(lengthMM float64) int { return int(lengthMM / 25.4 * dpi) }

// Layout returns the bottom-left corner, in millimetres from the page's
// bottom-left, of each photo on a sheet of perSheet photos.
func Layout(perSheet int) [][2]float64 {
	rows := perSheet / columns
	gridWidth := columns*PhotoWidthMM + (columns-1)*gapMM
	left := (a4WidthMM - gridWidth) / 2
	top := a4HeightMM - topMarginMM

	corners := make([][2]float64, 0, perSheet)
	for row := range rows {
		for col := range columns {
			x := left + float64(col)*(PhotoWidthMM+gapMM)
			y := top - float64(row+1)*PhotoHeightMM - float64(row)*gapMM
			corners = append(corners, [2]float64{x, y})
		}
	}

	return corners
}

// content draws one sheet: the photos and the cut marks around the grid.
func content(perSheet int, label string) []byte {
	var b bytes.Buffer
	corners := Layout(perSheet)
	w, h := mm(PhotoWidthMM), mm(PhotoHeightMM)
	for _, c := range corners {
		fmt.Fprintf(&b, "q %.3f 0 0 %.3f %.3f %.3f cm /Im1 Do Q\n", w, h, mm(c[0]), mm(c[1]))
	}

	rows := perSheet / columns
	left := corners[0][0]
	right := left + columns*PhotoWidthMM + (columns-1)*gapMM
	top := a4HeightMM - topMarginMM
	bottom := top - float64(rows)*PhotoHeightMM - float64(rows-1)*gapMM

	b.WriteString("0.3 w 0 G\n")
	line := func(x1, y1, x2, y2 float64) {
		fmt.Fprintf(&b, "%.3f %.3f m %.3f %.3f l S\n", mm(x1), mm(y1), mm(x2), mm(y2))
	}
	// Vertical marks above and below the grid at every photo's left and
	// right edge.
	for col := range columns {
		x := left + float64(col)*(PhotoWidthMM+gapMM)
		for _, edge := range []float64{x, x + PhotoWidthMM} {
			line(edge, top+markOffsetMM, edge, top+markOffsetMM+markLengthMM)
			line(edge, bottom-markOffsetMM, edge, bottom-markOffsetMM-markLengthMM)
		}
	}
	// Horizontal marks left and right of the grid at every photo's top and
	// bottom edge.
	for row := range rows {
		y := top - float64(row)*(PhotoHeightMM+gapMM)
		for _, edge := range []float64{y, y - PhotoHeightMM} {
			line(left-markOffsetMM, edge, left-markOffsetMM-markLengthMM, edge)
			line(right+markOffsetMM, edge, right+markOffsetMM+markLengthMM, edge)
		}
	}

	text := fmt.Sprintf("%d passport-size photos, 35 x 45 mm. Print at 100%% (actual size) and cut along the marks.", perSheet)
	if label = asciiOnly(label); label != "" {
		text = label + " - " + text
	}
	fmt.Fprintf(&b, "BT /F1 8 Tf %.3f %.3f Td (%s) Tj ET\n", mm(left-markOffsetMM-markLengthMM), mm(top+markOffsetMM+markLengthMM+4), pdfString(text))

	return b.Bytes()
}

func asciiOnly(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e {
			return -1
		}
		return r
	}, s)
	if len(s) > 60 {
		s = s[:60]
	}

	return strings.TrimSpace(s)
}

func pdfString(s string) string {
	return strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(s)
}

// writePDF builds the document by hand: one shared image, one shared page
// content stream and one page per sheet.
func writePDF(photo []byte, width, height int, sheet Sheet) []byte {
	var buf bytes.Buffer
	offsets := []int{}
	begin := func() int {
		offsets = append(offsets, buf.Len())
		n := len(offsets)
		fmt.Fprintf(&buf, "%d 0 obj\n", n)
		return n
	}

	buf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	// 1: catalog, 2: pages, 3: image, 4: font, 5: content, 6...: pages.
	firstPage := 6
	kids := make([]string, sheet.Sheets)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", firstPage+i)
	}

	begin()
	buf.WriteString("<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	begin()
	fmt.Fprintf(&buf, "<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", strings.Join(kids, " "), sheet.Sheets)
	begin()
	fmt.Fprintf(&buf, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n", width, height, len(photo))
	buf.Write(photo)
	buf.WriteString("\nendstream\nendobj\n")
	begin()
	buf.WriteString("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n")
	stream := content(sheet.PerSheet, sheet.Label)
	begin()
	fmt.Fprintf(&buf, "<< /Length %d >>\nstream\n", len(stream))
	buf.Write(stream)
	buf.WriteString("endstream\nendobj\n")
	for range sheet.Sheets {
		begin()
		fmt.Fprintf(&buf, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Im1 3 0 R >> /Font << /F1 4 0 R >> >> /Contents 5 0 R >>\nendobj\n", mm(a4WidthMM), mm(a4HeightMM))
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)

	return buf.Bytes()
}

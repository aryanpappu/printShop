package ppsheet_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"app/support/ppsheet"
)

func photo(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 200, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func pageCount(t *testing.T, pdf []byte) int {
	t.Helper()
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationStrict
	n, err := api.PageCount(context.Background(), bytes.NewReader(pdf), conf)
	if err != nil {
		t.Fatalf("the sheet isn't a valid PDF: %v", err)
	}

	return n
}

func TestASheetHasOnePagePerSheetAtExactSize(t *testing.T) {
	var out bytes.Buffer
	err := ppsheet.Write(&out, bytes.NewReader(photo(t, 600, 800)), ppsheet.Sheet{PerSheet: 16, Sheets: 3, Label: "Order AB12C"})
	if err != nil {
		t.Fatal(err)
	}

	if got := pageCount(t, out.Bytes()); got != 3 {
		t.Errorf("pages = %d, want 3", got)
	}
	// 35 x 45 mm is 99.213 x 127.559 points.
	if !strings.Contains(out.String(), "q 99.213 0 0 127.559 ") {
		t.Error("the photos aren't placed at 35 x 45 mm")
	}
	if got := strings.Count(out.String(), "/Im1 Do"); got != 16 {
		t.Errorf("one sheet draws %d photos, want 16", got)
	}
	if !strings.Contains(out.String(), "Order AB12C - 16 passport-size photos") {
		t.Error("the label is missing")
	}
}

func TestEightPhotosFitOnTwoRows(t *testing.T) {
	var out bytes.Buffer
	if err := ppsheet.Write(&out, bytes.NewReader(photo(t, 400, 300)), ppsheet.Sheet{PerSheet: 8, Sheets: 1}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "/Im1 Do"); got != 8 {
		t.Errorf("draws %d photos, want 8", got)
	}
	if pageCount(t, out.Bytes()) != 1 {
		t.Error("want one page")
	}
}

func TestTheGridStaysOnTheSheet(t *testing.T) {
	for _, per := range []int{8, 16} {
		for _, c := range ppsheet.Layout(per) {
			if c[0] < 10 || c[0]+ppsheet.PhotoWidthMM > 200 || c[1] < 10 || c[1]+ppsheet.PhotoHeightMM > 287 {
				t.Errorf("a photo at %v of a %d-photo sheet is off the printable area", c, per)
			}
		}
	}
}

func TestPNGPhotosWork(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 50, 50))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	var out bytes.Buffer
	if err := ppsheet.Write(&out, &buf, ppsheet.Sheet{PerSheet: 8, Sheets: 1}); err != nil {
		t.Fatal(err)
	}
}

func TestBadLayoutsAreRefused(t *testing.T) {
	for _, s := range []ppsheet.Sheet{{PerSheet: 12, Sheets: 1}, {PerSheet: 8, Sheets: 0}, {PerSheet: 8, Sheets: 11}} {
		if err := ppsheet.Write(&bytes.Buffer{}, bytes.NewReader(photo(t, 10, 10)), s); err == nil {
			t.Errorf("%+v was accepted", s)
		}
	}
	if err := ppsheet.Write(&bytes.Buffer{}, strings.NewReader("not an image"), ppsheet.Sheet{PerSheet: 8, Sheets: 1}); err == nil {
		t.Error("a file that isn't a photo was accepted")
	}
}

// withOrientation puts an EXIF segment holding orientation right after the
// JPEG's start marker.
func withOrientation(jpegData []byte, orientation uint16) []byte {
	var tiff bytes.Buffer
	tiff.WriteString("MM")
	_ = binary.Write(&tiff, binary.BigEndian, uint16(42))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(1))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(3))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(&tiff, binary.BigEndian, orientation)
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0))

	segment := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	var out bytes.Buffer
	out.Write(jpegData[:2])
	out.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(segment)+2))
	out.Write(segment)
	out.Write(jpegData[2:])

	return out.Bytes()
}

func TestOrientationIsReadFromExif(t *testing.T) {
	data := withOrientation(photo(t, 20, 10), 6)
	if got := ppsheet.Orientation(data); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
	if got := ppsheet.Orientation(photo(t, 20, 10)); got != 1 {
		t.Errorf("a photo without EXIF has orientation %d, want 1", got)
	}

	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	turned := ppsheet.Orient(img, 6)
	if b := turned.Bounds(); b.Dx() != 10 || b.Dy() != 20 {
		t.Errorf("a photo turned by orientation 6 is %dx%d, want 10x20", b.Dx(), b.Dy())
	}
}

func TestOrientMapsCorners(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	red := color.RGBA{255, 0, 0, 255}
	img.Set(0, 0, red) // top-left of the stored pixels

	// Where the stored top-left pixel ends up once turned upright.
	want := map[int][2]int{2: {2, 0}, 3: {2, 1}, 4: {0, 1}, 5: {0, 0}, 6: {1, 0}, 7: {1, 2}, 8: {0, 2}}
	for orientation, at := range want {
		out := ppsheet.Orient(img, orientation)
		if got := color.RGBAModel.Convert(out.At(at[0], at[1])).(color.RGBA); got != red {
			t.Errorf("orientation %d: the top-left pixel isn't at %v", orientation, at)
		}
	}
}

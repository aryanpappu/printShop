package pages

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// samplePDF builds a valid PDF with the given number of blank pages.
func samplePDF(pages int) []byte {
	var buf bytes.Buffer
	offsets := []int{}
	object := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	buf.WriteString("%PDF-1.4\n")
	object("<< /Type /Catalog /Pages 2 0 R >>")
	kids := ""
	for i := range pages {
		kids += fmt.Sprintf("%d 0 R ", i+3)
	}
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, pages))
	for range pages {
		object("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>")
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)

	return buf.Bytes()
}

func write(t *testing.T, name string, content []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestCountReadsAPDFsPages(t *testing.T) {
	count, kind, err := Count(context.Background(), write(t, "a.pdf", samplePDF(3)), "application/pdf")
	if err != nil || count != 3 || kind != Document {
		t.Fatalf("Count = %d, %q, %v; want 3 document pages", count, kind, err)
	}
}

func TestCountRefusesTooManyPages(t *testing.T) {
	_, _, err := Count(context.Background(), write(t, "big.pdf", samplePDF(MaxPages+1)), "application/pdf")
	if err == nil {
		t.Fatalf("a %d-page PDF was accepted", MaxPages+1)
	}
}

func TestCountRefusesBrokenPDFs(t *testing.T) {
	_, _, err := Count(context.Background(), write(t, "bad.pdf", []byte("%PDF-1.4\nnot really a pdf\n")), "application/pdf")
	if err == nil {
		t.Fatal("a broken PDF was accepted")
	}
}

func TestPDFsWithTooManyObjectsAreRefusedBeforeParsing(t *testing.T) {
	cases := map[string][]byte{
		"a huge cross-reference size": []byte("%PDF-1.4\n1 0 obj\n<< >>\nendobj\ntrailer\n<< /Size 5000000 /Root 1 0 R >>\n%%EOF\n"),
		"a huge object stream":        []byte("%PDF-1.5\n1 0 obj\n<< /Type /ObjStm /N 250000 /First 10 /Length 0 >>\nstream\n\nendstream\nendobj\n%%EOF\n"),
		"the count before the type":   []byte("%PDF-1.5\n1 0 obj\n<< /N 250000 /First 10 /Type /ObjStm >>\nendobj\n%%EOF\n"),
		"too many objects written":    []byte("%PDF-1.4\n" + strings.Repeat("1 0 obj\nnull\nendobj\n", MaxObjects+1)),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := Count(context.Background(), write(t, "bomb.pdf", content), "application/pdf")
			if !errors.Is(err, ErrTooComplex) {
				t.Fatalf("Count error = %v, want ErrTooComplex", err)
			}
		})
	}
}

func TestObjectCountingSpansReadChunks(t *testing.T) {
	// "endobj" split across the 1 MB read boundary is counted once.
	padding := bytes.Repeat([]byte{' '}, (1<<20)-3)
	content := append(append([]byte{}, padding...), []byte("endobj")...)
	if err := checkObjects(bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	if err := checkObjects(bytes.NewReader(samplePDF(50))); err != nil {
		t.Fatalf("a normal PDF was refused: %v", err)
	}
}

func TestOnlyAFewPDFsAreParsedAtOnce(t *testing.T) {
	previous := MaxWait
	MaxWait = 50 * time.Millisecond
	t.Cleanup(func() { MaxWait = previous })

	// Every slot is taken, as if other uploads were being parsed.
	releases := []func(){}
	for range MaxConcurrentPDFs {
		release, err := acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}

	path := write(t, "a.pdf", samplePDF(1))
	if _, _, err := Count(context.Background(), path, "application/pdf"); !errors.Is(err, ErrBusy) {
		t.Fatalf("Count while busy = %v, want ErrBusy", err)
	}

	releases[0]()
	if count, _, err := Count(context.Background(), path, "application/pdf"); err != nil || count != 1 {
		t.Fatalf("Count after a slot freed = %d, %v", count, err)
	}
	for _, release := range releases[1:] {
		release()
	}
}

func TestPhotosCountAsOnePage(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}

	count, kind, err := Count(context.Background(), write(t, "a.png", buf.Bytes()), "image/png")
	if err != nil || count != 1 || kind != Photo {
		t.Fatalf("Count = %d, %q, %v; want one photo page", count, kind, err)
	}
}

func TestPhotosThatClaimToBeHugeAreRefused(t *testing.T) {
	// A PNG header that claims 20,000 x 20,000 pixels (400 megapixels).
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	header := buf.Bytes()
	// IHDR's width and height follow the 8-byte signature, the chunk length
	// and the chunk type; the decoder checks the CRC, so rebuild the chunk.
	huge := pngWithSize(t, header, 20_000, 20_000)

	if _, _, err := Count(context.Background(), write(t, "bomb.png", huge), "image/png"); err == nil {
		t.Fatal("a 400-megapixel photo was accepted")
	}
}

func TestPhotosMustBeTheTypeTheyClaim(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Count(context.Background(), write(t, "a.jpg", buf.Bytes()), "image/jpeg"); err == nil {
		t.Fatal("a PNG sent as a JPEG was accepted")
	}
	if _, _, err := Count(context.Background(), write(t, "a.gif", buf.Bytes()), "image/gif"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("an unsupported type gave %v, want ErrUnsupported", err)
	}
}

// pngWithSize rewrites the IHDR chunk of encoded so it claims width x height
// pixels, with a correct CRC so the decoder reads it.
func pngWithSize(t *testing.T, encoded []byte, width, height uint32) []byte {
	t.Helper()

	out := append([]byte{}, encoded...)
	const ihdr = 8 // after the signature: length (4), "IHDR" (4), data (13), CRC (4)
	if string(out[ihdr+4:ihdr+8]) != "IHDR" {
		t.Fatal("no IHDR chunk")
	}
	binary.BigEndian.PutUint32(out[ihdr+8:], width)
	binary.BigEndian.PutUint32(out[ihdr+12:], height)
	binary.BigEndian.PutUint32(out[ihdr+21:], crc32.ChecksumIEEE(out[ihdr+4:ihdr+21]))

	return out
}

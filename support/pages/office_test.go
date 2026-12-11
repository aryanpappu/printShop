package pages

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"app/support/office/officetest"
)

func writeTemp(t *testing.T, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "upload")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestDetectOfficeTellsWordFromPowerPointByTheirParts(t *testing.T) {
	cases := map[string]struct {
		data []byte
		want string
	}{
		"docx": {officetest.Docx("One", "Two"), DOCX},
		"pptx": {officetest.Pptx("Title"), PPTX},
		"odt":  {officetest.Zip(map[string]string{"mimetype": ODT, "content.xml": "<x/>"}, []string{"mimetype", "content.xml"}), ODT},
		"odp":  {officetest.Zip(map[string]string{"mimetype": ODP, "content.xml": "<x/>"}, []string{"mimetype", "content.xml"}), ODP},
	}
	for name, tc := range cases {
		got, err := DetectOffice(context.Background(), writeTemp(t, tc.data))
		if err != nil || got != tc.want {
			t.Errorf("%s: DetectOffice = %q, %v; want %q", name, got, err, tc.want)
		}
	}
}

func TestDetectOfficeRefusesOtherFiles(t *testing.T) {
	cases := map[string][]byte{
		"plain zip":  officetest.Zip(map[string]string{"notes.txt": "hello"}, []string{"notes.txt"}),
		"xlsx-like":  officetest.Zip(map[string]string{"[Content_Types].xml": "<Types/>", "xl/workbook.xml": "<x/>"}, []string{"[Content_Types].xml", "xl/workbook.xml"}),
		"text":       []byte("just some text, not an office file"),
		"ole, other": append(append([]byte{}, oleMagic...), make([]byte, 600)...),
		"truncated":  officetest.Docx("One")[:200],
	}
	for name, data := range cases {
		if got, err := DetectOffice(context.Background(), writeTemp(t, data)); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: DetectOffice = %q, %v; want ErrUnsupported", name, got, err)
		}
	}
}

func TestDetectOfficeReadsLegacyWordAndPowerPointFiles(t *testing.T) {
	doc := append(append([]byte{}, oleMagic...), append(make([]byte, 64), utf16Name("WordDocument")...)...)
	ppt := append(append([]byte{}, oleMagic...), append(make([]byte, 64), utf16Name("PowerPoint Document")...)...)

	if got, err := DetectOffice(context.Background(), writeTemp(t, doc)); err != nil || got != DOC {
		t.Errorf("doc: %q, %v", got, err)
	}
	if got, err := DetectOffice(context.Background(), writeTemp(t, ppt)); err != nil || got != PPT {
		t.Errorf("ppt: %q, %v", got, err)
	}
}

// A ZIP bomb: a small .docx whose part inflates to more than MaxUnpackedBytes.
func TestDetectOfficeRefusesFilesThatUnpackTooLarge(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if name == "word/document.xml" {
			chunk := make([]byte, 1<<20)
			for range MaxUnpackedBytes>>20 + 1 {
				if _, err := w.Write(chunk); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > 2<<20 {
		t.Fatalf("the bomb is %d bytes; it should be small", buf.Len())
	}

	if _, err := DetectOffice(context.Background(), writeTemp(t, buf.Bytes())); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestDetectOfficeRefusesArchivesWithTooManyParts(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		if _, err := archive.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	for i := range MaxArchiveEntries {
		if _, err := archive.CreateHeader(&zip.FileHeader{Name: "p/" + strconv.Itoa(i), Method: zip.Store}); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := DetectOffice(context.Background(), writeTemp(t, buf.Bytes())); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

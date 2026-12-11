package office_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/support/office"
	"app/support/office/officetest"
	"app/support/pages"
)

// requireLibreOffice skips a test that runs the real converter where
// LibreOffice isn't installed (CI installs it).
func requireLibreOffice(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("LibreOffice (soffice) isn't installed; install libreoffice-writer-nogui and libreoffice-impress-nogui to run this test")
	}
}

func convert(t *testing.T, data []byte, ext string) (string, func()) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())

	result, err := office.Converter{Binary: "soffice", Timeout: 2 * time.Minute}.Convert(context.Background(), bytes.NewReader(data), ext)
	if err != nil {
		t.Fatalf("convert %s: %v", ext, err)
	}

	return result.Path, func() { _ = result.Close() }
}

func TestAWordFileBecomesAPDFWithItsPages(t *testing.T) {
	requireLibreOffice(t)

	path, done := convert(t, officetest.Docx("First", "Second", "Third"), ".docx")
	defer done()

	got, _, err := pages.Count(context.Background(), path, "application/pdf")
	if err != nil || got != 3 {
		t.Fatalf("pages = %d, %v; want 3", got, err)
	}
}

func TestAPowerPointFileBecomesAPDFWithASlidePerPage(t *testing.T) {
	requireLibreOffice(t)

	path, done := convert(t, officetest.Pptx("Hello", "World"), ".pptx")
	defer done()

	got, _, err := pages.Count(context.Background(), path, "application/pdf")
	if err != nil || got != 2 {
		t.Fatalf("pages = %d, %v; want 2", got, err)
	}
}

func TestAConversionLeavesNothingBehind(t *testing.T) {
	requireLibreOffice(t)

	path, done := convert(t, officetest.Docx("Only"), ".docx")
	work := filepath.Dir(filepath.Dir(path))
	if !strings.Contains(filepath.Base(work), "chhapo-office-") {
		t.Fatalf("work directory = %s", work)
	}
	done()
	if _, err := os.Stat(work); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("work directory still there: %v", err)
	}
}

func TestADamagedFileFailsCleanly(t *testing.T) {
	requireLibreOffice(t)
	t.Setenv("TMPDIR", t.TempDir())

	_, err := office.Converter{Binary: "soffice", Timeout: time.Minute}.
		Convert(context.Background(), strings.NewReader("PK\x03\x04 this is not a document"), ".docx")
	if !errors.Is(err, office.ErrFailed) {
		t.Fatalf("err = %v, want ErrFailed", err)
	}
}

func TestAMissingLibreOfficeIsReported(t *testing.T) {
	converter := office.Converter{Binary: "/nonexistent/soffice"}
	if converter.Available() {
		t.Fatal("a missing binary is available")
	}
	_, err := converter.Convert(context.Background(), strings.NewReader("x"), ".docx")
	if !errors.Is(err, office.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

// A conversion that runs past its timeout is killed, with every process it
// started, and reported as a timeout. A shell script stands in for a hung
// LibreOffice.
func TestAConversionThatHangsIsKilled(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", t.TempDir())
	script := filepath.Join(dir, "soffice")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 60 &\nsleep 60\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	started := time.Now()
	_, err := office.Converter{Binary: script, Timeout: 300 * time.Millisecond}.
		Convert(context.Background(), strings.NewReader("x"), ".docx")
	if !errors.Is(err, office.ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Fatalf("took %s to stop", elapsed)
	}
}

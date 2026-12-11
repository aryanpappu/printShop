// Package office converts Word, PowerPoint and OpenDocument files to PDF
// with LibreOffice running headless, so they print like any PDF.
//
// Each conversion runs in a fresh temporary directory (under TMPDIR, which
// the Docker image points into the writable storage volume) with its own
// LibreOffice profile, HOME and caches, so nothing is written elsewhere and
// one document can't affect the next. Conversions run one at a time in a
// process and are killed, with every process LibreOffice started, when they
// pass the timeout.
package office

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	// ErrUnavailable means LibreOffice isn't installed where SOFFICE_PATH
	// points.
	ErrUnavailable = errors.New("office: LibreOffice isn't installed")
	// ErrTimeout means the conversion ran longer than allowed and was
	// killed.
	ErrTimeout = errors.New("office: the conversion took too long")
	// ErrFailed means LibreOffice ran but wrote no PDF, as for a damaged or
	// password-protected file.
	ErrFailed = errors.New("office: LibreOffice couldn't convert the file")
)

// MaxPDFBytes is the largest PDF a conversion may produce.
const MaxPDFBytes = 200 << 20

// Converter runs LibreOffice.
type Converter struct {
	// Binary is the soffice program, a name looked up on PATH or a path.
	Binary string
	// Timeout is the longest one conversion may run.
	Timeout time.Duration
}

// Available reports whether the LibreOffice program can be found.
func (c Converter) Available() bool {
	_, err := exec.LookPath(c.binary())
	return err == nil
}

func (c Converter) binary() string {
	if c.Binary == "" {
		return "soffice"
	}

	return c.Binary
}

// one lets a single conversion run at a time in this process: LibreOffice
// takes hundreds of megabytes per document.
var one = make(chan struct{}, 1)

// Result is a converted PDF in a temporary directory. Call Close when done
// with it.
type Result struct {
	// Path is the PDF.
	Path string
	dir  string
}

// Close deletes the conversion's temporary directory.
func (r Result) Close() error {
	return os.RemoveAll(r.dir)
}

// Convert writes source to a temporary file with the extension ext (such as
// ".docx", which LibreOffice uses to pick its import filter) and converts it
// to PDF.
func (c Converter) Convert(ctx context.Context, source io.Reader, ext string) (Result, error) {
	bin, err := exec.LookPath(c.binary())
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	select {
	case one <- struct{}{}:
		defer func() { <-one }()
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}

	dir, err := os.MkdirTemp("", "chhapo-office-*")
	if err != nil {
		return Result{}, fmt.Errorf("office: work directory: %w", err)
	}
	result := Result{dir: dir}
	fail := func(err error) (Result, error) {
		_ = result.Close()
		return Result{}, err
	}

	for _, sub := range []string{"profile", "home", "out", "tmp"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
			return fail(fmt.Errorf("office: work directory: %w", err))
		}
	}

	input := filepath.Join(dir, "document"+ext)
	if err := writeFile(input, source); err != nil {
		return fail(err)
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	profile := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "profile")}).String()
	cmd := exec.CommandContext(runCtx, bin,
		"--headless", "--invisible", "--norestore", "--nologo", "--nodefault",
		"--nolockcheck", "--nofirststartwizard",
		"-env:UserInstallation="+profile,
		"--convert-to", "pdf",
		"--outdir", filepath.Join(dir, "out"),
		input,
	)
	cmd.Dir = dir
	cmd.Env = environment(dir)
	var output bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &output, left: 8 << 10}
	cmd.Stderr = cmd.Stdout
	isolate(cmd)
	cmd.WaitDelay = 5 * time.Second

	started := time.Now()
	err = cmd.Run()
	if runCtx.Err() != nil && ctx.Err() == nil {
		return fail(fmt.Errorf("%w (after %s)", ErrTimeout, timeout))
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}

	pdf := filepath.Join(dir, "out", "document.pdf")
	info, statErr := os.Stat(pdf)
	if err != nil || statErr != nil || info.Size() == 0 {
		slog.WarnContext(ctx, "LibreOffice wrote no PDF.", "error", err, "output", strings.TrimSpace(output.String()))

		return fail(ErrFailed)
	}
	if info.Size() > MaxPDFBytes {
		return fail(fmt.Errorf("%w: the PDF is %d bytes", ErrFailed, info.Size()))
	}

	slog.InfoContext(ctx, "Converted an office file to PDF.", "type", ext, "duration_ms", time.Since(started).Milliseconds())
	result.Path = pdf

	return result, nil
}

// environment gives LibreOffice only what it needs, with HOME and its
// caches inside the work directory, so it writes nowhere else (the Docker
// containers are read-only outside the storage volume).
func environment(dir string) []string {
	home := filepath.Join(dir, "home")
	env := []string{
		"HOME=" + home,
		"TMPDIR=" + filepath.Join(dir, "tmp"),
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"XDG_RUNTIME_DIR=" + filepath.Join(dir, "tmp"),
		"LANG=C.UTF-8",
		// No display: render with LibreOffice's own headless backend.
		"SAL_USE_VCLPLUGIN=svp",
	}
	if path := os.Getenv("PATH"); path != "" {
		env = append(env, "PATH="+path)
	} else {
		env = append(env, "PATH=/usr/local/bin:/usr/bin:/bin")
	}

	return env
}

func writeFile(path string, source io.Reader) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("office: input: %w", err)
	}
	if _, err := io.Copy(file, source); err != nil {
		_ = file.Close()
		return fmt.Errorf("office: input: %w", err)
	}

	return file.Close()
}

// limitedWriter keeps the first bytes of LibreOffice's output for the log
// and drops the rest.
type limitedWriter struct {
	w    io.Writer
	left int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.left > 0 {
		n := min(len(p), l.left)
		_, _ = l.w.Write(p[:n])
		l.left -= n
	}

	return len(p), nil
}

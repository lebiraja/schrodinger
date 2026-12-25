package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type download struct {
	name   string
	url    string
	file   string
	sha256 string // empty when upstream replaces the file in place
	magic  string // expected first bytes
}

const oleMagic = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" // every .msi starts with this

var (
	studioMSI = download{
		name:  "UiPath Studio Community",
		url:   "https://download.uipath.com/UiPathStudioCommunity.msi",
		file:  "UiPathStudioCommunity.msi",
		magic: oleMagic,
	}
	monoMSI = download{
		name:   "Wine Mono 11.3.0",
		url:    "https://dl.winehq.org/wine/wine-mono/11.3.0/wine-mono-11.3.0-x86.msi",
		file:   "wine-mono-11.3.0-x86.msi",
		sha256: "df2dfc1665c2511882e7cabd56eafd0c0a3d94e5a7e86f969277f6c189d418d3",
		magic:  oleMagic,
	}
)

// fetch downloads d into dir, or reuses a finished earlier download. The file only appears
// under its final name once its size, header and checksum are right.
func fetch(ctx context.Context, client *http.Client, d download, dir string, progress io.Writer) (string, error) {
	dst := filepath.Join(dir, d.file)
	if exists(dst) {
		if err := d.verify(dst); err == nil {
			return dst, nil
		}
		if err := os.Remove(dst); err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	part := dst + ".part"
	f, err := os.Create(part)
	if err != nil {
		return "", err
	}
	defer os.Remove(part)
	defer f.Close()
	if err := d.receive(ctx, client, f, progress); err != nil {
		return "", fmt.Errorf("download %s: %w", d.name, err)
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := d.verify(part); err != nil {
		return "", err
	}
	return dst, os.Rename(part, dst)
}

const maxAttempts = 5

var (
	stallTimeout = 30 * time.Second
	retryDelay   = 3 * time.Second
)

// receive downloads into f. When the connection drops or goes silent it reconnects and
// continues where it stopped.
func (d download) receive(ctx context.Context, client *http.Client, f *os.File, progress io.Writer) error {
	var version string
	for attempt := 1; ; attempt++ {
		retry, err := d.attempt(ctx, client, f, &version, progress)
		if err == nil || !retry || attempt == maxAttempts || ctx.Err() != nil {
			return err
		}
		fmt.Fprintf(progress, "  connection problem, trying again (%v)\n", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
}

// attempt makes one request and reports whether a failure is worth another try. version is
// the server's tag for the file, so a file that was replaced meanwhile is never mixed in.
func (d download) attempt(ctx context.Context, client *http.Client, f *os.File, version *string, progress io.Writer) (retry bool, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stall := time.AfterFunc(stallTimeout, func() { cancel(errors.New("no data received")) })
	defer stall.Stop()
	defer func() {
		if cause := context.Cause(ctx); err != nil && cause != nil {
			err = cause
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.url, nil)
	if err != nil {
		return false, err
	}
	have, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return false, err
	}
	if have > 0 && *version != "" {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		req.Header.Set("If-Range", *version)
	}
	res, err := client.Do(req)
	if err != nil {
		return true, err
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusPartialContent:
		if !strings.HasPrefix(res.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", have)) {
			return false, errors.New("server sent the wrong part of the file")
		}
	case http.StatusOK:
		if err := f.Truncate(0); err != nil {
			return false, err
		}
		if have, err = f.Seek(0, io.SeekStart); err != nil {
			return false, err
		}
		*version = versionTag(res.Header)
	default:
		return res.StatusCode >= 500, fmt.Errorf("server answered %s", res.Status)
	}

	m := &meter{out: progress, name: d.name, seen: have, stall: stall}
	if res.ContentLength >= 0 {
		m.total = have + res.ContentLength
	}
	_, err = io.Copy(io.MultiWriter(f, m), res.Body)
	m.done()
	return true, err // a body shorter than Content-Length is reported by io.Copy
}

func (d download) verify(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, len(d.magic))
	if _, err := io.ReadFull(f, head); err != nil || string(head) != d.magic {
		return fmt.Errorf("%s: this is not the expected kind of file", d.name)
	}
	if d.sha256 == "" {
		return nil
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, d.sha256) {
		return fmt.Errorf("%s: checksum mismatch (got %s)", d.name, got)
	}
	return nil
}

// versionTag picks what identifies this version of a file when resuming. Only quoted ETags
// count: weak ones (W/"x") aren't allowed, and UiPath's server ignores its own unquoted one.
func versionTag(h http.Header) string {
	if tag := h.Get("ETag"); strings.HasPrefix(tag, `"`) {
		return tag
	}
	return h.Get("Last-Modified")
}

type meter struct {
	out         io.Writer
	name        string
	seen, total int64
	last        time.Time
	stall       *time.Timer // restarted whenever data arrives
}

func (m *meter) Write(b []byte) (int, error) {
	m.seen += int64(len(b))
	m.stall.Reset(stallTimeout)
	if time.Since(m.last) > 200*time.Millisecond {
		m.last = time.Now()
		m.print()
	}
	return len(b), nil
}

func (m *meter) print() {
	if m.total > 0 {
		fmt.Fprintf(m.out, "\r  %s: %d / %d MB (%d%%)", m.name, m.seen>>20, m.total>>20, m.seen*100/m.total)
	} else {
		fmt.Fprintf(m.out, "\r  %s: %d MB", m.name, m.seen>>20)
	}
}

func (m *meter) done() { m.print(); fmt.Fprintln(m.out) }

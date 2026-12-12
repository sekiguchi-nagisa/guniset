package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sekiguchi-nagisa/guniset/op"
	"github.com/stretchr/testify/assert"
)

// withClientTimeout temporarily overrides the shared client so timeout tests do
// not have to wait for the production value.
func withClientTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := httpClient
	httpClient = &http.Client{Timeout: d}
	t.Cleanup(func() { httpClient = old })
}

// A server that accepts the request but never answers must not hang forever.
func TestFetchContentTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done() // hold the connection until the client gives up
	}))
	defer srv.Close()
	withClientTimeout(t, 300*time.Millisecond)

	output := filepath.Join(t.TempDir(), "out.txt")
	done := make(chan error, 1)
	go func() { done <- fetchContent(srv.URL, output) }()

	select {
	case err := <-done:
		assert.Error(t, err, "a stalled server must produce an error")
	case <-time.After(10 * time.Second):
		t.Fatal("fetchContent hung: no timeout applied")
	}
	_, statErr := os.Stat(output)
	assert.True(t, os.IsNotExist(statErr), "no output file must be left behind")
}

// An oversized response must be rejected instead of being written out in full.
func TestFetchContentTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chunk := make([]byte, 1<<20)
		for i := 0; i < 40; i++ { // 40 MiB, above the 32 MiB limit
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	output := filepath.Join(t.TempDir(), "out.txt")
	err := fetchContent(srv.URL, output)
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "exceeds"), "unexpected error: %v", err)
	_, statErr := os.Stat(output)
	assert.True(t, os.IsNotExist(statErr), "oversized response must not be kept")
}

// A successful fetch must write the body verbatim.
func TestFetchContentOK(t *testing.T) {
	const body = "0000..007F ; Cn # dummy\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	output := filepath.Join(t.TempDir(), "out.txt")
	if err := fetchContent(srv.URL, output); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, body, string(got))
}

// A non-200 response must be reported and must not create the output file.
func TestFetchContentNotFound(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	output := filepath.Join(t.TempDir(), "out.txt")
	err := fetchContent(srv.URL, output)
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "404"), "unexpected error: %v", err)
	_, statErr := os.Stat(output)
	assert.True(t, os.IsNotExist(statErr))
}

// UCD files come from the ucd directory of the requested revision, while emoji
// sequences come from the emoji release, which only follows the UCD revision
// from 17.0.0 on.
func TestUnicodeDataURL(t *testing.T) {
	ucd := op.DataFile{Filename: "Scripts.txt", RemotePath: "Scripts.txt"}
	emoji := op.DataFile{Filename: "emoji-sequences.txt", RemotePath: "emoji-sequences.txt", Emoji: true}

	assert.Equal(t, "https://www.unicode.org/Public/16.0.0/ucd/Scripts.txt",
		unicodeDataURL("16.0.0", ucd))
	assert.Equal(t, "https://www.unicode.org/Public/16.0.0/ucd/extracted/DerivedGeneralCategory.txt",
		unicodeDataURL("16.0.0", op.DataFile{
			Filename: "DerivedGeneralCategory.txt", RemotePath: "extracted/DerivedGeneralCategory.txt"}))

	assert.Equal(t, "https://www.unicode.org/Public/emoji/16.0/emoji-sequences.txt",
		unicodeDataURL("16.0.0", emoji))
	assert.Equal(t, "https://www.unicode.org/Public/17.0.0/emoji/emoji-sequences.txt",
		unicodeDataURL("17.0.0", emoji))
	assert.Equal(t, "https://www.unicode.org/Public/UCD/latest/emoji/emoji-sequences.txt",
		unicodeDataURL("UCD/latest", emoji))
}

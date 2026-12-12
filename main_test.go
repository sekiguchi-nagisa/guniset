package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sekiguchi-nagisa/guniset/op"
	"github.com/stretchr/testify/assert"
)

// setGunisetDir sets GUNISET_DIR for the duration of the test.
func setGunisetDir(t *testing.T, value string) {
	t.Helper()
	t.Setenv("GUNISET_DIR", value)
}

// TestResolveGunisetDirMissingFiles checks that a directory which exists but
// does not hold the data set fails up front, listing every missing file and
// telling the user how to fix it.
func TestResolveGunisetDirMissingFiles(t *testing.T) {
	dir := t.TempDir()
	setGunisetDir(t, dir)

	_, err := resolveGunisetDir()
	assert.Error(t, err)

	msg := err.Error()
	assert.Contains(t, msg, "GUNISET_DIR ("+dir+")")
	assert.Contains(t, msg, "missing 16 of 16")
	assert.Contains(t, msg, "guniset download "+dir, "should suggest the fix")
	for _, name := range op.NewUnicodeData(dir).Paths() {
		assert.Contains(t, msg, name, "every missing file should be listed")
	}
}

// TestResolveGunisetDirPartialData checks that a nearly complete directory
// reports only the files that are actually absent.
func TestResolveGunisetDirPartialData(t *testing.T) {
	dir := t.TempDir()
	data := op.NewUnicodeData(dir)
	for _, p := range data.Paths() {
		if err := os.WriteFile(p, []byte("# dummy\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Remove one file so the directory is incomplete.
	missingPath := data.Scripts
	if err := os.Remove(missingPath); err != nil {
		t.Fatal(err)
	}
	setGunisetDir(t, dir)

	_, err := resolveGunisetDir()
	assert.Error(t, err)
	msg := err.Error()
	assert.Contains(t, msg, "missing 1 of 16")
	assert.Contains(t, msg, missingPath)
	assert.NotContains(t, msg, data.PropList, "present files must not be listed")
}

// TestResolveGunisetDirNotADirectory checks the case where GUNISET_DIR points at
// a regular file.
func TestResolveGunisetDirNotADirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	setGunisetDir(t, file)

	_, err := resolveGunisetDir()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not a directory")
}

// TestResolveGunisetDirNonexistent checks that a missing directory is reported
// with the offending path.
func TestResolveGunisetDirNonexistent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "does-not-exist")
	setGunisetDir(t, dir)

	_, err := resolveGunisetDir()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), dir)
}

// TestResolveGunisetDirEmptyMeansCurrent checks that an empty GUNISET_DIR falls
// back to the current directory instead of failing to stat "".
func TestResolveGunisetDirEmptyMeansCurrent(t *testing.T) {
	// An empty value falls back to the current directory, so run from an empty
	// one to keep the result independent of the repository contents.
	t.Chdir(t.TempDir())
	setGunisetDir(t, "")

	_, err := resolveGunisetDir()
	// The working directory has no data set, so the error must be about the
	// data, not about an empty path.
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "GUNISET_DIR (.)")
}

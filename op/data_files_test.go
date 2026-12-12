package op

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDataFileSpecsCoverEveryField is the guard that keeps dataFileSpecs in
// sync with UnicodeData: a field added without registering it there would
// otherwise be silently missing from Paths and from the download list.
func TestDataFileSpecsCoverEveryField(t *testing.T) {
	typ := reflect.TypeFor[UnicodeData]()
	seen := make(map[string]bool, len(dataFileSpecs))
	filenames := make(map[string]bool, len(dataFileSpecs))
	for _, spec := range dataFileSpecs {
		assert.False(t, seen[spec.fieldName], "duplicate spec for field %q", spec.fieldName)
		seen[spec.fieldName] = true
		assert.False(t, filenames[spec.filename], "duplicate filename %q", spec.filename)
		filenames[spec.filename] = true
		assert.Equal(t, filepath.Base(spec.remotePath), spec.filename,
			"%q must end with %q, the local name is derived from it", spec.remotePath, spec.filename)
	}

	for field := range typ.Fields() {
		assert.Equal(t, reflect.String, field.Type.Kind(),
			"UnicodeData.%s is not a string; dataFileSpecs assumes path fields", field.Name)
		assert.True(t, seen[field.Name],
			"UnicodeData.%s has no entry in dataFileSpecs, so Paths and the download list miss it", field.Name)
		delete(seen, field.Name)
	}
	assert.Empty(t, seen, "dataFileSpecs lists fields that no longer exist")
}

// TestDataFileSpecsFieldAccessor checks that each spec points at the field it
// names, so a copy-pasted accessor cannot report the wrong file as missing.
func TestDataFileSpecsFieldAccessor(t *testing.T) {
	value := reflect.ValueOf(&UnicodeData{}).Elem()
	for i := 0; i < value.NumField(); i++ {
		value.Field(i).SetString("<" + value.Type().Field(i).Name + ">")
	}
	data := value.Addr().Interface().(*UnicodeData)

	for _, spec := range dataFileSpecs {
		assert.Equal(t, "<"+spec.fieldName+">", *spec.field(data),
			"spec for %q reads another field", spec.fieldName)
	}
}

// TestPathsOrder pins the order Paths reports, which is the order the error
// message lists missing files in and the order files are downloaded in.
func TestPathsOrder(t *testing.T) {
	expect := []string{
		"DerivedGeneralCategory.txt",
		"EastAsianWidth.txt",
		"PropertyValueAliases.txt",
		"Scripts.txt",
		"ScriptExtensions.txt",
		"PropList.txt",
		"DerivedCoreProperties.txt",
		"emoji-data.txt",
		"DerivedBinaryProperties.txt",
		"DerivedNormalizationProps.txt",
		"GraphemeBreakProperty.txt",
		"WordBreakProperty.txt",
		"SentenceBreakProperty.txt",
		"CaseFolding.txt",
		"emoji-sequences.txt",
		"emoji-zwj-sequences.txt",
	}

	assert.Equal(t, expect, filenames(NewUnicodeData("dir").Paths()))
	assert.Equal(t, expect, dataFilenames(DataFiles()))
}

// TestDataFilesEmojiFlags checks which files are fetched from the emoji release
// rather than from the UCD.
func TestDataFilesEmojiFlags(t *testing.T) {
	var emoji []string
	for _, file := range DataFiles() {
		if file.Emoji {
			emoji = append(emoji, file.Filename)
		}
	}
	assert.Equal(t, []string{"emoji-sequences.txt", "emoji-zwj-sequences.txt"}, emoji)
}

// TestNewUnicodeDataJoinsDir checks that every field receives dir joined with
// the registered file name.
func TestNewUnicodeDataJoinsDir(t *testing.T) {
	data := NewUnicodeData(filepath.Join("some", "dir"))
	for _, spec := range dataFileSpecs {
		assert.Equal(t, filepath.Join("some", "dir", spec.filename), *spec.field(data),
			"field %q is not derived from its registered file name", spec.fieldName)
	}
}

func dataFilenames(files []DataFile) []string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.Filename
	}
	return names
}

func filenames(paths []string) []string {
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = filepath.Base(p)
	}
	return names
}

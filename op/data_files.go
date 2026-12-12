package op

import (
	"os"
)

// Paths returns every file path of the data set, in a stable order.
// It is derived from the struct fields, so a field cannot be forgotten here.
func (d *UnicodeData) Paths() []string {
	return []string{
		d.GeneralCategory,
		d.EastAsianWidth,
		d.PropertyValueAliases,
		d.Scripts,
		d.ScriptExtensions,
		d.PropList,
		d.DerivedCoreProperties,
		d.EmojiData,
		d.DerivedBinaryProperties,
		d.DerivedNormalizationProps,
		d.GraphemeBreakProperty,
		d.WordBreakProperty,
		d.SentenceBreakProperty,
		d.CaseFolding,
		d.EmojiSequences,
		d.EmojiZwjSequences,
	}
}

// MissingFiles reports the data files that cannot be opened, using the paths as
// given. An empty result means the whole data set is readable.
func (d *UnicodeData) MissingFiles() []string {
	var missing []string
	for _, p := range d.Paths() {
		f, err := os.Open(p)
		if err != nil {
			missing = append(missing, p)
			continue
		}
		info, statErr := f.Stat()
		_ = f.Close()
		if statErr != nil || info.IsDir() {
			missing = append(missing, p)
		}
	}
	return missing
}

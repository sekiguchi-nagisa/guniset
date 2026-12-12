package op

import (
	"os"
)

// dataFileSpec describes one file of the data set: the UnicodeData field that
// holds its local path, the base name of the file inside the data directory,
// and where the file can be downloaded from.
type dataFileSpec struct {
	fieldName  string                       // UnicodeData field name, used by the tests
	filename   string                       // base name inside the data directory
	remotePath string                       // path below the UCD or emoji base URL
	emoji      bool                         // true when the emoji base URL serves the file
	field      func(d *UnicodeData) *string // accessor of the field above
}

// dataFileSpecs is the single place where the data files are listed, so a new
// field cannot be forgotten in Paths or in the download list;
// TestDataFileSpecsCoverEveryField enforces that.
//
// The order of dataFileSpecs is observable: it is the order Paths returns, hence
// the order in which missing files are reported and files are downloaded. Keep
// existing entries in place.
var dataFileSpecs = []dataFileSpec{
	{
		fieldName:  "GeneralCategory",
		filename:   "DerivedGeneralCategory.txt",
		remotePath: "extracted/DerivedGeneralCategory.txt",
		field:      func(d *UnicodeData) *string { return &d.GeneralCategory },
	},
	{
		fieldName:  "EastAsianWidth",
		filename:   "EastAsianWidth.txt",
		remotePath: "EastAsianWidth.txt",
		field:      func(d *UnicodeData) *string { return &d.EastAsianWidth },
	},
	{
		fieldName:  "PropertyValueAliases",
		filename:   "PropertyValueAliases.txt",
		remotePath: "PropertyValueAliases.txt",
		field:      func(d *UnicodeData) *string { return &d.PropertyValueAliases },
	},
	{
		fieldName:  "Scripts",
		filename:   "Scripts.txt",
		remotePath: "Scripts.txt",
		field:      func(d *UnicodeData) *string { return &d.Scripts },
	},
	{
		fieldName:  "ScriptExtensions",
		filename:   "ScriptExtensions.txt",
		remotePath: "ScriptExtensions.txt",
		field:      func(d *UnicodeData) *string { return &d.ScriptExtensions },
	},
	{
		fieldName:  "PropList",
		filename:   "PropList.txt",
		remotePath: "PropList.txt",
		field:      func(d *UnicodeData) *string { return &d.PropList },
	},
	{
		fieldName:  "DerivedCoreProperties",
		filename:   "DerivedCoreProperties.txt",
		remotePath: "DerivedCoreProperties.txt",
		field:      func(d *UnicodeData) *string { return &d.DerivedCoreProperties },
	},
	{
		fieldName:  "EmojiData",
		filename:   "emoji-data.txt",
		remotePath: "emoji/emoji-data.txt",
		field:      func(d *UnicodeData) *string { return &d.EmojiData },
	},
	{
		fieldName:  "DerivedBinaryProperties",
		filename:   "DerivedBinaryProperties.txt",
		remotePath: "extracted/DerivedBinaryProperties.txt",
		field:      func(d *UnicodeData) *string { return &d.DerivedBinaryProperties },
	},
	{
		fieldName:  "DerivedNormalizationProps",
		filename:   "DerivedNormalizationProps.txt",
		remotePath: "DerivedNormalizationProps.txt",
		field:      func(d *UnicodeData) *string { return &d.DerivedNormalizationProps },
	},
	{
		fieldName:  "GraphemeBreakProperty",
		filename:   "GraphemeBreakProperty.txt",
		remotePath: "auxiliary/GraphemeBreakProperty.txt",
		field:      func(d *UnicodeData) *string { return &d.GraphemeBreakProperty },
	},
	{
		fieldName:  "WordBreakProperty",
		filename:   "WordBreakProperty.txt",
		remotePath: "auxiliary/WordBreakProperty.txt",
		field:      func(d *UnicodeData) *string { return &d.WordBreakProperty },
	},
	{
		fieldName:  "SentenceBreakProperty",
		filename:   "SentenceBreakProperty.txt",
		remotePath: "auxiliary/SentenceBreakProperty.txt",
		field:      func(d *UnicodeData) *string { return &d.SentenceBreakProperty },
	},
	{
		fieldName:  "CaseFolding",
		filename:   "CaseFolding.txt",
		remotePath: "CaseFolding.txt",
		field:      func(d *UnicodeData) *string { return &d.CaseFolding },
	},
	{
		fieldName:  "EmojiSequences",
		filename:   "emoji-sequences.txt",
		remotePath: "emoji-sequences.txt",
		emoji:      true,
		field:      func(d *UnicodeData) *string { return &d.EmojiSequences },
	},
	{
		fieldName:  "EmojiZwjSequences",
		filename:   "emoji-zwj-sequences.txt",
		remotePath: "emoji-zwj-sequences.txt",
		emoji:      true,
		field:      func(d *UnicodeData) *string { return &d.EmojiZwjSequences },
	},
}

// DataFile is one file of the data set that has to be downloaded.
type DataFile struct {
	Filename   string // base name inside the data directory
	RemotePath string // path below the base URL
	Emoji      bool   // true when the emoji base URL serves the file
}

// DataFiles returns the files to download, in the order Paths returns them.
func DataFiles() []DataFile {
	files := make([]DataFile, len(dataFileSpecs))
	for i, spec := range dataFileSpecs {
		files[i] = DataFile{
			Filename:   spec.filename,
			RemotePath: spec.remotePath,
			Emoji:      spec.emoji,
		}
	}
	return files
}

// Paths returns every file path of the data set, in a stable order.
func (d *UnicodeData) Paths() []string {
	paths := make([]string, len(dataFileSpecs))
	for i, spec := range dataFileSpecs {
		paths[i] = *spec.field(d)
	}
	return paths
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

package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var gUniSetDir string

func TestMain(m *testing.M) {
	// get unicode data
	outputDir, err := os.MkdirTemp("", "guniset_test")
	if err != nil {
		log.Fatal(err)
	}
	defer func(path string) {
		_ = os.RemoveAll(path)
	}(outputDir)
	gUniSetDir = outputDir

	err = fetchUnicodeData("16.0.0", outputDir)
	if err != nil {
		log.Fatal(err)
	}
	exitCode := m.Run()
	if exitCode == 0 {
		_ = os.RemoveAll(outputDir)
	} else {
		_, _ = fmt.Fprintf(os.Stderr, "@@ failed workdir: %s\n", outputDir)
	}
	os.Exit(exitCode)
}

func runGoldenTest(t *testing.T, baseName string, filterOp SetFilterOp) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	targetDir := path.Join(wd, "test", "generate", baseName)
	cases, err := filepath.Glob(path.Join(targetDir, "*.test"))
	if err != nil {
		t.Fatal(err)
	}
	if cases == nil || len(cases) == 0 {
		t.Fatalf("no test cases found in %s", targetDir)
	}

	t.Parallel()
	for _, c := range cases {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			testData, err := os.ReadFile(c)
			if err != nil {
				t.Fatal(err)
			}
			expectFile := strings.TrimSuffix(c, ".test") + ".golden"
			expectData, err := os.ReadFile(expectFile)
			if err != nil {
				t.Fatal(err)
			}

			actualWriter := strings.Builder{}
			g, err := NewGUniSetFromDir(gUniSetDir, &actualWriter, string(testData))
			if err != nil {
				t.Fatal(err)
			}
			err = g.RunAndPrint(filterOp)
			if err != nil {
				t.Fatal(err)
			}

			// compare result
			assert.Equal(t, strings.TrimSpace(string(expectData)),
				strings.TrimSpace(actualWriter.String()), "See "+expectFile)
		})
	}
}

func TestPrintAll(t *testing.T) {
	runGoldenTest(t, "unicode16", SetPrintAll)
}

func TestPrintLong(t *testing.T) {
	runGoldenTest(t, "unicode16_long", SetPrintAll)
}

func TestPrintBMP(t *testing.T) {
	runGoldenTest(t, "unicode16_bmp", SetPrintBMP)
}

func TestPrintNonBMP(t *testing.T) {
	runGoldenTest(t, "unicode16_nonbmp", SetPrintNonBMP)
}

func TestPrintScript(t *testing.T) {
	runGoldenTest(t, "unicode16_script", SetPrintAll)
}

func TestPrintScriptExtension(t *testing.T) {
	runGoldenTest(t, "unicode16_scriptx", SetPrintAll)
}

func TestPrintPropList(t *testing.T) {
	runGoldenTest(t, "unicode16_proplist", SetPrintAll)
}

func TestPrintDerivedCoreProperty(t *testing.T) {
	runGoldenTest(t, "unicode16_dcp", SetPrintAll)
}

func TestPrintEmoji(t *testing.T) {
	runGoldenTest(t, "unicode16_emoji", SetPrintAll)
}

func TestPrintDerivedBinaryProperties(t *testing.T) {
	runGoldenTest(t, "unicode16_dbp", SetPrintAll)
}

func TestPrintDerivedNormalizationProperties(t *testing.T) {
	runGoldenTest(t, "unicode16_dnp", SetPrintAll)
}

func TestPrintBreakProperty(t *testing.T) {
	runGoldenTest(t, "unicode16_break", SetPrintAll)
}

func runSampling(t *testing.T, format PrintFormat, setOperation string, limit int) string {
	t.Helper()
	writer := strings.Builder{}
	g, err := NewGUniSetFromDir(gUniSetDir, &writer, setOperation)
	if err != nil {
		t.Fatal(err)
	}
	err = g.RunAndSampling(1, SetPrintAll, format, &limit, nil)
	if err != nil {
		t.Fatal(err)
	}
	return writer.String()
}

func runStrings(t *testing.T, format PrintFormat, property string) string {
	t.Helper()
	writer := strings.Builder{}
	g, err := NewGUniSetFromDir(gUniSetDir, &writer, property)
	if err != nil {
		t.Fatal(err)
	}
	err = g.RunStrings(format)
	if err != nil {
		t.Fatal(err)
	}
	return writer.String()
}

func TestSampleStringFormat(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "A\nB\nC\nD\nE\n",
		runSampling(t, StringFormat, "U+0041..U+0045", 8))
	assert.Equal(t, "\U0001F600\n",
		runSampling(t, StringFormat, "U+1F600", 8))
	// lone surrogates must be emitted as WTF-8 instead of being replaced with U+FFFD
	assert.Equal(t, "\xED\xA0\x80\n\xED\xA0\x81\n\xED\xA0\x82\n",
		runSampling(t, StringFormat, "U+D800..U+D802", 8))
}

func TestSampleUtf8EscapeFormat(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "\\x41\n\\x42\n\\x43\n\\x44\n\\x45\n",
		runSampling(t, Utf8EscapeFormat, "U+0041..U+0045", 8))
	assert.Equal(t, "\\xF0\\x9F\\x98\\x80\n",
		runSampling(t, Utf8EscapeFormat, "U+1F600", 8))
	// escaping must be lossless for lone surrogates
	assert.Equal(t, "\\xED\\xA0\\x80\n\\xED\\xA0\\x81\n\\xED\\xA0\\x82\n",
		runSampling(t, Utf8EscapeFormat, "U+D800..U+D802", 8))
}

func TestStringsStringFormat(t *testing.T) {
	t.Parallel()
	// Emoji_Keycap_Sequence is "#<VS16><U+20E3>" ... "9<VS16><U+20E3>"
	want := strings.Builder{}
	for _, r := range []rune{'#', '*', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9'} {
		want.WriteString(string(r) + "\uFE0F\u20E3\n")
	}
	assert.Equal(t, want.String(), runStrings(t, StringFormat, "Emoji_Keycap_Sequence"))
}

func TestStringsUtf8EscapeFormat(t *testing.T) {
	t.Parallel()
	suffix := "\\xEF\\xB8\\x8F\\xE2\\x83\\xA3" // <VS16><U+20E3> in WTF-8
	want := strings.Builder{}
	for _, r := range []rune{'#', '*', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9'} {
		want.WriteString(fmt.Sprintf("\\x%02X%s\n", r, suffix))
	}
	assert.Equal(t, want.String(), runStrings(t, Utf8EscapeFormat, "Emoji_Keycap_Sequence"))
}

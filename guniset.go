package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/sekiguchi-nagisa/guniset/op"
	"github.com/sekiguchi-nagisa/guniset/set"
)

type SetFilterOp int8

const (
	SetPrintAll SetFilterOp = iota
	SetPrintBMP
	SetPrintNonBMP
)

var strToSetPrintOps = map[string]SetFilterOp{
	"all":     SetPrintAll,
	"bmp":     SetPrintBMP,
	"non-bmp": SetPrintNonBMP,
}

type GUniSet struct {
	UnicodeData  *op.UnicodeData
	Writer       io.Writer // for generated Unicode set string
	SetOperation string
}

func NewGUniSetFromDir(unicodeDir string, writer io.Writer, setOperation string) (*GUniSet, error) {
	return &GUniSet{
		UnicodeData:  op.NewUnicodeData(unicodeDir),
		Writer:       writer,
		SetOperation: setOperation,
	}, nil
}

func PrintUniSet(uniSet *set.UniSet, writer io.Writer) error {
	for runeRange := range uniSet.Range {
		_, err := fmt.Fprintf(writer, "{ 0x%04X, 0x%04X },\n", runeRange.First, runeRange.Last)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *GUniSet) prepare() (*op.EvalContext, error) {
	return op.NewEvalContext(g.UnicodeData)
}

func (g *GUniSet) Run(filterOp SetFilterOp) (*set.UniSet, error) {
	ctx, err := g.prepare()
	if err != nil {
		return nil, err
	}
	node, err := op.NewParser(ctx.AliasMapRecord, &ctx.DefRecord).Run([]byte(g.SetOperation))
	if err != nil {
		return nil, err
	}
	uniSet := node.Eval(ctx)
	switch filterOp {
	case SetPrintAll: // do nothing
	case SetPrintBMP:
		uniSet.Filter(func(r rune) bool { // only allow bmp rune (remove non-bmp)
			return set.IsBmpRune(r)
		})
	case SetPrintNonBMP:
		uniSet.Filter(func(r rune) bool { // only allow non-bmp rune (remove bmp)
			return set.IsSupplementaryRune(r)
		})
	}
	return uniSet, nil
}

func (g *GUniSet) RunAndPrint(filterOp SetFilterOp) error {
	uniSet, err := g.Run(filterOp)
	if err != nil {
		return err
	}
	return PrintUniSet(uniSet, g.Writer)
}

type PrintFormat int8

const (
	CodePointFormat PrintFormat = iota
	StringFormat
	Utf8EscapeFormat
)

var strToPrintFormat = map[string]PrintFormat{
	"codepoint":  CodePointFormat,
	"string":     StringFormat,
	"utf8escape": Utf8EscapeFormat,
}

func (g *GUniSet) RunAndSampling(seed uint64, filterOp SetFilterOp, format PrintFormat, limit *int, ratio *float64) error {
	uniSet, err := g.Run(filterOp)
	if err != nil {
		return err
	}
	actualLimit := 5
	if limit != nil {
		actualLimit = *limit
	} else if ratio != nil {
		if math.IsNaN(*ratio) {
			*ratio = 0.0
		} else {
			*ratio = math.Max(0.0, math.Min(1.0, *ratio))
		}
		actualLimit = int(*ratio * float64(uniSet.Len()))
	}

	rnd := rand.New(rand.NewPCG(seed, 42))
	sampled := uniSet.Sample(rnd, actualLimit)
	for r := range sampled.Iter {
		switch format {
		case CodePointFormat:
			_, err = fmt.Fprintf(g.Writer, "U+%04X\n", r)
			if err != nil {
				return err
			}
		case StringFormat:
			_, err = fmt.Fprintf(g.Writer, "%s\n", toWTF8(r))
			if err != nil {
				return err
			}
		case Utf8EscapeFormat:
			_, err = fmt.Fprintf(g.Writer, "%s\n", formatAsEscapedUTF8(r))
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *GUniSet) RunStrings(format PrintFormat) error {
	ctx, err := g.prepare()
	if err != nil {
		return err
	}
	if g.SetOperation == "" {
		list := op.Properties(ctx.StringPropertyMap)
		_, err = fmt.Fprintf(g.Writer, "must be: %s\n", strings.Join(list, ", "))
		return err
	}
	if values := op.LookupStringPropertyValues(ctx.StringPropertyMap, g.SetOperation); len(values) > 0 {
		for _, v := range values {
			switch format {
			case CodePointFormat:
				for i, r := range v.Runes() {
					if i > 0 {
						_, err = fmt.Fprintf(g.Writer, " ")
						if err != nil {
							return err
						}
					}
					_, err = fmt.Fprintf(g.Writer, "U+%04X", r)
					if err != nil {
						return err
					}
				}
				_, err = fmt.Fprintf(g.Writer, "\n")
				if err != nil {
					return err
				}
			case StringFormat:
				var buf []byte
				for _, r := range v.Runes() {
					buf = append(buf, toWTF8(r)...)
				}
				_, err = fmt.Fprintf(g.Writer, "%s\n", string(buf))
				if err != nil {
					return err
				}
			case Utf8EscapeFormat:
				sb := strings.Builder{}
				for _, r := range v.Runes() {
					sb.WriteString(formatAsEscapedUTF8(r))
				}
				_, err = fmt.Fprintf(g.Writer, "%s\n", sb.String())
				if err != nil {
					return err
				}
			}
		}
		return nil
	}
	list := op.Properties(ctx.StringPropertyMap)
	return fmt.Errorf("unsupported string property: %s, must be: %s",
		g.SetOperation, strings.Join(list, ", "))
}

func formatScriptX(def *op.ScriptDef, scx []op.Script) string {
	builder := strings.Builder{}
	builder.WriteString("[")
	for i, s := range scx {
		if i > 0 {
			builder.WriteString(", ")
		}
		builder.WriteString(def.GetAbbr(s))
	}
	builder.WriteString("]")
	return builder.String()
}

func formatEmoji(def *op.PropertyDef[op.Emoji], emoji []op.Emoji) string {
	builder := strings.Builder{}
	builder.WriteString("[")
	for i, s := range emoji {
		if i > 0 {
			builder.WriteString(", ")
		}
		builder.WriteString(def.Format(s))
	}
	builder.WriteString("]")
	return builder.String()
}

func toWTF8(r rune) []byte {
	if r >= 0xD800 && r <= 0xDFFF { // surrogates
		bytes := make([]byte, 3)
		bytes[0] = byte(0xE0 | (r >> 12))
		bytes[1] = byte(0x80 | ((r >> 6) & 0x3F))
		bytes[2] = byte(0x80 | (r & 0x3F))
		return bytes
	}
	return utf8.AppendRune(nil, r)
}

func formatAsEscapedUTF8(r rune) string {
	sb := strings.Builder{}
	bytes := toWTF8(r)
	for _, b := range bytes {
		sb.WriteString(fmt.Sprintf("\\x%02X", b))
	}
	return sb.String()
}

func formatAsEscapedUTF16(r rune) string {
	sb := strings.Builder{}
	if r >= 0xD800 && r <= 0xDFFF { // surrogates (utf16.Encode would replace them with U+FFFD)
		sb.WriteString(fmt.Sprintf("\\u%04X", r))
		return sb.String()
	}
	for _, u := range utf16.Encode([]rune{r}) {
		sb.WriteString(fmt.Sprintf("\\u%04X", u))
	}
	return sb.String()
}

func (g *GUniSet) Query(asString bool) error {
	var r rune
	if asString {
		rr := []rune(g.SetOperation)
		if len(rr) != 1 {
			return errors.New("invalid string. must be exactly one rune")
		}
		r = rr[0]
	} else {
		r1, err := set.ParseRune(g.SetOperation)
		if err != nil {
			return err
		}
		r = r1
	}
	ctx, err := g.prepare()
	if err != nil {
		return err
	}
	cat := op.CAT_Cn
	eaw := op.EAW_N
	sc := ctx.DefRecord.ScriptDef.Unknown()
	var emoji []op.Emoji
	gbp := ""
	wbp := ""
	sbp := ""
	var scx []op.Script
	for cc, uniSet := range ctx.CateMap {
		if uniSet.Find(r) {
			cat = cc
			break
		}
	}
	for e, uniSet := range ctx.EawMap {
		if uniSet.Find(r) {
			eaw = e
			break
		}
	}
	for s, uniSet := range ctx.ScriptMap {
		if uniSet.Find(r) {
			sc = s
			break
		}
	}
	for s := range ctx.DefRecord.ScriptDef.EachScript {
		if m, ok := ctx.ScriptXMap[s]; ok && m.Find(r) {
			scx = append(scx, s) // may have multiple property
		}
	}
	for s := range ctx.DefRecord.EmojiDef.EachProperty {
		if m, ok := ctx.EmojiMap[s]; ok && m.Find(r) {
			emoji = append(emoji, s) // may have multiple property
		}
	}
	for s, uniSet := range ctx.GraphemeBreakPropMap {
		if uniSet.Find(r) {
			gbp = " " + ctx.DefRecord.GraphemeBreakPropDef.Format(s)
			break
		}
	}
	for s, uniSet := range ctx.WordBreakPropMap {
		if uniSet.Find(r) {
			wbp = " " + ctx.DefRecord.WordBreakPropDef.Format(s)
			break
		}
	}
	for s, uniSet := range ctx.SentenceBreakPropMap {
		if uniSet.Find(r) {
			sbp = " " + ctx.DefRecord.SentenceBreakPropDef.Format(s)
			break
		}
	}
	_, err = fmt.Fprintf(g.Writer, "CodePoint: U+%04X\n"+
		"UTF-8: %s\n"+
		"UTF-16: %s\n"+
		"GeneralCategory: %s\n"+
		"EastAsianWidth: %s\n"+
		"Script: %s\n"+
		"ScriptExtension: %s\n"+
		"Emoji: %s\n"+
		"GraphemeBreak:%s\n"+
		"WordBreak:%s\n"+
		"SentenceBreak:%s\n", r,
		formatAsEscapedUTF8(r),
		formatAsEscapedUTF16(r),
		cat.Format(ctx.AliasMapRecord.Category()),
		eaw.Format(ctx.AliasMapRecord.Eaw()),
		ctx.DefRecord.ScriptDef.Format(sc, ctx.AliasMapRecord.Script()),
		formatScriptX(ctx.DefRecord.ScriptDef, scx),
		formatEmoji(ctx.DefRecord.EmojiDef, emoji),
		gbp, wbp, sbp)
	return err
}

func (g *GUniSet) Info() error {
	ctx, err := g.prepare()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(g.Writer, "GUNISET_DIR: %s\n", path.Dir(g.UnicodeData.GeneralCategory))
	if err != nil {
		return err
	}
	return ctx.Headers.Print(g.Writer)
}

func (g *GUniSet) EnumerateProperty() error {
	ctx, err := g.prepare()
	if err != nil {
		return err
	}
	switch {
	case op.IsGeneralCategoryPrefix(g.SetOperation):
		for cat := range op.EachGeneralCategoryAll {
			_, err = fmt.Fprintln(g.Writer, cat.Format(ctx.AliasMapRecord.Category()))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsEastAsianWidthPrefix(g.SetOperation):
		for eaw := range op.EachEastAsianWidth {
			_, err = fmt.Fprintln(g.Writer, eaw.Format(ctx.AliasMapRecord.Eaw()))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsScriptPrefix(g.SetOperation) || op.IsScriptExtensionPrefix(g.SetOperation):
		for sc := range ctx.DefRecord.ScriptDef.EachScript {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.ScriptDef.Format(sc, ctx.AliasMapRecord.Script()))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsPropListPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.PropListDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.PropListDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsDerivedCorePropertyPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.DerivedCorePropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.DerivedCorePropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsEmojiPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.EmojiDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.EmojiDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsDerivedBinaryPropertyPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.DerivedBinaryPropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.DerivedBinaryPropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsDerivedNormalizationPropPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.DerivedNormalizationPropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.DerivedNormalizationPropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsGraphemeBreakPropertyPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.GraphemeBreakPropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.GraphemeBreakPropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsWordBreakPropertyPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.WordBreakPropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.WordBreakPropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	case op.IsSentenceBreakPropertyPrefix(g.SetOperation):
		for prop := range ctx.DefRecord.SentenceBreakPropDef.EachProperty {
			_, err = fmt.Fprintln(g.Writer, ctx.DefRecord.SentenceBreakPropDef.Format(prop))
			if err != nil {
				return err
			}
		}
		return nil
	}
	return errors.New(op.UnknowPropertyPrefixError(g.SetOperation))
}

// httpClient is used for every download. The zero-valued http.Client has no
// timeout, so a stalled connection would hang `guniset download` forever.
var httpClient = &http.Client{Timeout: 5 * time.Minute}

// maxContentSize bounds a single downloaded file so a wrong or malicious URL
// cannot fill the disk. The largest UCD file is well under 4 MiB.
const maxContentSize = 32 << 20 // 32 MiB

func fetchContent(url string, output string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("cannot fetch %s: %v", url, err)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot fetch %s: %v", url, err)
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cannot fetch %s: %s", url, resp.Status)
	}
	// write to a temporary file. after write, rename it to the final output
	tmp, err := os.CreateTemp(path.Dir(output), path.Base(output)+".*.tmp")
	if err != nil {
		return fmt.Errorf("cannot create temporary file for %s: %v", output, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op after a successful rename
	// Read one byte past the limit so an oversized response is detected instead
	// of being silently truncated.
	written, err := io.Copy(tmp, io.LimitReader(resp.Body, maxContentSize+1))
	if err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot read body %s: %v", url, err)
	}
	if written > maxContentSize {
		_ = tmp.Close()
		return fmt.Errorf("cannot fetch %s: response exceeds %d bytes", url, maxContentSize)
	}
	if err = tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, output)
}

var revPattern = regexp.MustCompile(`^[1-9][0-9]+\.[0-9]+\.[0-9]+$`)

const LATEST_REV = "latest"

type Revision struct {
	major, minor, patch int
}

func NewRevision(rev string) (*Revision, error) {
	rev1s := strings.Split(rev, ".")
	if len(rev1s) != 3 {
		return nil, fmt.Errorf("invalid revision %q", rev)
	}
	major, err := strconv.Atoi(rev1s[0])
	if err != nil {
		return nil, fmt.Errorf("invalid revision %q", rev)
	}
	minor, err := strconv.Atoi(rev1s[1])
	if err != nil {
		return nil, fmt.Errorf("invalid revision %q", rev)
	}
	patch, err := strconv.Atoi(rev1s[2])
	if err != nil {
		return nil, fmt.Errorf("invalid revision %q", rev)
	}
	return &Revision{major, minor, patch}, nil
}

func (rev *Revision) Compare(rev2 *Revision) int {
	if rev.major != rev2.major {
		return rev.major - rev2.major
	}
	if rev.minor != rev2.minor {
		return rev.minor - rev2.minor
	}
	return rev.patch - rev2.patch
}

func compareRevision(rev1s string, rev2s string) int {
	rev1, err := NewRevision(rev1s)
	if err != nil {
		return -1
	}
	rev2, err := NewRevision(rev2s)
	if err != nil {
		return 1
	}
	return rev1.Compare(rev2)
}

func fetchUnicodeData(rev string, output string) error {
	if !revPattern.MatchString(rev) && rev != LATEST_REV {
		return fmt.Errorf("invalid revision %q", rev)
	}
	if rev != LATEST_REV && compareRevision(rev, "13.0.0") < 0 {
		return fmt.Errorf("unsupported revision %q, please use a revision >= 13.0.0", rev)
	}
	if err := os.MkdirAll(output, 0o755); err != nil {
		return fmt.Errorf("cannot create output directory %s: %v", output, err)
	}

	targets := []string{
		"extracted/DerivedGeneralCategory.txt", "EastAsianWidth.txt", "PropertyValueAliases.txt",
		"Scripts.txt", "ScriptExtensions.txt", "PropList.txt", "DerivedCoreProperties.txt",
		"emoji/emoji-data.txt", "extracted/DerivedBinaryProperties.txt", "DerivedNormalizationProps.txt",
		"auxiliary/GraphemeBreakProperty.txt", "auxiliary/WordBreakProperty.txt", "auxiliary/SentenceBreakProperty.txt",
		"CaseFolding.txt",
	}
	if rev == LATEST_REV {
		rev = "UCD/latest"
	}
	for _, target := range targets {
		url := fmt.Sprintf("https://www.unicode.org/Public/%s/ucd/%s", rev, target)
		log.Printf("@@ try downloading %s to %s", url, output)
		err := fetchContent(url, path.Join(output, path.Base(target)))
		if err != nil {
			return err
		}
	}

	// for emoji sequence
	targets = []string{
		"emoji-sequences.txt",
		"emoji-zwj-sequences.txt",
	}
	for _, target := range targets {
		var url string
		if rev == "UCD/latest" || compareRevision(rev, "17.0.0") >= 0 {
			url = fmt.Sprintf("https://www.unicode.org/Public/%s/emoji/%s", rev, target)
		} else {
			revs := strings.Split(rev, ".")
			url = fmt.Sprintf("https://www.unicode.org/Public/emoji/%s.%s/%s", revs[0], revs[1], target)
		}
		log.Printf("@@ try downloading %s to %s", url, output)
		err := fetchContent(url, path.Join(output, path.Base(target)))
		if err != nil {
			return err
		}
	}
	return nil
}

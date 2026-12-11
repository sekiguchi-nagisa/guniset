package op

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/sekiguchi-nagisa/guniset/set"
)

type DataHeader struct {
	Filename string
	Created  string
}

type DataHeaders struct {
	List []DataHeader
}

func (d *DataHeaders) Print(writer io.Writer) error {
	for _, info := range d.List {
		_, err := fmt.Fprintf(writer, "- %s\n  %s\n", info.Filename, info.Created)
		if err != nil {
			return err
		}
	}
	return nil
}

type UnicodeData struct {
	GeneralCategory           string // DerivedGeneralCategory.txt
	EastAsianWidth            string // EastAsianWidth.txt
	Scripts                   string // Scripts.txt
	ScriptExtensions          string // ScriptExtensions.txt
	PropertyValueAliases      string // PropertyValueAliases.txt
	PropList                  string // PropList.txt
	DerivedCoreProperties     string // DerivedCoreProperties.txt
	EmojiData                 string // emoji-data.txt
	DerivedBinaryProperties   string // DerivedBinaryProperties.txt
	DerivedNormalizationProps string // DerivedNormalizationProps.txt
	GraphemeBreakProperty     string // GraphemeBreakProperty.txt
	WordBreakProperty         string // WordBreakProperty.txt
	SentenceBreakProperty     string // SentenceBreakProperty.txt
	CaseFolding               string // CaseFolding.txt
	EmojiSequences            string // emoji-sequences.txt
	EmojiZwjSequences         string // emoji-zwj-sequences.txt
}

func NewUnicodeData(unicodeDir string) *UnicodeData {
	return &UnicodeData{
		GeneralCategory:           path.Join(unicodeDir, "DerivedGeneralCategory.txt"),
		EastAsianWidth:            path.Join(unicodeDir, "EastAsianWidth.txt"),
		Scripts:                   path.Join(unicodeDir, "Scripts.txt"),
		ScriptExtensions:          path.Join(unicodeDir, "ScriptExtensions.txt"),
		PropertyValueAliases:      path.Join(unicodeDir, "PropertyValueAliases.txt"),
		PropList:                  path.Join(unicodeDir, "PropList.txt"),
		DerivedCoreProperties:     path.Join(unicodeDir, "DerivedCoreProperties.txt"),
		EmojiData:                 path.Join(unicodeDir, "emoji-data.txt"),
		DerivedBinaryProperties:   path.Join(unicodeDir, "DerivedBinaryProperties.txt"),
		DerivedNormalizationProps: path.Join(unicodeDir, "DerivedNormalizationProps.txt"),
		GraphemeBreakProperty:     path.Join(unicodeDir, "GraphemeBreakProperty.txt"),
		WordBreakProperty:         path.Join(unicodeDir, "WordBreakProperty.txt"),
		SentenceBreakProperty:     path.Join(unicodeDir, "SentenceBreakProperty.txt"),
		CaseFolding:               path.Join(unicodeDir, "CaseFolding.txt"),
		EmojiSequences:            path.Join(unicodeDir, "emoji-sequences.txt"),
		EmojiZwjSequences:         path.Join(unicodeDir, "emoji-zwj-sequences.txt"),
	}
}

type UniSetMap[T comparable] = map[T]*set.UniSet

type DefRecord struct {
	ScriptDef                   *ScriptDef
	PropListDef                 *PropertyDef[PropList]
	DerivedCorePropDef          *PropertyDef[DerivedCoreProperty]
	EmojiDef                    *PropertyDef[Emoji]
	DerivedBinaryPropDef        *PropertyDef[DerivedBinaryProperty]
	DerivedNormalizationPropDef *PropertyDef[DerivedNormalizationProp]
	GraphemeBreakPropDef        *PropertyDef[GraphemeBreakProperty]
	WordBreakPropDef            *PropertyDef[WordBreakProperty]
	SentenceBreakPropDef        *PropertyDef[SentenceBreakProperty]
}

type EvalContext struct {
	Headers                     DataHeaders
	CateMap                     UniSetMap[GeneralCategory]
	EawMap                      UniSetMap[EastAsianWidth]
	AliasMapRecord              *AliasMapRecord
	DefRecord                   DefRecord
	ScriptMap                   UniSetMap[Script]
	ScriptXMap                  UniSetMap[Script]
	PropListMap                 UniSetMap[PropList]
	DerivedCorePropMap          UniSetMap[DerivedCoreProperty]
	EmojiMap                    UniSetMap[Emoji]
	DerivedBinaryPropMap        UniSetMap[DerivedBinaryProperty]
	DerivedNormalizationPropMap UniSetMap[DerivedNormalizationProp]
	GraphemeBreakPropMap        UniSetMap[GraphemeBreakProperty]
	WordBreakPropMap            UniSetMap[WordBreakProperty]
	SentenceBreakPropMap        UniSetMap[SentenceBreakProperty]
	CaseFoldingMap              *CaseFoldMap
	StringPropertyMap           StringPropertyMap
}

func NewEvalContext(data *UnicodeData) (*EvalContext, error) {
	headers := DataHeaders{}
	catMap, err := LoadGeneralCategoryMap(data.GeneralCategory, &headers)
	if err != nil {
		return nil, err
	}
	eawMap, err := LoadEastAsianWidthMap(data.EastAsianWidth, &headers)
	if err != nil {
		return nil, err
	}
	aliasMaps, err := LoadTargetAliasMap(data.PropertyValueAliases, &headers)
	if err != nil {
		return nil, err
	}
	scriptDef, scriptMap, err := LoadScriptMap(data.Scripts, aliasMaps.Script(), &headers)
	if err != nil {
		return nil, err
	}
	scriptXMap, err := LoadScriptXMap(data.ScriptExtensions, scriptDef, scriptMap, aliasMaps.Script(), &headers)
	if err != nil {
		return nil, err
	}
	propDef, propListMap, err := LoadPropertyMap[PropList](data.PropList, &headers)
	if err != nil {
		return nil, err
	}
	derivedCorePropDef, derivedCorePropMap, err := LoadPropertyMapWithJoin[DerivedCoreProperty](data.DerivedCoreProperties, &headers, true)
	if err != nil {
		return nil, err
	}
	emojiDef, emojiMap, err := LoadPropertyMap[Emoji](data.EmojiData, &headers)
	if err != nil {
		return nil, err
	}
	derivedBinaryPropDef, derivedBinaryPropMap, err := LoadPropertyMap[DerivedBinaryProperty](data.DerivedBinaryProperties, &headers)
	if err != nil {
		return nil, err
	}
	derivedNormPropDef, derivedNormPropMap, err := LoadPropertyMap[DerivedNormalizationProp](data.DerivedNormalizationProps, &headers)
	if err != nil {
		return nil, err
	}
	graphemePropDef, graphemePropMap, err := LoadPropertyMap[GraphemeBreakProperty](data.GraphemeBreakProperty, &headers)
	if err != nil {
		return nil, err
	}
	wordPropDef, wordPropMap, err := LoadPropertyMap[WordBreakProperty](data.WordBreakProperty, &headers)
	if err != nil {
		return nil, err
	}
	sentencePropDef, sentencePropMap, err := LoadPropertyMap[SentenceBreakProperty](data.SentenceBreakProperty, &headers)
	if err != nil {
		return nil, err
	}
	caseFoldingMap, err := LoadCaseFoldingMap(data.CaseFolding, &headers)
	if err != nil {
		return nil, err
	}
	stringPropertyMap := make(StringPropertyMap)
	err = LoadStringPropertyMap(data.EmojiSequences, &headers, stringPropertyMap)
	if err != nil {
		return nil, err
	}
	err = LoadStringPropertyMap(data.EmojiZwjSequences, &headers, stringPropertyMap)
	if err != nil {
		return nil, err
	}

	return &EvalContext{
		Headers:        headers,
		CateMap:        catMap,
		EawMap:         eawMap,
		AliasMapRecord: aliasMaps,
		DefRecord: DefRecord{
			ScriptDef:                   scriptDef,
			PropListDef:                 propDef,
			DerivedCorePropDef:          derivedCorePropDef,
			EmojiDef:                    emojiDef,
			DerivedBinaryPropDef:        derivedBinaryPropDef,
			DerivedNormalizationPropDef: derivedNormPropDef,
			GraphemeBreakPropDef:        graphemePropDef,
			WordBreakPropDef:            wordPropDef,
			SentenceBreakPropDef:        sentencePropDef,
		},
		ScriptMap:                   scriptMap,
		ScriptXMap:                  scriptXMap,
		PropListMap:                 propListMap,
		DerivedCorePropMap:          derivedCorePropMap,
		EmojiMap:                    emojiMap,
		DerivedBinaryPropMap:        derivedBinaryPropMap,
		DerivedNormalizationPropMap: derivedNormPropMap,
		GraphemeBreakPropMap:        graphemePropMap,
		WordBreakPropMap:            wordPropMap,
		SentenceBreakPropMap:        sentencePropMap,
		CaseFoldingMap:              caseFoldingMap,
		StringPropertyMap:           stringPropertyMap,
	}, nil
}

func (e *EvalContext) FillEawN() *set.UniSet {
	eawSet := e.EawMap[EAW_N]
	if eawSet != nil {
		return eawSet
	}
	tmpSet := set.NewUniSetAll()
	builder := set.UniSetBuilder{}
	for eaw := range EachEastAsianWidth {
		if eaw != EAW_N {
			builder.AddSet(e.EawMap[eaw])
		}
	}
	tmpSet.RemoveSet(new(builder.Build()))
	e.EawMap[EAW_N] = &tmpSet
	return e.EawMap[EAW_N]
}

func (e *EvalContext) FillScriptUnknown() *set.UniSet {
	scriptSet := e.ScriptMap[e.DefRecord.ScriptDef.Unknown()]
	if scriptSet != nil {
		return scriptSet
	}
	tmpSet := set.NewUniSetAll()
	builder := set.UniSetBuilder{}
	for sc := range e.DefRecord.ScriptDef.EachScript {
		if sc != e.DefRecord.ScriptDef.Unknown() {
			builder.AddSet(e.ScriptMap[sc])
		}
	}
	tmpSet.RemoveSet(new(builder.Build()))
	e.ScriptMap[e.DefRecord.ScriptDef.Unknown()] = &tmpSet
	return e.ScriptMap[e.DefRecord.ScriptDef.Unknown()]
}

type DataLoader struct {
	name    string
	file    *os.File
	scanner *bufio.Scanner
	lineno  int
	header  DataHeader
}

func NewDataLoader(p string) (DataLoader, error) {
	f, err := os.Open(p)
	if err != nil {
		return DataLoader{}, err
	}
	return DataLoader{name: path.Base(p), file: f, scanner: bufio.NewScanner(f), lineno: 0}, nil
}

func (d *DataLoader) next() bool {
	ok := d.scanner.Scan()
	if ok {
		d.lineno++
	}
	return ok
}

func (d *DataLoader) line() string {
	return d.scanner.Text()
}

func (d *DataLoader) Next(yield func(int, string) bool) {
	for d.next() {
		if !yield(d.lineno, d.line()) {
			break
		}
	}
}

func (d *DataLoader) err() error {
	return d.scanner.Err()
}

func (d *DataLoader) formatErr(e error) error {
	return fmt.Errorf("%s:%d: [load error] %s", d.name, d.lineno, e.Error())
}

func parseEntry(line string, join bool) (runeRange set.RuneRange, property string, err error) {
	// line: 1D167..1D169  ; InCB; Extend # Mn
	// line: 1EE5B         ; Grapheme_Base # Lo

	// extract runeRange
	line = strings.TrimSpace(strings.Split(line, "#")[0])
	ss := strings.Split(line, ";")
	if len(ss) < 2 {
		return runeRange, "",
			fmt.Errorf("invalid entry (expected at least 2 fields): %s", line)
	}
	cc := strings.Split(strings.TrimSpace(ss[0]), "..")
	runeRange.First, err = set.ParseRune(cc[0])
	if err != nil {
		return
	}
	runeRange.Last = runeRange.First
	if len(cc) == 2 {
		runeRange.Last, err = set.ParseRune(cc[1])
		if err != nil {
			return
		}
	}

	// extract property
	if join {
		var pp []string
		for _, s := range ss[1:] {
			pp = append(pp, strings.TrimSpace(s))
		}
		property = strings.Join(pp, "_")
	} else {
		property = strings.TrimSpace(ss[1])
	}
	return
}

func (d *DataLoader) Load(callback func(string) error) error {
	defer func(reader io.ReadCloser) {
		_ = reader.Close()
	}(d.file)
	for lineno, line := range d.Next {
		if lineno == 1 && strings.HasPrefix(line, "#") {
			d.header.Filename = strings.TrimPrefix(line, "# ")
			continue
		}
		if lineno == 2 && strings.HasPrefix(line, "#") {
			d.header.Created = strings.TrimPrefix(line, "# ")
			continue
		}
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		// parse entry
		err := callback(line)
		if err != nil {
			return d.formatErr(err)
		}
	}
	err := d.err()
	if err != nil {
		return d.formatErr(err)
	}
	return nil
}

func (d *DataLoader) LoadProperties(join bool, callback func(set.RuneRange, string) error) error {
	return d.Load(func(line string) error {
		runeRange, property, err := parseEntry(line, join)
		if err != nil {
			return err
		}
		return callback(runeRange, property)
	})
}

func LoadGeneralCategoryMap(filename string, dbInfoList *DataHeaders) (setMap UniSetMap[GeneralCategory], e error) {
	builderMap := map[GeneralCategory]*set.UniSetBuilder{}
	for cate := range EachGeneralCategory {
		builderMap[cate] = &set.UniSetBuilder{}
	}

	// load
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, err
	}
	err = loader.LoadProperties(false, func(runeRange set.RuneRange, property string) error {
		cate, err := ParseGeneralCategory(property, nil)
		if err != nil {
			return err
		}
		builderMap[cate].AddRange(runeRange)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// build
	setMap = map[GeneralCategory]*set.UniSet{}
	for cate, builder := range builderMap {
		setMap[cate] = new(builder.Build())
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return
}

func LoadEastAsianWidthMap(filename string, dbInfoList *DataHeaders) (setMap UniSetMap[EastAsianWidth], e error) {
	builderMap := map[EastAsianWidth]*set.UniSetBuilder{}
	for eaw := range EachEastAsianWidth {
		if eaw == EAW_N {
			continue // fill N later
		}
		builderMap[eaw] = &set.UniSetBuilder{}
	}

	// load
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, err
	}
	err = loader.LoadProperties(false, func(runeRange set.RuneRange, property string) error {
		eaw, err := ParseEastAsianWidth(property, nil)
		if err != nil {
			return err
		}
		if eaw != EAW_N { // skip N (fill later)
			builderMap[eaw].AddRange(runeRange)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// build
	setMap = map[EastAsianWidth]*set.UniSet{}
	for cate, builder := range builderMap {
		setMap[cate] = new(builder.Build())
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return
}

func LoadTargetAliasMap(filename string, dbInfoList *DataHeaders) (*AliasMapRecord, error) {
	aliasMapRecord := NewAliasMapRecord()
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, err
	}
	err = loader.Load(func(line string) error {
		return aliasMapRecord.Resolve(line)
	})
	if err != nil {
		return nil, err
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return aliasMapRecord, nil
}

func LoadScriptMap(filename string, aliasMap *AliasMap, dbInfoList *DataHeaders) (def *ScriptDef, setMap UniSetMap[Script], e error) {
	builderMap := map[Script]*set.UniSetBuilder{}
	nameToScript := map[string]Script{}

	// load
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, nil, err
	}
	err = loader.LoadProperties(false, func(runeRange set.RuneRange, property string) error {
		if _, ok := nameToScript[property]; !ok { // init
			script := Script(len(nameToScript))
			nameToScript[property] = script
			builderMap[script] = &set.UniSetBuilder{}
		}
		script := nameToScript[property]
		builderMap[script].AddRange(runeRange)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	// fix-up
	longs := make([]string, len(nameToScript))
	for k, v := range nameToScript {
		longs[v] = k
	}
	scriptDef := NewScriptDef(longs, aliasMap)

	// build
	setMap = map[Script]*set.UniSet{}
	for cate, builder := range builderMap {
		setMap[cate] = new(builder.Build())
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return scriptDef, setMap, nil
}

func LoadScriptXMap(filename string, def *ScriptDef, scriptSetMap UniSetMap[Script], aliasMap *AliasMap, dbInfoList *DataHeaders) (setMap UniSetMap[Script], e error) {
	builderMap := map[Script]*set.UniSetBuilder{}
	foundSetBuilder := set.UniSetBuilder{}

	// load
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, err
	}
	err = loader.LoadProperties(false, func(runeRange set.RuneRange, property string) error {
		ss := strings.SplitSeq(property, " ")
		for s := range ss {
			script, err := def.Parse(s, aliasMap)
			if err != nil {
				return err
			}
			if _, ok := builderMap[script]; !ok { // lazy init
				builderMap[script] = &set.UniSetBuilder{}
			}
			builderMap[script].AddRange(runeRange)
			foundSetBuilder.AddRange(runeRange)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// build
	common, err := def.Parse("Common", aliasMap)
	if err != nil {
		return nil, err
	}
	inherited, err := def.Parse("Inherited", aliasMap)
	if err != nil {
		return nil, err
	}
	foundSet := foundSetBuilder.Build()
	setMap = map[Script]*set.UniSet{}
	for script, uniSet := range scriptSetMap {
		builder := set.UniSetBuilder{}
		if script == common || script == inherited {
			for r := range uniSet.Iter {
				if !foundSet.Find(r) {
					builder.Add(r)
				}
			}
		} else {
			builder.AddSet(uniSet)
			if r, ok := builderMap[script]; ok {
				builder.AddSet(new(r.Build()))
			}
		}
		setMap[script] = new(builder.Build())
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return setMap, nil
}

func LoadPropertyMapWithJoin[T ~int](filename string, dbInfoList *DataHeaders, join bool) (def *PropertyDef[T], setMap UniSetMap[T], e error) {
	builderMap := map[T]*set.UniSetBuilder{}
	nameToProp := map[string]T{}

	// load
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, nil, err
	}
	err = loader.LoadProperties(join, func(runeRange set.RuneRange, property string) error {
		if _, ok := nameToProp[property]; !ok { // init
			script := T(len(nameToProp))
			nameToProp[property] = script
			builderMap[script] = &set.UniSetBuilder{}
		}
		script := nameToProp[property]
		builderMap[script].AddRange(runeRange)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	// fix-up
	longs := make([]string, len(nameToProp))
	for k, v := range nameToProp {
		longs[v] = k
	}
	propDef := NewPropertyDef[T](longs)

	// build
	setMap = map[T]*set.UniSet{}
	for cate, builder := range builderMap {
		setMap[cate] = new(builder.Build())
	}
	dbInfoList.List = append(dbInfoList.List, loader.header)
	return propDef, setMap, nil
}

func LoadPropertyMap[T ~int](filename string, dbInfoList *DataHeaders) (def *PropertyDef[T], setMap UniSetMap[T], e error) {
	return LoadPropertyMapWithJoin[T](filename, dbInfoList, false)
}

func LoadCaseFoldingMap(filename string, dbInfoList *DataHeaders) (*CaseFoldMap, error) {
	loader, err := NewDataLoader(filename)
	if err != nil {
		return nil, err
	}
	var foldPairs [][2]rune
	err = loader.Load(func(line string) error {
		ss := strings.Split(line, ";")
		if len(ss) != 4 {
			return fmt.Errorf("invalid case folding map: %s", line)
		}
		before := strings.TrimSpace(ss[0])
		t := strings.TrimSpace(ss[1])
		after := strings.TrimSpace(ss[2])
		if t != "C" && t != "S" {
			return nil
		}
		beforeRune, err := set.ParseRune(before)
		if err != nil {
			return err
		}
		afterRune, err := set.ParseRune(after)
		if err != nil {
			return err
		}
		//caseFoldingMap[beforeRune] = afterRune
		foldPairs = append(foldPairs, [2]rune{beforeRune, afterRune})
		return nil
	})
	if err != nil {
		return nil, err
	}

	dbInfoList.List = append(dbInfoList.List, loader.header)
	caseFoldingMap := NewCaseFoldMap(foldPairs)
	return caseFoldingMap, nil
}

func LoadStringPropertyMap(filename string, dbInfoList *DataHeaders, propertyMap StringPropertyMap) error {
	loader, err := NewDataLoader(filename)
	if err != nil {
		return err
	}
	err = loader.Load(func(line string) error {
		ss := strings.Split(line, ";")
		if len(ss) < 2 {
			return fmt.Errorf("invalid string property map: %s", line)
		}
		codes := strings.TrimSpace(ss[0])
		property := strings.TrimSpace(ss[1])
		if _, ok := propertyMap[property]; !ok {
			propertyMap[property] = []String{}
		}
		if strings.Contains(codes, "..") { // range
			ranges := strings.Split(codes, "..")
			first, err := set.ParseRune(ranges[0])
			if err != nil {
				return err
			}
			last, err := set.ParseRune(ranges[1])
			if err != nil {
				return err
			}
			for r := first; r <= last; r++ {
				str := NewString([]rune{r})
				propertyMap[property] = append(propertyMap[property], str)
			}
		} else { //
			var runes []rune
			for c := range strings.SplitSeq(codes, " ") {
				r, err := set.ParseRune(c)
				if err != nil {
					return err
				}
				runes = append(runes, r)
			}
			str := NewString(runes)
			propertyMap[property] = append(propertyMap[property], str)
		}
		return nil
	})
	if err != nil {
		return err
	}

	dbInfoList.List = append(dbInfoList.List, loader.header)
	for _, v := range propertyMap {
		slices.SortFunc(v, func(a, b String) int {
			return strings.Compare(a.String(), b.String())
		})
	}
	return nil
}

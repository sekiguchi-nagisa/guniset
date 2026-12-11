package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/alecthomas/kong"
	"github.com/sekiguchi-nagisa/guniset/op"
)

type CLIGen struct {
	Set    string `arg:"" required:"" help:"Specify set operation"`
	Filter string `optional:"" help:"Filter output (all: include all, bmp: only bmp, non-bmp: exclude bmp)" enum:"all,bmp,non-bmp" default:"all"`
}

type CLIQuery struct {
	String    bool   `optional:"" short:"s" default:"false" help:"treat as UTF-8 string"`
	CodePoint string `arg:"" required:"" help:"Specify code point to query"`
}

type CLIInfo struct {
}

type CLISample struct {
	Set    string   `arg:"" required:"" help:"Specify set operation"`
	Filter string   `optional:"" help:"Filter output (all: include all, bmp: only bmp, non-bmp: exclude bmp)" enum:"all,bmp,non-bmp" default:"all"`
	Limit  *int     `optional:"" xor:"g" help:"Limit sampling count (default: 5)"`
	Ratio  *float64 `optional:"" xor:"g" help:"Sampling ratio (up to 1.0)"`
	Seed   *uint64  `optional:"" help:"Specify random seed. if not specified, use time.Now().UnixNano()"`
	Format string   `optional:"" help:"Specify output format (codepoint, string, utf8escape. default: codepoint). if string is specified, output as WTF-8 string" enum:"codepoint,string,utf8escape" default:"codepoint"`
}

type CLIStrings struct {
	Property string `arg:"" required:"" help:"Specify string property"`
	Format   string `optional:"" help:"Specify output format (codepoint, string, utf8escape. default: codepoint). if string is specified, output as WTF-8 string" enum:"codepoint,string,utf8escape" default:"codepoint"`
}

type CLIEnum struct {
	Property string `arg:"" required:"" help:"Specify enumerating property"`
}

type CLIDownload struct {
	Output string `arg:"" required:"" help:"Specify output directory name"`
	Rev    string `optional:"" help:"Specify revision (Unicode13.0.0 or later)" default:"latest"`
}

var CLI struct {
	Version  kong.VersionFlag `short:"v" help:"Show version information"`
	Generate CLIGen           `cmd:"" help:"Generate Unicode set"`
	Query    CLIQuery         `cmd:"" help:"Query code point property"`
	Info     CLIInfo          `cmd:"" help:"Show information about Unicode database"`
	Sample   CLISample        `cmd:"" help:"Sample Unicode code points"`
	Strings  CLIStrings       `cmd:"" help:"Show Unicode string property"`
	Enum     CLIEnum          `cmd:"" help:"Enumerate Unicode properties"`
	Download CLIDownload      `cmd:"" help:"Download Unicode database"`
}

var version = "" // for version embedding (specified like "-X main.version=v0.1.0")

func getVersion() string {
	info, ok := debug.ReadBuildInfo()
	if ok {
		rev := "unknown"
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				rev = setting.Value
				break
			}
		}
		var v = info.Main.Version
		if version != "" { // set by "-X main.version=v0.1.0"
			v = version
		}
		return fmt.Sprintf("%s (%s)", v, rev)
	} else {
		return "(unknown)"
	}
}

func resolveGunisetDir() (string, error) {
	gunisetDir := os.Getenv("GUNISET_DIR")
	if gunisetDir == "" {
		gunisetDir = "." // unset or empty both mean "current directory"
	}
	info, err := os.Stat(gunisetDir)
	if err != nil {
		return "", fmt.Errorf("cannot resolve GUNISET_DIR (%s): %v", gunisetDir, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("GUNISET_DIR is not a directory: %s", gunisetDir)
	}
	// Report every missing file at once: failing on the first one would make the
	// user run the command repeatedly to discover the full extent.
	data := op.NewUnicodeData(gunisetDir)
	if missing := data.MissingFiles(); len(missing) > 0 {
		return "", fmt.Errorf(
			"GUNISET_DIR (%s) is missing %d of %d required Unicode data files:\n  %s\n"+
				"run `guniset download %s` to fetch them",
			gunisetDir, len(missing), len(data.Paths()),
			strings.Join(missing, "\n  "), gunisetDir)
	}
	return gunisetDir, nil
}

func (c *CLIGen) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, c.Set)
	if err != nil {
		return err
	}
	printOp, ok := strToSetPrintOps[c.Filter]
	if !ok {
		return fmt.Errorf("unknown filter %q", c.Filter)
	}
	return g.RunAndPrint(printOp)
}

func (c *CLIQuery) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, c.CodePoint)
	if err != nil {
		return err
	}
	return g.Query(c.String)
}

func (c *CLIInfo) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, "")
	if err != nil {
		return err
	}
	return g.Info()
}

func (c *CLISample) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, c.Set)
	if err != nil {
		return err
	}
	printOp, ok := strToSetPrintOps[c.Filter]
	if !ok {
		return fmt.Errorf("unknown filter %q", c.Filter)
	}
	format, ok := strToPrintFormat[c.Format]
	if !ok {
		return fmt.Errorf("unknown format %q", c.Format)
	}
	if c.Limit != nil && *c.Limit < 0 {
		return fmt.Errorf("invalid limit %d", *c.Limit)
	}
	var seed uint64 = 0
	if c.Seed != nil {
		seed = *c.Seed
	} else {
		seed = uint64(time.Now().UnixNano())
	}
	return g.RunAndSampling(seed, printOp, format, c.Limit, c.Ratio)
}

func (c *CLIStrings) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, c.Property)
	if err != nil {
		return err
	}
	format, ok := strToPrintFormat[c.Format]
	if !ok {
		return fmt.Errorf("unknown format %q", c.Format)
	}
	return g.RunStrings(format)
}

func (c *CLIEnum) Run() error {
	gunisetDir, err := resolveGunisetDir()
	if err != nil {
		return err
	}
	g, err := NewGUniSetFromDir(gunisetDir, os.Stdout, c.Property)
	if err != nil {
		return err
	}
	return g.EnumerateProperty()
}

func (c *CLIDownload) Run() error {
	return fetchUnicodeData(c.Rev, c.Output)
}

func main() {
	ctx := kong.Parse(&CLI, kong.UsageOnError(), kong.Vars{"version": getVersion()})
	err := ctx.Run()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

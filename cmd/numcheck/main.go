// Command numcheck checks the numbers in an AI answer against the tool results the model was given.
//
//	numcheck answer.txt tool.json [more sources...]
//	cat answer.txt | numcheck - tool.json
//
// A source ending in .json is read as JSON; anything else as plain text. Each source is named after
// its file. The exit status is 0 when every number is found or near, 1 when any is not found or
// miscalculated (a sum the answer writes out is wrong), and 2 when the command can't run.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/devrei/numcheck"
)

func main() {
	all := flag.Bool("all", false, "list every number, not only those that are near or not found")
	asJSON := flag.Bool("json", false, "print the marks as JSON")
	decimal := flag.String("decimal", "auto", "the answer's decimal mark: auto, point (1,234.5) or comma (1.234,5)")
	dates := flag.String("dates", "auto", "the order in the answer's dates like 07/01/2015: auto, day (7 January) or month (July 1)")
	plain := flag.Bool("no-color", false, "print without colour (also when NO_COLOR is set, or output is not a terminal unless CLICOLOR_FORCE is set)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: numcheck [flags] ANSWER SOURCE...\n\n"+
			"Checks every number in ANSWER (a file, or - for standard input) against the\n"+
			"numbers in the SOURCE files: the tool results the model was given.\n"+
			"A SOURCE ending in .json is read as JSON, anything else as text.\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() < 2 {
		flag.Usage()
		os.Exit(2)
	}

	answerName := flag.Arg(0)
	answer, err := readFile(answerName)
	if err != nil {
		fail(err)
	}
	var sources []numcheck.Source
	for _, path := range flag.Args()[1:] {
		s, err := readSource(path)
		if err != nil {
			fail(err)
		}
		sources = append(sources, s)
	}

	opts := numcheck.Options{}
	switch *decimal {
	case "auto":
	case "point":
		opts.Decimal = numcheck.DecimalPoint
	case "comma":
		opts.Decimal = numcheck.DecimalComma
	default:
		fail(fmt.Errorf("-decimal must be auto, point or comma, not %q", *decimal))
	}
	switch *dates {
	case "auto":
	case "day":
		opts.DateOrder = numcheck.DayFirst
	case "month":
		opts.DateOrder = numcheck.MonthFirst
	default:
		fail(fmt.Errorf("-dates must be auto, day or month, not %q", *dates))
	}
	marks := numcheck.CheckWith(answer, sources, opts)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(marks); err != nil {
			fail(err)
		}
	} else {
		if answerName == "-" {
			answerName = "standard input"
		}
		var names []string
		for _, s := range sources {
			names = append(names, s.Name)
		}
		force := os.Getenv("CLICOLOR_FORCE") != "" && os.Getenv("CLICOLOR_FORCE") != "0"
		st := newStyle(!*plain && os.Getenv("NO_COLOR") == "" && (isTerminal(os.Stdout) || force))
		report(os.Stdout, st, answerName, names, answer, marks, *all, width())
	}
	for _, m := range marks {
		if m.Status == numcheck.NotFound || m.Status == numcheck.Miscalculated {
			os.Exit(1)
		}
	}
}

func readFile(path string) (string, error) {
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(os.Stdin)
	} else {
		b, err = os.ReadFile(path)
	}
	return string(b), err
}

func readSource(path string) (numcheck.Source, error) {
	text, err := readFile(path)
	if err != nil {
		return numcheck.Source{}, err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if strings.EqualFold(filepath.Ext(path), ".json") {
		var data any
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			return numcheck.Source{}, fmt.Errorf("%s is not valid JSON: %w", path, err)
		}
		return numcheck.Source{Name: name, Data: data}, nil
	}
	return numcheck.Source{Name: name, Text: text}, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "numcheck:", err)
	os.Exit(2)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// width is the text width: the terminal's ($COLUMNS) less the margin, at most 76 for reading.
func width() int {
	w := 80
	if c := os.Getenv("COLUMNS"); c != "" {
		fmt.Sscan(c, &w)
	}
	return max(30, min(w-4, 76))
}

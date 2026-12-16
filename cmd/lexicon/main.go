// Command lexicon works on localization files without the server: check
// them, round-trip them, and list validation issues.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "roundtrip":
		os.Exit(roundtrip(os.Args[2:]))
	case "validate":
		os.Exit(validateFiles(os.Args[2:]))
	case "load":
		os.Exit(load(os.Args[2:]))
	case "check":
		os.Exit(check())
	case "hunt":
		os.Exit(hunt(os.Args[2:]))
	case "plural":
		if len(os.Args) != 3 {
			usage()
		}
		r, _ := l10n.PluralRuleFor(os.Args[2])
		b, _ := json.Marshal(r.Forms)
		fmt.Println(string(b))
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  lexicon roundtrip FILE...         parse, write, compare structure and bytes
  lexicon validate [-json] FILE...  check translations in files
  lexicon load [flags]              import dataset releases through the API
  lexicon check < lines.jsonl       validate JSON lines {format, locale, source, numerus, forms}
  lexicon plural LOCALE             Qt plural form names for a locale
  lexicon hunt [-dir hunts]         validate shipped files listed in hunt manifests`)
	os.Exit(2)
}

func roundtrip(args []string) int {
	fail := 0
	for _, p := range args {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		r, err := l10n.CheckRoundTrip(data)
		if err != nil {
			fmt.Printf("%s: %v\n", p, err)
			fail++
			continue
		}
		fmt.Printf("%s: units=%d structural=%t bytes_identical=%t diffs=%d\n", p, r.Units, r.Structural, r.BytesIdentical, len(r.Diffs))
		for i, d := range r.Diffs {
			if i == 5 {
				break
			}
			fmt.Println("  ", d)
		}
		if !r.Structural {
			fail++
		}
	}
	if fail > 0 {
		return 1
	}
	return 0
}

func validateFiles(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print issues as JSON lines")
	fs.Parse(args)
	exit := 0
	for _, p := range fs.Args() {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		doc, err := l10n.Parse(data)
		if err != nil {
			fmt.Printf("%s: %v\n", p, err)
			exit = 1
			continue
		}
		counts := map[string]int{}
		for _, u := range doc.Units {
			if u.Obsolete() || !u.HasTranslation || u.State == "unfinished" || allEmpty(u.Forms) {
				continue
			}
			issues := validate.Check(validate.Input{Format: doc.Format, Locale: doc.Language, Source: u.Source, Numerus: u.Numerus, Forms: u.Forms})
			for _, is := range issues {
				counts[string(is.Severity)+" "+is.Rule]++
				if *asJSON {
					b, _ := json.Marshal(map[string]any{"file": p, "line": u.Line, "context": u.Context, "id": u.ID, "source": u.Source, "comment": u.Comment, "numerus": u.Numerus, "forms": u.Forms, "issue": is})
					fmt.Println(string(b))
				}
				if is.Severity == validate.Error {
					exit = 1
				}
			}
		}
		if !*asJSON {
			keys := make([]string, 0, len(counts))
			for k := range counts {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			var b bytes.Buffer
			for _, k := range keys {
				fmt.Fprintf(&b, " %s=%d", k, counts[k])
			}
			fmt.Printf("%s: %d units%s\n", p, len(doc.Units), b.String())
		}
	}
	return exit
}

func allEmpty(forms []string) bool {
	for _, f := range forms {
		if f != "" {
			return false
		}
	}
	return true
}

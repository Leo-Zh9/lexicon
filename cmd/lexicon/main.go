// Command lexicon works on localization files without the server: check
// them, round-trip them, and list validation issues.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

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
  lexicon validate [-json|-github] [-fail-on error|review|none] FILE|DIR...
                                    check translations in files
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
	github := fs.Bool("github", false, "print GitHub Actions annotations (errors, and review items as warnings)")
	failOn := fs.String("fail-on", "error", "exit 1 on: error, review, or none (report only)")
	style := fs.String("placeholders", "", "qt or printf (default: from the file format)")
	fs.Parse(args)
	switch *failOn {
	case "error", "review", "none":
	default:
		fmt.Fprintf(os.Stderr, "-fail-on must be error, review or none, not %q\n", *failOn)
		return 2
	}
	paths, err := expand(fs.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	failed := false
	total := map[validate.Severity]int{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		doc, err := l10n.Parse(data)
		if err != nil {
			if *github {
				fmt.Printf("::error file=%s,title=lexicon::%s\n", ghProperty(p), ghEscape(err.Error()))
			} else {
				fmt.Printf("%s: %v\n", p, err)
			}
			failed = true
			continue
		}
		st := *style
		if st == "" {
			st = l10n.DefaultPlaceholderStyle(doc.Format)
		}
		counts := map[string]int{}
		for _, u := range doc.Units {
			if !finished(&u) {
				continue
			}
			issues := validate.Check(validate.Input{Format: doc.Format, Placeholders: st, Locale: doc.Language, Source: u.Source, Numerus: u.Numerus, Forms: u.Forms})
			for _, is := range issues {
				counts[string(is.Severity)+" "+is.Rule]++
				total[is.Severity]++
				switch {
				case *asJSON:
					b, _ := json.Marshal(map[string]any{"file": p, "line": u.Line, "context": u.Context, "id": u.ID, "source": u.Source, "comment": u.Comment, "numerus": u.Numerus, "forms": u.Forms, "issue": is})
					fmt.Println(string(b))
				case *github && is.Severity != validate.Warning:
					kind := "error"
					if is.Severity == validate.Review {
						kind = "warning"
					}
					fmt.Printf("::%s file=%s,line=%d,title=%s::%s\n", kind, ghProperty(p), u.Line, "lexicon "+is.Rule,
						ghEscape(fmt.Sprintf("%s (%s: %q → %q)", is.Message, u.Context, short(u.Source), short(strings.Join(u.Forms, " | ")))))
				}
				if is.Severity == validate.Error && *failOn != "none" || is.Severity == validate.Review && *failOn == "review" {
					failed = true
				}
			}
		}
		if !*asJSON && !*github {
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
	if *github {
		fmt.Printf("lexicon: %d files, %d errors, %d to review, %d warnings\n", len(paths), total[validate.Error], total[validate.Review], total[validate.Warning])
	}
	if failed {
		return 1
	}
	return 0
}

// expand turns directory arguments into the .ts and .xliff files below them.
// TypeScript shares the .ts extension, so a .ts file found this way is kept
// only if it can be Qt TS. A file named on the command line is always read.
func expand(args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		st, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			out = append(out, a)
			continue
		}
		err = filepath.WalkDir(a, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			switch filepath.Ext(p) {
			case ".ts":
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				if !isTypeScript(data) {
					out = append(out, p)
				}
			case ".xliff", ".xlf":
				out = append(out, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// isTypeScript reports UTF-8 text that is not XML. Anything else, such as a
// UTF-16 or damaged Qt file, is left for the parser to reject.
func isTypeScript(data []byte) bool {
	text := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\ufeff")))
	return utf8.Valid(data) && bytes.IndexByte(data, 0) < 0 && !bytes.HasPrefix(text, []byte("<"))
}

// finished reports a translation that ships: not obsolete, not marked
// unfinished or needing work, and not empty.
func finished(u *l10n.Unit) bool {
	if u.Obsolete() || !u.HasTranslation || u.State == "unfinished" || u.State == "new" || strings.HasPrefix(u.State, "needs-") {
		return false
	}
	return !allEmpty(u.Forms)
}

// ghEscape escapes a workflow command message.
func ghEscape(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

// ghProperty escapes a workflow command property. File names come from the
// checked-out branch, so one with a line break could start its own command.
func ghProperty(s string) string {
	return strings.NewReplacer(":", "%3A", ",", "%2C").Replace(ghEscape(s))
}

func short(s string) string {
	r := []rune(strings.ReplaceAll(s, "\n", " "))
	if len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

func allEmpty(forms []string) bool {
	for _, f := range forms {
		if f != "" {
			return false
		}
	}
	return true
}

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

// check reads JSON lines {format, locale, source, numerus, forms} from stdin
// and writes the validator's issues for each line, for scripts in other
// languages.
func check() int {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 16<<20)
	out := json.NewEncoder(os.Stdout)
	for in.Scan() {
		var r struct {
			Format  string   `json:"format"`
			Locale  string   `json:"locale"`
			Source  string   `json:"source"`
			Numerus bool     `json:"numerus"`
			Forms   []string `json:"forms"`
		}
		if err := json.Unmarshal(in.Bytes(), &r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		f := l10n.Format(r.Format)
		forms := make([]string, len(r.Forms))
		for i, s := range r.Forms {
			forms[i] = l10n.ContentFromDisplay(f, r.Source, s)
		}
		issues := validate.Check(validate.Input{Format: f, Placeholders: l10n.DefaultPlaceholderStyle(f), Locale: r.Locale, Source: r.Source, Numerus: r.Numerus, Forms: forms})
		if issues == nil {
			issues = []validate.Issue{}
		}
		out.Encode(issues)
	}
	return 0
}

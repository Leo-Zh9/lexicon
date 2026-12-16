//go:build js && wasm

// Command wasm exposes the validator and release diff to the browser:
// GOOS=js GOARCH=wasm go build -o site/lexicon.wasm ./cmd/wasm
//
// Files are passed in as bytes and never leave the page.
package main

import (
	"encoding/json"
	"strings"
	"syscall/js"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

type issue struct {
	Line     int      `json:"line"`
	Context  string   `json:"context"`
	ID       string   `json:"id,omitempty"`
	Source   string   `json:"source"`
	Forms    []string `json:"forms"`
	Rule     string   `json:"rule"`
	Severity string   `json:"severity"`
	Message  string   `json:"message"`
}

type checkResult struct {
	OK         bool           `json:"ok"`
	Error      string         `json:"error,omitempty"`
	Format     string         `json:"format,omitempty"`
	Language   string         `json:"language,omitempty"`
	Units      int            `json:"units"`
	Translated int            `json:"translated"`
	Unfinished int            `json:"unfinished"`
	Obsolete   int            `json:"obsolete"`
	Counts     map[string]int `json:"counts"`
	ByRule     map[string]int `json:"by_rule"`
	Issues     []issue        `json:"issues"`
}

func bytesOf(v js.Value) []byte {
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b
}

func parse(data []byte) (*l10n.Document, string) {
	d, err := l10n.Parse(data)
	if err != nil {
		return nil, err.Error()
	}
	return d, ""
}

func finished(u *l10n.Unit) bool {
	if u.Obsolete() || !u.HasTranslation || u.State == "unfinished" || strings.HasPrefix(u.State, "needs-") || u.State == "new" {
		return false
	}
	for _, f := range u.Forms {
		if f != "" {
			return true
		}
	}
	return false
}

func check(data []byte) checkResult {
	r := checkResult{Counts: map[string]int{}, ByRule: map[string]int{}, Issues: []issue{}}
	d, err := parse(data)
	if err != "" {
		r.Error = err
		return r
	}
	r.OK, r.Format, r.Language = true, string(d.Format), d.Language
	style := l10n.DefaultPlaceholderStyle(d.Format)
	for i := range d.Units {
		u := &d.Units[i]
		if u.Obsolete() {
			r.Obsolete++
			continue
		}
		r.Units++
		if !finished(u) {
			if u.HasTranslation {
				r.Unfinished++
			}
			continue
		}
		r.Translated++
		for _, is := range validate.Check(validate.Input{Format: d.Format, Placeholders: style, Locale: d.Language, Source: u.Source, Numerus: u.Numerus, Forms: u.Forms}) {
			r.Counts[string(is.Severity)]++
			r.ByRule[is.Rule]++
			r.Issues = append(r.Issues, issue{Line: u.Line, Context: u.Context, ID: u.ID, Source: l10n.DisplayText(d.Format, u.Source),
				Forms: u.Forms, Rule: is.Rule, Severity: string(is.Severity), Message: is.Message})
		}
	}
	return r
}

type diffItem struct {
	Kind     string `json:"kind"`
	Line     int    `json:"line"`
	Context  string `json:"context"`
	Source   string `json:"source"`
	Previous string `json:"previous,omitempty"`
	Similar  bool   `json:"similar,omitempty"`
	Stale    bool   `json:"stale,omitempty"`
}

type diffResult struct {
	OK          bool       `json:"ok"`
	Error       string     `json:"error,omitempty"`
	Added       int        `json:"added"`
	Modified    int        `json:"modified"`
	Unchanged   int        `json:"unchanged"`
	Removed     int        `json:"removed"`
	BySimilar   int        `json:"modified_by_similarity"`
	Reusable    int        `json:"reusable"`
	Stale       int        `json:"stale"`
	NeedWork    int        `json:"need_work"`
	HasTargets  bool       `json:"has_translations"`
	Items       []diffItem `json:"items"`
	RemovedList []diffItem `json:"removed_items"`
}

// diff compares two versions of a file. When the older one carries
// translations, it also counts how many can be reused as they are (same
// string, same source) and how many go stale (source changed).
func diff(oldData, newData []byte) diffResult {
	r := diffResult{Items: []diffItem{}, RemovedList: []diffItem{}}
	a, err := parse(oldData)
	if err != "" {
		r.Error = "older file: " + err
		return r
	}
	b, err := parse(newData)
	if err != "" {
		r.Error = "newer file: " + err
		return r
	}
	r.OK = true
	changes, removed := l10n.Diff(a, b)
	for i := range a.Units {
		if finished(&a.Units[i]) {
			r.HasTargets = true
			break
		}
	}
	for _, c := range changes {
		it := diffItem{Kind: c.Kind, Line: c.Unit.Line, Context: c.Unit.Context, Source: l10n.DisplayText(b.Format, c.Unit.Source), Similar: c.BySimilarity}
		if c.Previous != nil && c.Kind == l10n.ChangeModified {
			it.Previous = l10n.DisplayText(a.Format, c.Previous.Source)
		}
		switch c.Kind {
		case l10n.ChangeAdded:
			r.Added++
			r.NeedWork++
		case l10n.ChangeModified:
			r.Modified++
			r.NeedWork++
			if c.BySimilarity {
				r.BySimilar++
			}
			if finished(c.Previous) {
				r.Stale++
				it.Stale = true
			}
		case l10n.ChangeUnchanged:
			r.Unchanged++
			if finished(c.Previous) {
				r.Reusable++
			} else {
				r.NeedWork++
			}
		}
		if c.Kind != l10n.ChangeUnchanged && len(r.Items) < 5000 {
			r.Items = append(r.Items, it)
		}
	}
	r.Removed = len(removed)
	for _, u := range removed {
		if len(r.RemovedList) < 5000 {
			r.RemovedList = append(r.RemovedList, diffItem{Kind: l10n.ChangeRemoved, Line: u.Line, Context: u.Context, Source: l10n.DisplayText(a.Format, u.Source)})
		}
	}
	return r
}

func jsonString(v any) js.Value {
	b, _ := json.Marshal(v)
	return js.ValueOf(string(b))
}

func main() {
	js.Global().Set("lexiconCheck", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return jsonString(check(bytesOf(args[0])))
	}))
	js.Global().Set("lexiconDiff", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return jsonString(diff(bytesOf(args[0]), bytesOf(args[1])))
	}))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("lexicon-ready"))
	select {}
}

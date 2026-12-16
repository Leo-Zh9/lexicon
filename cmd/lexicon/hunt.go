package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

type huntManifest struct {
	Target string `json:"target"`
	Repo   string `json:"repo"`
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
	Files  []struct {
		Path    string `json:"path"`
		Role    string `json:"role"`
		Cache   string `json:"cache"`
		Skipped string `json:"skipped"`
	} `json:"files"`
}

type huntFinding struct {
	Target  string         `json:"target"`
	Repo    string         `json:"repo"`
	Ref     string         `json:"ref"`
	Path    string         `json:"path"`
	Line    int            `json:"line"`
	URL     string         `json:"url"`
	Locale  string         `json:"locale"`
	Context string         `json:"context"`
	Comment string         `json:"comment,omitempty"`
	Source  string         `json:"source"`
	Numerus bool           `json:"numerus,omitempty"`
	Forms   []string       `json:"forms"`
	Issue   validate.Issue `json:"issue"`
}

// hunt validates every finished translation in the files a hunt manifest
// lists and writes each error with a permalink to its line at the tagged
// commit. Source templates, unfinished and obsolete messages are skipped.
func hunt(args []string) int {
	fs := flag.NewFlagSet("hunt", flag.ExitOnError)
	dir := fs.String("dir", "hunts", "directory with manifests/ and cache/")
	out := fs.String("out", "hunts/findings", "output directory")
	fs.Parse(args)
	mans, _ := filepath.Glob(filepath.Join(*dir, "manifests", "*.json"))
	sort.Strings(mans)
	os.MkdirAll(*out, 0o755)
	summary := map[string]any{}
	for _, mp := range mans {
		raw, err := os.ReadFile(mp)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var m huntManifest
		if err := json.Unmarshal(raw, &m); err != nil {
			fmt.Fprintln(os.Stderr, mp, err)
			return 1
		}
		cached := false
		for _, fe := range m.Files {
			if fe.Cache != "" {
				if _, err := os.Stat(filepath.Join(*dir, fe.Cache)); err == nil {
					cached = true
				}
				break
			}
		}
		if !cached {
			// Files are fetched on demand and may be deleted to save disk;
			// the earlier findings for this target stay as they are.
			fmt.Printf("%-18s files not in cache, previous findings kept\n", m.Target)
			if old, err := os.ReadFile(filepath.Join(*out, "summary.json")); err == nil {
				var prev map[string]any
				if json.Unmarshal(old, &prev) == nil && prev[m.Target] != nil {
					summary[m.Target] = prev[m.Target]
				}
			}
			continue
		}
		f, err := os.Create(filepath.Join(*out, m.Target+".jsonl"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		enc := json.NewEncoder(f)
		enc.SetEscapeHTML(false)
		stats := map[string]any{"repo": m.Repo, "ref": m.Ref, "commit": m.Commit}
		files, units, errorsN, rejected, skipped := 0, 0, 0, map[string]string{}, 0
		byRule := map[string]int{}
		for _, fe := range m.Files {
			if fe.Skipped != "" {
				skipped++
				continue
			}
			if fe.Role == "source" {
				continue
			}
			data, err := os.ReadFile(filepath.Join(*dir, fe.Cache))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			doc, err := l10n.Parse(data)
			if err != nil {
				rejected[fe.Path] = err.Error()
				continue
			}
			files++
			style := l10n.DefaultPlaceholderStyle(doc.Format)
			for _, u := range doc.Units {
				if u.Obsolete() || !u.HasTranslation || u.State == "unfinished" || strings.HasPrefix(u.State, "needs-") || allEmpty(u.Forms) {
					continue
				}
				units++
				for _, is := range validate.Check(validate.Input{Format: doc.Format, Placeholders: style, Locale: doc.Language, Source: u.Source, Numerus: u.Numerus, Forms: u.Forms}) {
					if is.Severity != validate.Error {
						continue
					}
					errorsN++
					byRule[is.Rule]++
					enc.Encode(huntFinding{Target: m.Target, Repo: m.Repo, Ref: m.Ref, Path: fe.Path, Line: u.Line,
						URL:    fmt.Sprintf("https://github.com/%s/blob/%s/%s#L%d", m.Repo, m.Commit, fe.Path, u.Line),
						Locale: doc.Language, Context: u.Context, Comment: u.Comment, Source: u.Source, Numerus: u.Numerus, Forms: u.Forms, Issue: is})
				}
			}
		}
		f.Close()
		stats["files_scanned"], stats["translated_units"], stats["errors"], stats["by_rule"] = files, units, errorsN, byRule
		stats["files_rejected"], stats["files_skipped_too_large"] = rejected, skipped
		summary[m.Target] = stats
		fmt.Printf("%-18s %-16s files=%-4d units=%-7d errors=%-4d rejected=%d %v\n", m.Target, m.Ref, files, units, errorsN, len(rejected), byRule)
	}
	b, _ := json.MarshalIndent(summary, "", " ")
	os.WriteFile(filepath.Join(*out, "summary.json"), append(b, '\n'), 0o644)
	return 0
}

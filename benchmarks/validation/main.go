// Experiment D: validation effectiveness. Naturally occurring defects in
// shipped files, then labelled corruptions and benign edits on a clean
// sample. Export-gate cases (stale, unapproved) run through the store. See
// docs/evaluation-protocol.md.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/db"
	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/store"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

type file struct{ Locale, Role, Cache string }

type manifest struct {
	Dataset      string `json:"dataset"`
	Resource     string `json:"resource"`
	SourceLocale string `json:"source_locale"`
	Format       string `json:"format"`
	Releases     []struct {
		Name  string `json:"name"`
		Files []file `json:"files"`
	} `json:"releases"`
}

type unit struct {
	Dataset, Locale, Context, Key, Source string
	Format                                l10n.Format
	Numerus                               bool
	Forms                                 []string
}

func (u unit) input(forms []string) validate.Input {
	return validate.Input{Format: u.Format, Placeholders: l10n.DefaultPlaceholderStyle(u.Format), Locale: u.Locale, Source: u.Source, Numerus: u.Numerus, Forms: forms}
}

type finding struct {
	Dataset string         `json:"dataset"`
	Locale  string         `json:"locale"`
	Context string         `json:"context"`
	Key     string         `json:"key"`
	Source  string         `json:"source"`
	Forms   []string       `json:"forms"`
	Issue   validate.Issue `json:"issue"`
}

type caseStats struct {
	Applied    int `json:"applied"`
	AsError    int `json:"detected_as_error"`
	AsAnyIssue int `json:"detected_as_any_issue"`
}

func main() {
	root := flag.String("mysql", "root:lexicon-root@tcp(127.0.0.1:3306)/", "MySQL root DSN")
	out := flag.String("out", "results/raw/validation.json", "raw summary")
	findingsOut := flag.String("findings", "results/raw/natural-defects.jsonl", "every error found in shipped files")
	perDataset := flag.Int("sample", 300, "clean units sampled per dataset")
	flag.Parse()
	rng := rand.New(rand.NewPCG(20261215, 0))
	res := map[string]any{"go": runtime.Version(), "date": time.Now().UTC().Format(time.RFC3339), "seed": 20261215}
	ff, err := os.Create(*findingsOut)
	must(err)
	defer ff.Close()
	enc := json.NewEncoder(ff)
	corruptions := map[string]*caseStats{}
	benign := map[string]*caseStats{}
	var checked int
	var checkTime time.Duration
	for _, mp := range []string{"datasets/manifests/keepassxc.json", "datasets/manifests/firefox-ios.json"} {
		raw, err := os.ReadFile(mp)
		must(err)
		var m manifest
		must(json.Unmarshal(raw, &m))
		rel := m.Releases[len(m.Releases)-1]
		units := load(m, rel.Files)
		natural := map[string]int{}
		naturalLocales := map[string]bool{}
		var clean []unit
		for _, u := range units {
			start := time.Now()
			is := validate.Check(u.input(u.Forms))
			checkTime += time.Since(start)
			checked++
			if len(is) == 0 {
				clean = append(clean, u)
			}
			for _, i := range is {
				if i.Severity != validate.Error {
					continue
				}
				natural[i.Rule]++
				naturalLocales[u.Locale] = true
				enc.Encode(finding{u.Dataset, u.Locale, u.Context, u.Key, u.Source, u.Forms, i})
			}
		}
		rng.Shuffle(len(clean), func(i, j int) { clean[i], clean[j] = clean[j], clean[i] })
		byKey := map[string][]unit{}
		for _, u := range clean {
			byKey[u.Key] = append(byKey[u.Key], u)
		}
		// Each case gets up to perDataset clean units where it applies, taken
		// in the same shuffled order.
		names := make([]string, 0, len(corruptors))
		for n := range corruptors {
			names = append(names, n)
		}
		sort.Strings(names)
		missed := map[string][]finding{}
		missedInline := map[string]int{}
		for _, name := range names {
			for _, u := range clean {
				if c := corruptions[m.Dataset+"/"+name]; c != nil && c.Applied >= *perDataset {
					break
				}
				forms, ok := corruptors[name](u, rng)
				if !ok {
					continue
				}
				if !record(corruptions, m.Dataset+"/"+name, u, forms) {
					if len(missed[name]) < 5 {
						missed[name] = append(missed[name], finding{u.Dataset, u.Locale, u.Context, u.Key, u.Source, forms, validate.Issue{Rule: name}})
					}
					if name == "broken_inline_formatting" {
						missedInline[droppedTag(u.Forms, forms)]++
					}
				}
			}
		}
		for _, u := range clean {
			if c := benign[m.Dataset+"/reorder_placeholders"]; c != nil && c.Applied >= *perDataset {
				break
			}
			if forms, ok := reorder(u); ok {
				record(benign, m.Dataset+"/reorder_placeholders", u, forms)
			}
		}
		for _, u := range clean {
			if c := benign[m.Dataset+"/other_locale_translation"]; c != nil && c.Applied >= *perDataset {
				break
			}
			for _, other := range byKey[u.Key] {
				if other.Locale != u.Locale && len(other.Forms) == len(u.Forms) {
					record(benign, m.Dataset+"/other_locale_translation", u, other.Forms)
					break
				}
			}
		}
		res["missed_"+m.Dataset] = missed
		res["missed_inline_by_tag_"+m.Dataset] = missedInline
		res["natural_"+m.Dataset] = map[string]any{"release": rel.Name, "units": len(units), "clean_units": len(clean),
			"errors_by_rule": natural, "locales_with_errors": len(naturalLocales)}
		fmt.Printf("%s %s: %d translated units, %d clean, errors %v in %d locales\n", m.Dataset, rel.Name, len(units), len(clean), natural, len(naturalLocales))
	}
	res["corruptions"] = corruptions
	res["benign"] = benign
	res["validation_us_per_unit"] = float64(checkTime.Microseconds()) / float64(checked)
	res["export_gate"] = exportGate(*root, rng)
	keys := func(m map[string]*caseStats) []string {
		var k []string
		for x := range m {
			k = append(k, x)
		}
		sort.Strings(k)
		return k
	}
	for _, k := range keys(corruptions) {
		c := corruptions[k]
		fmt.Printf("corruption %-40s applied=%4d error=%4d any=%4d\n", k, c.Applied, c.AsError, c.AsAnyIssue)
	}
	for _, k := range keys(benign) {
		c := benign[k]
		fmt.Printf("benign     %-40s applied=%4d error=%4d any=%4d\n", k, c.Applied, c.AsError, c.AsAnyIssue)
	}
	fmt.Printf("validation: %.1f µs per unit over %d units\n", res["validation_us_per_unit"], checked)
	b, _ := json.MarshalIndent(res, "", " ")
	must(os.WriteFile(*out, append(b, '\n'), 0o644))
}

// record checks one variant and reports whether it was flagged as an error.
func record(m map[string]*caseStats, name string, u unit, forms []string) bool {
	c := m[name]
	if c == nil {
		c = &caseStats{}
		m[name] = c
	}
	c.Applied++
	is := validate.Check(u.input(forms))
	if validate.Blocking(is) {
		c.AsError++
	}
	if len(is) > 0 {
		c.AsAnyIssue++
	}
	return validate.Blocking(is)
}

// load returns finished translations of every locale whose source unit is
// in the release's source file.
func load(m manifest, files []file) []unit {
	var src *l10n.Document
	for _, f := range files {
		if f.Role == "source" {
			src = parse(f.Cache)
		}
	}
	inSource := map[string]l10n.Unit{}
	for _, u := range src.Units {
		if !u.Obsolete() {
			inSource[u.Key()] = u
		}
	}
	var out []unit
	for _, f := range files {
		if f.Role != "translation" {
			continue
		}
		d := parse(f.Cache)
		for _, u := range d.Units {
			s, ok := inSource[u.Key()]
			if !ok || u.Obsolete() || !u.HasTranslation || u.State == "unfinished" || strings.HasPrefix(u.State, "needs-") || u.State == "new" || empty(u.Forms) || s.Source != u.Source {
				continue
			}
			out = append(out, unit{Dataset: m.Dataset, Locale: f.Locale, Context: u.Context, Key: u.Key(), Source: u.Source, Format: d.Format, Numerus: u.Numerus, Forms: u.Forms})
		}
	}
	return out
}

func parse(cache string) *l10n.Document {
	data, err := os.ReadFile(filepath.Join("datasets", cache))
	must(err)
	d, err := l10n.Parse(data)
	must(err)
	return d
}

func empty(f []string) bool {
	for _, s := range f {
		if s != "" {
			return false
		}
	}
	return true
}

func placeholders(u unit) []l10n.Placeholder {
	return l10n.Placeholders(l10n.DefaultPlaceholderStyle(u.Format), u.Source)
}

// mapForms applies f to the first form containing token, if any.
func mapForms(forms []string, token string, f func(string) string) ([]string, bool) {
	out := append([]string(nil), forms...)
	for i, s := range out {
		if strings.Contains(s, token) {
			out[i] = f(s)
			return out, true
		}
	}
	return nil, false
}

var htmlClose = regexp.MustCompile(`</(b|i|u|a|strong|em|span|p|li|ul|ol|qt|html|body|font|code|tt)>`)

var corruptors = map[string]func(unit, *rand.Rand) ([]string, bool){
	"delete_placeholder": func(u unit, _ *rand.Rand) ([]string, bool) {
		ps := placeholders(u)
		if len(ps) == 0 {
			return nil, false
		}
		tok := ps[0].Token
		return mapForms(u.Forms, tok, func(s string) string { return strings.Replace(s, tok, "", 1) })
	},
	"add_placeholder": func(u unit, _ *rand.Rand) ([]string, bool) {
		extra := " %9"
		if u.Format == l10n.FormatXLIFF {
			extra = " %9$@"
		}
		out := append([]string(nil), u.Forms...)
		out[0] += extra
		return out, true
	},
	"duplicate_placeholder": func(u unit, _ *rand.Rand) ([]string, bool) {
		ps := placeholders(u)
		if len(ps) == 0 || !ps[0].Positional {
			return nil, false
		}
		tok := ps[0].Token
		return mapForms(u.Forms, tok, func(s string) string { return s + " " + tok })
	},
	"lookalike_placeholder": func(u unit, r *rand.Rand) ([]string, bool) {
		ps := placeholders(u)
		if len(ps) == 0 || ps[0].Arg == 0 {
			return nil, false
		}
		tok := ps[0].Token
		n := fmt.Sprint(ps[0].Arg)
		look := []string{"٪" + n, n + "%", "$" + n}[r.IntN(3)]
		return mapForms(u.Forms, tok, func(s string) string { return strings.Replace(s, tok, look, 1) })
	},
	"broken_xml": func(u unit, _ *rand.Rand) ([]string, bool) {
		if u.Format != l10n.FormatXLIFF {
			return nil, false
		}
		out := append([]string(nil), u.Forms...)
		if i := strings.LastIndex(out[0], "</"); i >= 0 {
			out[0] = out[0][:i]
		} else {
			out[0] += " & "
		}
		return out, true
	},
	"broken_inline_formatting": func(u unit, _ *rand.Rand) ([]string, bool) {
		if u.Format == l10n.FormatXLIFF {
			if !strings.Contains(u.Forms[0], ` id="`) {
				return nil, false
			}
			out := append([]string(nil), u.Forms...)
			out[0] = strings.Replace(out[0], ` id="`, ` id="9`, 1)
			return out, true
		}
		for i, s := range u.Forms {
			if loc := htmlClose.FindAllStringIndex(s, -1); len(loc) > 0 {
				out := append([]string(nil), u.Forms...)
				last := loc[len(loc)-1]
				out[i] = s[:last[0]] + s[last[1]:]
				return out, true
			}
		}
		return nil, false
	},
	"missing_plural_form": func(u unit, _ *rand.Rand) ([]string, bool) {
		if !u.Numerus || len(u.Forms) < 2 {
			return nil, false
		}
		return append([]string(nil), u.Forms[:len(u.Forms)-1]...), true
	},
}

// droppedTag names the closing tag a corruption removed.
func droppedTag(before, after []string) string {
	for i := range before {
		if i < len(after) && before[i] != after[i] {
			b, a := htmlClose.FindAllString(before[i], -1), htmlClose.FindAllString(after[i], -1)
			cb := map[string]int{}
			for _, t := range b {
				cb[t]++
			}
			for _, t := range a {
				cb[t]--
			}
			for t, n := range cb {
				if n > 0 {
					return t
				}
			}
		}
	}
	return "?"
}

// reorder swaps the first two distinct positional placeholders, which
// positional substitution allows.
func reorder(u unit) ([]string, bool) {
	var toks []string
	seen := map[string]bool{}
	for _, p := range placeholders(u) {
		if p.Positional && p.Arg > 0 && !seen[p.Token] && (u.Format == l10n.FormatTS || strings.Contains(p.Token, "$")) {
			seen[p.Token] = true
			toks = append(toks, p.Token)
		}
	}
	if len(toks) < 2 {
		return nil, false
	}
	a, b := toks[0], toks[1]
	out := make([]string, len(u.Forms))
	changed := false
	for i, s := range u.Forms {
		if strings.Contains(s, a) && strings.Contains(s, b) {
			s = strings.ReplaceAll(s, a, "\x00")
			s = strings.ReplaceAll(s, b, a)
			s = strings.ReplaceAll(s, "\x00", b)
			changed = true
		}
		out[i] = s
	}
	return out, changed
}

// exportGate checks the release export gate against ground truth from the
// files. Stale: a synthetic next release of Firefox iOS with 100 sampled
// source strings edited under the same ids. Unapproved: KeePassXC's real
// unfinished German translations.
func exportGate(root string, rng *rand.Rand) map[string]any {
	ctx := context.Background()
	name := "bench_gate"
	admin, err := db.OpenMySQL(root)
	must(err)
	defer admin.Close()
	admin.Exec("DROP DATABASE IF EXISTS " + name)
	_, err = admin.Exec("CREATE DATABASE " + name)
	must(err)
	defer admin.Exec("DROP DATABASE " + name)
	conn, err := db.OpenMySQL(root + name)
	must(err)
	defer conn.Close()
	_, err = db.MigrateMySQL(ctx, conn)
	must(err)
	st := store.New(conn, slog.New(slog.NewTextHandler(io.Discard, nil)))
	out := map[string]any{}

	// Stale.
	fm := readManifest("datasets/manifests/firefox-ios.json")
	rel := fm.Releases[len(fm.Releases)-1]
	locale := "de"
	srcFile, trFile := pick(rel.Files, "source", ""), pick(rel.Files, "translation", locale)
	p, _ := st.CreateProject(ctx, store.Project{Slug: "f", Name: "f", SourceLocale: fm.SourceLocale, PlaceholderStyle: l10n.PlaceholdersPrintf})
	ra, _ := st.CreateRelease(ctx, p.ID, "a", false)
	imp(ctx, st, p, ra, fm.Resource, srcFile, read(srcFile.Cache))
	imp(ctx, st, p, ra, fm.Resource, trFile, read(trFile.Cache))
	tr := parse(trFile.Cache)
	finished := map[string]bool{}
	for _, u := range tr.Units {
		if u.HasTranslation && !empty(u.Forms) && !strings.HasPrefix(u.State, "needs-") {
			finished[u.Key()] = true
		}
	}
	src := parse(srcFile.Cache)
	var candidates []int
	for i, u := range src.Units {
		if finished[u.Key()] {
			candidates = append(candidates, i)
		}
	}
	rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	edited := map[string]bool{}
	for _, i := range candidates[:100] {
		src.Units[i].Source += " (edited)"
		edited[src.Units[i].File+"\x1f"+src.Units[i].ID] = true
	}
	syn, err := l10n.Write(src)
	must(err)
	rb, _ := st.CreateRelease(ctx, p.ID, "b", false)
	imp(ctx, st, p, rb, fm.Resource, srcFile, syn)
	rep, _, err := st.Export(ctx, p, rb, fm.Resource, locale, "release", true)
	must(err)
	tp, fp := 0, 0
	for _, is := range rep.Issues {
		if is.Rule != validate.RuleStale {
			continue
		}
		if edited[is.Context+"\x1f"+is.UnitID] {
			tp++
		} else {
			fp++
		}
	}
	out["stale"] = map[string]any{"dataset": fm.Dataset, "release": rel.Name, "locale": locale, "edited": len(edited), "flagged_edited": tp, "flagged_other": fp,
		"issues_listed": len(rep.Issues), "export_ready": rep.Ready}

	// Unapproved.
	km := readManifest("datasets/manifests/keepassxc.json")
	krel := km.Releases[len(km.Releases)-1]
	// The locale with the most unfinished translations in the release.
	best := -1
	for _, f := range krel.Files {
		if f.Role != "translation" {
			continue
		}
		n := 0
		for _, u := range parse(f.Cache).Units {
			if !u.Obsolete() && u.State == "unfinished" && !empty(u.Forms) {
				n++
			}
		}
		if n > best {
			best, locale = n, f.Locale
		}
	}
	kp, _ := st.CreateProject(ctx, store.Project{Slug: "k", Name: "k", SourceLocale: km.SourceLocale})
	kr, _ := st.CreateRelease(ctx, kp.ID, krel.Name, false)
	ks, kt := pick(krel.Files, "source", ""), pick(krel.Files, "translation", locale)
	imp(ctx, st, kp, kr, km.Resource, ks, read(ks.Cache))
	imp(ctx, st, kp, kr, km.Resource, kt, read(kt.Cache))
	inSource := map[string]bool{}
	for _, u := range parse(ks.Cache).Units {
		if !u.Obsolete() {
			inSource[u.Key()] = true
		}
	}
	expected := 0
	for _, u := range parse(kt.Cache).Units {
		if inSource[u.Key()] && !u.Obsolete() && u.State == "unfinished" && !empty(u.Forms) {
			expected++
		}
	}
	krep, _, err := st.Export(ctx, kp, kr, km.Resource, locale, "release", true)
	must(err)
	out["unapproved"] = map[string]any{"dataset": km.Dataset, "release": krel.Name, "locale": locale, "unfinished_in_file": expected,
		"flagged_unapproved": krep.Unapproved, "export_ready": krep.Ready, "by_rule": krep.ByRule}
	fmt.Printf("export gate: %v\n", out)
	return out
}

func readManifest(p string) manifest {
	raw, err := os.ReadFile(p)
	must(err)
	var m manifest
	must(json.Unmarshal(raw, &m))
	return m
}

func read(cache string) []byte {
	b, err := os.ReadFile(filepath.Join("datasets", cache))
	must(err)
	return b
}

func pick(files []file, role, loc string) file {
	for _, f := range files {
		if f.Role == role && (role == "source" || f.Locale == loc) {
			return f
		}
	}
	log.Fatalf("no %s file for %q", role, loc)
	return file{}
}

func imp(ctx context.Context, st *store.Store, p *store.Project, r *store.Release, resource string, f file, data []byte) {
	_, err := st.Import(ctx, p, r, data, store.ImportOptions{Resource: resource, Locale: f.Locale, Role: f.Role})
	must(err)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

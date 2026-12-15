// Experiment F: export fidelity. Parser round trips for every dataset file,
// then import and draft export through the store for the evaluation
// releases. See docs/evaluation-protocol.md.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/db"
	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

type manifest struct {
	Dataset      string `json:"dataset"`
	Resource     string `json:"resource"`
	SourceLocale string `json:"source_locale"`
	Releases     []struct {
		Name  string `json:"name"`
		Files []struct {
			Locale, Role, Cache string
		} `json:"files"`
	} `json:"releases"`
}

type parserStats struct {
	Files          int            `json:"files"`
	Rejected       map[string]int `json:"rejected_by_code"`
	Units          int            `json:"units"`
	Structural     int            `json:"files_structurally_identical"`
	BytesIdentical int            `json:"files_byte_identical"`
	ByteDiffKinds  map[string]int `json:"byte_difference_kinds"`
	FieldDiffs     map[string]int `json:"unit_field_differences"`
}

type systemStats struct {
	Dataset        string         `json:"dataset"`
	Release        string         `json:"release"`
	Files          int            `json:"files"`
	UnitsCompared  int            `json:"units_compared"`
	UnitsEqual     int            `json:"units_equal"`
	FieldDiffs     map[string]int `json:"unit_field_differences"`
	ObsoleteLeft   int            `json:"obsolete_units_left_out"`
	NotInSource    int            `json:"units_not_in_source_left_out"`
	UnfinishedKept int            `json:"unfinished_units"`
	HeaderEqual    int            `json:"files_with_equal_header"`
	BytesIdentical int            `json:"files_byte_identical"`
	Deterministic  bool           `json:"second_export_identical"`
}

func main() {
	root := flag.String("mysql", "root:lexicon-root@tcp(127.0.0.1:3306)/", "MySQL root DSN")
	out := flag.String("out", "results/raw/fidelity.json", "raw output")
	flag.Parse()
	res := map[string]any{"go": runtime.Version(), "date": time.Now().UTC().Format(time.RFC3339)}
	var system []systemStats
	for _, mp := range []string{"datasets/manifests/keepassxc.json", "datasets/manifests/firefox-ios.json"} {
		raw, err := os.ReadFile(mp)
		must(err)
		var m manifest
		must(json.Unmarshal(raw, &m))
		ps := parserStats{Rejected: map[string]int{}, ByteDiffKinds: map[string]int{}, FieldDiffs: map[string]int{}}
		for _, r := range m.Releases {
			for _, f := range r.Files {
				data, err := os.ReadFile(filepath.Join("datasets", f.Cache))
				must(err)
				ps.Files++
				rt, err := l10n.CheckRoundTrip(data)
				if err != nil {
					code := "other"
					if pe, ok := err.(*l10n.ParseError); ok {
						code = pe.Code
					}
					ps.Rejected[code]++
					continue
				}
				ps.Units += rt.Units
				if rt.Structural {
					ps.Structural++
				}
				for _, d := range rt.Diffs {
					ps.FieldDiffs[diffField(d)]++
				}
				if rt.BytesIdentical {
					ps.BytesIdentical++
				} else {
					doc, _ := l10n.Parse(data)
					w, _ := l10n.Write(doc)
					ps.ByteDiffKinds[byteDiffKind(data, w)]++
				}
			}
		}
		res["parser_"+m.Dataset] = ps
		fmt.Printf("%s parser: %d files, %d structurally identical, %d byte-identical, rejected %v, byte diffs %v\n",
			m.Dataset, ps.Files, ps.Structural, ps.BytesIdentical, ps.Rejected, ps.ByteDiffKinds)
		system = append(system, throughSystem(*root, m))
	}
	res["system"] = system
	b, _ := json.MarshalIndent(res, "", " ")
	must(os.WriteFile(*out, append(b, '\n'), 0o644))
}

// diffField takes the field name out of a CompareDocuments line,
// "unit 12 (Context): Forms [...] vs [...]".
func diffField(d string) string {
	if i := strings.Index(d, "): "); i >= 0 {
		d = d[i+3:]
	}
	return strings.SplitN(d, " ", 2)[0]
}

// byteDiffKind names the first difference between original and rewritten
// bytes by the kind of text around it.
func byteDiffKind(a, b []byte) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	ctx := func(x []byte) string {
		lo, hi := max(0, i-20), min(len(x), i+20)
		return string(x[lo:hi])
	}
	ca, cb := ctx(a), ctx(b)
	switch {
	case i >= len(a) || i >= len(b):
		return "trailing"
	case strings.Contains(ca, "&apos;") != strings.Contains(cb, "&apos;") || strings.Contains(ca, "'") != strings.Contains(cb, "'"):
		return "apostrophe escaping"
	case strings.Contains(ca, "&quot;") != strings.Contains(cb, "&quot;") || strings.Contains(ca, "\"") != strings.Contains(cb, "\""):
		return "quote escaping"
	case strings.Contains(ca, "&gt;") != strings.Contains(cb, "&gt;"):
		return "> escaping"
	case strings.TrimSpace(ca) == strings.TrimSpace(cb) || strings.Contains(ca, "\n") != strings.Contains(cb, "\n"):
		return "whitespace or layout"
	}
	return "other"
}

func throughSystem(root string, m manifest) systemStats {
	ctx := context.Background()
	rel := m.Releases[len(m.Releases)-1]
	name := "bench_fidelity"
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
	p, err := st.CreateProject(ctx, store.Project{Slug: m.Dataset, Name: m.Dataset, SourceLocale: m.SourceLocale})
	must(err)
	r, err := st.CreateRelease(ctx, p.ID, rel.Name, false)
	must(err)
	ss := systemStats{Dataset: m.Dataset, Release: rel.Name, FieldDiffs: map[string]int{}, Deterministic: true}
	var source *l10n.Document
	for _, role := range []string{"source", "translation"} {
		for _, f := range rel.Files {
			if f.Role != role {
				continue
			}
			data, err := os.ReadFile(filepath.Join("datasets", f.Cache))
			must(err)
			_, err = st.Import(ctx, p, r, data, store.ImportOptions{Resource: m.Resource, Locale: f.Locale, Role: role})
			must(err)
			if role == "source" {
				source, _ = l10n.Parse(data)
				continue
			}
			ss.Files++
			_, out, err := st.Export(ctx, p, r, m.Resource, f.Locale, "draft", false)
			must(err)
			_, out2, _ := st.Export(ctx, p, r, m.Resource, f.Locale, "draft", false)
			if !bytes.Equal(out, out2) {
				ss.Deterministic = false
			}
			if bytes.Equal(out, data) {
				ss.BytesIdentical++
			}
			compare(&ss, source, data, out)
		}
	}
	fmt.Printf("%s %s system: %d files, %d/%d units equal, obsolete left out %d, not in source %d, header equal %d, byte-identical %d, deterministic %t, diffs %v\n",
		m.Dataset, rel.Name, ss.Files, ss.UnitsEqual, ss.UnitsCompared, ss.ObsoleteLeft, ss.NotInSource, ss.HeaderEqual, ss.BytesIdentical, ss.Deterministic, ss.FieldDiffs)
	return ss
}

// compare matches units of the original translation file and the export by
// key. Units the release does not contain are counted, not compared.
func compare(ss *systemStats, source *l10n.Document, orig, exported []byte) {
	a, err := l10n.Parse(orig)
	must(err)
	b, err := l10n.Parse(exported)
	must(err)
	if a.Language == b.Language && a.SourceLanguage == b.SourceLanguage && a.Version == b.Version && reflect.DeepEqual(a.Files, b.Files) {
		ss.HeaderEqual++
	}
	inSource := map[string]bool{}
	for _, u := range source.Units {
		inSource[u.Key()] = true
	}
	got := map[string]l10n.Unit{}
	for _, u := range b.Units {
		got[u.Key()] = u
	}
	for _, u := range a.Units {
		switch {
		case u.Obsolete():
			ss.ObsoleteLeft++
			continue
		case !inSource[u.Key()]:
			ss.NotInSource++
			continue
		}
		if u.State == "unfinished" {
			ss.UnfinishedKept++
		}
		ss.UnitsCompared++
		e, ok := got[u.Key()]
		if !ok {
			ss.FieldDiffs["missing_in_export"]++
			continue
		}
		if reflect.DeepEqual(normalize(u), normalize(e)) {
			ss.UnitsEqual++
			continue
		}
		va, vb := reflect.ValueOf(normalize(u)), reflect.ValueOf(normalize(e))
		var fields []string
		for i := 0; i < va.NumField(); i++ {
			if !reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
				fields = append(fields, va.Type().Field(i).Name)
			}
		}
		sort.Strings(fields)
		ss.FieldDiffs[strings.Join(fields, "+")]++
	}
}

// normalize drops what an export cannot carry from a single locale file:
// metadata of the source template differs from what a locale file had when
// the platform that wrote it lagged behind the template.
func normalize(u l10n.Unit) l10n.Unit {
	if u.Numerus && allEmpty(u.Forms) {
		u.Forms = nil
	}
	return u
}

func allEmpty(f []string) bool {
	for _, s := range f {
		if s != "" {
			return false
		}
	}
	return true
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

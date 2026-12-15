// Experiment A: version-aware incremental release processing against full
// reprocessing. See docs/evaluation-protocol.md.
//
//	go run ./benchmarks/incremental -manifest datasets/manifests/keepassxc.json -out results/raw/incremental-keepassxc.json
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/db"
	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/store"
)

type manifest struct {
	Dataset      string    `json:"dataset"`
	Resource     string    `json:"resource"`
	SourceLocale string    `json:"source_locale"`
	Format       string    `json:"format"`
	Releases     []release `json:"releases"`
}

type release struct {
	Name   string `json:"name"`
	Commit string `json:"commit"`
	Files  []struct {
		Locale string `json:"locale"`
		Role   string `json:"role"`
		Cache  string `json:"cache"`
	} `json:"files"`
}

type trial struct {
	Strategy   string                `json:"strategy"`
	Trial      int                   `json:"trial"`
	DurationMs float64               `json:"duration_ms"`
	HeapPeak   uint64                `json:"heap_peak_bytes"`
	Writes     map[string]int64      `json:"writes"`
	WritesTot  int64                 `json:"writes_total"`
	Schedule   *store.ScheduleReport `json:"schedule"`
}

type pairResult struct {
	From            string         `json:"from"`
	ToRelease       string         `json:"to"`
	Locales         int            `json:"locales"`
	Strings         int            `json:"strings"`
	Changes         map[string]int `json:"changes"`
	Trials          []trial        `json:"trials"`
	DraftsIdentical bool           `json:"drafts_identical_after_upstream_import"`
	// Strings whose source did not change but whose upstream translation
	// did, summed over locales. Incremental processing keeps the earlier
	// approved translation for these.
	UpstreamEditsOnUnchanged int `json:"upstream_edits_on_unchanged_source"`
	UnchangedPairs           int `json:"unchanged_pairs_with_translation_in_both"`
	// Pairs that needed a job only because release N had no approved
	// translation for an unchanged string.
	MissingCarriedOver int `json:"jobs_for_unchanged_but_untranslated"`
}

func main() {
	manPath := flag.String("manifest", "datasets/manifests/keepassxc.json", "dataset manifest")
	root := flag.String("mysql", "root:lexicon-root@tcp(127.0.0.1:3306)/", "MySQL root DSN without database")
	trials := flag.Int("trials", 3, "trials per pair and strategy")
	out := flag.String("out", "", "raw JSON output")
	only := flag.String("pairs", "", "comma-separated target releases to run (default all)")
	flag.Parse()
	ctx := context.Background()
	raw, err := os.ReadFile(*manPath)
	must(err)
	var m manifest
	must(json.Unmarshal(raw, &m))
	base := filepath.Dir(filepath.Dir(*manPath))
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	admin, err := db.OpenMySQL(*root)
	must(err)
	want := map[string]bool{}
	for _, s := range strings.Split(*only, ",") {
		if s != "" {
			want[s] = true
		}
	}
	var results []pairResult
	for i := 0; i+1 < len(m.Releases); i++ {
		a, b := m.Releases[i], m.Releases[i+1]
		if len(want) > 0 && !want[b.Name] {
			continue
		}
		log.Printf("%s -> %s", a.Name, b.Name)
		res := pairResult{From: a.Name, ToRelease: b.Name}
		setup := "bench_setup"
		st := fresh(ctx, admin, *root, setup, quiet)
		p, err := st.CreateProject(ctx, store.Project{Slug: m.Dataset, Name: m.Dataset, SourceLocale: m.SourceLocale})
		must(err)
		r1, err := st.CreateRelease(ctx, p.ID, a.Name, false)
		must(err)
		for _, role := range []string{"source", "translation"} {
			for _, f := range a.Files {
				if f.Role != role {
					continue
				}
				data, err := os.ReadFile(filepath.Join(base, f.Cache))
				must(err)
				_, err = st.Import(ctx, p, r1, data, store.ImportOptions{Resource: m.Resource, Locale: f.Locale, Role: role})
				must(err)
				if role == "translation" {
					res.Locales++
				}
			}
		}
		st.DB.Close()
		var srcB []byte
		for _, f := range b.Files {
			if f.Role == "source" {
				srcB, err = os.ReadFile(filepath.Join(base, f.Cache))
				must(err)
			}
		}
		// Timed trials run in a transaction that is rolled back, so every
		// trial and both strategies start from the same database.
		st = open(*root+setup, quiet)
		p, err = st.Project(ctx, m.Dataset)
		must(err)
		r2, err := st.CreateRelease(ctx, p.ID, b.Name, false)
		must(err)
		for t := 1; t <= *trials; t++ {
			for _, strategy := range []string{store.StrategyIncremental, store.StrategyFull} {
				runtime.GC()
				rep, err := st.Import(ctx, p, r2, srcB, store.ImportOptions{Resource: m.Resource, Locale: m.SourceLocale, Role: "source", Strategy: strategy, Schedule: true, DryRun: true})
				must(err)
				res.Trials = append(res.Trials, trial{Strategy: strategy, Trial: t, DurationMs: rep.DurationMs, HeapPeak: rep.HeapPeakBytes, Writes: rep.Writes, WritesTot: rep.WritesTotal, Schedule: rep.Schedule})
				res.Strings = rep.Units - rep.Obsolete
				res.Changes = map[string]int{"added": rep.Added, "modified": rep.Modified, "modified_by_similarity": rep.ModifiedBySimilarity, "unchanged": rep.Unchanged, "removed": rep.Removed}
			}
		}
		st.DB.Close()
		// Committed once per strategy for the equivalence check.
		clone(ctx, admin, setup, "bench_full")
		dbs := map[string]string{store.StrategyIncremental: setup, store.StrategyFull: "bench_full"}
		for strategy, name := range dbs {
			st := open(*root+name, quiet)
			p, _ := st.Project(ctx, m.Dataset)
			r2, _ := st.Release(ctx, p.ID, b.Name)
			rep, err := st.Import(ctx, p, r2, srcB, store.ImportOptions{Resource: m.Resource, Locale: m.SourceLocale, Role: "source", Strategy: strategy, Schedule: true})
			must(err)
			if strategy == store.StrategyIncremental {
				var n int
				st.DB.QueryRow(`SELECT COUNT(*) FROM translation_jobs j JOIN release_strings rs ON rs.release_id = ? AND rs.identity_id = j.identity_id WHERE rs.change_kind = 'unchanged'`, r2.ID).Scan(&n)
				res.MissingCarriedOver = n
				_ = rep
			}
			st.DB.Close()
		}
		// Upstream translations of N+1 into both, then compare drafts.
		drafts := map[string]map[string]string{}
		for strategy, name := range dbs {
			st := open(*root+name, quiet)
			p, _ := st.Project(ctx, m.Dataset)
			r2, _ := st.Release(ctx, p.ID, b.Name)
			drafts[strategy] = map[string]string{}
			for _, f := range b.Files {
				if f.Role != "translation" {
					continue
				}
				data, err := os.ReadFile(filepath.Join(base, f.Cache))
				must(err)
				_, err = st.Import(ctx, p, r2, data, store.ImportOptions{Resource: m.Resource, Locale: f.Locale, Role: "translation"})
				must(err)
				rep, _, err := st.Export(ctx, p, r2, m.Resource, f.Locale, "draft", false)
				must(err)
				drafts[strategy][f.Locale] = rep.Artifact.SHA256
			}
			st.DB.Close()
			if name != setup {
				admin.Exec("DROP DATABASE " + name)
			}
		}
		res.DraftsIdentical = len(drafts[store.StrategyFull]) > 0
		for loc, sum := range drafts[store.StrategyIncremental] {
			if drafts[store.StrategyFull][loc] != sum {
				res.DraftsIdentical = false
			}
		}
		res.UpstreamEditsOnUnchanged, res.UnchangedPairs = upstreamEdits(base, a, b)
		admin.Exec("DROP DATABASE " + setup)
		results = append(results, res)
		summarize(res)
	}
	env := map[string]any{"dataset": m.Dataset, "trials": *trials, "go": runtime.Version(), "goos": runtime.GOOS, "goarch": runtime.GOARCH,
		"cpus": runtime.NumCPU(), "mysql": version(admin), "date": time.Now().UTC().Format(time.RFC3339), "pairs": results}
	b, _ := json.MarshalIndent(env, "", " ")
	if *out != "" {
		must(os.WriteFile(*out, append(b, '\n'), 0o644))
	}
}

func summarize(r pairResult) {
	med := func(strategy string, f func(trial) float64) float64 {
		var v []float64
		for _, t := range r.Trials {
			if t.Strategy == strategy {
				v = append(v, f(t))
			}
		}
		sort.Float64s(v)
		return v[len(v)/2]
	}
	jobs := func(t trial) float64 { return float64(t.Schedule.JobsScheduled) }
	fmt.Printf("%s->%s locales=%d strings=%d changes=%v jobs inc=%.0f full=%.0f writes inc=%.0f full=%.0f ms inc=%.0f full=%.0f drafts_identical=%t upstream_edits=%d/%d\n",
		r.From, r.ToRelease, r.Locales, r.Strings, r.Changes,
		med("incremental", jobs), med("full", jobs),
		med("incremental", func(t trial) float64 { return float64(t.WritesTot) }), med("full", func(t trial) float64 { return float64(t.WritesTot) }),
		med("incremental", func(t trial) float64 { return t.DurationMs }), med("full", func(t trial) float64 { return t.DurationMs }),
		r.DraftsIdentical, r.UpstreamEditsOnUnchanged, r.UnchangedPairs)
}

// upstreamEdits counts unchanged source strings whose finished upstream
// translation differs between the two releases, over all locales present in
// both.
func upstreamEdits(base string, a, b release) (int, int) {
	files := func(r release) map[string]string {
		out := map[string]string{}
		for _, f := range r.Files {
			out[f.Role+":"+f.Locale] = f.Cache
		}
		return out
	}
	fa, fb := files(a), files(b)
	units := func(path string) map[string]l10n.Unit {
		data, err := os.ReadFile(filepath.Join(base, path))
		must(err)
		d, err := l10n.Parse(data)
		must(err)
		out := map[string]l10n.Unit{}
		for _, u := range d.Units {
			if !u.Obsolete() {
				out[u.Key()] = u
			}
		}
		return out
	}
	srcA, srcB := units(fa["source:"+firstSource(fa)]), units(fb["source:"+firstSource(fb)])
	edits, pairs := 0, 0
	for k, f := range fa {
		if !strings.HasPrefix(k, "translation:") || fb[k] == "" {
			continue
		}
		ua, ub := units(f), units(fb[k])
		for key, s := range srcB {
			old, ok := srcA[key]
			if !ok || old.ContentHash() != s.ContentHash() {
				continue
			}
			ta, okA := ua[key]
			tb, okB := ub[key]
			if !okA || !okB || ta.State != "" && ta.State != "translated" || tb.State != "" && tb.State != "translated" || allEmpty(ta.Forms) || allEmpty(tb.Forms) {
				continue
			}
			pairs++
			if strings.Join(ta.Forms, "\x1f") != strings.Join(tb.Forms, "\x1f") {
				edits++
			}
		}
	}
	return edits, pairs
}

func firstSource(f map[string]string) string {
	for k := range f {
		if strings.HasPrefix(k, "source:") {
			return strings.TrimPrefix(k, "source:")
		}
	}
	return ""
}

func allEmpty(f []string) bool {
	for _, s := range f {
		if s != "" {
			return false
		}
	}
	return true
}

func fresh(ctx context.Context, admin *sql.DB, root, name string, log *slog.Logger) *store.Store {
	admin.Exec("DROP DATABASE IF EXISTS " + name)
	_, err := admin.Exec("CREATE DATABASE " + name)
	must(err)
	st := open(root+name, log)
	_, err = db.MigrateMySQL(ctx, st.DB)
	must(err)
	return st
}

func open(dsn string, log *slog.Logger) *store.Store {
	conn, err := db.OpenMySQL(dsn)
	must(err)
	return store.New(conn, log)
}

// clone copies every table of src into a new database dst, leaving out
// generated columns, which MySQL computes again.
func clone(ctx context.Context, admin *sql.DB, src, dst string) {
	admin.Exec("DROP DATABASE IF EXISTS " + dst)
	_, err := admin.Exec("CREATE DATABASE " + dst)
	must(err)
	rows, err := admin.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema = ? AND table_type = 'BASE TABLE'`, src)
	must(err)
	var tables []string
	for rows.Next() {
		var t string
		rows.Scan(&t)
		tables = append(tables, t)
	}
	rows.Close()
	conn, err := admin.Conn(ctx)
	must(err)
	defer conn.Close()
	conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0")
	for _, t := range tables {
		_, err := conn.ExecContext(ctx, fmt.Sprintf("CREATE TABLE %s.%s LIKE %s.%s", dst, t, src, t))
		must(err)
		cr, err := conn.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema = ? AND table_name = ? AND extra NOT LIKE '%GENERATED%' ORDER BY ordinal_position`, src, t)
		must(err)
		var cols []string
		for cr.Next() {
			var c string
			cr.Scan(&c)
			cols = append(cols, "`"+c+"`")
		}
		cr.Close()
		list := strings.Join(cols, ", ")
		_, err = conn.ExecContext(ctx, fmt.Sprintf("INSERT INTO %s.%s (%s) SELECT %s FROM %s.%s", dst, t, list, list, src, t))
		must(err)
	}
	conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1")
}

func version(d *sql.DB) string {
	var v string
	d.QueryRow("SELECT VERSION()").Scan(&v)
	return v
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

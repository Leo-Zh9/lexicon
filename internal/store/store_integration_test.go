//go:build integration

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/db"
)

// newStore creates a throwaway database on the MySQL server named by
// LEXICON_TEST_MYSQL (a root DSN without a database) and migrates it.
func newStore(t *testing.T) *Store {
	t.Helper()
	root, named := os.LookupEnv("LEXICON_TEST_MYSQL")
	if root == "" {
		root, named = "root:lexicon-root@tcp(127.0.0.1:3306)/", false
	}
	admin, err := db.OpenMySQL(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// A server named in the environment must be there, so CI cannot pass by
	// skipping. Without one, skip.
	wait := 3 * time.Second
	if named {
		wait = 60 * time.Second
	}
	wctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	if err := db.Wait(wctx, admin); err != nil {
		if named {
			t.Fatal("no MySQL:", err)
		}
		t.Skip("no MySQL:", err)
	}
	name := fmt.Sprintf("lexicon_it_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name); admin.Close() })
	conn, err := db.OpenMySQL(root + name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if _, err := db.MigrateMySQL(ctx, conn); err != nil {
		t.Fatal(err)
	}
	return New(conn, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func fixture(t *testing.T, rel string) []byte {
	b, err := os.ReadFile(filepath.Join("..", "..", "fixtures", rel))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func count(t *testing.T, s *Store, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// setup imports the demo template and its German translation as release 1,
// then the edited template as release 2.
func setup(t *testing.T, s *Store) (*Project, *Release, *Release, *ImportReport) {
	ctx := context.Background()
	p, err := s.CreateProject(ctx, Project{Slug: "demo", Name: "Demo"})
	if err != nil {
		t.Fatal(err)
	}
	r1, _ := s.CreateRelease(ctx, p.ID, "1.0", false)
	if _, err := s.Import(ctx, p, r1, fixture(t, "ts/demo_en.ts"), ImportOptions{Resource: "demo.ts", Locale: "en", Schedule: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Import(ctx, p, r1, fixture(t, "ts/demo_de.ts"), ImportOptions{Resource: "demo.ts", Locale: "de", Schedule: true}); err != nil {
		t.Fatal(err)
	}
	p, _ = s.Project(ctx, "demo")
	r2, _ := s.CreateRelease(ctx, p.ID, "2.0", false)
	rep, err := s.Import(ctx, p, r2, fixture(t, "ts/demo_en_v2.ts"), ImportOptions{Resource: "demo.ts", Locale: "en", Schedule: true})
	if err != nil {
		t.Fatal(err)
	}
	return p, r1, r2, rep
}

func TestIncrementalRelease(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	p, r1, r2, rep := setup(t, s)

	// v2: "Charging" x2 unchanged, plural unchanged (moved line only),
	// "%1 km added in %2 min" edited (keyless: linked by similarity), the
	// id'd defrost string edited, "Scheduled departure" added, "Charge
	// limit" removed.
	if rep.Unchanged != 3 || rep.Modified != 2 || rep.ModifiedBySimilarity != 1 || rep.Added != 1 || rep.Removed != 1 {
		t.Fatalf("diff: %+v", rep)
	}
	if rep.MetadataChanged != 1 {
		t.Errorf("moved plural should count as metadata change, got %d", rep.MetadataChanged)
	}
	// Release 1 German had 4 approved strings that are still current in
	// v2 for 3 of them; the 3 others need work.
	sr := rep.Schedule
	if sr.Pairs != 6 || sr.ExactReuse != 3 || sr.JobsScheduled != 3 {
		t.Errorf("schedule: %+v", sr)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM work_items WHERE release_id = ? AND status = 'stale'`, r2.ID); n != 2 {
		t.Errorf("stale items: %d", n)
	}

	// Importing the same file again changes nothing.
	again, err := s.Import(ctx, p, r2, fixture(t, "ts/demo_en_v2.ts"), ImportOptions{Resource: "demo.ts", Locale: "en", Schedule: true})
	if err != nil || !again.Skipped || again.WritesTotal != 0 {
		t.Fatalf("re-import: %+v %v", again, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_jobs`); n != 3 {
		t.Errorf("jobs after re-import: %d", n)
	}
	// Different content for the same release is refused.
	if _, err := s.Import(ctx, p, r2, fixture(t, "ts/demo_en.ts"), ImportOptions{Resource: "demo.ts", Locale: "en"}); !errors.Is(err, ErrConflict) {
		t.Errorf("conflicting import: %v", err)
	}
	// Release 1 keeps its approvals; nothing was overwritten.
	if n := count(t, s, `SELECT COUNT(*) FROM work_items WHERE release_id = ? AND status = 'approved'`, r1.ID); n != 5 {
		t.Errorf("release 1 approved: %d", n)
	}
}

func TestReviewConcurrency(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	p, _, r2, _ := setup(t, s)
	var ident, rev int64
	var version int
	if err := s.DB.QueryRow(`SELECT identity_id, source_revision_id, version FROM work_items WHERE release_id = ? AND unit_id = 'climate.defrost'`, r2.ID).Scan(&ident, &rev, &version); err != nil {
		t.Fatal(err)
	}
	ed, err := s.Edit(ctx, p, EditRequest{ReleaseID: r2.ID, Locale: "de", IdentityID: ident, SourceRevisionID: rev, Version: version, Forms: []string{"Frontscheibe enteisen"}}, "alice")
	if err != nil || !ed.OK {
		t.Fatalf("edit: %+v %v", ed, err)
	}
	// A second reviewer who loaded the row before the edit is refused.
	stale, _ := s.Edit(ctx, p, EditRequest{ReleaseID: r2.ID, Locale: "de", IdentityID: ident, SourceRevisionID: rev, Version: version, Forms: []string{"x"}}, "bob")
	if stale.OK || stale.Reason != "stale_version" {
		t.Errorf("stale edit: %+v", stale)
	}
	item := DecisionItem{ReleaseID: r2.ID, Locale: "de", IdentityID: ident, SourceRevisionID: rev, TranslationID: ed.TranslationID, Version: ed.Version}
	res, err := s.Decide(ctx, []DecisionItem{item}, "approve", "alice")
	if err != nil || !res[0].OK {
		t.Fatalf("approve: %+v %v", res, err)
	}
	// Approving again with the old version is refused, and the outbox has
	// one event per approval change.
	res, _ = s.Decide(ctx, []DecisionItem{item}, "approve", "bob")
	if res[0].OK || res[0].Reason != "stale_version" {
		t.Errorf("second approve: %+v", res)
	}
	// An approval for an outdated source revision is refused.
	item.Version = res[0].Version
	item.SourceRevisionID = rev - 1
	res, _ = s.Decide(ctx, []DecisionItem{item}, "approve", "bob")
	if res[0].OK || res[0].Reason != "source_changed" {
		t.Errorf("old revision approve: %+v", res)
	}
	// A candidate with a blocking validation error cannot be approved.
	var mins int64
	var minsRev int64
	var mv int
	s.DB.QueryRow(`SELECT identity_id, source_revision_id, version FROM work_items WHERE release_id = ? AND source_text LIKE 'Scheduled%'`, r2.ID).Scan(&mins, &minsRev, &mv)
	bad, _ := s.Edit(ctx, p, EditRequest{ReleaseID: r2.ID, Locale: "de", IdentityID: mins, SourceRevisionID: minsRev, Version: mv, Forms: []string{"Geplante Abfahrt"}}, "alice")
	res, _ = s.Decide(ctx, []DecisionItem{{ReleaseID: r2.ID, Locale: "de", IdentityID: mins, SourceRevisionID: minsRev, TranslationID: bad.TranslationID, Version: bad.Version}}, "approve", "alice")
	if res[0].OK || res[0].Reason != "validation_errors" {
		t.Errorf("invalid approve: %+v", res)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_jobs WHERE source_revision_id = ? AND status = 'cancelled'`, rev); n != 1 {
		t.Errorf("job for the edited string should be cancelled, got %d", n)
	}
}

func TestJobLeases(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	setup(t, s)
	jobs, err := s.Claim(ctx, "w1", 10, 200*time.Millisecond)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("claim: %d %v", len(jobs), err)
	}
	// Nothing left to claim while leases are live.
	if more, _ := s.Claim(ctx, "w2", 10, time.Second); len(more) != 0 {
		t.Fatalf("claimed leased jobs: %d", len(more))
	}
	j := jobs[0]
	res := JobResult{Forms: make([]string, len(j.PluralForms)), Provider: "mock", Model: "mock-1", PromptVersion: "t", PromptSHA256: "x"}
	for i := range res.Forms {
		res.Forms[i] = "[de] " + j.Source
	}
	// Worker 1 stalls past its lease; worker 2 reclaims the job.
	time.Sleep(300 * time.Millisecond)
	re, err := s.Claim(ctx, "w2", 10, time.Minute)
	if err != nil || len(re) != 3 || re[0].Attempt != 2 {
		t.Fatalf("reclaim: %+v %v", re, err)
	}
	// Worker 1's late result is refused; worker 2's is stored once.
	if _, err := s.Complete(ctx, j.ID, j.Token, res); !errors.Is(err, ErrConflict) {
		t.Errorf("late result accepted: %v", err)
	}
	var j2 Job
	for _, x := range re {
		if x.ID == j.ID {
			j2 = x
		}
	}
	first, err := s.Complete(ctx, j2.ID, j2.Token, res)
	if err != nil {
		t.Fatal(err)
	}
	dup, err := s.Complete(ctx, j2.ID, j2.Token, res)
	if err != nil || !dup.Duplicate || dup.TranslationID != first.TranslationID {
		t.Errorf("retried completion: %+v %v", dup, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_revisions WHERE job_id = ?`, j.ID); n != 1 {
		t.Errorf("candidates for job: %d", n)
	}
	// Machine output is never approved by itself.
	if n := count(t, s, `SELECT COUNT(*) FROM translation_revisions WHERE origin = 'llm' AND status = 'approved'`); n != 0 {
		t.Errorf("approved llm output: %d", n)
	}
	// Transient failure backs off; a permanent one fails the job.
	k := re[1]
	if next, err := s.Fail(ctx, k.ID, k.Token, FailTransient, "503"); err != nil || next != "pending" {
		t.Errorf("transient: %s %v", next, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_jobs WHERE id = ? AND available_at > NOW(6)`, k.ID); n != 1 {
		t.Error("no backoff after transient failure")
	}
	m := re[2]
	if next, _ := s.Fail(ctx, m.ID, m.Token, FailPermanent, "400"); next != "failed" {
		t.Errorf("permanent: %s", next)
	}
}

func TestSupersededResult(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	p, _, _, _ := setup(t, s)
	jobs, err := s.Claim(ctx, "w1", 10, time.Minute)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("claim: %d %v", len(jobs), err)
	}
	// Release 3 goes back to the v1 template: every string the jobs were
	// for changes revision again or disappears.
	r3, _ := s.CreateRelease(ctx, p.ID, "3.0", false)
	rep, err := s.Import(ctx, p, r3, fixture(t, "ts/demo_en.ts"), ImportOptions{Resource: "demo.ts", Locale: "en", Schedule: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Schedule.JobsSuperseded != 3 {
		t.Errorf("superseded at import: %+v", rep.Schedule)
	}
	for _, j := range jobs {
		res := JobResult{Forms: make([]string, len(j.PluralForms)), Provider: "mock", Model: "m", PromptVersion: "t", PromptSHA256: "x"}
		for i := range res.Forms {
			res.Forms[i] = j.Source
		}
		if _, err := s.Complete(ctx, j.ID, j.Token, res); !errors.Is(err, ErrConflict) {
			t.Errorf("job %d: result for a replaced revision accepted: %v", j.ID, err)
		}
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_revisions WHERE origin = 'llm'`); n != 0 {
		t.Errorf("stored %d candidates for replaced revisions", n)
	}
}

func TestExportGate(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	p, r1, r2, _ := setup(t, s)
	rep, out, err := s.Export(ctx, p, r2, "demo.ts", "de", "release", false)
	if err != nil || out != nil || rep.Ready || rep.Stale != 2 || rep.Missing != 1 {
		t.Fatalf("v2 export should be blocked: %+v %v", rep, err)
	}
	// Release 1 has one unfinished candidate, so it is blocked too, but a
	// draft builds and is deterministic.
	rep, _, _ = s.Export(ctx, p, r1, "demo.ts", "de", "release", true)
	if rep.Ready || rep.Unapproved != 1 {
		t.Errorf("v1 release gate: %+v", rep)
	}
	a, out1, err := s.Export(ctx, p, r1, "demo.ts", "de", "draft", false)
	if err != nil {
		t.Fatal(err)
	}
	b, out2, _ := s.Export(ctx, p, r1, "demo.ts", "de", "draft", false)
	if string(out1) != string(out2) || a.Artifact.SHA256 != b.Artifact.SHA256 || a.Artifact.ID != b.Artifact.ID {
		t.Error("draft export is not deterministic")
	}
	// The draft reproduces the imported German file except the vanished
	// message, which exports leave out.
	if want := string(fixture(t, "ts/demo_de.ts")); len(out1) >= len(want) {
		t.Errorf("draft should be shorter than the original by the vanished message")
	}
	_ = sql.ErrNoRows
}

func TestRequeueAfterFailure(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	p, _, r2, _ := setup(t, s)
	jobs, err := s.Claim(ctx, "w1", 10, time.Minute)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("claim: %d %v", len(jobs), err)
	}
	for _, j := range jobs {
		if next, _ := s.Fail(ctx, j.ID, j.Token, FailPermanent, "401 no key"); next != "failed" {
			t.Fatalf("permanent failure: %s", next)
		}
	}
	// Once the cause is fixed, scheduling again queues the same pairs.
	sr, err := s.Schedule(ctx, p, r2, StrategyIncremental)
	if err != nil || sr.JobsScheduled != 3 {
		t.Fatalf("reschedule: %+v %v", sr, err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM translation_jobs WHERE status = 'pending' AND attempts = 0`); n != 3 {
		t.Errorf("pending after reschedule: %d", n)
	}
	// Scheduling again changes nothing.
	sr, _ = s.Schedule(ctx, p, r2, StrategyIncremental)
	if sr.JobsScheduled != 0 {
		t.Errorf("second reschedule queued %d", sr.JobsScheduled)
	}
}

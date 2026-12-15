package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

const (
	StrategyIncremental = "incremental"
	// StrategyFull is the baseline for the incremental-processing benchmark:
	// every string in every locale is sent for translation again, as a
	// pipeline without version awareness would.
	StrategyFull = "full"
)

type ImportOptions struct {
	Resource string
	Locale   string
	Role     string // "source" or "translation"
	Strategy string
	Schedule bool
	Reviewer string
	// DryRun does all the work and rolls it back. Used by the incremental
	// benchmark to repeat a trial on an identical database.
	DryRun bool
}

type ImportReport struct {
	Release  string `json:"release"`
	Resource string `json:"resource"`
	Locale   string `json:"locale"`
	Role     string `json:"role"`
	Format   string `json:"format"`
	Strategy string `json:"strategy,omitempty"`
	SHA256   string `json:"sha256"`
	Skipped  bool   `json:"skipped"`
	Units    int    `json:"units"`
	Obsolete int    `json:"obsolete"`

	Added                int `json:"added,omitempty"`
	Modified             int `json:"modified,omitempty"`
	ModifiedBySimilarity int `json:"modified_by_similarity,omitempty"`
	Unchanged            int `json:"unchanged,omitempty"`
	Removed              int `json:"removed,omitempty"`
	NewRevisions         int `json:"new_revisions,omitempty"`
	MetadataChanged      int `json:"metadata_changed,omitempty"`

	Translated       int      `json:"translated,omitempty"`
	Approved         int      `json:"approved,omitempty"`
	Candidates       int      `json:"candidates,omitempty"`
	AlreadyPresent   int      `json:"already_present,omitempty"`
	Unmatched        int      `json:"unmatched,omitempty"`
	UnmatchedKeys    []string `json:"unmatched_keys,omitempty"`
	SourceMismatch   int      `json:"source_mismatch,omitempty"`
	ValidationErrors int      `json:"validation_errors,omitempty"`

	Schedule      *ScheduleReport  `json:"schedule,omitempty"`
	Writes        map[string]int64 `json:"writes"`
	WritesTotal   int64            `json:"writes_total"`
	DurationMs    float64          `json:"duration_ms"`
	HeapPeakBytes uint64           `json:"heap_peak_bytes"`
}

type ScheduleReport struct {
	Strategy        string `json:"strategy"`
	Pairs           int    `json:"pairs"`            // strings x target locales
	ExactReuse      int    `json:"exact_reuse"`      // approved translation of the same revision exists
	CandidateExists int    `json:"candidate_exists"` // awaiting review, no new request needed
	JobsScheduled   int    `json:"jobs_scheduled"`
	JobsSuperseded  int    `json:"jobs_superseded"`
}

// heapSampler records the peak heap while an import runs.
type heapSampler struct {
	stop chan struct{}
	done chan uint64
	once sync.Once
	peak uint64
}

func sampleHeap() *heapSampler {
	h := &heapSampler{stop: make(chan struct{}), done: make(chan uint64)}
	go func() {
		var peak uint64
		var m runtime.MemStats
		t := time.NewTicker(5 * time.Millisecond)
		defer t.Stop()
		for {
			runtime.ReadMemStats(&m)
			if m.HeapAlloc > peak {
				peak = m.HeapAlloc
			}
			select {
			case <-h.stop:
				h.done <- peak
				return
			case <-t.C:
			}
		}
	}()
	return h
}

func (h *heapSampler) Stop() uint64 {
	h.once.Do(func() { close(h.stop); h.peak = <-h.done })
	return h.peak
}

// Import stores one localization file in a release. A source file defines the
// release's strings for its resource; a translation file adds translations
// for strings already in the release. Re-importing an identical file is a
// no-op; importing different content for the same release, resource and
// locale is refused, since release content is immutable.
func (s *Store) Import(ctx context.Context, p *Project, r *Release, data []byte, opt ImportOptions) (*ImportReport, error) {
	start := time.Now()
	heap := sampleHeap()
	defer heap.Stop()
	if opt.Strategy == "" {
		opt.Strategy = StrategyIncremental
	}
	if opt.Strategy != StrategyIncremental && opt.Strategy != StrategyFull {
		return nil, errorf(ErrInvalid, "unknown strategy %q", opt.Strategy)
	}
	if opt.Resource == "" {
		return nil, errorf(ErrInvalid, "resource is required")
	}
	doc, err := l10n.Parse(data)
	if err != nil {
		return nil, errorf(ErrInvalid, "%v", err)
	}
	if opt.Locale == "" {
		opt.Locale = doc.Language
	}
	if opt.Role == "" {
		opt.Role = "translation"
		if opt.Locale == p.SourceLocale {
			opt.Role = "source"
		}
	}
	if !validate.ValidLocale(opt.Locale) {
		return nil, errorf(ErrInvalid, "locale %q is not a valid locale tag", opt.Locale)
	}
	rep := &ImportReport{Release: r.Name, Resource: opt.Resource, Locale: opt.Locale, Role: opt.Role, Format: string(doc.Format),
		SHA256: shaHex(data), Units: len(doc.Units)}
	for _, u := range doc.Units {
		if u.Obsolete() {
			rep.Obsolete++
		}
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	w := writes{}

	resID, err := s.resource(ctx, tx, p.ID, opt.Resource, doc.Format, w)
	if err != nil {
		return nil, err
	}
	// Serialize imports per release, then check for an earlier import of
	// this file.
	var lock int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM releases WHERE id = ? FOR UPDATE`, r.ID).Scan(&lock); err != nil {
		return nil, err
	}
	var prevSHA string
	var prevReport []byte
	err = tx.QueryRowContext(ctx, `SELECT sha256, report FROM release_files WHERE release_id = ? AND resource_id = ? AND locale = ?`, r.ID, resID, opt.Locale).Scan(&prevSHA, &prevReport)
	switch {
	case err == nil && prevSHA == rep.SHA256:
		var old ImportReport
		json.Unmarshal(prevReport, &old)
		old.Skipped = true
		old.Writes = map[string]int64{}
		old.WritesTotal = 0
		old.Schedule = nil
		old.DurationMs = float64(time.Since(start).Microseconds()) / 1000
		return &old, nil
	case err == nil:
		return nil, errorf(ErrConflict, "release %s already has a different %s file for %s; import it into a new release", r.Name, opt.Locale, opt.Resource)
	case err != sql.ErrNoRows:
		return nil, err
	}

	switch opt.Role {
	case "source":
		err = s.importSource(ctx, tx, p, r, resID, doc, opt, rep, w)
	case "translation":
		err = s.importTranslations(ctx, tx, p, r, resID, doc, opt, rep, w)
	default:
		err = errorf(ErrInvalid, "role must be source or translation")
	}
	if err != nil {
		return nil, err
	}

	skel := *doc
	skel.Units = nil
	rep.Writes = w
	rep.WritesTotal = w.total() + 1
	rep.DurationMs = float64(time.Since(start).Microseconds()) / 1000
	res, err := tx.ExecContext(ctx, `INSERT INTO release_files (release_id, resource_id, locale, role, sha256, size_bytes, content, skeleton, report) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, resID, opt.Locale, opt.Role, rep.SHA256, len(data), data, mustJSON(skel), mustJSON(rep))
	if err != nil {
		return nil, err
	}
	w.add("release_files", res)
	if opt.DryRun {
		rep.DurationMs = float64(time.Since(start).Microseconds()) / 1000
		rep.HeapPeakBytes = heap.Stop()
		return rep, tx.Rollback()
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	rep.HeapPeakBytes = heap.Stop()
	rep.DurationMs = float64(time.Since(start).Microseconds()) / 1000
	return rep, nil
}

func (s *Store) resource(ctx context.Context, tx *sql.Tx, projectID int64, name string, f l10n.Format, w writes) (int64, error) {
	var id int64
	var format string
	err := tx.QueryRowContext(ctx, `SELECT id, format FROM resources WHERE project_id = ? AND name = ?`, projectID, name).Scan(&id, &format)
	if err == nil {
		if format != string(f) {
			return 0, errorf(ErrInvalid, "resource %q is %s, file is %s", name, format, f)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO resources (project_id, name, format) VALUES (?, ?, ?)`, projectID, name, f)
	if err != nil {
		return 0, err
	}
	w.add("resources", res)
	return res.LastInsertId()
}

// unitMeta is what release_strings.meta keeps of a source unit: everything
// except the source text, which lives in source_revisions.
type unitMeta struct {
	ID                string          `json:"id,omitempty"`
	Comment           string          `json:"comment,omitempty"`
	OldSource         string          `json:"old_source,omitempty"`
	OldComment        string          `json:"old_comment,omitempty"`
	ExtraComment      string          `json:"extra_comment,omitempty"`
	TranslatorComment string          `json:"translator_comment,omitempty"`
	Notes             []l10n.Note     `json:"notes,omitempty"`
	Locations         []l10n.Location `json:"locations,omitempty"`
	Attrs             []l10n.Attr     `json:"attrs,omitempty"`
	Extras            []l10n.Extra    `json:"extras,omitempty"`
	File              string          `json:"file,omitempty"`
}

func metaOf(u *l10n.Unit) unitMeta {
	return unitMeta{ID: u.ID, Comment: u.Comment, OldSource: u.OldSource, OldComment: u.OldComment, ExtraComment: u.ExtraComment,
		TranslatorComment: u.TranslatorComment, Notes: u.Notes, Locations: u.Locations, Attrs: u.Attrs, Extras: u.Extras, File: u.File}
}

// translationMeta is per-locale unit metadata from an imported translation
// file, kept on the translation revision.
type translationMeta struct {
	TranslatorComment string       `json:"translator_comment,omitempty"`
	State             string       `json:"state,omitempty"`
	TargetAttrs       []l10n.Attr  `json:"target_attrs,omitempty"`
	Extras            []l10n.Extra `json:"extras,omitempty"`
}

type prevString struct {
	identity int64
	revision int64
	hash     [32]byte
	context  string
	source   string
	keyless  bool
}

func (s *Store) importSource(ctx context.Context, tx *sql.Tx, p *Project, r *Release, resID int64, doc *l10n.Document, opt ImportOptions, rep *ImportReport, w writes) error {
	units := make([]*l10n.Unit, 0, len(doc.Units))
	for i := range doc.Units {
		if !doc.Units[i].Obsolete() {
			units = append(units, &doc.Units[i])
		}
	}
	keys := make([][32]byte, len(units))
	for i, u := range units {
		keys[i] = sha([]byte(u.Key()))
	}

	// Identities: load the resource's, insert the missing ones.
	ids, err := s.identities(ctx, tx, resID)
	if err != nil {
		return err
	}
	var missing []int
	for i := range units {
		if _, ok := ids[keys[i]]; !ok {
			missing = append(missing, i)
		}
	}
	err = batches(len(missing), 500, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*5)
		for _, i := range missing[lo:hi] {
			args = append(args, p.ID, resID, keys[i][:], truncate(units[i].Context, 512), truncate(units[i].ID, 512))
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO string_identities (project_id, resource_id, key_hash, context, unit_id) VALUES `+placeholders(hi-lo, 5), args...)
		w.add("string_identities", res)
		return err
	})
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		if ids, err = s.identities(ctx, tx, resID); err != nil {
			return err
		}
	}

	// Source revisions.
	revs, err := s.revisions(ctx, tx, resID)
	if err != nil {
		return err
	}
	hashes := make([][32]byte, len(units))
	var newRevs []int
	for i, u := range units {
		hashes[i] = sha([]byte(u.ContentHash()))
		if _, ok := revs[revKey{ids[keys[i]], hashes[i]}]; !ok {
			newRevs = append(newRevs, i)
		}
	}
	err = batches(len(newRevs), 500, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*5)
		for _, i := range newRevs[lo:hi] {
			args = append(args, ids[keys[i]], hashes[i][:], units[i].Source, units[i].Numerus, r.ID)
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO source_revisions (identity_id, content_hash, source_text, numerus, created_release_id) VALUES `+placeholders(hi-lo, 5), args...)
		w.add("source_revisions", res)
		return err
	})
	if err != nil {
		return err
	}
	rep.NewRevisions = len(newRevs)
	if len(newRevs) > 0 {
		if revs, err = s.revisions(ctx, tx, resID); err != nil {
			return err
		}
	}

	// Diff against the previous release that has this resource.
	prev, prevMeta, err := s.previousStrings(ctx, tx, r, resID)
	if err != nil {
		return err
	}
	kinds := make([]string, len(units))
	prevRev := make([]int64, len(units))
	present := map[int64]bool{}
	for i, u := range units {
		id := ids[keys[i]]
		present[id] = true
		rev := revs[revKey{id, hashes[i]}]
		if old, ok := prev[id]; ok {
			if old.revision == rev {
				kinds[i] = "unchanged"
				rep.Unchanged++
				if m, _ := json.Marshal(metaOf(u)); !bytes.Equal(m, prevMeta[id]) {
					rep.MetadataChanged++
				}
			} else {
				kinds[i] = "modified"
				prevRev[i] = old.revision
				rep.Modified++
			}
		} else {
			kinds[i] = "added"
		}
	}
	var removed []prevString
	for id, old := range prev {
		if !present[id] {
			removed = append(removed, old)
		}
	}
	rep.Removed = len(removed)
	linkSimilar(units, kinds, prevRev, removed, rep)
	for _, k := range kinds {
		if k == "added" {
			rep.Added++
		}
	}

	// Release membership.
	err = batches(len(units), 400, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*8)
		for i := lo; i < hi; i++ {
			id := ids[keys[i]]
			var pr any
			if prevRev[i] != 0 {
				pr = prevRev[i]
			}
			args = append(args, r.ID, id, revs[revKey{id, hashes[i]}], resID, i, kinds[i], pr, mustJSON(metaOf(units[i])))
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO release_strings (release_id, identity_id, source_revision_id, resource_id, ordinal, change_kind, previous_revision_id, meta) VALUES `+placeholders(hi-lo, 8), args...)
		w.add("release_strings", res)
		return err
	})
	if err != nil {
		return err
	}

	locales, err := s.locales(ctx, tx, p.ID)
	if err != nil {
		return err
	}
	for _, l := range locales {
		if l == p.SourceLocale {
			continue
		}
		if err := s.ensureWorkItems(ctx, tx, r.ID, resID, l, w); err != nil {
			return err
		}
	}
	if opt.Schedule {
		sr, err := s.schedule(ctx, tx, p, r, resID, opt.Strategy, w)
		if err != nil {
			return err
		}
		rep.Schedule = sr
	}
	s.Log.Info("source imported", "project", p.Slug, "release", r.Name, "resource", opt.Resource,
		"added", rep.Added, "modified", rep.Modified, "unchanged", rep.Unchanged, "removed", rep.Removed)
	return nil
}

// linkSimilar pairs keyless TS messages that look edited: an added message
// and a removed one in the same context whose sources are close. Qt keys
// such messages by their text, so an edit reads as remove plus add.
func linkSimilar(units []*l10n.Unit, kinds []string, prevRev []int64, removed []prevString, rep *ImportReport) {
	byCtx := map[string][]int{}
	for j, rm := range removed {
		if rm.keyless {
			byCtx[rm.context] = append(byCtx[rm.context], j)
		}
	}
	used := map[int]bool{}
	for i, u := range units {
		if kinds[i] != "added" || u.ID != "" {
			continue
		}
		best, bestScore := -1, 0.0
		for _, j := range byCtx[u.Context] {
			if used[j] {
				continue
			}
			if sc := similarity(u.Source, removed[j].source); sc > bestScore {
				best, bestScore = j, sc
			}
		}
		if best >= 0 && bestScore >= 0.7 {
			used[best] = true
			kinds[i] = "modified"
			prevRev[i] = removed[best].revision
			rep.Modified++
			rep.ModifiedBySimilarity++
			rep.Removed--
		}
	}
}

// similarity is the Dice coefficient over character trigrams.
func similarity(a, b string) float64 {
	grams := func(s string) map[string]int {
		r := []rune(" " + strings.ToLower(s) + " ")
		m := map[string]int{}
		for i := 0; i+3 <= len(r); i++ {
			m[string(r[i:i+3])]++
		}
		return m
	}
	ga, gb := grams(a), grams(b)
	inter, na, nb := 0, 0, 0
	for k, v := range ga {
		na += v
		if w, ok := gb[k]; ok {
			inter += min(v, w)
		}
	}
	for _, v := range gb {
		nb += v
	}
	if na+nb == 0 {
		return 0
	}
	return 2 * float64(inter) / float64(na+nb)
}

type revKey struct {
	identity int64
	hash     [32]byte
}

func (s *Store) identities(ctx context.Context, tx *sql.Tx, resID int64) (map[[32]byte]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, key_hash FROM string_identities WHERE resource_id = ?`, resID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[[32]byte]int64{}
	for rows.Next() {
		var id int64
		var h []byte
		if err := rows.Scan(&id, &h); err != nil {
			return nil, err
		}
		out[[32]byte(h)] = id
	}
	return out, rows.Err()
}

func (s *Store) revisions(ctx context.Context, tx *sql.Tx, resID int64) (map[revKey]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT sr.id, sr.identity_id, sr.content_hash FROM source_revisions sr JOIN string_identities si ON si.id = sr.identity_id WHERE si.resource_id = ?`, resID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[revKey]int64{}
	for rows.Next() {
		var id, ident int64
		var h []byte
		if err := rows.Scan(&id, &ident, &h); err != nil {
			return nil, err
		}
		out[revKey{ident, [32]byte(h)}] = id
	}
	return out, rows.Err()
}

func (s *Store) previousStrings(ctx context.Context, tx *sql.Tx, r *Release, resID int64) (map[int64]prevString, map[int64][]byte, error) {
	var prevID int64
	err := tx.QueryRowContext(ctx, `SELECT rel.id FROM releases rel JOIN release_files f ON f.release_id = rel.id AND f.resource_id = ? AND f.role = 'source'
		WHERE rel.project_id = ? AND rel.seq < ? ORDER BY rel.seq DESC LIMIT 1`, resID, r.ProjectID, r.Seq).Scan(&prevID)
	if err == sql.ErrNoRows {
		return map[int64]prevString{}, map[int64][]byte{}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT rs.identity_id, rs.source_revision_id, sr.content_hash, si.context, sr.source_text, si.unit_id = '', rs.meta
		FROM release_strings rs JOIN source_revisions sr ON sr.id = rs.source_revision_id JOIN string_identities si ON si.id = rs.identity_id
		WHERE rs.release_id = ? AND rs.resource_id = ?`, prevID, resID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := map[int64]prevString{}
	meta := map[int64][]byte{}
	for rows.Next() {
		var p prevString
		var h, m []byte
		if err := rows.Scan(&p.identity, &p.revision, &h, &p.context, &p.source, &p.keyless, &m); err != nil {
			return nil, nil, err
		}
		p.hash = [32]byte(h)
		out[p.identity] = p
		var um unitMeta
		json.Unmarshal(m, &um)
		meta[p.identity] = []byte(mustJSON(um))
	}
	return out, meta, rows.Err()
}

// translationUnit maps an incoming translation onto the release's strings.
type releaseString struct {
	identity int64
	revision int64
	source   string
	numerus  bool
}

func (s *Store) importTranslations(ctx context.Context, tx *sql.Tx, p *Project, r *Release, resID int64, doc *l10n.Document, opt ImportOptions, rep *ImportReport, w writes) error {
	var hasSource bool
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) > 0 FROM release_files WHERE release_id = ? AND resource_id = ? AND role = 'source'`, r.ID, resID).Scan(&hasSource); err != nil {
		return err
	}
	if !hasSource {
		return errorf(ErrConflict, "import the source file of %s into %s before its translations", opt.Resource, r.Name)
	}
	if opt.Locale == p.SourceLocale {
		return errorf(ErrInvalid, "%s is the project's source locale", opt.Locale)
	}
	res, err := tx.ExecContext(ctx, `INSERT IGNORE INTO project_locales (project_id, locale) VALUES (?, ?)`, p.ID, opt.Locale)
	if err != nil {
		return err
	}
	w.add("project_locales", res)
	if err := s.ensureWorkItems(ctx, tx, r.ID, resID, opt.Locale, w); err != nil {
		return err
	}

	strs := map[[32]byte]releaseString{}
	rows, err := tx.QueryContext(ctx, `SELECT si.key_hash, rs.identity_id, rs.source_revision_id, sr.source_text, sr.numerus
		FROM release_strings rs JOIN string_identities si ON si.id = rs.identity_id JOIN source_revisions sr ON sr.id = rs.source_revision_id
		WHERE rs.release_id = ? AND rs.resource_id = ?`, r.ID, resID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var h []byte
		var rs releaseString
		if err := rows.Scan(&h, &rs.identity, &rs.revision, &rs.source, &rs.numerus); err != nil {
			rows.Close()
			return err
		}
		strs[[32]byte(h)] = rs
	}
	rows.Close()

	glossary, err := s.glossary(ctx, tx, p.ID, opt.Locale)
	if err != nil {
		return err
	}
	type incoming struct {
		rs       releaseString
		forms    []string
		approved bool
		meta     translationMeta
		issues   []validate.Issue
	}
	var in []incoming
	for i := range doc.Units {
		u := &doc.Units[i]
		if u.Obsolete() || !u.HasTranslation || allEmpty(u.Forms) {
			continue
		}
		rep.Translated++
		rs, ok := strs[sha([]byte(u.Key()))]
		if !ok {
			rep.Unmatched++
			if len(rep.UnmatchedKeys) < 20 {
				rep.UnmatchedKeys = append(rep.UnmatchedKeys, u.Context+" / "+truncate(firstNonEmpty(u.ID, u.Source), 80))
			}
			continue
		}
		if rs.source != u.Source || rs.numerus != u.Numerus {
			rep.SourceMismatch++
			continue
		}
		it := incoming{rs: rs, forms: u.Forms, approved: importedApproved(doc.Format, u),
			meta: translationMeta{TranslatorComment: u.TranslatorComment, State: u.State, TargetAttrs: u.TargetAttrs}}
		it.issues = validate.Check(s.validationInput(p, doc.Format, opt.Locale, rs.source, rs.numerus, u.Forms, glossary))
		if validate.Blocking(it.issues) {
			rep.ValidationErrors++
		}
		in = append(in, it)
	}

	// Existing translations of these revisions in this locale.
	existing := map[[2]string]int64{}
	approvedNow := map[int64]int64{}
	revIDs := make([]any, 0, len(in))
	for _, it := range in {
		revIDs = append(revIDs, it.rs.revision)
	}
	err = batches(len(revIDs), 1000, func(lo, hi int) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, source_revision_id, HEX(content_hash), status FROM translation_revisions WHERE locale = ? AND source_revision_id IN (`+inList(hi-lo)+`)`,
			append([]any{opt.Locale}, revIDs[lo:hi]...)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, rev int64
			var h, st string
			if err := rows.Scan(&id, &rev, &h, &st); err != nil {
				return err
			}
			existing[[2]string{fmt.Sprint(rev), strings.ToLower(h)}] = id
			if st == "approved" {
				approvedNow[rev] = id
			}
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}

	tmEligible := !r.Holdout
	reviewer := "import:" + rep.SHA256[:12]
	var toInsert []incoming
	var approvals []approval
	for _, it := range in {
		h := fmt.Sprintf("%x", formsHash(it.forms))
		if id, ok := existing[[2]string{fmt.Sprint(it.rs.revision), h}]; ok {
			rep.AlreadyPresent++
			if it.approved && approvedNow[it.rs.revision] != id {
				approvals = append(approvals, approval{id, it.rs.revision})
			}
			continue
		}
		toInsert = append(toInsert, it)
		if !it.approved {
			rep.Candidates++
		}
	}
	// New translations go in as candidates first, then approvals are applied
	// in bulk, so an earlier approval is superseded and both changes reach
	// the outbox.
	err = batches(len(toInsert), 300, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*12)
		revs := make([]any, 0, hi-lo)
		for _, it := range toInsert[lo:hi] {
			args = append(args, it.rs.identity, it.rs.revision, opt.Locale, mustJSON(it.forms), formsHash(it.forms), "imported", "candidate",
				tmEligible, mustJSON(it.meta), mustJSON(nonNil(it.issues)), validate.Status(it.issues), reviewer)
			revs = append(revs, it.rs.revision)
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO translation_revisions (identity_id, source_revision_id, locale, forms, content_hash, origin, status, tm_eligible, meta, validation, validation_status, created_by) VALUES `+placeholders(hi-lo, 12), args...)
		w.add("translation_revisions", res)
		if err != nil {
			return err
		}
		ids := map[[2]string]int64{}
		rows, err := tx.QueryContext(ctx, `SELECT id, source_revision_id, HEX(content_hash) FROM translation_revisions WHERE locale = ? AND source_revision_id IN (`+inList(len(revs))+`)`,
			append([]any{opt.Locale}, revs...)...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, rev int64
			var h string
			if err := rows.Scan(&id, &rev, &h); err != nil {
				rows.Close()
				return err
			}
			ids[[2]string{fmt.Sprint(rev), strings.ToLower(h)}] = id
		}
		rows.Close()
		for _, it := range toInsert[lo:hi] {
			if it.approved {
				approvals = append(approvals, approval{ids[[2]string{fmt.Sprint(it.rs.revision), fmt.Sprintf("%x", formsHash(it.forms))}], it.rs.revision})
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.approveBulk(ctx, tx, approvals, opt.Locale, r.ID, reviewer, w); err != nil {
		return err
	}
	rep.Approved = len(approvals)
	if len(revIDs) > 0 {
		if err := s.recomputeRevisions(ctx, tx, opt.Locale, int64s(revIDs), w); err != nil {
			return err
		}
	}
	s.Log.Info("translations imported", "project", p.Slug, "release", r.Name, "resource", opt.Resource, "locale", opt.Locale,
		"approved", rep.Approved, "candidates", rep.Candidates, "unmatched", rep.Unmatched)
	return nil
}

// importedApproved decides whether an imported translation counts as
// approved: finished TS messages, and XLIFF targets whose state does not ask
// for more work.
func importedApproved(f l10n.Format, u *l10n.Unit) bool {
	if f == l10n.FormatTS {
		return u.State == ""
	}
	switch u.State {
	case "new", "needs-translation", "needs-adaptation", "needs-l10n", "needs-review-translation", "needs-review-adaptation", "needs-review-l10n":
		return false
	}
	return true
}

func (s *Store) validationInput(p *Project, f l10n.Format, locale, source string, numerus bool, forms []string, gl []validate.GlossaryTerm) validate.Input {
	style := p.PlaceholderStyle
	if style == "" {
		style = l10n.DefaultPlaceholderStyle(f)
	}
	return validate.Input{Format: f, Placeholders: style, Locale: locale, Source: source, Numerus: numerus, Forms: forms, Glossary: gl, MaxLengthRatio: p.MaxLengthRatio}
}

func (s *Store) glossary(ctx context.Context, q queryer, projectID int64, locale string) ([]validate.GlossaryTerm, error) {
	rows, err := q.QueryContext(ctx, `SELECT source_term, target_term FROM glossary_terms WHERE project_id = ? AND locale = ? ORDER BY source_term`, projectID, locale)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []validate.GlossaryTerm
	for rows.Next() {
		var g validate.GlossaryTerm
		if err := rows.Scan(&g.Source, &g.Target); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func allEmpty(forms []string) bool {
	for _, f := range forms {
		if f != "" {
			return false
		}
	}
	return true
}

func nonNil(is []validate.Issue) []validate.Issue {
	if is == nil {
		return []validate.Issue{}
	}
	return is
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func int64s(v []any) []int64 {
	out := make([]int64, 0, len(v))
	seen := map[int64]bool{}
	for _, x := range v {
		i := x.(int64)
		if !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a] < out[b] })
	return out
}

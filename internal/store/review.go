package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

type ReviewQuery struct {
	ReleaseID  int64
	Locale     string
	Status     string
	Validation string
	Change     string
	Search     string
	Start      int
	Length     int
	OrderCol   string
	OrderDir   string
}

type ReviewRow struct {
	IdentityID       int64     `json:"identity_id"`
	SourceRevisionID int64     `json:"source_revision_id"`
	TranslationID    *int64    `json:"translation_revision_id"`
	Context          string    `json:"context"`
	UnitID           string    `json:"unit_id"`
	Source           string    `json:"source"`
	Target           *string   `json:"target"`
	Locale           string    `json:"locale"`
	Status           string    `json:"status"`
	Validation       string    `json:"validation"`
	Change           string    `json:"change"`
	Version          int       `json:"version"`
	Ordinal          int       `json:"ordinal"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type ReviewPage struct {
	Total    int         `json:"recordsTotal"`
	Filtered int         `json:"recordsFiltered"`
	Rows     []ReviewRow `json:"data"`
	QueryMs  float64     `json:"query_ms"`
}

var orderColumns = map[string]string{
	"ordinal": "wi.ordinal", "context": "wi.context", "unit_id": "wi.unit_id", "source": "wi.source_text",
	"target": "wi.target_text", "status": "wi.status", "validation": "wi.validation_status", "updated_at": "wi.updated_at",
	"source_revision_id": "wi.source_revision_id", "change": "wi.change_kind",
}

const reviewCols = `wi.identity_id, wi.source_revision_id, wi.translation_revision_id, wi.context, wi.unit_id, wi.source_text, wi.target_text,
	wi.locale, wi.status, wi.validation_status, wi.change_kind, wi.version, wi.ordinal, wi.updated_at`

// Review is the server-side query behind the review table: filter, search,
// sort and page inside MySQL, return one page.
func (s *Store) Review(ctx context.Context, q ReviewQuery) (*ReviewPage, error) {
	start := time.Now()
	if q.Length <= 0 || q.Length > 500 {
		q.Length = 50
	}
	where := []string{"wi.release_id = ?"}
	args := []any{q.ReleaseID}
	if q.Locale != "" {
		where = append(where, "wi.locale = ?")
		args = append(args, q.Locale)
	}
	base := len(where)
	page := &ReviewPage{Rows: []ReviewRow{}}
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM work_items wi WHERE `+strings.Join(where, " AND "), args...).Scan(&page.Total); err != nil {
		return nil, err
	}
	if q.Status != "" {
		where = append(where, "wi.status = ?")
		args = append(args, q.Status)
	}
	if q.Validation != "" {
		where = append(where, "wi.validation_status = ?")
		args = append(args, q.Validation)
	}
	if q.Change != "" {
		where = append(where, "wi.change_kind = ?")
		args = append(args, q.Change)
	}
	if term := strings.TrimSpace(q.Search); term != "" {
		// The ngram index needs at least two characters per token; shorter
		// terms fall back to a scan of the release and locale.
		if utf8.RuneCountInString(term) >= 2 {
			where = append(where, "MATCH(wi.source_text, wi.target_text) AGAINST (? IN BOOLEAN MODE)")
			args = append(args, `"`+strings.ReplaceAll(term, `"`, " ")+`"`)
		} else {
			where = append(where, "(wi.source_text LIKE ? OR wi.target_text LIKE ?)")
			args = append(args, "%"+term+"%", "%"+term+"%")
		}
	}
	w := strings.Join(where, " AND ")
	page.Filtered = page.Total
	if len(where) > base {
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM work_items wi WHERE `+w, args...).Scan(&page.Filtered); err != nil {
			return nil, err
		}
	}
	col, ok := orderColumns[q.OrderCol]
	if !ok {
		col = "wi.ordinal"
	}
	dir := "ASC"
	if strings.EqualFold(q.OrderDir, "desc") {
		dir = "DESC"
	}
	order := col + " " + dir
	if col != "wi.ordinal" {
		order += ", wi.ordinal"
	}
	order += ", wi.locale"
	rows, err := s.DB.QueryContext(ctx, `SELECT `+reviewCols+` FROM work_items wi WHERE `+w+` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(args, q.Length, q.Start)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanReviewRow(rows)
		if err != nil {
			return nil, err
		}
		page.Rows = append(page.Rows, r)
	}
	page.QueryMs = float64(time.Since(start).Microseconds()) / 1000
	return page, rows.Err()
}

// ReviewAll returns every row of a release, optionally one locale. It exists
// only as the baseline for the review-table benchmark.
func (s *Store) ReviewAll(ctx context.Context, releaseID int64, locale string) ([]ReviewRow, error) {
	q := `SELECT ` + reviewCols + ` FROM work_items wi WHERE wi.release_id = ?`
	args := []any{releaseID}
	if locale != "" {
		q += ` AND wi.locale = ?`
		args = append(args, locale)
	}
	rows, err := s.DB.QueryContext(ctx, q+` ORDER BY wi.ordinal, wi.locale`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewRow{}
	for rows.Next() {
		r, err := scanReviewRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func scanReviewRow(rows *sql.Rows) (ReviewRow, error) {
	var r ReviewRow
	var tr sql.NullInt64
	var tgt sql.NullString
	err := rows.Scan(&r.IdentityID, &r.SourceRevisionID, &tr, &r.Context, &r.UnitID, &r.Source, &tgt, &r.Locale, &r.Status, &r.Validation, &r.Change, &r.Version, &r.Ordinal, &r.UpdatedAt)
	if tr.Valid {
		r.TranslationID = &tr.Int64
	}
	if tgt.Valid {
		r.Target = &tgt.String
	}
	return r, err
}

type TranslationView struct {
	ID         int64            `json:"id"`
	Forms      []string         `json:"forms"`
	Origin     string           `json:"origin"`
	Status     string           `json:"status"`
	Validation []validate.Issue `json:"validation"`
	CreatedBy  string           `json:"created_by"`
	CreatedAt  time.Time        `json:"created_at"`
	Provenance *Provenance      `json:"provenance,omitempty"`
}

type Provenance struct {
	Provider      string          `json:"provider"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	PromptSHA256  string          `json:"prompt_sha256"`
	Retrieved     json.RawMessage `json:"retrieved"`
	InputTokens   int             `json:"input_tokens"`
	OutputTokens  int             `json:"output_tokens"`
	LatencyMs     int             `json:"latency_ms"`
	Notes         string          `json:"notes,omitempty"`
	Ambiguous     json.RawMessage `json:"ambiguous,omitempty"`
}

type ItemDetail struct {
	Row          ReviewRow         `json:"row"`
	Format       string            `json:"format"`
	Numerus      bool              `json:"numerus"`
	PluralForms  []string          `json:"plural_forms"`
	Meta         json.RawMessage   `json:"meta"`
	Previous     *PreviousVersion  `json:"previous,omitempty"`
	Translations []TranslationView `json:"translations"`
	Examples     []Example         `json:"examples"`
	Job          *JobState         `json:"job,omitempty"`
}

type PreviousVersion struct {
	SourceRevisionID int64    `json:"source_revision_id"`
	Source           string   `json:"source"`
	Approved         []string `json:"approved,omitempty"`
}

// Example is a retrieved translation memory entry shown to the reviewer,
// resolved from MySQL so its text and approval state are current.
type Example struct {
	TranslationID int64    `json:"translation_revision_id"`
	Source        string   `json:"source"`
	Forms         []string `json:"forms"`
	Context       string   `json:"context"`
	Score         float64  `json:"score"`
	Method        string   `json:"method"`
	StillApproved bool     `json:"still_approved"`
}

type JobState struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	ErrorKind string `json:"error_kind,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

func (s *Store) Item(ctx context.Context, p *Project, releaseID int64, locale string, identity int64) (*ItemDetail, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+reviewCols+` FROM work_items wi WHERE wi.release_id = ? AND wi.locale = ? AND wi.identity_id = ?`, releaseID, locale, identity)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		rows.Close()
		return nil, errorf(ErrNotFound, "work item")
	}
	row, err := scanReviewRow(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	d := &ItemDetail{Row: row, Translations: []TranslationView{}, Examples: []Example{}}
	var prev sql.NullInt64
	err = s.DB.QueryRowContext(ctx, `SELECT res.format, sr.numerus, rs.meta, rs.previous_revision_id FROM release_strings rs
		JOIN source_revisions sr ON sr.id = rs.source_revision_id JOIN resources res ON res.id = rs.resource_id
		WHERE rs.release_id = ? AND rs.identity_id = ?`, releaseID, identity).Scan(&d.Format, &d.Numerus, &d.Meta, &prev)
	if err != nil {
		return nil, err
	}
	if d.Numerus {
		rule, _ := l10n.PluralRuleFor(locale)
		d.PluralForms = rule.Forms
	}
	if prev.Valid {
		pv := &PreviousVersion{SourceRevisionID: prev.Int64}
		s.DB.QueryRowContext(ctx, `SELECT source_text FROM source_revisions WHERE id = ?`, prev.Int64).Scan(&pv.Source)
		var forms []byte
		if err := s.DB.QueryRowContext(ctx, `SELECT forms FROM translation_revisions WHERE source_revision_id = ? AND locale = ? AND status IN ('approved','superseded') ORDER BY status = 'approved' DESC, id DESC LIMIT 1`, prev.Int64, locale).Scan(&forms); err == nil {
			json.Unmarshal(forms, &pv.Approved)
		}
		d.Previous = pv
	}
	trs, err := s.DB.QueryContext(ctx, `SELECT tr.id, tr.forms, tr.origin, tr.status, tr.validation, tr.created_by, tr.created_at,
		p.provider, p.model, p.prompt_version, p.prompt_sha256, p.retrieved, p.input_tokens, p.output_tokens, p.latency_ms, p.notes, p.ambiguous
		FROM translation_revisions tr LEFT JOIN translation_provenance p ON p.id = tr.provenance_id
		WHERE tr.source_revision_id = ? AND tr.locale = ? ORDER BY tr.id DESC`, row.SourceRevisionID, locale)
	if err != nil {
		return nil, err
	}
	var retrieved []json.RawMessage
	for trs.Next() {
		var t TranslationView
		var forms, val []byte
		var prov struct {
			provider, model, pv, psha sql.NullString
			retrieved, ambiguous      []byte
			in, out, lat              sql.NullInt64
			notes                     sql.NullString
		}
		if err := trs.Scan(&t.ID, &forms, &t.Origin, &t.Status, &val, &t.CreatedBy, &t.CreatedAt,
			&prov.provider, &prov.model, &prov.pv, &prov.psha, &prov.retrieved, &prov.in, &prov.out, &prov.lat, &prov.notes, &prov.ambiguous); err != nil {
			trs.Close()
			return nil, err
		}
		json.Unmarshal(forms, &t.Forms)
		json.Unmarshal(val, &t.Validation)
		if prov.provider.Valid {
			t.Provenance = &Provenance{Provider: prov.provider.String, Model: prov.model.String, PromptVersion: prov.pv.String, PromptSHA256: prov.psha.String,
				Retrieved: prov.retrieved, InputTokens: int(prov.in.Int64), OutputTokens: int(prov.out.Int64), LatencyMs: int(prov.lat.Int64), Notes: prov.notes.String, Ambiguous: prov.ambiguous}
			retrieved = append(retrieved, prov.retrieved)
		}
		d.Translations = append(d.Translations, t)
	}
	trs.Close()
	if len(retrieved) > 0 {
		d.Examples, err = s.resolveExamples(ctx, retrieved[0])
		if err != nil {
			return nil, err
		}
	}
	var j JobState
	var ek, le sql.NullString
	if err := s.DB.QueryRowContext(ctx, `SELECT id, status, attempts, error_kind, last_error FROM translation_jobs WHERE source_revision_id = ? AND locale = ?`, row.SourceRevisionID, locale).
		Scan(&j.ID, &j.Status, &j.Attempts, &ek, &le); err == nil {
		j.ErrorKind, j.LastError = ek.String, le.String
		d.Job = &j
	}
	return d, nil
}

type retrievedRef struct {
	ID     int64   `json:"id"`
	Score  float64 `json:"score"`
	Method string  `json:"method"`
}

func (s *Store) resolveExamples(ctx context.Context, raw json.RawMessage) ([]Example, error) {
	var refs []retrievedRef
	json.Unmarshal(raw, &refs)
	out := []Example{}
	for _, r := range refs {
		e := Example{TranslationID: r.ID, Score: r.Score, Method: r.Method}
		var forms []byte
		var status string
		err := s.DB.QueryRowContext(ctx, `SELECT sr.source_text, tr.forms, si.context, tr.status FROM translation_revisions tr
			JOIN source_revisions sr ON sr.id = tr.source_revision_id JOIN string_identities si ON si.id = tr.identity_id WHERE tr.id = ?`, r.ID).
			Scan(&e.Source, &forms, &e.Context, &status)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}
		json.Unmarshal(forms, &e.Forms)
		e.StillApproved = status == "approved"
		out = append(out, e)
	}
	return out, nil
}

type EditRequest struct {
	ReleaseID        int64    `json:"release_id"`
	Locale           string   `json:"locale"`
	IdentityID       int64    `json:"identity_id"`
	SourceRevisionID int64    `json:"source_revision_id"`
	Version          int      `json:"version"`
	Forms            []string `json:"forms"`
}

type DecisionItem struct {
	ReleaseID        int64  `json:"release_id"`
	Locale           string `json:"locale"`
	IdentityID       int64  `json:"identity_id"`
	SourceRevisionID int64  `json:"source_revision_id"`
	TranslationID    int64  `json:"translation_revision_id"`
	Version          int    `json:"version"`
}

type DecisionResult struct {
	IdentityID    int64            `json:"identity_id"`
	OK            bool             `json:"ok"`
	Reason        string           `json:"reason,omitempty"`
	Issues        []validate.Issue `json:"issues,omitempty"`
	Version       int              `json:"version,omitempty"`
	TranslationID int64            `json:"translation_revision_id,omitempty"`
}

// lockItem reads a work item for update and checks the client's view of it.
func lockItem(ctx context.Context, tx *sql.Tx, releaseID int64, locale string, identity, rev int64, version int) (cur struct {
	rev     int64
	tr      sql.NullInt64
	version int
}, reason string, err error) {
	err = tx.QueryRowContext(ctx, `SELECT source_revision_id, translation_revision_id, version FROM work_items WHERE release_id = ? AND locale = ? AND identity_id = ? FOR UPDATE`,
		releaseID, locale, identity).Scan(&cur.rev, &cur.tr, &cur.version)
	if err == sql.ErrNoRows {
		return cur, "not_found", nil
	}
	if err != nil {
		return cur, "", err
	}
	if cur.rev != rev {
		return cur, "source_changed", nil
	}
	if cur.version != version {
		return cur, "stale_version", nil
	}
	return cur, "", nil
}

// Edit stores a reviewer's translation as a candidate. It is checked against
// the version the reviewer saw.
func (s *Store) Edit(ctx context.Context, p *Project, req EditRequest, reviewer string) (*DecisionResult, error) {
	res := &DecisionResult{IdentityID: req.IdentityID}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, reason, err := lockItem(ctx, tx, req.ReleaseID, req.Locale, req.IdentityID, req.SourceRevisionID, req.Version)
	if err != nil {
		return nil, err
	}
	if reason != "" {
		res.Reason = reason
		return res, nil
	}
	var format string
	var source string
	var numerus bool
	if err := tx.QueryRowContext(ctx, `SELECT res.format, sr.source_text, sr.numerus FROM source_revisions sr JOIN string_identities si ON si.id = sr.identity_id
		JOIN resources res ON res.id = si.resource_id WHERE sr.id = ?`, cur.rev).Scan(&format, &source, &numerus); err != nil {
		return nil, err
	}
	forms := make([]string, len(req.Forms))
	for i, f := range req.Forms {
		forms[i] = l10n.ContentFromDisplay(l10n.Format(format), source, f)
	}
	gl, err := s.glossary(ctx, tx, p.ID, req.Locale)
	if err != nil {
		return nil, err
	}
	issues := validate.Check(s.validationInput(p, l10n.Format(format), req.Locale, source, numerus, forms, gl))
	w := writes{}
	r, err := tx.ExecContext(ctx, `INSERT INTO translation_revisions (identity_id, source_revision_id, locale, forms, content_hash, origin, status, validation, validation_status, created_by)
		VALUES (?, ?, ?, ?, ?, 'human', 'candidate', ?, ?, ?)
		ON DUPLICATE KEY UPDATE status = IF(status = 'approved', 'approved', 'candidate'), id = LAST_INSERT_ID(id)`,
		req.IdentityID, cur.rev, req.Locale, mustJSON(forms), formsHash(forms), mustJSON(nonNil(issues)), validate.Status(issues), reviewer)
	if err != nil {
		return nil, err
	}
	trID, _ := r.LastInsertId()
	if _, err := tx.ExecContext(ctx, `INSERT INTO review_decisions (translation_revision_id, release_id, decision, reviewer) VALUES (?, ?, 'edit', ?)`, trID, req.ReleaseID, reviewer); err != nil {
		return nil, err
	}
	// A human candidate replaces a queued or running machine request; a
	// leased job's result is then refused.
	if _, err := tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'cancelled', finished_at = NOW(6), lease_token = NULL WHERE source_revision_id = ? AND locale = ? AND status IN ('pending','leased')`, cur.rev, req.Locale); err != nil {
		return nil, err
	}
	if err := s.recomputeRevisions(ctx, tx, req.Locale, []int64{cur.rev}, w); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT version FROM work_items WHERE release_id = ? AND locale = ? AND identity_id = ?`, req.ReleaseID, req.Locale, req.IdentityID).Scan(&res.Version); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	res.OK, res.Issues, res.TranslationID = true, issues, trID
	return res, nil
}

// Decide applies approve, reject or revoke to each item in its own
// transaction, so one stale item does not fail a bulk action. Approval
// requires the translation the reviewer saw, at the version they saw, for
// the current source revision, with no blocking validation issue.
func (s *Store) Decide(ctx context.Context, items []DecisionItem, decision, reviewer string) ([]DecisionResult, error) {
	switch decision {
	case "approve", "reject", "revoke":
	default:
		return nil, errorf(ErrInvalid, "decision must be approve, reject or revoke")
	}
	out := make([]DecisionResult, 0, len(items))
	for _, it := range items {
		r, err := s.decideOne(ctx, it, decision, reviewer)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, nil
}

func (s *Store) decideOne(ctx context.Context, it DecisionItem, decision, reviewer string) (*DecisionResult, error) {
	res := &DecisionResult{IdentityID: it.IdentityID, TranslationID: it.TranslationID}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, reason, err := lockItem(ctx, tx, it.ReleaseID, it.Locale, it.IdentityID, it.SourceRevisionID, it.Version)
	if err != nil {
		return nil, err
	}
	if reason != "" {
		res.Reason = reason
		return res, nil
	}
	var status, vstatus, locale string
	var val []byte
	var trRev int64
	err = tx.QueryRowContext(ctx, `SELECT status, validation_status, validation, source_revision_id, locale FROM translation_revisions WHERE id = ? FOR UPDATE`, it.TranslationID).
		Scan(&status, &vstatus, &val, &trRev, &locale)
	if err == sql.ErrNoRows || (err == nil && (trRev != cur.rev || locale != it.Locale)) {
		res.Reason = "translation_not_for_this_revision"
		return res, nil
	}
	if err != nil {
		return nil, err
	}
	w := writes{}
	switch decision {
	case "approve":
		if status == "approved" {
			res.OK, res.Version = true, cur.version
			return res, nil
		}
		if status != "candidate" {
			res.Reason = "not_a_candidate"
			return res, nil
		}
		if vstatus == "error" {
			res.Reason = "validation_errors"
			json.Unmarshal(val, &res.Issues)
			return res, nil
		}
		if err := s.approve(ctx, tx, it.TranslationID, cur.rev, it.Locale, it.ReleaseID, reviewer, w); err != nil {
			return nil, err
		}
	case "reject":
		if status != "candidate" {
			res.Reason = "not_a_candidate"
			return res, nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'rejected', decided_at = NOW(6) WHERE id = ?`, it.TranslationID); err != nil {
			return nil, err
		}
	case "revoke":
		if status != "approved" {
			res.Reason = "not_approved"
			return res, nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'candidate', decided_at = NOW(6) WHERE id = ?`, it.TranslationID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO tm_outbox (translation_revision_id, event) VALUES (?, 'revoked')`, it.TranslationID); err != nil {
			return nil, err
		}
	}
	if decision != "approve" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO review_decisions (translation_revision_id, release_id, decision, reviewer) VALUES (?, ?, ?, ?)`, it.TranslationID, it.ReleaseID, decision, reviewer); err != nil {
			return nil, err
		}
	}
	if err := s.recomputeRevisions(ctx, tx, it.Locale, []int64{cur.rev}, w); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT version FROM work_items WHERE release_id = ? AND locale = ? AND identity_id = ?`, it.ReleaseID, it.Locale, it.IdentityID).Scan(&res.Version); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	res.OK = true
	return res, nil
}

func (s *Store) AddGlossaryTerm(ctx context.Context, projectID int64, locale, src, tgt, note string) error {
	if src == "" || tgt == "" {
		return errorf(ErrInvalid, "source and target terms are required")
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO glossary_terms (project_id, locale, source_term, target_term, note) VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE target_term = VALUES(target_term), note = VALUES(note)`, projectID, locale, src, tgt, note)
	return err
}

func (s *Store) Glossary(ctx context.Context, projectID int64, locale string) ([]validate.GlossaryTerm, error) {
	gl, err := s.glossary(ctx, s.DB, projectID, locale)
	if gl == nil {
		gl = []validate.GlossaryTerm{}
	}
	return gl, err
}

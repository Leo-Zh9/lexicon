package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

// Failure kinds a worker reports.
const (
	FailTransient       = "transient"        // retried with backoff
	FailPermanent       = "permanent"        // not retried
	FailInvalidResponse = "invalid_response" // retried; models are not deterministic
)

// Job is what a worker needs to translate one string into one locale.
type Job struct {
	ID                int64                   `json:"id"`
	Token             string                  `json:"token"`
	Attempt           int                     `json:"attempt"`
	LeaseExpiresAt    time.Time               `json:"lease_expires_at"`
	ProjectID         int64                   `json:"project_id"`
	ReleaseSeq        int                     `json:"release_seq"`
	IdentityID        int64                   `json:"identity_id"`
	SourceRevisionID  int64                   `json:"source_revision_id"`
	Locale            string                  `json:"locale"`
	SourceLocale      string                  `json:"source_locale"`
	Format            string                  `json:"format"`
	Placeholders      string                  `json:"placeholders"`
	Context           string                  `json:"context"`
	Source            string                  `json:"source"`
	Markup            bool                    `json:"markup"`
	Numerus           bool                    `json:"numerus"`
	PluralForms       []string                `json:"plural_forms"`
	Comment           string                  `json:"comment,omitempty"`
	ExtraComment      string                  `json:"extra_comment,omitempty"`
	PreviousSource    string                  `json:"previous_source,omitempty"`
	PreviousForms     []string                `json:"previous_forms,omitempty"`
	Glossary          []validate.GlossaryTerm `json:"glossary"`
	PlaceholderTokens []string                `json:"placeholder_tokens"`
}

// Claim leases up to n runnable jobs: pending jobs whose backoff has passed,
// and leased jobs whose lease expired (their worker died or hung). Each claim
// gets a fresh token; only the holder of the current token can finish the
// job. SKIP LOCKED lets concurrent workers claim disjoint jobs.
func (s *Store) Claim(ctx context.Context, worker string, n int, lease time.Duration) ([]Job, error) {
	if n <= 0 || n > 100 {
		n = 10
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	type claim struct {
		id       int64
		attempts int
		max      int
		expired  bool
		oldToken sql.NullString
	}
	var claims []claim
	for _, q := range []string{
		`SELECT id, attempts, max_attempts, FALSE, lease_token FROM translation_jobs WHERE status = 'pending' AND available_at <= NOW(6) ORDER BY available_at, id LIMIT ? FOR UPDATE SKIP LOCKED`,
		`SELECT id, attempts, max_attempts, TRUE, lease_token FROM translation_jobs WHERE status = 'leased' AND lease_expires_at < NOW(6) ORDER BY lease_expires_at, id LIMIT ? FOR UPDATE SKIP LOCKED`,
	} {
		if len(claims) >= n {
			break
		}
		rows, err := tx.QueryContext(ctx, q, n-len(claims))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var c claim
			if err := rows.Scan(&c.id, &c.attempts, &c.max, &c.expired, &c.oldToken); err != nil {
				rows.Close()
				return nil, err
			}
			claims = append(claims, c)
		}
		rows.Close()
	}
	var ids []int64
	tokens := map[int64]string{}
	for _, c := range claims {
		if c.expired && c.oldToken.Valid {
			if _, err := tx.ExecContext(ctx, `UPDATE job_attempts SET outcome = 'lease_lost', ended_at = NOW(6), error = 'lease expired' WHERE job_id = ? AND lease_token = ? AND outcome = 'running'`, c.id, c.oldToken.String); err != nil {
				return nil, err
			}
		}
		if c.attempts >= c.max {
			if _, err := tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'failed', error_kind = 'lease_expired', last_error = 'attempts exhausted after an expired lease', lease_token = NULL, finished_at = NOW(6) WHERE id = ?`, c.id); err != nil {
				return nil, err
			}
			continue
		}
		t := token()
		if _, err := tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'leased', attempts = attempts + 1, lease_token = ?, lease_owner = ?, lease_expires_at = NOW(6) + INTERVAL ? MICROSECOND WHERE id = ?`,
			t, worker, lease.Microseconds(), c.id); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO job_attempts (job_id, attempt, worker, lease_token) VALUES (?, ?, ?, ?)`, c.id, c.attempts+1, worker, t); err != nil {
			return nil, err
		}
		ids = append(ids, c.id)
		tokens[c.id] = t
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	jobs := make([]Job, 0, len(ids))
	for _, id := range ids {
		j, err := s.jobPayload(ctx, id)
		if err != nil {
			return nil, err
		}
		j.Token = tokens[id]
		jobs = append(jobs, *j)
	}
	return jobs, nil
}

func (s *Store) jobPayload(ctx context.Context, id int64) (*Job, error) {
	j := &Job{ID: id, Glossary: []validate.GlossaryTerm{}}
	var style sql.NullString
	var meta []byte
	var prev sql.NullInt64
	err := s.DB.QueryRowContext(ctx, `SELECT j.attempts, j.lease_expires_at, j.project_id, j.identity_id, j.source_revision_id, j.locale,
		p.source_locale, p.placeholder_style, res.format, si.context, sr.source_text, sr.numerus, rel.seq, rs.meta, rs.previous_revision_id
		FROM translation_jobs j JOIN projects p ON p.id = j.project_id JOIN source_revisions sr ON sr.id = j.source_revision_id
		JOIN string_identities si ON si.id = j.identity_id JOIN resources res ON res.id = si.resource_id
		JOIN releases rel ON rel.id = j.release_id
		JOIN release_strings rs ON rs.release_id = j.release_id AND rs.identity_id = j.identity_id
		WHERE j.id = ?`, id).Scan(&j.Attempt, &j.LeaseExpiresAt, &j.ProjectID, &j.IdentityID, &j.SourceRevisionID, &j.Locale,
		&j.SourceLocale, &style, &j.Format, &j.Context, &j.Source, &j.Numerus, &j.ReleaseSeq, &meta, &prev)
	if err != nil {
		return nil, err
	}
	f := l10n.Format(j.Format)
	j.Placeholders = style.String
	if j.Placeholders == "" {
		j.Placeholders = l10n.DefaultPlaceholderStyle(f)
	}
	j.Markup = f == l10n.FormatXLIFF && l10n.HasInline(j.Source)
	j.Source = l10n.DisplayText(f, j.Source)
	rule, _ := l10n.PluralRuleFor(j.Locale)
	if j.Numerus {
		j.PluralForms = rule.Forms
	} else {
		j.PluralForms = []string{"Translation"}
	}
	var um unitMeta
	json.Unmarshal(meta, &um)
	j.Comment, j.ExtraComment = um.Comment, um.ExtraComment
	if prev.Valid {
		var forms []byte
		s.DB.QueryRowContext(ctx, `SELECT source_text FROM source_revisions WHERE id = ?`, prev.Int64).Scan(&j.PreviousSource)
		j.PreviousSource = l10n.DisplayText(f, j.PreviousSource)
		if err := s.DB.QueryRowContext(ctx, `SELECT forms FROM translation_revisions WHERE source_revision_id = ? AND locale = ? AND status IN ('approved','superseded') ORDER BY status = 'approved' DESC, id DESC LIMIT 1`,
			prev.Int64, j.Locale).Scan(&forms); err == nil {
			json.Unmarshal(forms, &j.PreviousForms)
			for i := range j.PreviousForms {
				j.PreviousForms[i] = l10n.DisplayText(f, j.PreviousForms[i])
			}
		}
	}
	gl, err := s.glossary(ctx, s.DB, j.ProjectID, j.Locale)
	if err != nil {
		return nil, err
	}
	for _, g := range gl {
		if containsFold(j.Source, g.Source) {
			j.Glossary = append(j.Glossary, g)
		}
	}
	j.PlaceholderTokens = []string{}
	for _, p := range l10n.Placeholders(j.Placeholders, j.Source) {
		j.PlaceholderTokens = append(j.PlaceholderTokens, p.Token)
	}
	return j, nil
}

func (s *Store) Heartbeat(ctx context.Context, id int64, tok string, lease time.Duration) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE translation_jobs SET lease_expires_at = NOW(6) + INTERVAL ? MICROSECOND
		WHERE id = ? AND lease_token = ? AND status = 'leased' AND lease_expires_at >= NOW(6)`, lease.Microseconds(), id, tok)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errorf(ErrConflict, "lease_lost")
	}
	return nil
}

type JobResult struct {
	Forms         []string        `json:"forms"`
	Notes         string          `json:"notes"`
	Ambiguous     json.RawMessage `json:"ambiguous_terms"`
	Provider      string          `json:"provider"`
	Model         string          `json:"model"`
	PromptVersion string          `json:"prompt_version"`
	PromptSHA256  string          `json:"prompt_sha256"`
	Retrieved     json.RawMessage `json:"retrieved"`
	InputTokens   int             `json:"input_tokens"`
	OutputTokens  int             `json:"output_tokens"`
	LatencyMs     int             `json:"latency_ms"`
}

type CompleteResult struct {
	TranslationID int64            `json:"translation_revision_id"`
	Issues        []validate.Issue `json:"issues"`
	Duplicate     bool             `json:"duplicate"`
}

// Complete stores a worker's candidate. The write happens only if the
// caller still holds the lease, the lease has not expired, the job's source
// revision is still the current one, and nothing approved the pair in the
// meantime. A retry of a call that already succeeded returns the same
// translation.
func (s *Store) Complete(ctx context.Context, id int64, tok string, r JobResult) (*CompleteResult, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var j struct {
		status, locale         string
		token                  sql.NullString
		expired                bool
		attempts               int
		identity, rev, project int64
		result                 sql.NullInt64
	}
	var lastToken sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT status, locale, lease_token, lease_expires_at < NOW(6), attempts, identity_id, source_revision_id, project_id, result_revision_id,
		(SELECT lease_token FROM job_attempts WHERE job_id = translation_jobs.id ORDER BY attempt DESC LIMIT 1)
		FROM translation_jobs WHERE id = ? FOR UPDATE`, id).Scan(&j.status, &j.locale, &j.token, &j.expired, &j.attempts, &j.identity, &j.rev, &j.project, &j.result, &lastToken)
	if err == sql.ErrNoRows {
		return nil, errorf(ErrNotFound, "job %d", id)
	}
	if err != nil {
		return nil, err
	}
	if j.status == "done" && j.result.Valid && lastToken.String == tok {
		return &CompleteResult{TranslationID: j.result.Int64, Duplicate: true}, nil
	}
	endAttempt := func(outcome, msg string) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_attempts SET outcome = ?, error = ?, ended_at = NOW(6) WHERE job_id = ? AND lease_token = ? AND outcome = 'running'`, outcome, msg, id, tok)
		return err
	}
	if j.status != "leased" || !j.token.Valid || j.token.String != tok {
		reason := "lease_lost"
		switch j.status {
		case "superseded", "cancelled":
			reason = j.status
		}
		if err := endAttempt("lease_lost", reason); err != nil {
			return nil, err
		}
		tx.Commit()
		return nil, errorf(ErrConflict, "%s", reason)
	}
	if j.expired {
		if err := endAttempt("lease_lost", "result after lease expiry"); err != nil {
			return nil, err
		}
		tx.Commit()
		return nil, errorf(ErrConflict, "lease_lost")
	}
	var current int64
	if err := tx.QueryRowContext(ctx, `SELECT rs.source_revision_id FROM release_strings rs JOIN releases rel ON rel.id = rs.release_id
		WHERE rs.identity_id = ? ORDER BY rel.seq DESC LIMIT 1`, j.identity).Scan(&current); err != nil {
		return nil, err
	}
	if current != j.rev {
		tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'superseded', lease_token = NULL, finished_at = NOW(6) WHERE id = ?`, id)
		endAttempt("superseded", "source revision changed")
		tx.Commit()
		return nil, errorf(ErrConflict, "superseded")
	}
	var approved int
	tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM translation_revisions WHERE source_revision_id = ? AND locale = ? AND status = 'approved'`, j.rev, j.locale).Scan(&approved)
	if approved > 0 {
		tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'cancelled', lease_token = NULL, finished_at = NOW(6) WHERE id = ?`, id)
		endAttempt("superseded", "approved translation exists")
		tx.Commit()
		return nil, errorf(ErrConflict, "cancelled")
	}

	var format, source string
	var numerus bool
	if err := tx.QueryRowContext(ctx, `SELECT res.format, sr.source_text, sr.numerus FROM source_revisions sr JOIN string_identities si ON si.id = sr.identity_id
		JOIN resources res ON res.id = si.resource_id WHERE sr.id = ?`, j.rev).Scan(&format, &source, &numerus); err != nil {
		return nil, err
	}
	rule, _ := l10n.PluralRuleFor(j.locale)
	want := 1
	if numerus {
		want = rule.N()
	}
	if len(r.Forms) != want {
		return nil, errorf(ErrInvalid, "expected %d forms, got %d", want, len(r.Forms))
	}
	forms := make([]string, len(r.Forms))
	for i, f := range r.Forms {
		forms[i] = l10n.ContentFromDisplay(l10n.Format(format), source, f)
	}
	var p Project
	var style sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT id, source_locale, placeholder_style, max_length_ratio FROM projects WHERE id = ?`, j.project).Scan(&p.ID, &p.SourceLocale, &style, &p.MaxLengthRatio); err != nil {
		return nil, err
	}
	p.PlaceholderStyle = style.String
	gl, err := s.glossary(ctx, tx, p.ID, j.locale)
	if err != nil {
		return nil, err
	}
	issues := validate.Check(s.validationInput(&p, l10n.Format(format), j.locale, source, numerus, forms, gl))

	if len(r.Retrieved) == 0 {
		r.Retrieved = json.RawMessage("[]")
	}
	var amb any
	if len(r.Ambiguous) > 0 {
		amb = string(r.Ambiguous)
	}
	pres, err := tx.ExecContext(ctx, `INSERT INTO translation_provenance (job_id, attempt, provider, model, prompt_version, prompt_sha256, retrieved, input_tokens, output_tokens, latency_ms, notes, ambiguous)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, j.attempts, r.Provider, r.Model, r.PromptVersion, r.PromptSHA256, string(r.Retrieved), r.InputTokens, r.OutputTokens, r.LatencyMs, r.Notes, amb)
	if err != nil {
		return nil, err
	}
	provID, _ := pres.LastInsertId()
	// An identical text already stored for this revision (an earlier
	// candidate, or a rejected one) is reused rather than duplicated; a
	// rejected text stays rejected.
	tres, err := tx.ExecContext(ctx, `INSERT INTO translation_revisions (identity_id, source_revision_id, locale, forms, content_hash, origin, status, job_id, provenance_id, validation, validation_status, created_by)
		VALUES (?, ?, ?, ?, ?, 'llm', 'candidate', ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`,
		j.identity, j.rev, j.locale, mustJSON(forms), formsHash(forms), id, provID, mustJSON(nonNil(issues)), validate.Status(issues), "worker:"+r.Provider+"/"+r.Model)
	if err != nil {
		return nil, err
	}
	trID, _ := tres.LastInsertId()
	if _, err := tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'done', result_revision_id = ?, lease_token = NULL, finished_at = NOW(6), error_kind = NULL WHERE id = ?`, trID, id); err != nil {
		return nil, err
	}
	outcome := "done"
	if validate.Blocking(issues) {
		outcome = "validation_failed"
	}
	if err := endAttempt(outcome, ""); err != nil {
		return nil, err
	}
	if err := s.recomputeRevisions(ctx, tx, j.locale, []int64{j.rev}, writes{}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &CompleteResult{TranslationID: trID, Issues: nonNil(issues)}, nil
}

// Fail records a failed attempt. Transient errors and invalid model
// responses are retried with exponential backoff and jitter until the job's
// attempts are used up; permanent errors fail the job at once.
func (s *Store) Fail(ctx context.Context, id int64, tok, kind, msg string) (string, error) {
	switch kind {
	case FailTransient, FailPermanent, FailInvalidResponse:
	default:
		return "", errorf(ErrInvalid, "unknown failure kind %q", kind)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var status string
	var cur sql.NullString
	var attempts, max int
	err = tx.QueryRowContext(ctx, `SELECT status, lease_token, attempts, max_attempts FROM translation_jobs WHERE id = ? FOR UPDATE`, id).Scan(&status, &cur, &attempts, &max)
	if err == sql.ErrNoRows {
		return "", errorf(ErrNotFound, "job %d", id)
	}
	if err != nil {
		return "", err
	}
	if status != "leased" || cur.String != tok {
		return "", errorf(ErrConflict, "lease_lost")
	}
	msg = truncate(msg, 2000)
	next := "failed"
	if kind != FailPermanent && attempts < max {
		next = "pending"
		delay := Backoff(attempts)
		_, err = tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'pending', lease_token = NULL, available_at = NOW(6) + INTERVAL ? MICROSECOND, error_kind = ?, last_error = ? WHERE id = ?`,
			delay.Microseconds(), kind, msg, id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'failed', lease_token = NULL, finished_at = NOW(6), error_kind = ?, last_error = ? WHERE id = ?`, kind, msg, id)
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE job_attempts SET outcome = ?, error = ?, ended_at = NOW(6) WHERE job_id = ? AND lease_token = ? AND outcome = 'running'`, kind, msg, id, tok); err != nil {
		return "", err
	}
	return next, tx.Commit()
}

// Backoff is 2s doubled per attempt, capped at 10 minutes, with ±20% jitter.
func Backoff(attempt int) time.Duration {
	d := 2 * time.Second * time.Duration(math.Pow(2, float64(attempt-1)))
	if d > 10*time.Minute || d <= 0 {
		d = 10 * time.Minute
	}
	j := 0.8 + 0.4*rand.Float64()
	return time.Duration(float64(d) * j)
}

func containsFold(text, term string) bool {
	return term != "" && strings.Contains(strings.ToLower(text), strings.ToLower(term))
}

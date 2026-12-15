package store

import (
	"context"
	"database/sql"
	"time"
)

type LocaleStats struct {
	Locale           string `json:"locale"`
	Strings          int    `json:"strings"`
	Approved         int    `json:"approved"`
	Candidates       int    `json:"candidates"`
	Stale            int    `json:"stale"`
	Missing          int    `json:"missing"`
	Rejected         int    `json:"rejected"`
	ValidationErrors int    `json:"validation_errors"`
	Reused           int    `json:"reused"`
	ExportReady      bool   `json:"export_ready"`
}

type ReleaseStats struct {
	Release string           `json:"release"`
	Seq     int              `json:"seq"`
	Strings int              `json:"strings"`
	Changes map[string]int   `json:"changes"`
	Locales []LocaleStats    `json:"locales"`
	Queue   QueueStats       `json:"queue"`
	LLM     LLMStats         `json:"llm"`
	Imports []map[string]any `json:"imports"`
}

type QueueStats struct {
	Pending           int            `json:"pending"`
	Leased            int            `json:"leased"`
	Done              int            `json:"done"`
	Failed            int            `json:"failed"`
	Superseded        int            `json:"superseded"`
	Cancelled         int            `json:"cancelled"`
	OldestPendingSecs float64        `json:"oldest_pending_seconds"`
	AttemptOutcomes   map[string]int `json:"attempt_outcomes"`
}

type LLMStats struct {
	Requests     int            `json:"requests"`
	InputTokens  int64          `json:"input_tokens"`
	OutputTokens int64          `json:"output_tokens"`
	ByModel      map[string]int `json:"by_model"`
}

// ReleaseStats reads the dashboard's numbers straight from the registry.
func (s *Store) ReleaseStats(ctx context.Context, p *Project, r *Release) (*ReleaseStats, error) {
	st := &ReleaseStats{Release: r.Name, Seq: r.Seq, Changes: map[string]int{}, Locales: []LocaleStats{}, Imports: []map[string]any{}}
	rows, err := s.DB.QueryContext(ctx, `SELECT change_kind, COUNT(*) FROM release_strings WHERE release_id = ? GROUP BY change_kind`, r.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k string
		var n int
		rows.Scan(&k, &n)
		st.Changes[k] = n
		st.Strings += n
	}
	rows.Close()
	// Reused: approved for a source revision first seen in an earlier release.
	rows, err = s.DB.QueryContext(ctx, `SELECT wi.locale, COUNT(*), SUM(wi.status = 'approved'), SUM(wi.status = 'candidate'), SUM(wi.status = 'stale'),
		SUM(wi.status = 'missing'), SUM(wi.status = 'rejected'), SUM(wi.validation_status = 'error'),
		SUM(wi.status = 'approved' AND sr.created_release_id <> wi.release_id)
		FROM work_items wi JOIN source_revisions sr ON sr.id = wi.source_revision_id WHERE wi.release_id = ? GROUP BY wi.locale ORDER BY wi.locale`, r.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var l LocaleStats
		if err := rows.Scan(&l.Locale, &l.Strings, &l.Approved, &l.Candidates, &l.Stale, &l.Missing, &l.Rejected, &l.ValidationErrors, &l.Reused); err != nil {
			rows.Close()
			return nil, err
		}
		l.ExportReady = l.Approved == l.Strings && l.ValidationErrors == 0
		st.Locales = append(st.Locales, l)
	}
	rows.Close()
	q, err := s.queue(ctx, "WHERE project_id = ?", p.ID)
	if err != nil {
		return nil, err
	}
	st.Queue = *q
	st.LLM.ByModel = map[string]int{}
	rows, err = s.DB.QueryContext(ctx, `SELECT pv.provider, pv.model, COUNT(*), SUM(pv.input_tokens), SUM(pv.output_tokens)
		FROM translation_provenance pv JOIN translation_jobs j ON j.id = pv.job_id WHERE j.project_id = ? GROUP BY pv.provider, pv.model`, p.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var prov, model string
		var n int
		var in, out int64
		rows.Scan(&prov, &model, &n, &in, &out)
		st.LLM.Requests += n
		st.LLM.InputTokens += in
		st.LLM.OutputTokens += out
		st.LLM.ByModel[prov+"/"+model] = n
	}
	rows.Close()
	rows, err = s.DB.QueryContext(ctx, `SELECT res.name, f.locale, f.role, f.size_bytes, f.imported_at, JSON_EXTRACT(f.report, '$.duration_ms') FROM release_files f
		JOIN resources res ON res.id = f.resource_id WHERE f.release_id = ? ORDER BY f.role DESC, f.locale`, r.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var res, loc, role string
		var size int
		var at time.Time
		var dur sql.NullFloat64
		rows.Scan(&res, &loc, &role, &size, &at, &dur)
		st.Imports = append(st.Imports, map[string]any{"resource": res, "locale": loc, "role": role, "size": size, "imported_at": at, "duration_ms": dur.Float64})
	}
	rows.Close()
	return st, nil
}

func (s *Store) queue(ctx context.Context, where string, args ...any) (*QueueStats, error) {
	q := &QueueStats{AttemptOutcomes: map[string]int{}}
	rows, err := s.DB.QueryContext(ctx, `SELECT status, COUNT(*), COALESCE(TIMESTAMPDIFF(MICROSECOND, MIN(created_at), NOW(6)), 0) FROM translation_jobs `+where+` GROUP BY status`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var status string
		var n int
		var age int64
		rows.Scan(&status, &n, &age)
		switch status {
		case "pending":
			q.Pending = n
			q.OldestPendingSecs = float64(age) / 1e6
		case "leased":
			q.Leased = n
		case "done":
			q.Done = n
		case "failed":
			q.Failed = n
		case "superseded":
			q.Superseded = n
		case "cancelled":
			q.Cancelled = n
		}
	}
	rows.Close()
	rows, err = s.DB.QueryContext(ctx, `SELECT a.outcome, COUNT(*) FROM job_attempts a JOIN translation_jobs j ON j.id = a.job_id `+where+` GROUP BY a.outcome`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var o string
		var n int
		rows.Scan(&o, &n)
		q.AttemptOutcomes[o] = n
	}
	return q, rows.Err()
}

// Gauges are the registry-wide values the metrics endpoint samples.
type Gauges struct {
	Queue            QueueStats
	OutboxLagEvents  int64
	OutboxLagSeconds float64
	ValidationByRule map[string]int
}

func (s *Store) Gauges(ctx context.Context) (*Gauges, error) {
	q, err := s.queue(ctx, "")
	if err != nil {
		return nil, err
	}
	g := &Gauges{Queue: *q, ValidationByRule: map[string]int{}}
	var last sql.NullInt64
	s.DB.QueryRowContext(ctx, `SELECT MIN(last_event_id) FROM tm_consumers`).Scan(&last)
	var lagAge sql.NullInt64
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*), TIMESTAMPDIFF(MICROSECOND, MIN(created_at), NOW(6)) FROM tm_outbox WHERE id > ?`, last.Int64).Scan(&g.OutboxLagEvents, &lagAge); err != nil {
		return nil, err
	}
	g.OutboxLagSeconds = float64(lagAge.Int64) / 1e6
	rows, err := s.DB.QueryContext(ctx, `SELECT jt.rule, COUNT(*) FROM translation_revisions tr,
		JSON_TABLE(tr.validation, '$[*]' COLUMNS (rule VARCHAR(64) PATH '$.rule', severity VARCHAR(16) PATH '$.severity')) jt
		WHERE tr.status IN ('approved','candidate') AND jt.severity = 'error' GROUP BY jt.rule`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var rule string
		var n int
		rows.Scan(&rule, &n)
		g.ValidationByRule[rule] = n
	}
	return g, rows.Err()
}

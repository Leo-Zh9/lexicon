package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// OutboxEvent carries the current state of a translation revision at read
// time, not at event time. Replaying an old event therefore never brings
// back an approval that was revoked later.
type OutboxEvent struct {
	EventID          int64     `json:"event_id"`
	Event            string    `json:"event"`
	CreatedAt        time.Time `json:"created_at"`
	TranslationID    int64     `json:"translation_revision_id"`
	Indexable        bool      `json:"indexable"`
	ProjectID        int64     `json:"project_id"`
	Locale           string    `json:"locale"`
	IdentityID       int64     `json:"identity_id"`
	SourceRevisionID int64     `json:"source_revision_id"`
	ReleaseSeq       int       `json:"release_seq"`
	Context          string    `json:"context"`
	Comment          string    `json:"comment"`
	Source           string    `json:"source"`
	Forms            []string  `json:"forms"`
	Numerus          bool      `json:"numerus"`
}

const tmEntrySelect = `SELECT tr.id, tr.status = 'approved' AND tr.tm_eligible = 1, si.project_id, tr.locale, tr.identity_id, tr.source_revision_id,
	(SELECT r.seq FROM releases r WHERE r.id = sr.created_release_id), si.context,
	COALESCE((SELECT JSON_UNQUOTE(JSON_EXTRACT(rs.meta, '$.extra_comment')) FROM release_strings rs WHERE rs.source_revision_id = sr.id ORDER BY rs.release_id DESC LIMIT 1), ''),
	sr.source_text, tr.forms, sr.numerus
	FROM translation_revisions tr JOIN source_revisions sr ON sr.id = tr.source_revision_id JOIN string_identities si ON si.id = tr.identity_id`

func scanTMEntry(row interface{ Scan(...any) error }, e *OutboxEvent) error {
	var forms []byte
	var comment sql.NullString
	if err := row.Scan(&e.TranslationID, &e.Indexable, &e.ProjectID, &e.Locale, &e.IdentityID, &e.SourceRevisionID, &e.ReleaseSeq, &e.Context, &comment, &e.Source, &forms, &e.Numerus); err != nil {
		return err
	}
	e.Comment = comment.String
	if e.Comment == "null" {
		e.Comment = ""
	}
	return json.Unmarshal(forms, &e.Forms)
}

func (s *Store) Outbox(ctx context.Context, after int64, limit int) ([]OutboxEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, event, created_at, translation_revision_id FROM tm_outbox WHERE id > ? ORDER BY id LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	var evs []OutboxEvent
	for rows.Next() {
		var e OutboxEvent
		if err := rows.Scan(&e.EventID, &e.Event, &e.CreatedAt, &e.TranslationID); err != nil {
			rows.Close()
			return nil, err
		}
		evs = append(evs, e)
	}
	rows.Close()
	for i := range evs {
		e := &evs[i]
		id, ev, at := e.EventID, e.Event, e.CreatedAt
		if err := scanTMEntry(s.DB.QueryRowContext(ctx, tmEntrySelect+` WHERE tr.id = ?`, e.TranslationID), e); err != nil {
			return nil, err
		}
		e.EventID, e.Event, e.CreatedAt = id, ev, at
	}
	return evs, nil
}

func (s *Store) AckOutbox(ctx context.Context, consumer string, last int64) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO tm_consumers (consumer, last_event_id) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE last_event_id = GREATEST(last_event_id, VALUES(last_event_id))`, consumer, last)
	return err
}

// ApprovedIndexable pages through every translation that belongs in the
// index, for reconciliation.
func (s *Store) ApprovedIndexable(ctx context.Context, after int64, limit int) ([]OutboxEvent, error) {
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	rows, err := s.DB.QueryContext(ctx, tmEntrySelect+` WHERE tr.status = 'approved' AND tr.tm_eligible = 1 AND tr.id > ? ORDER BY tr.id LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxEvent
	for rows.Next() {
		var e OutboxEvent
		if err := scanTMEntry(rows, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// StillApproved filters translation ids down to those that are approved and
// index-eligible now. Workers call it before putting retrieved examples into
// a prompt, since the index can lag behind MySQL.
func (s *Store) StillApproved(ctx context.Context, ids []int64) ([]int64, error) {
	out := []int64{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM translation_revisions WHERE status = 'approved' AND tm_eligible = 1 AND id IN (`+inList(len(ids))+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		out = append(out, id)
	}
	return out, rows.Err()
}

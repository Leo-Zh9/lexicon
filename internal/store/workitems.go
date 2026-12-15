package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// ensureWorkItems creates the review rows of one release, resource and
// locale, then derives their state.
func (s *Store) ensureWorkItems(ctx context.Context, tx *sql.Tx, releaseID, resID int64, locale string, w writes) error {
	res, err := tx.ExecContext(ctx, `INSERT IGNORE INTO work_items (release_id, locale, identity_id, source_revision_id, prev_revision_id, status, change_kind, ordinal, context, unit_id, source_text)
		SELECT rs.release_id, ?, rs.identity_id, rs.source_revision_id, rs.previous_revision_id, 'missing', rs.change_kind, rs.ordinal, si.context, si.unit_id, sr.source_text
		FROM release_strings rs JOIN string_identities si ON si.id = rs.identity_id JOIN source_revisions sr ON sr.id = rs.source_revision_id
		WHERE rs.release_id = ? AND rs.resource_id = ?`, locale, releaseID, resID)
	if err != nil {
		return err
	}
	w.add("work_items", res)
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	return s.recompute(ctx, tx, `wi.release_id = ? AND wi.locale = ?`, []any{releaseID, locale}, w)
}

// recomputeRevisions refreshes every release's rows for these source
// revisions in one locale, after their translations changed.
func (s *Store) recomputeRevisions(ctx context.Context, tx *sql.Tx, locale string, revs []int64, w writes) error {
	return batches(len(revs), 1000, func(lo, hi int) error {
		args := []any{locale}
		for _, r := range revs[lo:hi] {
			args = append(args, r)
		}
		return s.recompute(ctx, tx, `wi.locale = ? AND wi.source_revision_id IN (`+inList(hi-lo)+`)`, args, w)
	})
}

type wiRow struct {
	release, identity, rev int64
	prev                   sql.NullInt64
	locale                 string
	trID                   sql.NullInt64
	status                 string
	validation             string
	target                 sql.NullString
}

type trBest struct {
	id         int64
	status     string
	validation string
	forms      []byte
}

// recompute derives each selected row's status from translation_revisions:
// approved > latest candidate > rejected; with none, stale when the previous
// revision had an approved translation, else missing. Rows whose state did
// not change keep their version.
func (s *Store) recompute(ctx context.Context, tx *sql.Tx, where string, args []any, w writes) error {
	// Locking the rows first, in key order, makes a concurrent decision on
	// the same revision wait, so its state is read after it commits instead
	// of being overwritten with what was there before.
	rows, err := tx.QueryContext(ctx, `SELECT wi.release_id, wi.identity_id, wi.source_revision_id, wi.prev_revision_id, wi.locale FROM work_items wi WHERE `+where+
		` ORDER BY wi.release_id, wi.locale, wi.identity_id FOR UPDATE`, args...)
	if err != nil {
		return err
	}
	var items []wiRow
	revSet := map[int64]bool{}
	locale := ""
	for rows.Next() {
		var r wiRow
		if err := rows.Scan(&r.release, &r.identity, &r.rev, &r.prev, &r.locale); err != nil {
			rows.Close()
			return err
		}
		locale = r.locale
		items = append(items, r)
		revSet[r.rev] = true
		if r.prev.Valid {
			revSet[r.prev.Int64] = true
		}
	}
	rows.Close()
	if len(items) == 0 {
		return nil
	}
	for _, r := range items {
		if r.locale != locale {
			return fmt.Errorf("recompute spans locales")
		}
	}
	revs := make([]any, 0, len(revSet))
	for r := range revSet {
		revs = append(revs, r)
	}
	best := map[int64]trBest{}
	approvedRev := map[int64]bool{}
	err = batches(len(revs), 1000, func(lo, hi int) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, source_revision_id, status, validation_status, forms FROM translation_revisions
			WHERE locale = ? AND status <> 'superseded' AND source_revision_id IN (`+inList(hi-lo)+`) ORDER BY id`, append([]any{locale}, revs[lo:hi]...)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b trBest
			var rev int64
			if err := rows.Scan(&b.id, &rev, &b.status, &b.validation, &b.forms); err != nil {
				return err
			}
			if b.status == "approved" {
				approvedRev[rev] = true
			}
			cur, ok := best[rev]
			if !ok || rankStatus(b.status) >= rankStatus(cur.status) {
				best[rev] = b
			}
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	for i := range items {
		r := &items[i]
		r.validation = "none"
		if b, ok := best[r.rev]; ok {
			r.trID = sql.NullInt64{Int64: b.id, Valid: true}
			r.status = b.status
			r.validation = b.validation
			r.target = sql.NullString{String: displayForms(b.forms), Valid: true}
		} else if r.prev.Valid && approvedRev[r.prev.Int64] {
			r.status = "stale"
		} else {
			r.status = "missing"
		}
	}
	return s.applyWorkItems(ctx, tx, items, w)
}

func rankStatus(s string) int {
	switch s {
	case "approved":
		return 3
	case "candidate":
		return 2
	case "rejected":
		return 1
	}
	return 0
}

// displayForms is the review table's text for a translation: forms joined
// with a separator for plurals.
func displayForms(raw []byte) string {
	var forms []string
	json.Unmarshal(raw, &forms)
	return strings.Join(forms, " ‖ ")
}

// applyWorkItems writes derived state through a temporary table, so a
// release-sized update is two statements instead of one per row.
func (s *Store) applyWorkItems(ctx context.Context, tx *sql.Tx, items []wiRow, w writes) error {
	if _, err := tx.ExecContext(ctx, `CREATE TEMPORARY TABLE IF NOT EXISTS tmp_wi (
		release_id BIGINT UNSIGNED, locale VARCHAR(32), identity_id BIGINT UNSIGNED, translation_revision_id BIGINT UNSIGNED NULL,
		status VARCHAR(16), validation_status VARCHAR(16), target_text TEXT NULL, PRIMARY KEY (release_id, locale, identity_id))`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tmp_wi`); err != nil {
		return err
	}
	err := batches(len(items), 500, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*7)
		for _, r := range items[lo:hi] {
			args = append(args, r.release, r.locale, r.identity, r.trID, r.status, r.validation, r.target)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO tmp_wi VALUES `+placeholders(hi-lo, 7), args...)
		return err
	})
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE work_items wi JOIN tmp_wi t ON t.release_id = wi.release_id AND t.locale = wi.locale AND t.identity_id = wi.identity_id
		SET wi.version = wi.version + IF(wi.status = t.status AND wi.translation_revision_id <=> t.translation_revision_id AND wi.validation_status = t.validation_status AND wi.target_text <=> t.target_text, 0, 1),
		    wi.status = t.status, wi.translation_revision_id = t.translation_revision_id, wi.validation_status = t.validation_status, wi.target_text = t.target_text`)
	if err != nil {
		return err
	}
	w.add("work_items", res)
	_, err = tx.ExecContext(ctx, `DELETE FROM tmp_wi`)
	return err
}

// approve makes a translation revision the approved one for its source
// revision and locale. A previous approval is superseded, both changes go to
// the outbox, and any queued job for that pair is cancelled.
func (s *Store) approve(ctx context.Context, tx *sql.Tx, trID, rev int64, locale string, releaseID int64, reviewer string, w writes) error {
	var old sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT id FROM translation_revisions WHERE approved_key = ? FOR UPDATE`, fmt.Sprintf("%d:%s", rev, locale)).Scan(&old)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if old.Valid && old.Int64 == trID {
		return nil
	}
	if old.Valid {
		res, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'superseded', decided_at = NOW(6) WHERE id = ?`, old.Int64)
		if err != nil {
			return err
		}
		w.add("translation_revisions", res)
		res, err = tx.ExecContext(ctx, `INSERT INTO tm_outbox (translation_revision_id, event) VALUES (?, 'superseded')`, old.Int64)
		if err != nil {
			return err
		}
		w.add("tm_outbox", res)
	}
	res, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'approved', decided_at = NOW(6) WHERE id = ?`, trID)
	if err != nil {
		return err
	}
	w.add("translation_revisions", res)
	decision := "approve"
	if strings.HasPrefix(reviewer, "import:") {
		decision = "import"
	}
	var rel any
	if releaseID != 0 {
		rel = releaseID
	}
	res, err = tx.ExecContext(ctx, `INSERT INTO review_decisions (translation_revision_id, release_id, decision, reviewer) VALUES (?, ?, ?, ?)`, trID, rel, decision, reviewer)
	if err != nil {
		return err
	}
	w.add("review_decisions", res)
	res, err = tx.ExecContext(ctx, `INSERT INTO tm_outbox (translation_revision_id, event) VALUES (?, 'approved')`, trID)
	if err != nil {
		return err
	}
	w.add("tm_outbox", res)
	res, err = tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'cancelled', finished_at = NOW(6), lease_token = NULL
		WHERE source_revision_id = ? AND locale = ? AND status IN ('pending','leased')`, rev, locale)
	if err != nil {
		return err
	}
	w.add("translation_jobs", res)
	return nil
}

type approval struct{ id, rev int64 }

// approveBulk is approve for many translations of one locale at once, as an
// import needs: the same effects in a handful of statements per batch.
func (s *Store) approveBulk(ctx context.Context, tx *sql.Tx, items []approval, locale string, releaseID int64, reviewer string, w writes) error {
	decision := "approve"
	if strings.HasPrefix(reviewer, "import:") {
		decision = "import"
	}
	return batches(len(items), 500, func(lo, hi int) error {
		batch := items[lo:hi]
		keys := make([]any, len(batch))
		for i, a := range batch {
			keys[i] = fmt.Sprintf("%d:%s", a.rev, locale)
		}
		current := map[int64]int64{}
		rows, err := tx.QueryContext(ctx, `SELECT id, source_revision_id FROM translation_revisions WHERE approved_key IN (`+inList(len(keys))+`) FOR UPDATE`, keys...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, rev int64
			rows.Scan(&id, &rev)
			current[rev] = id
		}
		rows.Close()
		var supersede, approve, revs []any
		for _, a := range batch {
			if old, ok := current[a.rev]; ok {
				if old == a.id {
					continue
				}
				supersede = append(supersede, old)
			}
			approve = append(approve, a.id)
			revs = append(revs, a.rev)
		}
		if len(supersede) > 0 {
			res, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'superseded', decided_at = NOW(6) WHERE id IN (`+inList(len(supersede))+`)`, supersede...)
			if err != nil {
				return err
			}
			w.add("translation_revisions", res)
			res, err = tx.ExecContext(ctx, `INSERT INTO tm_outbox (translation_revision_id, event) SELECT id, 'superseded' FROM translation_revisions WHERE id IN (`+inList(len(supersede))+`) ORDER BY id`, supersede...)
			if err != nil {
				return err
			}
			w.add("tm_outbox", res)
		}
		if len(approve) == 0 {
			return nil
		}
		res, err := tx.ExecContext(ctx, `UPDATE translation_revisions SET status = 'approved', decided_at = NOW(6) WHERE id IN (`+inList(len(approve))+`)`, approve...)
		if err != nil {
			return err
		}
		w.add("translation_revisions", res)
		var rel any
		if releaseID != 0 {
			rel = releaseID
		}
		res, err = tx.ExecContext(ctx, `INSERT INTO review_decisions (translation_revision_id, release_id, decision, reviewer) SELECT id, ?, ?, ? FROM translation_revisions WHERE id IN (`+inList(len(approve))+`) ORDER BY id`,
			append([]any{rel, decision, reviewer}, approve...)...)
		if err != nil {
			return err
		}
		w.add("review_decisions", res)
		res, err = tx.ExecContext(ctx, `INSERT INTO tm_outbox (translation_revision_id, event) SELECT id, 'approved' FROM translation_revisions WHERE id IN (`+inList(len(approve))+`) ORDER BY id`, approve...)
		if err != nil {
			return err
		}
		w.add("tm_outbox", res)
		res, err = tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'cancelled', finished_at = NOW(6), lease_token = NULL
			WHERE locale = ? AND status IN ('pending','leased') AND source_revision_id IN (`+inList(len(revs))+`)`, append([]any{locale}, revs...)...)
		if err != nil {
			return err
		}
		w.add("translation_jobs", res)
		return nil
	})
}

// Schedule queues translation jobs for a release's strings that need work.
func (s *Store) Schedule(ctx context.Context, p *Project, r *Release, strategy string) (*ScheduleReport, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	w := writes{}
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT resource_id FROM release_strings WHERE release_id = ?`, r.ID)
	if err != nil {
		return nil, err
	}
	var resIDs []int64
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		resIDs = append(resIDs, id)
	}
	rows.Close()
	total := &ScheduleReport{Strategy: strategy}
	for _, id := range resIDs {
		sr, err := s.schedule(ctx, tx, p, r, id, strategy, w)
		if err != nil {
			return nil, err
		}
		total.Pairs += sr.Pairs
		total.ExactReuse += sr.ExactReuse
		total.CandidateExists += sr.CandidateExists
		total.JobsScheduled += sr.JobsScheduled
		total.JobsSuperseded += sr.JobsSuperseded
	}
	return total, tx.Commit()
}

// schedule is the exact-reuse step. A pair (string, locale) needs a
// translation request only when no approved translation and no candidate
// exist for its current source revision. The full strategy skips the check.
func (s *Store) schedule(ctx context.Context, tx *sql.Tx, p *Project, r *Release, resID int64, strategy string, w writes) (*ScheduleReport, error) {
	sr := &ScheduleReport{Strategy: strategy}
	rows, err := tx.QueryContext(ctx, `SELECT wi.identity_id, wi.source_revision_id, wi.locale, wi.status FROM work_items wi
		JOIN release_strings rs ON rs.release_id = wi.release_id AND rs.identity_id = wi.identity_id
		WHERE wi.release_id = ? AND rs.resource_id = ? ORDER BY wi.locale, wi.ordinal`, r.ID, resID)
	if err != nil {
		return nil, err
	}
	type pair struct {
		identity, rev int64
		locale        string
	}
	var need []pair
	for rows.Next() {
		var pr pair
		var status string
		if err := rows.Scan(&pr.identity, &pr.rev, &pr.locale, &status); err != nil {
			rows.Close()
			return nil, err
		}
		sr.Pairs++
		if strategy != StrategyFull {
			switch status {
			case "approved":
				sr.ExactReuse++
				continue
			case "candidate":
				sr.CandidateExists++
				continue
			}
		}
		need = append(need, pr)
	}
	rows.Close()
	upsert := `INSERT IGNORE INTO translation_jobs (project_id, release_id, identity_id, source_revision_id, locale) VALUES `
	if strategy == StrategyFull {
		upsert = `INSERT INTO translation_jobs (project_id, release_id, identity_id, source_revision_id, locale) VALUES `
	}
	err = batches(len(need), 500, func(lo, hi int) error {
		args := make([]any, 0, (hi-lo)*5)
		for _, pr := range need[lo:hi] {
			args = append(args, p.ID, r.ID, pr.identity, pr.rev, pr.locale)
		}
		q := upsert + placeholders(hi-lo, 5)
		if strategy == StrategyFull {
			q += ` ON DUPLICATE KEY UPDATE status = 'pending', attempts = 0, available_at = NOW(6), release_id = VALUES(release_id), lease_token = NULL, finished_at = NULL`
		}
		res, err := tx.ExecContext(ctx, q, args...)
		if err != nil {
			return err
		}
		w.add("translation_jobs", res)
		n, _ := res.RowsAffected()
		if strategy == StrategyFull {
			// MySQL counts an upsert that updated a row as 2.
			sr.JobsScheduled += hi - lo
			return nil
		}
		sr.JobsScheduled += int(n)
		// A pair that still needs work but whose job already ended (failed,
		// cancelled, superseded, or done with a candidate a reviewer
		// rejected) is queued again.
		keys := make([]any, 0, (hi-lo)*2)
		for _, pr := range need[lo:hi] {
			keys = append(keys, pr.rev, pr.locale)
		}
		res, err = tx.ExecContext(ctx, `UPDATE translation_jobs SET status = 'pending', attempts = 0, available_at = NOW(6), release_id = ?,
			lease_token = NULL, finished_at = NULL, error_kind = NULL, last_error = NULL, result_revision_id = NULL
			WHERE status IN ('failed','cancelled','superseded','done') AND (source_revision_id, locale) IN (`+placeholders(hi-lo, 2)+`)`, append([]any{r.ID}, keys...)...)
		if err != nil {
			return err
		}
		w.add("translation_jobs", res)
		n, _ = res.RowsAffected()
		sr.JobsScheduled += int(n)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Jobs for revisions this release replaced are no longer wanted, when
	// this is the project's latest release.
	var latest int
	if err := tx.QueryRowContext(ctx, `SELECT MAX(seq) FROM releases WHERE project_id = ?`, p.ID).Scan(&latest); err != nil {
		return nil, err
	}
	if latest == r.Seq {
		res, err := tx.ExecContext(ctx, `UPDATE translation_jobs j JOIN release_strings rs ON rs.identity_id = j.identity_id AND rs.release_id = ?
			SET j.status = 'superseded', j.finished_at = NOW(6), j.lease_token = NULL
			WHERE j.source_revision_id <> rs.source_revision_id AND j.status IN ('pending','leased')`, r.ID)
		if err != nil {
			return nil, err
		}
		w.add("translation_jobs", res)
		n, _ := res.RowsAffected()
		sr.JobsSuperseded = int(n)
		res, err = tx.ExecContext(ctx, `UPDATE translation_jobs j JOIN string_identities si ON si.id = j.identity_id AND si.resource_id = ?
			LEFT JOIN release_strings rs ON rs.release_id = ? AND rs.identity_id = j.identity_id
			SET j.status = 'superseded', j.finished_at = NOW(6), j.lease_token = NULL
			WHERE rs.identity_id IS NULL AND j.status IN ('pending','leased')`, resID, r.ID)
		if err != nil {
			return nil, err
		}
		w.add("translation_jobs", res)
		n, _ = res.RowsAffected()
		sr.JobsSuperseded += int(n)
	}
	return sr, nil
}

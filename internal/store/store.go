// Package store holds the registry's business logic over MySQL: projects,
// releases, imports, review, jobs and exports. MySQL is the only source of
// truth; the retrieval index is fed from tm_outbox.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type Store struct {
	DB  *sql.DB
	Log *slog.Logger
}

func New(db *sql.DB, log *slog.Logger) *Store { return &Store{DB: db, Log: log} }

// Error kinds the API maps to status codes.
var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid request")
)

// Errorf wraps a kind with detail.
func errorf(kind error, format string, args ...any) error {
	return fmt.Errorf("%w: %s", kind, fmt.Sprintf(format, args...))
}

type Project struct {
	ID               int64    `json:"id"`
	Slug             string   `json:"slug"`
	Name             string   `json:"name"`
	SourceLocale     string   `json:"source_locale"`
	PlaceholderStyle string   `json:"placeholder_style,omitempty"`
	MaxLengthRatio   float64  `json:"max_length_ratio"`
	Locales          []string `json:"locales"`
}

type Release struct {
	ID        int64  `json:"id"`
	ProjectID int64  `json:"project_id"`
	Name      string `json:"name"`
	Seq       int    `json:"seq"`
	Holdout   bool   `json:"holdout"`
}

func (s *Store) CreateProject(ctx context.Context, p Project) (*Project, error) {
	if p.Slug == "" || p.Name == "" {
		return nil, errorf(ErrInvalid, "slug and name are required")
	}
	if p.SourceLocale == "" {
		p.SourceLocale = "en"
	}
	var style any
	if p.PlaceholderStyle != "" {
		style = p.PlaceholderStyle
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO projects (slug, name, source_locale, placeholder_style, max_length_ratio) VALUES (?, ?, ?, ?, ?)`,
		p.Slug, p.Name, p.SourceLocale, style, p.MaxLengthRatio)
	if isDuplicate(err) {
		return nil, errorf(ErrConflict, "project %q exists", p.Slug)
	}
	if err != nil {
		return nil, err
	}
	return s.Project(ctx, p.Slug)
}

func (s *Store) Project(ctx context.Context, slug string) (*Project, error) {
	var p Project
	var style sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT id, slug, name, source_locale, placeholder_style, max_length_ratio FROM projects WHERE slug = ?`, slug).
		Scan(&p.ID, &p.Slug, &p.Name, &p.SourceLocale, &style, &p.MaxLengthRatio)
	if err == sql.ErrNoRows {
		return nil, errorf(ErrNotFound, "project %q", slug)
	}
	if err != nil {
		return nil, err
	}
	p.PlaceholderStyle = style.String
	p.Locales, err = s.locales(ctx, s.DB, p.ID)
	return &p, err
}

func (s *Store) Projects(ctx context.Context) ([]Project, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT slug FROM projects ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var slugs []string
	for rows.Next() {
		var sl string
		if err := rows.Scan(&sl); err != nil {
			rows.Close()
			return nil, err
		}
		slugs = append(slugs, sl)
	}
	rows.Close()
	out := []Project{}
	for _, sl := range slugs {
		p, err := s.Project(ctx, sl)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, nil
}

type queryer interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
}

func (s *Store) locales(ctx context.Context, q queryer, projectID int64) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT locale FROM project_locales WHERE project_id = ? ORDER BY locale`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) CreateRelease(ctx context.Context, projectID int64, name string, holdout bool) (*Release, error) {
	if name == "" {
		return nil, errorf(ErrInvalid, "release name is required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var seq int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) + 1 FROM releases WHERE project_id = ? FOR UPDATE`, projectID).Scan(&seq); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO releases (project_id, name, seq, holdout) VALUES (?, ?, ?, ?)`, projectID, name, seq, holdout)
	if isDuplicate(err) {
		return nil, errorf(ErrConflict, "release %q exists", name)
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Release(ctx, projectID, name)
}

func (s *Store) Release(ctx context.Context, projectID int64, name string) (*Release, error) {
	var r Release
	err := s.DB.QueryRowContext(ctx, `SELECT id, project_id, name, seq, holdout FROM releases WHERE project_id = ? AND name = ?`, projectID, name).
		Scan(&r.ID, &r.ProjectID, &r.Name, &r.Seq, &r.Holdout)
	if err == sql.ErrNoRows {
		return nil, errorf(ErrNotFound, "release %q", name)
	}
	return &r, err
}

func (s *Store) ReleaseByID(ctx context.Context, id int64) (*Release, error) {
	var r Release
	err := s.DB.QueryRowContext(ctx, `SELECT id, project_id, name, seq, holdout FROM releases WHERE id = ?`, id).
		Scan(&r.ID, &r.ProjectID, &r.Name, &r.Seq, &r.Holdout)
	if err == sql.ErrNoRows {
		return nil, errorf(ErrNotFound, "release %d", id)
	}
	return &r, err
}

func (s *Store) Releases(ctx context.Context, projectID int64) ([]Release, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, project_id, name, seq, holdout FROM releases WHERE project_id = ? ORDER BY seq`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Release{}
	for rows.Next() {
		var r Release
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Name, &r.Seq, &r.Holdout); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func isDuplicate(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Error 1062")
}

func sha(b []byte) [32]byte { return sha256.Sum256(b) }

func shaHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func formsHash(forms []string) []byte {
	b, _ := json.Marshal(forms)
	h := sha256.Sum256(b)
	return h[:]
}

func token() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// mustJSON returns a string: MySQL refuses JSON from binary parameters.
func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// placeholders builds "(?, ?, ?)" groups for multi-row statements.
func placeholders(rows, cols int) string {
	g := "(" + strings.TrimSuffix(strings.Repeat("?, ", cols), ", ") + ")"
	return strings.TrimSuffix(strings.Repeat(g+", ", rows), ", ")
}

func inList(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

// batches calls fn for consecutive slices of at most size items.
func batches(n, size int, fn func(lo, hi int) error) error {
	for lo := 0; lo < n; lo += size {
		hi := lo + size
		if hi > n {
			hi = n
		}
		if err := fn(lo, hi); err != nil {
			return err
		}
	}
	return nil
}

// writes counts rows a transaction changed, by table, for import reports
// and the incremental-processing benchmark.
type writes map[string]int64

func (w writes) add(table string, res sql.Result) {
	if res == nil {
		return
	}
	n, _ := res.RowsAffected()
	w[table] += n
}

func (w writes) total() int64 {
	var t int64
	for _, v := range w {
		t += v
	}
	return t
}

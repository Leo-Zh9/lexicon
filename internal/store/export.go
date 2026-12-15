package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
	"github.com/Leo-Zh9/lexicon/internal/validate"
)

const exportGenerator = "lexicon-export/1"

type ExportIssue struct {
	IdentityID       int64  `json:"identity_id"`
	SourceRevisionID int64  `json:"source_revision_id"`
	TranslationID    int64  `json:"translation_revision_id,omitempty"`
	Context          string `json:"context"`
	UnitID           string `json:"unit_id,omitempty"`
	Source           string `json:"source"`
	Rule             string `json:"rule"`
	Severity         string `json:"severity"`
	Message          string `json:"message"`
}

type ExportReport struct {
	Project    string         `json:"project"`
	Release    string         `json:"release"`
	Resource   string         `json:"resource"`
	Locale     string         `json:"locale"`
	Format     string         `json:"format"`
	Mode       string         `json:"mode"`
	Ready      bool           `json:"ready"`
	Units      int            `json:"units"`
	Approved   int            `json:"approved"`
	Missing    int            `json:"missing"`
	Stale      int            `json:"stale"`
	Unapproved int            `json:"unapproved"`
	Errors     int            `json:"errors"`
	Warnings   int            `json:"warnings"`
	ByRule     map[string]int `json:"by_rule"`
	Issues     []ExportIssue  `json:"issues"`
	Artifact   *Artifact      `json:"artifact,omitempty"`
}

type Artifact struct {
	ID       int64           `json:"id"`
	SHA256   string          `json:"sha256"`
	Size     int             `json:"size"`
	Filename string          `json:"filename"`
	Manifest json.RawMessage `json:"manifest"`
}

const maxListedIssues = 1000

type exportString struct {
	identity, rev int64
	prev          sql.NullInt64
	source        string
	numerus       bool
	meta          unitMeta
	context       string
	unitID        string
}

type exportTr struct {
	id     int64
	forms  []string
	status string
	meta   translationMeta
}

// Export builds a localization file for one release, resource and locale
// from approved translations of the release's current source revisions.
// In release mode it refuses to build the file while any string is missing,
// stale, unapproved or fails validation, and returns the report instead.
// Draft mode always builds, marking unapproved strings unfinished. With
// dryRun only the report is produced.
func (s *Store) Export(ctx context.Context, p *Project, r *Release, resource, locale, mode string, dryRun bool) (*ExportReport, []byte, error) {
	if mode == "" {
		mode = "release"
	}
	if mode != "release" && mode != "draft" {
		return nil, nil, errorf(ErrInvalid, "mode must be release or draft")
	}
	rep := &ExportReport{Project: p.Slug, Release: r.Name, Resource: resource, Locale: locale, Mode: mode, ByRule: map[string]int{}, Issues: []ExportIssue{}}
	var resID int64
	if err := s.DB.QueryRowContext(ctx, `SELECT id, format FROM resources WHERE project_id = ? AND name = ?`, p.ID, resource).Scan(&resID, &rep.Format); err == sql.ErrNoRows {
		return nil, nil, errorf(ErrNotFound, "resource %q", resource)
	} else if err != nil {
		return nil, nil, err
	}
	format := l10n.Format(rep.Format)
	var srcSkel, srcSHA []byte
	if err := s.DB.QueryRowContext(ctx, `SELECT skeleton, sha256 FROM release_files WHERE release_id = ? AND resource_id = ? AND role = 'source'`, r.ID, resID).Scan(&srcSkel, &srcSHA); err == sql.ErrNoRows {
		return nil, nil, errorf(ErrNotFound, "release %s has no source file for %s", r.Name, resource)
	} else if err != nil {
		return nil, nil, err
	}
	var doc l10n.Document
	json.Unmarshal(srcSkel, &doc)
	var trSkel []byte
	err := s.DB.QueryRowContext(ctx, `SELECT skeleton FROM release_files WHERE release_id = ? AND resource_id = ? AND locale = ? AND role = 'translation'`, r.ID, resID, locale).Scan(&trSkel)
	switch {
	case err == nil:
		var td l10n.Document
		json.Unmarshal(trSkel, &td)
		if format == l10n.FormatTS {
			doc.Prolog, doc.Trailer, doc.Style = td.Prolog, td.Trailer, td.Style
		}
		doc.Language = td.Language
	case err == sql.ErrNoRows:
		if format == l10n.FormatTS {
			doc.Prolog, doc.Trailer = "", ""
		}
		doc.Language = locale
	default:
		return nil, nil, err
	}
	if doc.Language == "" {
		doc.Language = locale
	}

	strs, err := s.exportStrings(ctx, r.ID, resID)
	if err != nil {
		return nil, nil, err
	}
	approved, candidates, prevApproved, err := s.exportTranslations(ctx, strs, locale)
	if err != nil {
		return nil, nil, err
	}
	gl, err := s.glossary(ctx, s.DB, p.ID, locale)
	if err != nil {
		return nil, nil, err
	}
	rule, _ := l10n.PluralRuleFor(locale)
	addIssue := func(st *exportString, trID int64, rl, sev, msg string) {
		rep.ByRule[rl]++
		if sev == string(validate.Error) {
			rep.Errors++
		} else {
			rep.Warnings++
		}
		if len(rep.Issues) < maxListedIssues {
			rep.Issues = append(rep.Issues, ExportIssue{IdentityID: st.identity, SourceRevisionID: st.rev, TranslationID: trID, Context: st.context, UnitID: st.unitID,
				Source: truncate(st.source, 200), Rule: rl, Severity: sev, Message: msg})
		}
	}
	var trIDs []string
	doc.Units = make([]l10n.Unit, 0, len(strs))
	for i := range strs {
		st := &strs[i]
		m := st.meta
		u := l10n.Unit{File: m.File, Context: st.context, ID: m.ID, Source: st.source, OldSource: m.OldSource, Comment: m.Comment, OldComment: m.OldComment,
			ExtraComment: m.ExtraComment, TranslatorComment: m.TranslatorComment, Notes: m.Notes, Locations: m.Locations, Numerus: st.numerus, Attrs: m.Attrs, Extras: m.Extras}
		if format == l10n.FormatXLIFF {
			u.Context = m.File
		}
		rep.Units++
		if a, ok := approved[st.rev]; ok {
			rep.Approved++
			trIDs = append(trIDs, fmt.Sprintf("%d:%d", st.rev, a.id))
			issues := validate.Check(s.validationInput(p, format, locale, st.source, st.numerus, a.forms, gl))
			for _, is := range issues {
				addIssue(st, a.id, is.Rule, string(is.Severity), is.Message)
			}
			u.HasTranslation, u.Forms = true, a.forms
			u.State, u.TargetAttrs = a.meta.State, a.meta.TargetAttrs
			if format == l10n.FormatTS {
				u.State = ""
				u.TranslatorComment = a.meta.TranslatorComment
			}
			doc.Units = append(doc.Units, u)
			continue
		}
		c, hasCandidate := candidates[st.rev]
		switch {
		case hasCandidate:
			rep.Unapproved++
			addIssue(st, c.id, validate.RuleUnapproved, string(validate.Error), "translation awaits review")
		case st.prev.Valid && prevApproved[st.prev.Int64]:
			rep.Stale++
			addIssue(st, 0, validate.RuleStale, string(validate.Error), "source changed since the last approved translation")
		default:
			rep.Missing++
			addIssue(st, 0, validate.RuleMissing, string(validate.Error), "no translation")
		}
		if format == l10n.FormatTS {
			u.HasTranslation, u.State = true, "unfinished"
			switch {
			case hasCandidate:
				u.Forms = c.forms
			case st.numerus:
				u.Forms = make([]string, rule.N())
			default:
				u.Forms = []string{""}
			}
		} else if hasCandidate {
			u.HasTranslation, u.Forms, u.State = true, c.forms, "needs-review-translation"
		}
		doc.Units = append(doc.Units, u)
	}
	rep.Ready = rep.Errors == 0
	if dryRun || (mode == "release" && !rep.Ready) {
		return rep, nil, nil
	}
	out, err := l10n.Write(&doc)
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(trIDs)
	trHash := sha256.Sum256([]byte(strings.Join(trIDs, "\n")))
	manifest := map[string]any{
		"generator":                    exportGenerator,
		"project":                      p.Slug,
		"release":                      r.Name,
		"release_seq":                  r.Seq,
		"resource":                     resource,
		"locale":                       locale,
		"format":                       rep.Format,
		"mode":                         mode,
		"units":                        rep.Units,
		"approved":                     rep.Approved,
		"unapproved_or_missing":        rep.Units - rep.Approved,
		"source_file_sha256":           string(srcSHA),
		"approved_translations_sha256": hex.EncodeToString(trHash[:]),
		"validation_warnings":          rep.Warnings,
	}
	sum := sha256.Sum256(out)
	art := &Artifact{SHA256: hex.EncodeToString(sum[:]), Size: len(out), Filename: exportFilename(resource, locale, format), Manifest: json.RawMessage(mustJSON(manifest))}
	res, err := s.DB.ExecContext(ctx, `INSERT INTO export_artifacts (release_id, resource_id, locale, mode, sha256, size_bytes, content, manifest) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`, r.ID, resID, locale, mode, art.SHA256, len(out), out, string(art.Manifest))
	if err != nil {
		return nil, nil, err
	}
	art.ID, _ = res.LastInsertId()
	rep.Artifact = art
	return rep, out, nil
}

func exportFilename(resource, locale string, f l10n.Format) string {
	base := resource
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	return base + "_" + locale + "." + string(f)
}

func (s *Store) exportStrings(ctx context.Context, releaseID, resID int64) ([]exportString, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT rs.identity_id, rs.source_revision_id, rs.previous_revision_id, sr.source_text, sr.numerus, rs.meta, si.context, si.unit_id
		FROM release_strings rs JOIN source_revisions sr ON sr.id = rs.source_revision_id JOIN string_identities si ON si.id = rs.identity_id
		WHERE rs.release_id = ? AND rs.resource_id = ? ORDER BY rs.ordinal`, releaseID, resID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []exportString
	for rows.Next() {
		var st exportString
		var meta []byte
		if err := rows.Scan(&st.identity, &st.rev, &st.prev, &st.source, &st.numerus, &meta, &st.context, &st.unitID); err != nil {
			return nil, err
		}
		json.Unmarshal(meta, &st.meta)
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) exportTranslations(ctx context.Context, strs []exportString, locale string) (approved, candidates map[int64]exportTr, prevApproved map[int64]bool, err error) {
	approved, candidates, prevApproved = map[int64]exportTr{}, map[int64]exportTr{}, map[int64]bool{}
	var revs []any
	for _, st := range strs {
		revs = append(revs, st.rev)
		if st.prev.Valid {
			revs = append(revs, st.prev.Int64)
		}
	}
	err = batches(len(revs), 1000, func(lo, hi int) error {
		rows, err := s.DB.QueryContext(ctx, `SELECT id, source_revision_id, forms, status, meta FROM translation_revisions
			WHERE locale = ? AND status IN ('approved','candidate') AND source_revision_id IN (`+inList(hi-lo)+`) ORDER BY id`, append([]any{locale}, revs[lo:hi]...)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t exportTr
			var rev int64
			var forms, meta []byte
			if err := rows.Scan(&t.id, &rev, &forms, &t.status, &meta); err != nil {
				return err
			}
			json.Unmarshal(forms, &t.forms)
			if meta != nil {
				json.Unmarshal(meta, &t.meta)
			}
			if t.status == "approved" {
				approved[rev] = t
				prevApproved[rev] = true
			} else {
				candidates[rev] = t
			}
		}
		return rows.Err()
	})
	return
}

func (s *Store) Artifacts(ctx context.Context, releaseID int64) ([]map[string]any, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT a.id, res.name, a.locale, a.mode, a.sha256, a.size_bytes, a.created_at FROM export_artifacts a JOIN resources res ON res.id = a.resource_id
		WHERE a.release_id = ? ORDER BY a.id DESC LIMIT 200`, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var res, loc, mode, sum string
		var size int
		var at any
		if err := rows.Scan(&id, &res, &loc, &mode, &sum, &size, &at); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "resource": res, "locale": loc, "mode": mode, "sha256": sum, "size": size, "created_at": at})
	}
	return out, rows.Err()
}

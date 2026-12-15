"""Evaluation queries from the registry (MySQL) and buckets from the
retrieval index (PostgreSQL). Buckets follow docs/evaluation-protocol.md."""

import json

import psycopg
import pymysql


def trigram_dice(a: str, b: str) -> float:
    def g(s):
        s = f" {s.lower()} "
        out = {}
        for i in range(len(s) - 2):
            out[s[i:i + 3]] = out.get(s[i:i + 3], 0) + 1
        return out
    ga, gb = g(a), g(b)
    inter = sum(min(v, gb.get(k, 0)) for k, v in ga.items())
    tot = sum(ga.values()) + sum(gb.values())
    return 2 * inter / tot if tot else 0.0


def mysql():
    return pymysql.connect(host="127.0.0.1", user="lexicon", password="lexicon", database="lexicon", charset="utf8mb4")


def queries(project: str, eval_release: str, memory_max_seq: int, locale: str) -> list[dict]:
    """Strings of the evaluation release with an approved holdout reference in
    this locale, with whether their source revision already existed in a
    memory release."""
    db = mysql()
    with db.cursor() as c:
        c.execute("""
            SELECT rs.identity_id, rs.source_revision_id, sr.source_text, sr.numerus, si.context,
                   (SELECT r.seq FROM releases r WHERE r.id = sr.created_release_id) AS created_seq,
                   tr.forms, res.format
            FROM releases rel
            JOIN projects p ON p.id = rel.project_id AND p.slug = %s
            JOIN release_strings rs ON rs.release_id = rel.id
            JOIN source_revisions sr ON sr.id = rs.source_revision_id
            JOIN string_identities si ON si.id = rs.identity_id
            JOIN resources res ON res.id = rs.resource_id
            JOIN translation_revisions tr ON tr.source_revision_id = rs.source_revision_id AND tr.locale = %s AND tr.status = 'approved'
            WHERE rel.name = %s
            ORDER BY rs.ordinal""", (project, locale, eval_release))
        rows = c.fetchall()
    db.close()
    out = []
    for ident, rev, src, numerus, ctx, created_seq, forms, fmt in rows:
        forms = json.loads(forms)
        out.append({"identity_id": ident, "source_revision_id": rev, "source": src, "numerus": bool(numerus), "context": ctx,
                    "in_memory_release": created_seq <= memory_max_seq, "reference": forms, "format": fmt})
    return out


def memory(pg_dsn: str, project_id: int, locale: str, max_seq: int) -> list[dict]:
    with psycopg.connect(pg_dsn) as conn, conn.cursor() as c:
        c.execute("SELECT translation_revision_id, source_text, target_forms, context, source_revision_id FROM tm_entries WHERE project_id = %s AND locale = %s AND release_seq <= %s",
                  (project_id, locale, max_seq))
        return [{"id": r[0], "source": r[1], "forms": r[2], "context": r[3], "source_revision_id": r[4]} for r in c.fetchall()]


def bucket(q: dict, mem_sources: set[str], mem_list: list[str]) -> str:
    if q["in_memory_release"]:
        return "exact"
    if q["source"] in mem_sources:
        return "same_text"
    if any(trigram_dice(q["source"], m) >= 0.9 for m in mem_list):
        return "near_duplicate"
    return "novel"

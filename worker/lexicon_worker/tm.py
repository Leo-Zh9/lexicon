"""Translation memory in PostgreSQL/pgvector. A derived index: every row can
be rebuilt from MySQL, and nothing here decides whether a translation is
approved."""

import json

import numpy as np
import psycopg
from pgvector.psycopg import register_vector

METHODS = ("exact", "lexical", "vector", "hybrid")
RRF_K = 60


class TM:
    def __init__(self, dsn: str, embedder):
        self.conn = psycopg.connect(dsn)
        register_vector(self.conn)
        self.embedder = embedder

    def close(self):
        self.conn.close()

    def cursor(self, consumer: str) -> int:
        with self.conn.cursor() as c:
            c.execute("SELECT last_event_id FROM tm_sync WHERE consumer = %s", (consumer,))
            row = c.fetchone()
        self.conn.commit()
        return row[0] if row else 0

    def apply(self, events: list[dict], consumer: str | None = None) -> dict:
        """Applies outbox events (or reconciliation entries) in one
        transaction, together with the consumer cursor. Each event carries
        the translation's state at read time, so applying it twice, or out of
        date, converges on the current state."""
        stats = {"upserted": 0, "deleted": 0, "unchanged": 0}
        if not events:
            return stats
        ids = [e["translation_revision_id"] for e in events]
        with self.conn.cursor() as c:
            c.execute("SELECT translation_revision_id, source_text, target_forms, embedding_model FROM tm_entries WHERE translation_revision_id = ANY(%s)", (ids,))
            have = {r[0]: (r[1], r[2], r[3]) for r in c.fetchall()}
        latest = {}
        for e in events:
            latest[e["translation_revision_id"]] = e
        current = lambda e: have.get(e["translation_revision_id"]) == (e["source"], e["forms"], self.embedder.name)
        todo = [e for e in latest.values() if e["indexable"] and not current(e)]
        vecs = self.embedder.embed([e["source"] for e in todo]) if todo else np.zeros((0, 0))
        with self.conn.cursor() as c:
            for e in latest.values():
                tid = e["translation_revision_id"]
                if not e["indexable"]:
                    c.execute("DELETE FROM tm_entries WHERE translation_revision_id = %s", (tid,))
                    stats["deleted"] += c.rowcount
                elif current(e):
                    stats["unchanged"] += 1
            for e, v in zip(todo, vecs):
                c.execute(
                    """INSERT INTO tm_entries (translation_revision_id, project_id, locale, identity_id, source_revision_id, release_seq,
                         context, comment, source_text, target_forms, numerus, embedding, embedding_model, outbox_event_id, indexed_at)
                       VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, now())
                       ON CONFLICT (translation_revision_id) DO UPDATE SET source_text = EXCLUDED.source_text, target_forms = EXCLUDED.target_forms,
                         context = EXCLUDED.context, comment = EXCLUDED.comment, embedding = EXCLUDED.embedding,
                         embedding_model = EXCLUDED.embedding_model, outbox_event_id = EXCLUDED.outbox_event_id, indexed_at = now()""",
                    (e["translation_revision_id"], e["project_id"], e["locale"], e["identity_id"], e["source_revision_id"], e["release_seq"],
                     e["context"], e.get("comment") or "", e["source"], json.dumps(e["forms"], ensure_ascii=False), e["numerus"], v,
                     self.embedder.name, e.get("event_id", 0)))
                stats["upserted"] += 1
            if consumer is not None:
                last = max(e.get("event_id", 0) for e in events)
                c.execute("""INSERT INTO tm_sync (consumer, last_event_id, updated_at) VALUES (%s, %s, now())
                             ON CONFLICT (consumer) DO UPDATE SET last_event_id = GREATEST(tm_sync.last_event_id, EXCLUDED.last_event_id), updated_at = now()""",
                          (consumer, last))
        self.conn.commit()
        return stats

    def ids(self) -> set[int]:
        with self.conn.cursor() as c:
            c.execute("SELECT translation_revision_id FROM tm_entries")
            out = {r[0] for r in c.fetchall()}
        self.conn.commit()
        return out

    def delete(self, ids: list[int]) -> int:
        with self.conn.cursor() as c:
            c.execute("DELETE FROM tm_entries WHERE translation_revision_id = ANY(%s)", (ids,))
            n = c.rowcount
        self.conn.commit()
        return n

    def search(self, project_id: int, locale: str, text: str, method: str, k: int,
               exclude_revisions: tuple[int, ...] = (), vec: np.ndarray | None = None,
               max_release_seq: int | None = None) -> list[dict]:
        """Top-k approved examples for a source string in one project and
        target locale. max_release_seq limits the memory to earlier releases
        (used by the evaluation)."""
        where = "project_id = %s AND locale = %s AND NOT (source_revision_id = ANY(%s))"
        args: list = [project_id, locale, list(exclude_revisions)]
        if max_release_seq is not None:
            where += " AND release_seq <= %s"
            args.append(max_release_seq)
        cols = "translation_revision_id, source_text, target_forms, context, source_revision_id"
        with self.conn.cursor() as c:
            if method == "exact":
                c.execute(f"SELECT {cols}, 1.0 FROM tm_entries WHERE {where} AND md5(source_text) = md5(%s) AND source_text = %s ORDER BY translation_revision_id DESC LIMIT %s",
                          (*args, text, text, k))
                rows = c.fetchall()
            elif method == "lexical":
                c.execute(f"SELECT {cols}, similarity(source_text, %s) s FROM tm_entries WHERE {where} ORDER BY s DESC, translation_revision_id DESC LIMIT %s",
                          (text, *args, k))
                rows = c.fetchall()
            elif method == "vector":
                if vec is None:
                    vec = self.embedder.embed([text])[0]
                c.execute(f"SELECT {cols}, 1 - (embedding <=> %s) s FROM tm_entries WHERE {where} AND embedding_model = %s ORDER BY embedding <=> %s, translation_revision_id DESC LIMIT %s",
                          (vec, *args, self.embedder.name, vec, k))
                rows = c.fetchall()
            elif method == "hybrid":
                self.conn.commit()
                lex = self.search(project_id, locale, text, "lexical", 20, exclude_revisions, None, max_release_seq)
                vv = self.search(project_id, locale, text, "vector", 20, exclude_revisions, vec, max_release_seq)
                fused: dict[int, dict] = {}
                for ranked in (lex, vv):
                    for rank, r in enumerate(ranked):
                        f = fused.setdefault(r["id"], {**r, "score": 0.0})
                        f["score"] += 1.0 / (RRF_K + rank + 1)
                out = sorted(fused.values(), key=lambda r: (-r["score"], -r["id"]))[:k]
                for r in out:
                    r["method"] = "hybrid"
                return out
            else:
                raise ValueError(method)
        self.conn.commit()
        return [{"id": r[0], "source": r[1], "forms": r[2], "context": r[3], "source_revision_id": r[4], "score": float(r[5]), "method": method}
                for r in rows]

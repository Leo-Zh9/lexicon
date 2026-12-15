"""Against the running compose stack: approval, revocation and holdout
releases as seen from the retrieval index. Run with LEXICON_IT=1."""

import os
import uuid
from pathlib import Path

import httpx
import pytest

from lexicon_worker import indexer
from lexicon_worker.api import API
from lexicon_worker.embed import HashEmbedder
from lexicon_worker.tm import TM

pytestmark = pytest.mark.skipif(os.environ.get("LEXICON_IT") != "1", reason="needs the compose stack")
FIX = Path(__file__).resolve().parents[2] / "fixtures" / "ts"
URL = os.environ.get("API_URL", "http://127.0.0.1:8080")
TOKEN = os.environ.get("WORKER_TOKEN", "change-me")
PG = os.environ.get("POSTGRES_DSN", "postgresql://lexicon:lexicon@127.0.0.1:5432/lexicon_tm")


def test_index_follows_approval_state():
    c = httpx.Client(base_url=URL, timeout=30)
    slug = "it-" + uuid.uuid4().hex[:8]
    assert c.post("/api/projects", json={"slug": slug, "name": slug}).status_code == 201
    pid = c.get(f"/api/projects/{slug}").json()["id"]
    imp = lambda rel, f, loc: c.post(f"/api/projects/{slug}/releases/{rel}/files", params={"resource": "demo.ts", "locale": loc},
                                     content=(FIX / f).read_bytes())
    assert c.post(f"/api/projects/{slug}/releases", json={"name": "1"}).status_code == 201
    assert imp("1", "demo_en.ts", "en").status_code == 200
    assert imp("1", "demo_de.ts", "de").status_code == 200
    # Release 2 is held out: its new translations are evaluation references.
    assert c.post(f"/api/projects/{slug}/releases", json={"name": "2", "holdout": True}).status_code == 201
    assert imp("2", "demo_en_v2.ts", "en").status_code == 200
    assert imp("2", "demo_de_v2.ts", "de").json()["approved"] == 3

    api, tm = API(URL, TOKEN), TM(PG, HashEmbedder())
    while indexer.sync_once(api, tm, 500):
        pass
    sources = lambda: {h["source"] for h in tm.search(pid, "de", "Charging", "lexical", 50)}
    have = sources()
    assert "Charging" in have and "Defrost windshield" in have
    assert "Scheduled departure at %1" not in have and "Defrost front windshield" not in have

    # Revoke release 1's "Defrost windshield" through the review API.
    rel1 = c.get(f"/api/projects/{slug}/releases").json()[0]["id"]
    rows = c.get(f"/api/projects/{slug}/releases/1/review", params={"locale": "de", "length": 50}).json()["data"]
    row = next(r for r in rows if r["unit_id"] == "climate.defrost")
    hit = next(h for h in tm.search(pid, "de", "Defrost windshield", "exact", 1))
    res = c.post(f"/api/projects/{slug}/review/decide", json={"decision": "revoke", "items": [{
        "release_id": rel1, "locale": "de", "identity_id": row["identity_id"], "source_revision_id": row["source_revision_id"],
        "translation_revision_id": row["translation_revision_id"], "version": row["version"]}]}).json()
    assert res["applied"] == 1
    # Before the index catches up, the worker's verification drops it.
    assert hit["id"] not in api.still_approved([hit["id"]])
    while indexer.sync_once(api, tm, 500):
        pass
    assert "Defrost windshield" not in sources()
    # Reconciliation agrees with the outbox-driven state.
    before = sources()
    stats = indexer.reconcile(api, tm)
    assert stats["deleted"] == 0 and sources() == before

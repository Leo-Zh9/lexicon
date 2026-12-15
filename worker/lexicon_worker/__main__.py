"""python -m lexicon_worker {run,translate,index,reconcile}

run        translate jobs and keep the index in sync (default)
translate  translate jobs only
index      keep the index in sync only
reconcile  compare the index with MySQL once, fix differences, exit
"""

import json
import logging
import signal
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor

from prometheus_client import start_http_server

from . import indexer, translate
from .api import API
from .config import Config
from .embed import make_embedder
from .providers import make_provider
from .tm import TM


class JSONFormatter(logging.Formatter):
    skip = set(logging.LogRecord("", 0, "", 0, "", (), None).__dict__) | {"message"}

    def format(self, r):
        d = {"time": self.formatTime(r), "level": r.levelname, "logger": r.name, "msg": r.getMessage()}
        d.update({k: v for k, v in r.__dict__.items() if k not in self.skip})
        if r.exc_info:
            d["exc"] = self.formatException(r.exc_info)
        return json.dumps(d, default=str)


def main(argv: list[str]) -> int:
    h = logging.StreamHandler()
    h.setFormatter(JSONFormatter())
    logging.basicConfig(level=logging.INFO, handlers=[h])
    logging.getLogger("httpx").setLevel(logging.WARNING)
    cmd = argv[0] if argv else "run"
    cfg = Config()
    api = API(cfg.api_url, cfg.worker_token)
    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    signal.signal(signal.SIGINT, lambda *_: stop.set())
    needs_embedder = cmd in ("run", "index", "reconcile") or cfg.retrieval in ("vector", "hybrid")
    embedder = make_embedder(cfg) if needs_embedder else None
    log = logging.getLogger("lexicon.worker")
    log.info("starting", extra={"command": cmd, "worker": cfg.worker_id, "provider": cfg.llm_provider, "model": cfg.llm_model,
                                "embedding": embedder.name if embedder else None, "retrieval": cfg.retrieval, "prompt_mode": cfg.prompt_mode})
    if cmd == "reconcile":
        tm = TM(cfg.postgres_dsn, embedder)
        print(json.dumps(indexer.reconcile(api, tm)))
        return 0
    start_http_server(cfg.metrics_port)
    threads = []
    if cmd in ("run", "index"):
        t = threading.Thread(target=indexer.run, args=(api, TM(cfg.postgres_dsn, embedder), cfg.poll_seconds, stop), daemon=True)
        t.start()
        threads.append(t)
    if cmd in ("run", "translate"):
        provider = make_provider(cfg)
        local = threading.local()

        def tm_for_thread():
            if not hasattr(local, "tm"):
                local.tm = TM(cfg.postgres_dsn, embedder) if cfg.retrieval != "none" else None
            return local.tm

        with ThreadPoolExecutor(cfg.concurrency) as pool:
            while not stop.is_set():
                try:
                    jobs = api.claim(cfg.worker_id, cfg.concurrency, cfg.lease_seconds)
                except Exception:
                    log.exception("claim failed")
                    stop.wait(5)
                    continue
                if not jobs:
                    stop.wait(cfg.poll_seconds)
                    continue
                list(pool.map(lambda j: translate.process(api, tm_for_thread(), provider, cfg, j), jobs))
    else:
        while not stop.is_set():
            stop.wait(1)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

from prometheus_client import Counter, Gauge, Histogram

JOBS = Counter("lexicon_worker_jobs_total", "Jobs finished by this worker, by outcome.", ["outcome"])
PROVIDER_LATENCY = Histogram("lexicon_worker_provider_seconds", "Model request latency.", ["provider"],
                             buckets=(0.05, 0.1, 0.25, 0.5, 1, 2, 4, 8, 16, 32, 64))
TOKENS = Counter("lexicon_worker_tokens_total", "Model tokens used, by direction.", ["provider", "model", "direction"])
RETRIEVAL_LATENCY = Histogram("lexicon_worker_retrieval_seconds", "Translation memory lookup latency.", ["method"],
                              buckets=(0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1))
RETRIEVED_DROPPED = Counter("lexicon_worker_retrieved_dropped_total", "Retrieved examples dropped because MySQL no longer has them approved.")
INDEX_EVENTS = Counter("lexicon_worker_index_events_total", "Outbox events applied to the index, by effect.", ["effect"])
INDEX_CURSOR = Gauge("lexicon_worker_index_cursor", "Last outbox event applied to the index.")

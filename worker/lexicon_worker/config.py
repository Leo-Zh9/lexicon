import os
import socket
from dataclasses import dataclass, field


def _env(name: str, default: str = "") -> str:
    return os.environ.get(name, default)


@dataclass(frozen=True)
class Config:
    api_url: str = field(default_factory=lambda: _env("API_URL", "http://127.0.0.1:8080"))
    worker_token: str = field(default_factory=lambda: _env("WORKER_TOKEN"))
    worker_id: str = field(default_factory=lambda: _env("WORKER_ID", f"{socket.gethostname()}-{os.getpid()}"))
    concurrency: int = field(default_factory=lambda: int(_env("WORKER_CONCURRENCY", "4")))
    lease_seconds: int = field(default_factory=lambda: int(_env("JOB_LEASE_SECONDS", "60")))
    poll_seconds: float = field(default_factory=lambda: float(_env("POLL_SECONDS", "2")))
    postgres_dsn: str = field(default_factory=lambda: _env("POSTGRES_DSN", "postgresql://lexicon:lexicon@127.0.0.1:5432/lexicon_tm"))
    llm_provider: str = field(default_factory=lambda: _env("LLM_PROVIDER", "mock"))
    llm_base_url: str = field(default_factory=lambda: _env("LLM_BASE_URL", "https://api.x.ai/v1"))
    llm_model: str = field(default_factory=lambda: _env("LLM_MODEL", "grok-4.5"))
    llm_api_style: str = field(default_factory=lambda: _env("LLM_API_STYLE", "responses"))
    llm_api_key: str = field(default_factory=lambda: _env("LLM_API_KEY"), repr=False)
    llm_timeout: float = field(default_factory=lambda: float(_env("LLM_TIMEOUT_SECONDS", "60")))
    llm_temperature: float = field(default_factory=lambda: float(_env("LLM_TEMPERATURE", "0")))
    embedding_provider: str = field(default_factory=lambda: _env("EMBEDDING_PROVIDER", "fastembed"))
    embedding_model: str = field(default_factory=lambda: _env("EMBEDDING_MODEL", "BAAI/bge-small-en-v1.5"))
    retrieval: str = field(default_factory=lambda: _env("RETRIEVAL", "hybrid"))
    retrieval_k: int = field(default_factory=lambda: int(_env("RETRIEVAL_K", "5")))
    prompt_mode: str = field(default_factory=lambda: _env("PROMPT_MODE", "rag"))
    metrics_port: int = field(default_factory=lambda: int(_env("METRICS_PORT", "9100")))
    mock_fail_rate: float = field(default_factory=lambda: float(_env("MOCK_FAIL_RATE", "0")))
    mock_latency_ms: int = field(default_factory=lambda: int(_env("MOCK_LATENCY_MS", "0")))

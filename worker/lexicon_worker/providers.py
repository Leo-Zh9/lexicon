"""Translation providers. Each returns raw model text plus usage; parsing
and schema checks happen in one place (schema.parse_output)."""

import hashlib
import json
import time
from dataclasses import dataclass

import httpx

from .schema import OUTPUT_SCHEMA


class TransientError(Exception):
    """Worth retrying: rate limits, server errors, timeouts, dropped
    connections."""


class PermanentError(Exception):
    """Retrying the same request will not help: bad request, auth, unknown
    model."""


@dataclass
class Completion:
    text: str
    input_tokens: int
    output_tokens: int
    latency_ms: int
    model: str


class MockProvider:
    """Deterministic stand-in used to exercise the pipeline without network
    access. Its output is the source text tagged with the locale; it says
    nothing about translation quality. fail_rate makes a deterministic share
    of attempts fail, half transient and half with malformed output, to test
    retries."""

    name = "mock"

    def __init__(self, model: str = "mock-echo-1", fail_rate: float = 0.0, latency_ms: int = 0):
        self.model = model
        self.fail_rate = fail_rate
        self.latency_ms = latency_ms

    def complete(self, messages: list[dict], job: dict) -> Completion:
        start = time.monotonic()
        if self.latency_ms:
            time.sleep(self.latency_ms / 1000)
        roll = int(hashlib.sha256(f"{job['id']}:{job['attempt']}".encode()).hexdigest()[:8], 16) / 0xFFFFFFFF
        if roll < self.fail_rate / 2:
            raise TransientError("mock: simulated 503")
        if roll < self.fail_rate:
            return Completion("{not json", 0, 0, 0, self.model)
        forms = [f"⟦{job['locale']}⟧ {job['source']}" for _ in job["plural_forms"]]
        text = json.dumps({"translations": forms, "notes": "", "ambiguous_terms": []}, ensure_ascii=False)
        prompt_chars = sum(len(m["content"]) for m in messages)
        return Completion(text, prompt_chars // 4, len(text) // 4, int((time.monotonic() - start) * 1000), self.model)


class OpenAICompatibleProvider:
    """Structured JSON output from an OpenAI-compatible API.

    style "responses": POST /responses with text.format = json_schema, the
    form xAI documents for structured outputs (docs.grok.com, guides,
    structured-outputs, read 2026-12-15).
    style "chat": POST /chat/completions with response_format = json_schema,
    for endpoints that support it."""

    name = "openai_compatible"

    def __init__(self, base_url: str, api_key: str, model: str, timeout: float, temperature: float, style: str = "responses"):
        if not api_key:
            raise PermanentError("LLM_API_KEY is not set")
        if style not in ("responses", "chat"):
            raise PermanentError(f"unknown LLM_API_STYLE {style!r}")
        self.model, self.temperature, self.style = model, temperature, style
        self.c = httpx.Client(base_url=base_url.rstrip("/"), timeout=timeout,
                              headers={"Authorization": f"Bearer {api_key}"})

    def request(self, messages: list[dict]) -> tuple[str, dict]:
        if self.style == "responses":
            return "/responses", {
                "model": self.model, "input": messages, "temperature": self.temperature,
                "text": {"format": {"type": "json_schema", "name": "translation", "strict": True, "schema": OUTPUT_SCHEMA}},
            }
        return "/chat/completions", {
            "model": self.model, "messages": messages, "temperature": self.temperature,
            "response_format": {"type": "json_schema", "json_schema": {"name": "translation", "strict": True, "schema": OUTPUT_SCHEMA}},
        }

    def parse(self, data: dict) -> tuple[str, int, int]:
        usage = data.get("usage") or {}
        if self.style == "responses":
            text = data.get("output_text") or ""
            if not text:
                for item in data.get("output") or []:
                    for part in item.get("content") or []:
                        if part.get("type") in ("output_text", "text"):
                            text += part.get("text", "")
            return text, int(usage.get("input_tokens", 0)), int(usage.get("output_tokens", 0))
        try:
            text = data["choices"][0]["message"]["content"] or ""
        except (KeyError, IndexError, TypeError):
            text = ""
        return text, int(usage.get("prompt_tokens", 0)), int(usage.get("completion_tokens", 0))

    def complete(self, messages: list[dict], job: dict) -> Completion:
        path, body = self.request(messages)
        start = time.monotonic()
        try:
            r = self.c.post(path, json=body)
        except (httpx.TimeoutException, httpx.TransportError) as e:
            raise TransientError(f"{type(e).__name__}: {e}") from e
        latency = int((time.monotonic() - start) * 1000)
        if r.status_code == 429 or r.status_code >= 500:
            raise TransientError(f"HTTP {r.status_code}: {r.text[:200]}")
        if r.status_code >= 400:
            raise PermanentError(f"HTTP {r.status_code}: {r.text[:200]}")
        data = r.json()
        text, tin, tout = self.parse(data)
        return Completion(text, tin, tout, latency, data.get("model", self.model))


def make_provider(cfg):
    if cfg.llm_provider == "mock":
        return MockProvider(fail_rate=cfg.mock_fail_rate, latency_ms=cfg.mock_latency_ms)
    if cfg.llm_provider == "openai_compatible":
        return OpenAICompatibleProvider(cfg.llm_base_url, cfg.llm_api_key, cfg.llm_model, cfg.llm_timeout, cfg.llm_temperature, cfg.llm_api_style)
    raise PermanentError(f"unknown LLM_PROVIDER {cfg.llm_provider!r}")

"""Builds the translation prompt. The template is versioned: a change to the
template or to what goes into the payload needs a new PROMPT_VERSION."""

import hashlib
import json
from pathlib import Path

PROMPT_VERSION = "translate-v1"
_TEMPLATE = (Path(__file__).parent / "prompts" / "translate_v1.md").read_text()

MODES = ("source_only", "context", "rag")

PLACEHOLDER_RULES = {
    "qt": "Qt markers such as %1, %2, %L1 and %n. They may move within the sentence; do not add or drop any.",
    "printf": "format specifiers such as %@, %d, %1$@ and %%. Use positional forms (%1$@) if you reorder them.",
}


def build(job: dict, examples: list[dict], mode: str = "rag") -> tuple[list[dict], str]:
    """Returns chat messages and the SHA-256 of the rendered prompt.

    source_only: the string and its locales.
    context:     adds UI context, comments, glossary, previous translation.
    rag:         context plus approved translation-memory examples.
    """
    if mode not in MODES:
        raise ValueError(mode)
    payload: dict = {
        "source": job["source"],
        "forms": job["plural_forms"],
        "placeholders": job["placeholder_tokens"],
    }
    if mode in ("context", "rag"):
        payload["ui_context"] = job["context"]
        if job.get("comment"):
            payload["disambiguation"] = job["comment"]
        if job.get("extra_comment"):
            payload["developer_note"] = job["extra_comment"]
        if job.get("glossary"):
            payload["required_glossary"] = [{"source": g["source"], "target": g["target"]} for g in job["glossary"]]
        if job.get("previous_forms"):
            payload["previous_version"] = {"source": job.get("previous_source", ""), "approved_translation": job["previous_forms"]}
    if mode == "rag" and examples:
        payload["approved_examples"] = [
            {"source": e["source"], "translation": e["forms"], "ui_context": e["context"]} for e in examples
        ]
    markup = "XLIFF inline elements such as <g id=\"1\">…</g> and <x id=\"2\"/>, unchanged ids" if job.get("markup") \
        else "HTML tags such as <b> and <br>, if present"
    text = _TEMPLATE.format(
        source_locale=job["source_locale"], target_locale=job["locale"],
        placeholder_rule=PLACEHOLDER_RULES.get(job["placeholders"], PLACEHOLDER_RULES["qt"]),
        markup_rule=markup, payload=json.dumps(payload, ensure_ascii=False, indent=1),
    )
    messages = [{"role": "user", "content": text}]
    return messages, hashlib.sha256(text.encode()).hexdigest()

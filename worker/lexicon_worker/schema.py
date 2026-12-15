"""The structured output every provider must return."""

from pydantic import BaseModel, Field, ValidationError, field_validator

OUTPUT_SCHEMA = {
    "type": "object",
    "additionalProperties": False,
    "required": ["translations", "notes", "ambiguous_terms"],
    "properties": {
        "translations": {"type": "array", "items": {"type": "string"},
                         "description": "One entry per requested plural form, in the order given."},
        "notes": {"type": "string", "description": "Short note for the reviewer, or empty."},
        "ambiguous_terms": {"type": "array", "items": {"type": "string"},
                            "description": "Source terms whose meaning was unclear without more context."},
    },
}


class TranslationOutput(BaseModel):
    translations: list[str] = Field(min_length=1)
    notes: str = ""
    ambiguous_terms: list[str] = []

    @field_validator("translations")
    @classmethod
    def no_empty(cls, v: list[str]) -> list[str]:
        if any(not t.strip() for t in v):
            raise ValueError("empty translation form")
        return v


class InvalidResponse(Exception):
    pass


def parse_output(raw: str, forms: int) -> TranslationOutput:
    try:
        out = TranslationOutput.model_validate_json(raw)
    except ValidationError as e:
        raise InvalidResponse(f"schema: {e.errors()[:3]}") from e
    if len(out.translations) != forms:
        raise InvalidResponse(f"expected {forms} forms, got {len(out.translations)}")
    return out

FROM python:3.12.16-slim-trixie
COPY --from=ghcr.io/astral-sh/uv:0.12.13 /uv /usr/local/bin/uv
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN uv sync --frozen --no-dev
COPY lexicon_worker ./lexicon_worker
RUN useradd --system --uid 10001 --create-home lexicon && mkdir -p /cache && chown lexicon /cache
USER lexicon
ENV PATH=/app/.venv/bin:$PATH FASTEMBED_CACHE_PATH=/cache PYTHONUNBUFFERED=1
EXPOSE 9100
ENTRYPOINT ["python", "-m", "lexicon_worker"]
CMD ["run"]

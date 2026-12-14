# Build Python agent service
FROM python:3.12-slim@sha256:d764629ce0ddd8c71fd371e9901efb324a95789d2315a47db7e4d27e78f1b0e9 AS builder
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN pip install --no-cache-dir uv==0.11.22 \
    && uv sync --locked --no-dev --no-install-project

# Tests: the locked dev tools (pytest, ruff), the same as CI's `task
# check:agent`, with nothing installed on the machine. The repository is
# mounted read-only at /repo when it runs (some tests read contracts/ and
# src/api fixtures), so the image holds only the tools. Not part of the image
# the app runs: `task test:agent:docker` builds it with --target test.
FROM python:3.12-slim@sha256:d764629ce0ddd8c71fd371e9901efb324a95789d2315a47db7e4d27e78f1b0e9 AS test
WORKDIR /tools
COPY pyproject.toml uv.lock ./
RUN pip install --no-cache-dir uv==0.11.22 \
    && uv sync --locked --extra dev --no-install-project
ENV PYTHONUNBUFFERED=1
ENV PYTHONDONTWRITEBYTECODE=1
ENV PATH="/tools/.venv/bin:$PATH"
WORKDIR /repo/src/agent
CMD ["sh", "-c", "ruff check --no-cache app/ tests/ && pytest tests/ -q -p no:cacheprovider"]

# Final image (the last stage, so a plain build makes it)
FROM python:3.12-slim@sha256:d764629ce0ddd8c71fd371e9901efb324a95789d2315a47db7e4d27e78f1b0e9
# Strip system pip (25.0.1, PYSEC-2026-3721) — the app venv never needs pip at runtime.
RUN apt-get update \
    && apt-get upgrade -y \
    && rm -rf /var/lib/apt/lists/* \
    && python -m pip uninstall -y pip
RUN groupadd --gid 10001 app \
    && useradd --uid 10001 --gid 10001 --home-dir /app --shell /usr/sbin/nologin --no-create-home app
WORKDIR /app
COPY --from=builder --chown=app:app /app/.venv /app/.venv
COPY --chown=app:app app/ ./app/
RUN chown -R app:app /app

ENV PYTHONUNBUFFERED=1
ENV PATH="/app/.venv/bin:$PATH"
EXPOSE 8081

USER 10001:10001
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8081"]

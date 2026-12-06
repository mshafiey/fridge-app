# Build from the repo root: docker build -f worker/Dockerfile .
FROM python:3.12-slim AS app
WORKDIR /app
COPY worker/pyproject.toml worker/
COPY worker/worker worker/worker
RUN pip install --no-cache-dir ./worker
COPY db/migrations db/migrations
ENV MIGRATIONS_DIR=/app/db/migrations
USER nobody
ENTRYPOINT ["worker"]

FROM app AS test
USER root
RUN pip install --no-cache-dir pytest==8.3.4
COPY worker/tests worker/tests
USER nobody
ENTRYPOINT ["pytest", "-q", "-p", "no:cacheprovider", "worker/tests"]

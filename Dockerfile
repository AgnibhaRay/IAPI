FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

# Browsers are already in this image. Do not pip-install Playwright or run
# `playwright install --with-deps` on Render — that step is too heavy for the
# free builder, and golang:1.26-bookworm is not the image that already works.
FROM mcr.microsoft.com/playwright/python:v1.62.0-jammy
USER root
WORKDIR /app
COPY --from=build /out/api /out/worker ./
COPY migrations ./migrations
COPY data ./data
COPY adapters ./adapters
# Image bakes browsers into /ms-playwright, then deletes the venv that installed
# them. We only need the matching Python package — do not run playwright install.
RUN python3 -m pip install --no-cache-dir playwright==1.62.0 \
    && chmod +x /app/api /app/worker \
    && chown -R pwuser:pwuser /app
ENV IAPI_MIGRATIONS=/app/migrations
ENV IAPI_SAMPLE_PATH=/app/data/sample/sample_v1.yaml
ENV IAPI_ADAPTERS=/app/adapters
ENV IAPI_PYTHON=python3
ENV IAPI_LIVE_ASYNC=1
ENV IAPI_BROWSER=chromium
ENV GOMEMLIMIT=384MiB
ENV GOGC=50
ENV MALLOC_ARENA_MAX=2
ENV IAPI_LIVE_TIMEOUT=40
ENV IAPI_LIVE_BROWSER=0
ENV PYTHONUNBUFFERED=1
ENV TZ=Asia/Kolkata
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright
EXPOSE 8088
USER pwuser
CMD ["./api"]

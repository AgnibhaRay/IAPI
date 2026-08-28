FROM golang:1.26-bookworm AS build
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

# Python + Playwright so /v1/collect/live can run on Render.
FROM python:3.12-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/api /out/worker ./
COPY migrations ./migrations
COPY data ./data
COPY adapters ./adapters
RUN pip install --no-cache-dir -r adapters/requirements.txt \
    && python -m playwright install --with-deps firefox chromium
ENV IAPI_MIGRATIONS=/app/migrations
ENV IAPI_SAMPLE_PATH=/app/data/sample/sample_v1.yaml
ENV IAPI_ADAPTERS=/app/adapters
ENV IAPI_PYTHON=python3
ENV IAPI_LIVE_ASYNC=1
ENV PYTHONUNBUFFERED=1
ENV TZ=Asia/Kolkata
EXPOSE 8088
CMD ["./api"]

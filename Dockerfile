FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/api /out/worker ./
COPY migrations ./migrations
COPY data ./data
ENV IAPI_MIGRATIONS=/app/migrations
ENV IAPI_SAMPLE_PATH=/app/data/sample/sample_v1.yaml
EXPOSE 8088
CMD ["./api"]

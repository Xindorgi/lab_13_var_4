# Этап сборки
FROM golang:1.26.1 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/orchestrator ./cmd/orchestrator
RUN CGO_ENABLED=0 go build -o /bin/collector    ./cmd/collector
RUN CGO_ENABLED=0 go build -o /bin/similarity   ./cmd/similarity
# RUN CGO_ENABLED=0 go build -o /bin/generator    ./cmd/generator
RUN CGO_ENABLED=0 go build -o /bin/evaluator    ./cmd/evaluator
RUN CGO_ENABLED=0 go build -o /bin/autoscaler   ./cmd/autoscaler

# Финальный образ
FROM alpine:3.18 AS final
ARG TARGET
COPY --from=builder /bin/${TARGET} /bin/service
RUN if [ "$TARGET" = "autoscaler" ]; then \
        apk add --no-cache docker-cli; \
    fi
ENTRYPOINT ["/bin/service"]
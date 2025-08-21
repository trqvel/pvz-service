FROM golang:1.23 AS builder
WORKDIR /app
COPY . .

ENV GO111MODULE=on
ENV GOPROXY=https://proxy.golang.org,direct
ENV GOSUMDB=off

RUN go mod download && \
    go build -o pvz-server ./cmd/pvz && \
    go build -o outbox-worker ./cmd/worker && \
    go build -o notifier ./cmd/notifier

FROM gcr.io/distroless/base-debian12
WORKDIR /

COPY --from=builder /app/pvz-server /pvz-server
COPY --from=builder /app/outbox-worker /outbox-worker
COPY --from=builder /app/notifier /notifier
COPY --from=builder /app/internal/api/swagger /internal/api/swagger

EXPOSE 8080 8081 8082
CMD ["/pvz-server"]

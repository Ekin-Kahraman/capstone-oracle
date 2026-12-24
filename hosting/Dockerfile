FROM golang:1.27.5-alpine AS builder
WORKDIR /src
COPY worker/go.mod worker/go.sum ./worker/
COPY monitor/go.mod monitor/go.sum ./monitor/
RUN cd worker && go mod download && cd ../monitor && go mod download
COPY worker ./worker
COPY monitor ./monitor
ENV CGO_ENABLED=0
RUN cd worker && go build -o /app/worker ./cmd/worker
RUN cd monitor && go build -o /app/monitor .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates bash tini
COPY --from=builder /app/ /app/
COPY hosting/start.sh /app/start.sh
USER 65532:65532
EXPOSE 8090
ENTRYPOINT ["/sbin/tini","--","/app/start.sh"]

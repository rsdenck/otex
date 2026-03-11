# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.20-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  go mod download
COPY . ./
RUN GOOS=linux GOARCH=amd64 go build -o gg-exporter ./graphon/cmd/exporter

FROM alpine:3.18
RUN apk --no-cache add ca-certificates zabbix-sender
COPY --from=builder /src/gg-exporter /gg-exporter
ENTRYPOINT ["/gg-exporter"]

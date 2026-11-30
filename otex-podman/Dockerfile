# Dockerfile para otex-podman
# Build multi-stage: compila em Go, executa em imagem mínima Alpine

FROM golang:1.21-alpine AS builder

WORKDIR /app

# Instalar dependências para compilação
RUN apk add --no-cache git gcc musl-dev

COPY go.mod ./
RUN go mod download

COPY . .

# Compilar binário estático
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /bin/otex-podman ./cmd/otex-podman

# Imagem final mínima
FROM alpine:3.18

RUN apk add --no-cache ca-certificates tini

COPY --from=builder /bin/otex-podman /bin/otex-podman

# Criar usuário não-root para execução
RUN addgroup -g 1000 otex && \
    adduser -D -u 1000 -G otex otex

USER otex

# Expor porta do agente HTTP
EXPOSE 9595

# Entrypoint com tini para gerenciamento de sinais
ENTRYPOINT ["/sbin/tini", "--", "/bin/otex-podman"]

# Argumentos padrão
CMD ["-listen", ":9595", "-config", "/etc/otex-podman/config.yaml"]

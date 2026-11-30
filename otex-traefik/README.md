# otex-traefik

Exporter OpenTelemetry para Traefik, desenvolvido em Go (Golang). Coleta telemetria da API REST do Traefik e exporta para OTLP, Zabbix, Prometheus e JSON.

Parte do ecossistema **OTEX** (OpenTelemetry Exporters Hub) de **rsdenck**.

## Tecnologia monitorada

Traefik (reverse proxy e load balancer moderno)

## Metodos de coleta

- HTTP Agent via API REST nativa do Traefik (`/api`)
- Autenticacao: Bearer token ou Basic Auth
- TLS configuravel (inseguro se necessario)
- Retry com backoff e context cancelamento

## Contrato de telemetria

Versao: `traefik.inventory.v1.0.0`

## Instalacao

```bash
# Build
cd otex-traefik
go build -o otex-traefik ./cmd/otex-traefik

# Executar
TRAEFIK_URL=http://localhost:8080 TRAEFIK_API_PATH=/api ./otex-traefik
```

## Variaveis de ambiente

| Variavel | Descricao | Padrao |
|----------|-----------|--------|
| TRAEFIK_URL | URL base do Traefik | http://localhost:8080 |
| TRAEFIK_API_PATH | Caminho da API | /api |
| TRAEFIK_USER | Usuario para Basic Auth | - |
| TRAEFIK_PASSWORD | Senha para Basic Auth | - |
| TRAEFIK_TOKEN | Token Bearer | - |
| TRAEFIK_INSECURE_TLS | Desabilitar verificacao TLS | false |
| TRAEFIK_TIMEOUT_SECONDS | Timeout de requisicao | 10 |
| TRAEFIK_SCRAPE_INTERVAL | Intervalo de coleta (s) | 30 |
| OTEX_METRICS_LISTEN | Endereco do servidor de metricas | :9190 |
| OTEX_EXPORTER_LISTEN | Endereco do exporter | :9191 |
| ZABBIX_HOST | Host do Zabbix | localhost |
| ZABBIX_PORT | Porta do Zabbix | 10051 |
| OTEL_ENABLED | Habilitar OTLP | false |
| OTEL_TRACING_URL | URL de traces OTLP | - |
| OTEL_METRICS_URL | URL de metricas OTLP | - |

## Templates Zabbix correspondentes

- `zt-web-traefik` (repositorio rsdenck/zt)

## Build

```bash
go build -o otex-traefik-linux-amd64 ./cmd/otex-traefik
GOARCH=arm64 go build -o otex-traefik-linux-arm64 ./cmd/otex-traefik
```

## Testes

```bash
go test ./...
```

## Versao

Semantic Versioning. Veja `CHANGELOG.md` e `RELEASE_NOTES.md`.

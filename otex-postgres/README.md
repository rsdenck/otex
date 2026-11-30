# otex-postgres

Exporter OpenTelemetry para PostgreSQL, desenvolvido em Go (Golang). Coleta telemetria do PostgreSQL e exporta para OTLP, Zabbix, Prometheus e JSON.

Parte do ecossistema **OTEX** (OpenTelemetry Exporters Hub) de **rsdenck**.

## Tecnologia monitorada

PostgreSQL (banco de dados relacional)

## Metodos de coleta

- Consulta direta ao PostgreSQL via lib/pq ou pgx
- Autenticacao: usuario/senha
- SSL/TLS configuravel

## Contrato de telemetria

Versao: `postgresql.inventory.v1.0.0`

## Templates Zabbix correspondentes

- `zt-db-postgresql` (repositorio rsdenck/zt)

## Build

```bash
go build -o otex-postgres-linux-amd64 ./cmd/otex-postgres
GOARCH=arm64 go build -o otex-postgres-linux-arm64 ./cmd/otex-postgres
```

## Testes

```bash
go test ./...
```

## Versao

Semantic Versioning. Veja `CHANGELOG.md` e `RELEASE_NOTES.md`.

# otex-nginx

Exporter OpenTelemetry para Nginx, desenvolvido em Go (Golang). Coleta telemetria do Nginx (mod_status, API) e exporta para OTLP, Zabbix, Prometheus e JSON.

Parte do ecossistema **OTEX** (OpenTelemetry Exporters Hub) de **rsdenck**.

## Tecnologia monitorada

Nginx (servidor web e proxy reverso)

## Metodos de coleta

- HTTP Agent via endpoints do Nginx (`/nginx_status`, `/status`, `/api`)
- Autenticacao: Bearer token ou Basic Auth
- TLS configuravel

## Contrato de telemetria

Versao: `nginx.inventory.v1.0.0`

## Templates Zabbix correspondentes

- `zt-web-nginx` (repositorio rsdenck/zt)

## Build

```bash
go build -o otex-nginx-linux-amd64 ./cmd/otex-nginx
GOARCH=arm64 go build -o otex-nginx-linux-arm64 ./cmd/otex-nginx
```

## Testes

```bash
go test ./...
```

## Versao

Semantic Versioning. Veja `CHANGELOG.md` e `RELEASE_NOTES.md`.

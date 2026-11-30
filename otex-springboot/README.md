# otex-springboot

Exporter OpenTelemetry para Spring Boot, desenvolvido em Go (Golang). Coleta telemetria dos endpoints Actuator do Spring Boot e exporta para OTLP, Zabbix, Prometheus e JSON.

Parte do ecossistema **OTEX** (OpenTelemetry Exporters Hub) de **rsdenck**.

## Tecnologia monitorada

Spring Boot (Java framework com Actuator)

## Metodos de coleta

- HTTP Agent via endpoints Actuator do Spring Boot (`/actuator/health`, `/actuator/metrics`, `/actuator/info`, etc.)
- Autenticacao: Bearer token ou Basic Auth
- TLS configuravel

## Contrato de telemetria

Versao: `springboot.inventory.v1.0.0`

## Instalacao

```bash
cd otex-springboot
go build -o otex-springboot ./cmd/otex-springboot
SPRING_BOOT_URL=http://localhost:8080 ./otex-springboot
```

## Templates Zabbix correspondentes

- `zt-app-springboot` (repositorio rsdenck/zt)

## Build

```bash
go build -o otex-springboot-linux-amd64 ./cmd/otex-springboot
GOARCH=arm64 go build -o otex-springboot-linux-arm64 ./cmd/otex-springboot
```

## Testes

```bash
go test ./...
```

## Versao

Semantic Versioning. Veja `CHANGELOG.md` e `RELEASE_NOTES.md`.

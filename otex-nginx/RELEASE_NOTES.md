# Release Notes - otex-nginx v1.0.0

Primeira versao estavel do exporter OTEX para Nginx.

## Recursos

- Coleta telemetria do Nginx via mod_status e API
- Suporte a múltiplos destinos: OTLP, Zabbix, Prometheus, JSON
- Autenticacao segura via Bearer token ou Basic Auth
- Estrutura modular em Go
- Testes unitarios incluidos
- Binarios para Linux AMD64 e ARM64

## Contrato

`nginx.inventory.v1.0.0`

## Template Zabbix correspondente

`zt-web-nginx` no repositorio rsdenck/zt

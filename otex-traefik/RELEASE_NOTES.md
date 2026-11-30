# Release Notes - otex-traefik v1.0.0

Primeira versao estavel do exporter OTEX para Traefik.

## Recursos

- Coleta telemetria da API REST do Traefik
- Suporte a múltiplos destinos: OTLP, Zabbix, Prometheus, JSON
- Autenticacao segura via Bearer token ou Basic Auth
- Estrutura modular em Go (collector, exporter, config, contract)
- Testes unitarios incluidos
- Binarios para Linux AMD64 e ARM64

## Contrato

`traefik.inventory.v1.0.0`

## Template Zabbix correspondente

`zt-web-traefik` no repositorio rsdenck/zt

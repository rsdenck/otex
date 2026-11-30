# Release Notes - otex-springboot v1.0.0

Primeira versao estavel do exporter OTEX para Spring Boot.

## Recursos

- Coleta telemetria dos endpoints Actuator do Spring Boot
- Suporte a múltiplos destinos: OTLP, Zabbix, Prometheus, JSON
- Autenticacao segura via Bearer token ou Basic Auth
- Estrutura modular em Go
- Testes unitarios incluidos
- Binarios para Linux AMD64 e ARM64

## Contrato

`springboot.inventory.v1.0.0`

## Template Zabbix correspondente

`zt-app-springboot` no repositorio rsdenck/zt

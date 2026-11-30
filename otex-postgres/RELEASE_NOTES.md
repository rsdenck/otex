# Release Notes - otex-postgres v1.0.0

Primeira versao do exporter OTEX para PostgreSQL.

## Recursos

- Coleta telemetria basica do PostgreSQL
- Suporte a múltiplos destinos: OTLP, Zabbix, Prometheus, JSON
- Autenticacao usuario/senha
- Estrutura modular em Go
- Testes unitarios incluidos
- Binarios para Linux AMD64 e ARM64

## Contrato

`postgresql.inventory.v1.0.0`

## Template Zabbix correspondente

`zt-db-postgresql` no repositorio rsdenck/zt

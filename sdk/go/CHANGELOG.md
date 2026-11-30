# Changelog — SDK Go OTEX

Todas as mudanças relevantes são documentadas aqui. Formato baseado em Keep a Changelog e SemVer.

## [0.1.0] - 2026-11-30

### Added

- Módulo Go `github.com/rsdenck/otex/sdk/go` com versão própria (`0.1.0`) e tag de release `sdk/go/v0.1.0`.
- Pacote `contract` com `Observation`, `Discovery`, `LogRecord`, `TraceSpan`, `Batch`, `LogBatch` e `TraceBatch`, construtores com timestamps, helpers de merge/descoberta e ordenação determinística.
- Validação de lote antes da exportação: identificadores, versão, nomes de métricas, tipos primitivos, proibição de `NaN`, sinais de log e spans consistentes.
- Pacote `config` com `ExportersConfig` e configuração de todos os adapters, incluindo os endpoints separados `otlp_logs` e `otlp_traces`.
- Pacote `exporter` com interface comum, `Build`, `StartAll`, `CloseAll`, `ExportAll` e chaves estáveis para métricas e descobertas.
- Adapter Zabbix sender em Go puro, com TLS opcional e verificação habilitada por padrão.
- Adapters OTLP/HTTP JSON para métricas (`/v1/metrics`), logs (`/v1/logs`) e traces (`/v1/traces`), com atributos de recurso e scope do SDK.
- Adapter Prometheus text exposition, adapter HTTP/JSON com fan-out dos três sinais e header `X-OTEX-Signal`, e adapter JSON/NDJSON para stdout ou arquivo com permissão `0600`.
- Testes unitários de contrato, adapters e conversão dos três sinais, com execução via `go test -race ./...`.

### Security

- Nenhuma credencial é gravada no SDK ou nos exemplos; tokens e chaves são fornecidos pelos módulos consumidores.
- Arquivos de saída JSON são criados com permissão restrita; destinos de rede usam timeout e `context.Context`.

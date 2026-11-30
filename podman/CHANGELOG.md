# Changelog — otex-podman

Todas as mudanças relevantes são documentadas aqui. Formato baseado em Keep a Changelog e SemVer.

## [0.1.0] - 2026-11-29

### Added

- Cliente Go da API Podman com endpoints `unix://`, `tcp://`, `http://` e `https://`, API token, TLS configurável, timeout, retry com backoff/jitter, `Retry-After`, cache e cancelamento por contexto.
- Coletores independentes para `/_ping`, `/info`, `/proc/loadavg`, `/proc/uptime`, `/system/df`, `/containers/json`, `/containers/{id}/json`, `/containers/stats`, `/pods/json`, `/images/json`, `/volumes/json` e `/networks/json`.
- Contrato versionado `podman.inventory.v1.0.0` com catálogo de métricas, unidades, estados, códigos, discovery e política SemVer.
- Adapters de exportação desacoplados: Zabbix sender em Go puro, OTLP/HTTP JSON, Prometheus text, HTTP/JSON e JSON stdout/arquivo.
- Configuração externa JSON com overrides por variáveis de ambiente e segredos somente por env var/arquivo.
- Logs estruturados com `log/slog`, degradação parcial, filtros de cardinalidade e validação do lote.
- Testes unitários e de integração com API/servidores mockados.
- Workflow de CI com `go vet`, `go test -race`, builds Linux AMD64/ARM64 e release automatizado por tag `podman/v*`.
- Documentação de instalação, permissões mínimas, segurança, contrato e rollback.

### Security

- Verificação TLS habilitada por padrão; `insecure_skip_verify` requer opt-in.
- Nenhuma credencial é gravada no código ou no arquivo de configuração.

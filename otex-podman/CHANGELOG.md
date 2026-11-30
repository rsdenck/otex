# Changelog — otex-podman

## [0.3.0] - 2026-11-30

### Changed

- Nome oficial do modulo passou a ser `otex-podman`, com diretorio `otex-podman/`, modulo Go `github.com/rsdenck/otex/otex-podman`, binario `otex-podman` e tag `otex-podman/v0.3.0`.
- Contrato `podman.inventory.v2.0.0` inalterado.
- Tags antigas `podman/v0.1.0` e `podman/v0.2.0` mantidas somente para rollback.

Todas as mudanças relevantes são documentadas aqui. Formato baseado em Keep a Changelog e SemVer.

## [0.2.0] - 2026-11-30

### Added

- SDK Go compartilhado `github.com/rsdenck/otex/sdk/go` `0.1.0` como fonte única do contrato, da configuração dos adapters e de todos os adapters de saída.
- Coletores adicionais: `/version`, stats detalhado por container, logs de stdout/stderr, `top` e mudanças no filesystem de containers, inspect/stats/`top` de pods, inspect e histórico de imagens, inspect de volumes e redes, eventos e metadados de segredos e configurações.
- Logs e traces no lote: registros `LogRecord` para logs de containers e eventos, spans `collect.<nome>` por coletor e adapters OTLP separados para cada sinal.
- Adapters `otlp_logs` e `otlp_traces` além dos adapters já existentes; o adapter HTTP/JSON passou a separar os três sinais com o header `X-OTEX-Signal`.
- Novos campos de configuração: `collectors.version`, `container_stats`, `container_logs`, `container_top`, `container_changes`, `pod_inspect`, `pod_stats`, `pod_top`, `image_inspect`, `image_history`, `volume_inspect`, `network_inspect`, `events`, `secrets`, `configs`, `inspect_max_per_cycle`, `log_tail_lines`, `log_max_bytes`, `top_pids` e `event_lookback_seconds`.
- Contrato `podman.inventory.v2.0.0` com novas entidades, descobertas, métricas, regras para logs/traces e política SemVer atualizada.
- Testes para os novos coletores, redaction de logs, validação dos três sinais e envio separado de logs e traces.

### Changed

- O módulo passou a versão `0.3.0`; a versão impressa por `-version` segue a versão declarada no código.
- A validação do contrato e os adapters agora vêm do SDK Go compartilhado, eliminando implementações duplicadas.
- Documentação de instalação, contrato, configuração, segurança, changelog e release notes alinhada aos backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON.

### Security

- Logs de containers têm valores que parecem credenciais removidos antes da exportação; caracteres de controle são descartados e linhas são limitadas a 4096 bytes.
- `secrets` e `configs` exportam somente metadados; nenhum valor é lido ou publicado.
- Verificação TLS permanece habilitada por padrão e `insecure_skip_verify` continua exigindo opt-in explícito.

## [0.1.0] - 2026-11-29

### Added

- Cliente Go da API Podman com endpoints `unix://`, `tcp://`, `http://` e `https://`, API token, TLS configurável, timeout, retry com backoff/jitter, `Retry-After`, cache e cancelamento por contexto.
- Coletores independentes para `/_ping`, `/info`, `/proc/loadavg`, `/proc/uptime`, `/system/df`, `/containers/json`, `/containers/{id}/json`, `/containers/stats`, `/pods/json`, `/images/json`, `/volumes/json` e `/networks/json`.
- Contrato versionado `podman.inventory.v1.0.0` com catálogo de métricas, unidades, estados, códigos, discovery e política SemVer.
- Adapters de exportação desacoplados: Zabbix sender em Go puro, OTLP/HTTP JSON, Prometheus text, HTTP/JSON e JSON stdout/arquivo.
- Configuração externa JSON com overrides por variáveis de ambiente e segredos somente por env var/arquivo.
- Logs estruturados com `log/slog`, degradação parcial, filtros de cardinalidade e validação do lote.
- Testes unitários e de integração com API/servidores mockados.
- Workflow de CI com `go vet`, `go test -race`, builds Linux AMD64/ARM64 e release automatizado por tag `otex-podman/v*`.
- Documentação de instalação, permissões mínimas, segurança, contrato e rollback.

### Security

- Verificação TLS habilitada por padrão; `insecure_skip_verify` requer opt-in.
- Nenhuma credencial é gravada no código ou no arquivo de configuração.

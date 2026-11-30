# otex-podman

Exporter Go completo para **Podman**. Faz parte da coleção OTEX de exporters independentes e entrega telemetria normalizada para os backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON sem exigir Python, Bash, Node.js, Rust ou o binário `zabbix_sender` em runtime. Os adapters vêm do SDK Go compartilhado.

- **Versão:** `0.2.0`
- **Contrato:** [`podman.inventory.v2.0.0`](contract/README.md)
- **Runtime:** binário estático Linux AMD64/ARM64
- **Go mínimo:** 1.23
- **SDK Go:** `github.com/rsdenck/otex/sdk/go` `0.1.0`
- **API Podman suportada:** `/v6.0.0/libpod` (configurável via `api_version`)

## 1. O que é coletado

| Área | Dados |
| --- | --- |
| Disponibilidade | `/_ping`, contagem de endpoints falhos, status `ok`/`degraded` |
| Versão | `/version`: build, API, SO, arquitetura, kernel e flag experimental |
| Host | `/info`, storage, load average e uptime de `/proc` |
| Containers | estado, exit code, restarts, health, runtime, privilégio, limites, montagens, portas e redes |
| Stats agregados | CPU, memória, PIDs, uptime, block I/O, rede agregada e por interface |
| Stats detalhados | `/containers/{id}/stats?stream=false`: CPU por core, throttling, cache/RSS/swap, failcnt, Pids e rede detalhada |
| Logs de container | stdout/stderr via `/containers/{id}/logs`, com `tail`, limite de bytes e remoção de valores que parecem segredos |
| Processos de container | `/containers/{id}/top`: PID, PPID, CPU, memória, tempo e nome do comando |
| Mudanças no filesystem | `/containers/{id}/changes`: contagem por tipo e caminho agrupado em `path_bucket` |
| Pods | list, inspect, stats e top (processos do pod) |
| Imagens | list, inspect e histórico de camadas |
| Volumes | list e inspect (mountpoint, status, opções, rótulos e uso) |
| Redes | list, inspect e subredes com gateway |
| Storage | imagens, camadas, volumes e bytes usados via `/system/df` |
| Eventos | `/events?stream=false`, janelas por tipo/ação e registros de log |
| Segredos e configurações | somente metadados de `/secrets/json` e `/configs/json`; nenhum valor é exportado |
| Observabilidade do coletor | um span `collect.<nome>` por coletor, com duração e falha |

Falhas parciais são preservadas: se `/containers/stats` falhar, os demais dados ainda são exportados e o host passa a `status=degraded` com `endpoint_failures`.

## 2. Arquitetura

```text
Podman REST API
     │  client: TLS, token, timeout, retry/backoff, cache, context
     ▼
collector (mais de 20 coletores independentes)
     │  contract.Batch validado com observations, discoveries, logs e traces
     ▼
adapters do SDK Go (adapters desacoplados)
     ├── zabbix       sender protocol em Go puro
     ├── otlp         OTLP/HTTP JSON de métricas (/v1/metrics)
     ├── otlp_logs    OTLP/HTTP JSON de logs (/v1/logs)
     ├── otlp_traces  OTLP/HTTP JSON de traces (/v1/traces)
     ├── prometheus   text exposition
     ├── http         POST de JSON normalizado, com X-OTEX-Signal
     └── json         stdout ou arquivo, com suporte a NDJSON
```

O exporter publica apenas o contrato versionado. Ele é consumido de forma independente pelos backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON, sem depender da configuração interna de nenhum deles.

## 3. Build e execução

```bash
cd podman
go test -race ./...
go build -o podman-exporter ./cmd/podman-exporter

./podman-exporter -version
./podman-exporter -config examples/config.json -once
```

Variáveis de ambiente úteis:

| Variável | Finalidade |
| --- | --- |
| `OTEX_PODMAN_CONFIG` | caminho padrão do arquivo de configuração |
| `OTEX_PODMAN_ENDPOINT` | substitui `endpoint` |
| `OTEX_PODMAN_API_VERSION` | substitui `api_version` |
| `OTEX_PODMAN_HOST` | substitui `host_name` |
| `OTEX_PODMAN_LOG_LEVEL` | substitui `log_level` |
| `OTEX_PODMAN_INTERVAL_SECONDS` | substitui `interval_seconds` |
| `OTEX_PODMAN_TIMEOUT_SECONDS` | substitui `timeout_seconds` |
| `OTEX_PODMAN_TOKEN` | token bearer quando a API exigir autenticação |
| `OTEX_PODMAN_TOKEN_ENV` | nome da variável que contém o token |
| `OTEX_PODMAN_TOKEN_FILE` | arquivo contendo o token (alternativa à env var) |
| `OTEX_PODMAN_LOG_TAIL` | substitui `collectors.log_tail_lines` |
| `OTEX_PODMAN_LOG_MAX_BYTES` | substitui `collectors.log_max_bytes` |
| `OTEX_PODMAN_ZABBIX_SERVER` | substitui `exporters.zabbix.server` |
| `OTEX_PODMAN_ZABBIX_ENABLED` | `true`/`false` para habilitar o adapter Zabbix |

Flags:

```text
-config string   arquivo de configuração JSON
-once            coleta/exporta um lote e encerra
-version         imprime versão do módulo e do contrato
```

## 4. Configuração

Copie [`examples/config.json`](examples/config.json) e ajuste. Nos defaults do código nenhum exporter é habilitado; no exemplo, apenas `zabbix` está habilitado e os demais ficam desligados. Nenhum segredo é gravado no JSON e `tls.insecure_skip_verify` é `false` por padrão.

### Endpoint

| Formato | Uso típico |
| --- | --- |
| `unix:///run/podman/podman.sock` | rootful, padrão |
| `unix:///run/user/1000/podman/podman.sock` | rootless |
| `tcp://127.0.0.1:8899` | API TCP local sem TLS |
| `https://podman.example:8899` | API TCP remota com TLS |

### Coletores

| Campo em `collectors` | Padrão | Função |
| --- | --- | --- |
| `version` | `true` | `/version` com detalhes do build |
| `info` | `true` | `/info` com versão, host e contagens |
| `host_proc` | `true` | load average e uptime de `/proc` |
| `system_df` | `true` | storage de `/system/df` |
| `containers` | `true` | lista de containers |
| `stats` | `true` | `/containers/stats` agregado |
| `inspect` | `true` | detalhes de containers em `/containers/{id}/json` |
| `inspect_max_per_cycle` | `50` | limite de inspeções detalhadas por ciclo |
| `container_stats` | `true` | stats completo por container |
| `container_logs` | `false` | stdout/stderr por container, com redaction |
| `log_tail_lines` | `100` | últimas linhas pedidas em cada leitura de log |
| `log_max_bytes` | `1048576` | limite de bytes por leitura de log |
| `container_top` | `true` | processos de cada container |
| `top_pids` | `10` | limite de processos por `top` |
| `container_changes` | `true` | mudanças no filesystem de cada container |
| `pods` | `true` | lista de pods |
| `pod_inspect` | `true` | detalhes de pods |
| `pod_stats` | `true` | stats de pods |
| `pod_top` | `true` | processos de pods |
| `images` | `true` | lista de imagens |
| `image_inspect` | `true` | detalhes de imagens |
| `image_history` | `false` | histórico de camadas das imagens |
| `volumes` | `true` | lista de volumes |
| `volume_inspect` | `true` | detalhes de volumes |
| `networks` | `true` | lista de redes |
| `network_inspect` | `true` | detalhes de redes e subredes |
| `events` | `true` | eventos desde `event_lookback_seconds` |
| `event_lookback_seconds` | `300` | janela inicial de consulta de eventos |
| `secrets` | `true` | metadados de segredos |
| `configs` | `true` | metadados de configurações |

Use `filters.container_name_include/exclude` e `filters.pod_name_include/exclude` para limitar a cardinalidade em ambientes grandes.

### Permissões mínimas

- **Unix socket rootless:** o usuário do exporter precisa de acesso de leitura/escrita ao socket do usuário.
- **Unix socket rootful:** usar um usuário dedicado no grupo dono do socket ou executar o exporter como `root` apenas se não houver alternativa.
- **API TCP:** token somente com escopo de leitura (`view`) quando suportado; certificado de cliente mTLS quando exigido.
- **`/proc/loadavg` e `/proc/uptime`:** leitura mundial em Linux; desabilite `collectors.host_proc` se não desejar esses dados.
- **Containers:** `inspect`, `stats`, `logs`, `top` e `changes` exigem permissão de leitura na API; `container_logs` deve ser habilitado apenas quando a leitura de stdout/stderr for necessária.
- **Arquivo de configuração:** `0600`, sem tokens.
- **Arquivo de token:** `0600`, fora do controle de versão.

### Exporters

| Adapter | Configuração mínima | Observação |
| --- | --- | --- |
| `zabbix` | `server`, `host`, `enabled` | protocolo sender na porta 10051; `tls=true` habilita TLS com verificação |
| `otlp` | `enabled`, `endpoint` | métricas em `POST /v1/metrics` |
| `otlp_logs` | `enabled`, `endpoint` | registros em `POST /v1/logs` |
| `otlp_traces` | `enabled`, `endpoint` | spans em `POST /v1/traces` |
| `prometheus` | `listen`, `path` | última janela coletada em texto Prometheus |
| `http` | `url` | JSON normalizado, com `X-OTEX-Signal` por sinal e headers configuráveis |
| `json` | `path` | `stdout` ou arquivo; `ndjson=true` ativa uma linha por sinal |

O sufixo `/v1/<sinal>` é acrescentado automaticamente quando o endpoint termina apenas na base do coletor OTLP.

## 5. Exemplo de uso com Zabbix APM

1. Habilite `exporters.zabbix` (protocolo sender em Go) ou `exporters.otlp` apontando para o endpoint OTLP do Zabbix APM.
2. Configure `host_name` com o host que receberá os dados no Zabbix.
3. As séries chegam com chaves estáveis: `podman.<entity>.<métrica>[<id>]`.
4. Listas de entidades são publicadas como `podman.<entity>.discovery`.
5. Para enviar logs e traces ao backend, habilite `otlp_logs` e `otlp_traces` com endpoints próprios.

Chaves, tipos de sinal, unidades, entidades e registros são documentados em [`contract/README.md`](contract/README.md).

## 6. Segurança e confiabilidade

- TLS com verificação por padrão; `insecure_skip_verify` requer opt-in explícito.
- CA e certificado de cliente configuráveis por arquivo.
- Token lido somente de env var ou arquivo, nunca do JSON.
- Logs de container passam por remoção de padrões `password`, `passwd`, `token`, `secret`, `api_key` e de cabeçalhos `Authorization: Bearer`; caracteres de controle são removidos e linhas são limitadas a 4096 bytes.
- Limites `log_tail_lines`, `log_max_bytes`, `top_pids`, `inspect_max_per_cycle` e `event_lookback_seconds` controlam volume e exposição.
- `secrets` e `configs` exportam apenas metadados: nome, timestamps e quantidade de rótulos. Nenhum valor é lido para o lote.
- Timeout por requisição, cancelamento por `context`, sinais `SIGINT`/`SIGTERM`.
- Retry com backoff, jitter e `Retry-After`; erros `4xx` não são repetidos.
- Cache em memória para endpoints de baixa volatilidade.
- Logs estruturados via `log/slog` e spans por coletor.
- Validação do lote antes da exportação, inclusive dos sinais de log e trace.

## 7. Testes

```bash
go test -race ./...
go vet ./...
```

Os testes cobrem:

- validação e merge do contrato, incluindo logs e traces;
- carregamento de configuração, env overrides e segredos;
- cliente HTTP/TLS/token/retry/cache/cancelamento;
- todos os coletores com API mockada;
- falha parcial, filtros de discovery e limites de coleta;
- redaction de logs e geração de spans;
- adapters Zabbix, OTLP (métricas, logs e traces), Prometheus, HTTP e JSON.

## 8. Limitações conhecidas

- OTLP/gRPC não é implementado diretamente; use um OTel Collector.
- `started_at_timestamp` e `created_timestamp` são emitidos como valores numéricos quando a API fornece números; strings RFC3339 são ignoradas para evitar parse dependente de versão.
- `/proc` é específico de Linux; em outros sistemas essas métricas simplesmente não aparecem.
- A remoção de segredos em logs é baseada em padrões comuns; não substitui revisão de dados sensíveis na origem.
- O exporter não executa comandos `podman` externos.
- Releases são versionadas de forma independente dos demais módulos OTEX.

## 9. Release

Tags seguem o padrão `podman/vX.Y.Z` (atual: `podman/v0.2.0`). Cada release publica:

- changelog e release notes;
- binários `podman-exporter-linux-amd64` e `podman-exporter-linux-arm64`;
- `checksums.txt` (SHA-256);
- versão do contrato e versões suportadas da API Podman.

Rollback: substitua o binário pela tag anterior (`podman/v0.1.0`) e ajuste os consumidores para o contrato `podman.inventory.v1.0.0`, já que a passagem para `v2.0.0` é uma mudança `MAJOR`.

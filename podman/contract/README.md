# Contrato de telemetria — `podman.inventory.v2.0.0`

Este documento é a fonte canônica do contrato entre `otex-podman` e qualquer consumidor: OTLP, Zabbix APM, Coroot, Prometheus e pipelines HTTP/JSON. O contrato é versionado com SemVer e é independente de backend.

- **Versão do contrato:** `2.0.0`
- **Identificador estável:** `podman.inventory.v2.0.0`
- **Versão do módulo:** `0.2.0`
- **SDK Go:** `github.com/rsdenck/otex/sdk/go` `0.1.0`
- **Frequência padrão:** 60 s (`interval_seconds`)
- **Cache padrão:** 30 s para endpoints de baixa volatilidade (`/version`, `/info`, `/images/json`, `/volumes/json`, `/networks/json`, `/system/df`, `/containers/{id}/json`)
- **Semântica de compatibilidade:** `MAJOR` muda a forma do lote; `MINOR` adiciona campos ou métricas sem quebrar consumidores; `PATCH` corrige sem alterar a forma.

## 1. Formato do lote

```json
{
  "source": "otex-podman",
  "contract_version": "podman.inventory.v2.0.0",
  "timestamp": 1796000000,
  "timestamp_ns": 1796000000123456789,
  "observations": [
    {
      "entity": "container",
      "id": "abc123",
      "name": "web",
      "timestamp": 1796000000,
      "timestamp_ns": 1796000000123456789,
      "source": "otex-podman",
      "contract_version": "podman.inventory.v2.0.0",
      "status": "running",
      "error": "",
      "labels": { "context": "podman-node", "image": "alpine:latest", "pod_id": "pod1" },
      "metrics": {
        "cpu_percent": { "name": "cpu_percent", "type": "gauge", "unit": "percent", "value": 1.5 }
      }
    }
  ],
  "discoveries": [
    {
      "name": "container",
      "data": [{ "id": "abc123", "name": "web", "pod_id": "pod1", "pod_name": "mypod" }]
    }
  ],
  "logs": [
    {
      "entity": "container_log",
      "id": "abc123",
      "timestamp": 1796000000,
      "timestamp_ns": 1796000000123456789,
      "severity": "WARN",
      "severity_number": 9,
      "body": "retrying upstream connection",
      "source": "otex-podman",
      "contract_version": "podman.inventory.v2.0.0",
      "attributes": { "container_name": "web" }
    }
  ],
  "traces": [
    {
      "trace_id": "1a2b3c4d5e6f708192a3b4c5d6e7f809",
      "span_id": "0a1b2c3d4e5f6071",
      "name": "collect.containers",
      "kind": "INTERNAL",
      "start_timestamp_ns": 1796000000123456789,
      "end_timestamp_ns": 1796000000456789123,
      "source": "otex-podman",
      "contract_version": "podman.inventory.v2.0.0",
      "status_code": "STATUS_CODE_OK",
      "attributes": { "collector": "containers" }
    }
  ]
}
```

### Regras obrigatórias

1. `source` é sempre `otex-podman`.
2. `contract_version` é sempre `podman.inventory.v2.0.0`, inclusive em cada registro de log e cada span.
3. `entity + id` identifica uma observação de forma única dentro do lote.
4. Nomes de métricas usam `snake_case`: `[a-z][a-z0-9_]*`.
5. Valores permitidos: `string`, `bool`, `int`, `int64` e `float64`. `NaN` é proibido.
6. `labels` e `discovery.data` contêm apenas identificadores de baixa cardinalidade.
7. Registros de log exigem `timestamp_ns`, `body` não vazio, `severity` e `severity_number` (`5` DEBUG, `9` INFO/WARN, `13` ERROR, `17` FATAL).
8. Spans exigem `trace_id`, `span_id`, `name` e `end_timestamp_ns >= start_timestamp_ns`; falhas usam `STATUS_CODE_ERROR` com mensagem curta.
9. Strings de erro são truncadas na origem e nunca contêm credenciais.
10. `Batch.Validate()` do SDK valida observações, descobertas, logs e traces antes de qualquer exportação. `LogBatch` e `TraceBatch` validam sinais isolados.

## 2. Entidades

| Entity | ID | Descrição |
| --- | --- | --- |
| `host` | `host` | Nó Podman, disponibilidade da API e capacidade de storage |
| `container` | Container ID | Estado, saúde, recursos, rede agregada e contadores de `top`/`changes` |
| `container_interface` | `<container_id>/<interface>` | Rede por interface, agregada e detalhada |
| `container_process` | `<container_id>/<pid>` | Processos retornados por `/containers/{id}/top` |
| `pod` | Pod ID | Estado, configuração e recursos do pod |
| `pod_process` | `<pod_id>/<pid>` | Processos retornados por `/pods/{id}/top` |
| `image` | Image ID | Imagens locais, inspect e histórico |
| `volume` | Nome do volume | Volumes locais e metadados de inspect |
| `network` | Network ID | Redes Podman e metadados de inspect |
| `event` | `event` | Contadores de eventos; cada evento também gera um registro de log com id `<tipo>/<ação>` |
| `secret` | Nome do segredo | Somente metadados do segredo |
| `config` | Nome da configuração | Somente metadados da configuração |

Logs de stdout/stderr usam a entidade de sinal `container_log` com o ID do container; logs de eventos usam a entidade `event`. Esses sinais não são duplicados em `observations`.

## 3. Estados e códigos

### `host.status`

| Valor | Significado |
| --- | --- |
| `ok` | Todos os endpoints habilitados responderam |
| `degraded` | Pelo menos um endpoint falhou; dados parciais foram preservados |

`api_available` é `1` quando `/_ping` responde `OK`, caso contrário `0`. `endpoint_failures` conta a quantidade de coletores com falha no ciclo. `api_error` reúne as falhas em uma string curta.

### `container.state_code`

| Estado Podman | Código |
| --- | --- |
| `running` | 1 |
| `exited` / `stopped` | 2 |
| `paused` | 3 |
| `created` | 4 |
| `dead` | 5 |
| desconhecido | 0 |

### `health_status_code`

| Saúde | Código |
| --- | --- |
| `healthy` | 1 |
| `unhealthy` | 2 |
| `none` / vazio | 3 |
| desconhecido | 0 |

### Erros de API

O cliente usa `APIError` com `status_code`, `method`, `path` e corpo truncado. Retry com backoff exponencial e jitter é aplicado a erros de rede, `429` e `5xx`. Erros `4xx` (exceto `429`) não são repetidos. `Retry-After` é respeitado em `429`. Falhas em um coletor geram um span com `STATUS_CODE_ERROR` e não descartam as demais observações.

## 4. Catálogo de métricas

### `host`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `api_available` | gauge | boolean | `/_ping` |
| `api_error` | info | string | agregação de falhas |
| `endpoint_failures` | gauge | count | agregação de falhas |
| `podman_version` | info | string | `/info` |
| `podman_api_version` | info | string | `/info` |
| `podman_build_version` | info | string | `/version` |
| `podman_min_api_version` | info | string | `/version` |
| `podman_git_commit` | info | string | `/version` |
| `podman_go_version` | info | string | `/version` |
| `podman_build_time` | info | string | `/version` |
| `podman_experimental` | gauge | boolean | `/version` |
| `os_name` | info | string | `/info` |
| `os_arch` | info | string | `/info` |
| `podman_os` | info | string | `/version` |
| `podman_arch` | info | string | `/version` |
| `podman_kernel_version` | info | string | `/version` |
| `graph_driver` | info | string | `/info` |
| `cpus_total` | gauge | count | `/info` |
| `cpu_user_percent` | gauge | percent | `/info` |
| `cpu_system_percent` | gauge | percent | `/info` |
| `cpu_idle_percent` | gauge | percent | `/info` |
| `memory_total_bytes` | gauge | bytes | `/info` |
| `memory_free_bytes` | gauge | bytes | `/info` |
| `memory_used_bytes` | gauge | bytes | calculado |
| `memory_used_percent` | gauge | percent | calculado |
| `swap_total_bytes` | gauge | bytes | `/info` |
| `swap_free_bytes` | gauge | bytes | `/info` |
| `swap_used_bytes` | gauge | bytes | calculado |
| `containers_total` | gauge | count | `/info` ou `/system/df` |
| `containers_running` | gauge | count | `/info` |
| `containers_paused` | gauge | count | `/info` |
| `containers_stopped` | gauge | count | `/info` |
| `images_total` | gauge | count | `/info` ou `/system/df` |
| `storage_total_bytes` | gauge | bytes | `/info` |
| `storage_used_bytes` | gauge | bytes | `/info` |
| `images_size_bytes` | gauge | bytes | `/system/df` |
| `layers_total` | gauge | count | `/system/df` |
| `volumes_total` | gauge | count | `/system/df` |
| `load_average_1m` | gauge | load | `/proc/loadavg` |
| `load_average_5m` | gauge | load | `/proc/loadavg` |
| `load_average_15m` | gauge | load | `/proc/loadavg` |
| `uptime_seconds` | gauge | seconds | `/proc/uptime` |

### `container`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `state_code` | gauge | enum | `/containers/json` |
| `exit_code` | gauge | count | `/containers/json` |
| `restarts` | gauge | count | `/containers/json` |
| `created_timestamp` | gauge | seconds | `/containers/json` |
| `started_at_timestamp` | gauge | seconds | `/containers/json` |
| `exited` | gauge | boolean | `/containers/json` |
| `is_infra` | gauge | boolean | `/containers/json` |
| `ports_total` | gauge | count | `/containers/json` |
| `mounts_total` | gauge | count | `/containers/json` |
| `networks_total` | gauge | count | `/containers/json` |
| `health_status_code` | gauge | enum | `/containers/{id}/json` |
| `health_status` | info | string | `/containers/{id}/json` |
| `health_failing_streak` | gauge | count | `/containers/{id}/json` |
| `restart_policy` | info | string | `/containers/{id}/json` |
| `runtime` | info | string | `/containers/{id}/json` |
| `privileged` | gauge | boolean | `/containers/{id}/json` |
| `memory_limit_bytes` | gauge | bytes | inspect ou `/containers/stats` |
| `cpu_shares` | gauge | count | `/containers/{id}/json` |
| `inspect_ports_total` | gauge | count | `/containers/{id}/json` |
| `cpu_percent` | gauge | percent | `/containers/stats` |
| `memory_usage_bytes` | gauge | bytes | `/containers/stats` |
| `memory_percent` | gauge | percent | `/containers/stats` |
| `processes` | gauge | count | `/containers/stats` |
| `uptime_seconds` | gauge | seconds | `/containers/stats` |
| `block_input_bytes` | gauge | bytes | `/containers/stats` |
| `block_output_bytes` | gauge | bytes | `/containers/stats` |
| `network_rx_bytes` | gauge | bytes | soma das interfaces |
| `network_tx_bytes` | gauge | bytes | soma das interfaces |
| `network_rx_errors` | gauge | count | soma das interfaces |
| `network_tx_errors` | gauge | count | soma das interfaces |
| `network_rx_dropped` | gauge | count | soma das interfaces |
| `network_tx_dropped` | gauge | count | soma das interfaces |
| `network_rx_packets` | gauge | count | soma das interfaces |
| `network_tx_packets` | gauge | count | soma das interfaces |
| `cpu_total_usage_ns` | gauge | nanoseconds | `/containers/{id}/stats` |
| `cpu_system_usage_ns` | gauge | nanoseconds | `/containers/{id}/stats` |
| `cpu_online_count` | gauge | count | `/containers/{id}/stats` |
| `cpu_throttling_periods` | counter | count | `/containers/{id}/stats` |
| `cpu_throttled_periods` | counter | count | `/containers/{id}/stats` |
| `cpu_throttled_time_ns` | counter | nanoseconds | `/containers/{id}/stats` |
| `cpu_core_<n>_usage_ns` | counter | nanoseconds | `/containers/{id}/stats` |
| `memory_cache_bytes` | gauge | bytes | `/containers/{id}/stats` |
| `memory_rss_bytes` | gauge | bytes | `/containers/{id}/stats` |
| `memory_max_usage_bytes` | gauge | bytes | `/containers/{id}/stats` |
| `memory_swap_bytes` | gauge | bytes | `/containers/{id}/stats` |
| `memory_failures` | counter | count | `/containers/{id}/stats` |
| `pids_current` | gauge | count | `/containers/{id}/stats` |
| `network_rx_bytes_detailed` | counter | bytes | `/containers/{id}/stats` |
| `network_tx_bytes_detailed` | counter | bytes | `/containers/{id}/stats` |
| `top_processes` | gauge | count | `/containers/{id}/top` |
| `fs_changes_total` | gauge | count | `/containers/{id}/changes` |
| `fs_changes_modified` | gauge | count | `/containers/{id}/changes` |
| `fs_changes_added` | gauge | count | `/containers/{id}/changes` |
| `fs_changes_deleted` | gauge | count | `/containers/{id}/changes` |

### Demais entidades

| Entity | Métricas (tipo/unidade) |
| --- | --- |
| `container_interface` | `rx_bytes`, `tx_bytes` (gauge/bytes); `rx_errors`, `tx_errors`, `rx_dropped`, `tx_dropped`, `rx_packets`, `tx_packets` (gauge/count); `rx_bytes_detailed`, `tx_bytes_detailed` (counter/bytes); `rx_packets_detailed`, `tx_packets_detailed` (counter/count); rótulo `container_id` |
| `container_process` | `cpu_percent` (gauge/percent), `memory_percent` (gauge/percent), `parent_pid` (gauge/count), `elapsed_seconds` (gauge/seconds); rótulo `container_id` |
| `pod` | `created_timestamp` (gauge/seconds), `infra_containers` (gauge/boolean), `containers_total`, `restarts_total` (gauge/count), `namespace` (info/string), `cgroup_parent`, `runtime`, `hostname` (info/string), `exit_code`, `infra_containers`, `dns_servers`, `dns_searches`, `networks_total`, `mounts_total`, `labels_total`, `security_opts_total` (gauge/count), `cpu_total_usage_ns`, `cpu_system_usage_ns` (gauge/nanoseconds), `memory_usage_bytes`, `memory_limit_bytes` (gauge/bytes), `network_rx_bytes`, `network_tx_bytes` (counter/bytes), `top_processes` (gauge/count) |
| `pod_process` | `cpu_percent` (gauge/percent), `memory_percent` (gauge/percent), `parent_pid` (gauge/count), `elapsed_seconds` (gauge/seconds); rótulo `pod_id` |
| `image` | `size_bytes` (gauge/bytes), `created_timestamp` (gauge/seconds), `architecture`, `os`, `author` (info/string), `layers_total`, `config_env_keys`, `exposed_ports`, `config_labels`, `entrypoint_total`, `cmd_total` (gauge/count), `history_layers`, `history_non_empty_layers` (gauge/count), `history_layer_size_bytes` (gauge/bytes) |
| `volume` | `driver`, `scope` (info/string), `mountpoint`, `status` (info/string), `options_total`, `labels_total`, `used_by_total` (gauge/count) |
| `network` | `internal` (gauge/boolean), `containers_total` (gauge/count), `driver`, `ipam_driver` (info/string), `ipv6_enabled`, `dns_enabled` (gauge/boolean), `options_total`, `labels_total`, `routes_total`, `subnets_total` (gauge/count) |
| `event` | `events_total` (gauge/count) e `events_<tipo>_<acao>` (gauge/count) para cada par observado |
| `secret` | `created_timestamp`, `updated_timestamp` (gauge/seconds), `labels_total` (gauge/count) |
| `config` | `created_timestamp`, `updated_timestamp` (gauge/seconds), `labels_total` (gauge/count) |

Séries ausentes são omitidas, nunca inventadas. Campos de configuração de imagem, por exemplo, são contados; valores de `Env`, `Cmd` e rótulos não são publicados.

## 5. Logs e traces no lote

| Sinal | Conteúdo | Configuração |
| --- | --- | --- |
| Logs | stdout/stderr de containers (`container_log`), eventos (`event`) e avisos de truncate | `collectors.container_logs`, `log_tail_lines`, `log_max_bytes`, `collectors.events` |
| Traces | um span `collect.<nome>` por coletor, com duração, atributo `collector` e status de erro | gerado automaticamente a cada ciclo |

A lista `logs` contém `LogRecord` com `entity`, `id`, timestamps em segundos e nanossegundos, severidade textual e numérica, corpo e atributos de baixa cardinalidade. A lista `traces` contém `TraceSpan` com IDs hexadecimais, nome, tipo `INTERNAL`, tempos de início/fim e `status_code`. Um ciclo com falha parcial mantém `host.status=degraded` e marca o span correspondente como `STATUS_CODE_ERROR`.

Textos de log passam por remoção de padrões de credenciais (`password`, `passwd`, `token`, `secret`, `api_key`, `Authorization: Bearer`), caracteres de controle são removidos e cada linha é limitada a 4096 bytes. Nenhum valor de segredo ou configuração é publicado.

## 6. Descoberta de entidades

Todas as linhas usam chaves neutras e identificadores de baixa cardinalidade. Cada backend decide como representar a lista: rótulos em séries OTLP/Prometheus, campos em um lote HTTP/JSON ou outro formato próprio.

| Nome | Chaves | Cardinalidade controlada por |
| --- | --- | --- |
| `container` | `id`, `name`, `pod_id`, `pod_name`, `image`, `state` | `container_name_include/exclude` |
| `mount` | `container_id`, `container_name`, `destination`, `type` | `inspect_max_per_cycle` e filtro de container |
| `container_interface` | `container_id`, `interface` | interfaces presentes em `/containers/stats` |
| `container_process` | `container_id`, `pid` | `top_pids` e `inspect_max_per_cycle` |
| `container_fs_change` | `container_id`, `kind`, `path_bucket` | `inspect_max_per_cycle` e agrupamento do caminho |
| `pod` | `id`, `name`, `namespace` | `pod_name_include/exclude` |
| `pod_process` | `pod_id`, `pid` | `top_pids` e `inspect_max_per_cycle` |
| `image` | `id`, `tag` | nenhuma tag arbitrária é emitida |
| `volume` | `name`, `driver` | nenhum rótulo livre é emitido |
| `network` | `id`, `name` | `inspect_max_per_cycle` |
| `network_subnet` | `network_id`, `cidr`, `gateway` | subredes presentes no inspect da rede |
| `event` | `type`, `action`, `status` | `event_lookback_seconds` e normalização dos campos |
| `secret` | `name`, `entity` | metadados existentes na API |
| `config` | `name`, `entity` | metadados existentes na API |

`path_bucket` é o primeiro segmento do caminho alterado, normalizado; caminhos completos não são publicados.

## 7. Mapeamento para backends

As chaves abaixo são estáveis e servem de ponte entre o contrato e os backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON. Cada adapter converte a chave e o tipo de sinal para o formato do destino.

| Contrato | Chave estável | Tipo de sinal | Uso nos backends |
| --- | --- | --- | --- |
| `host` + `api_available` | `podman.host.api_available` | gauge (métrica) | série em OTLP/Prometheus, valor numérico em HTTP/JSON |
| `container` + `cpu_percent` + `id=abc` | `podman.container.cpu_percent[abc]` | gauge (métrica) | série com rótulo `id`, valor numérico em HTTP/JSON |
| descoberta `container` | `podman.container.discovery` | labels/lista (identificadores) | atributos de recurso OTLP, rótulos Prometheus, lista em HTTP/JSON |
| `labels` de uma observação | `podman.<entity>.labels` | labels (dimensões) | atributos/rótulos de baixa cardinalidade |
| `error` de uma observação | `podman.<entity>.error` | log/estado | registro estruturado em OTLP ou campo `error` em HTTP/JSON |
| `logs[]` | `logs` em `LogBatch` | log | `POST /v1/logs`, envelope `otex.logs` em JSON/NDJSON |
| `traces[]` | `traces` em `TraceBatch` | trace | `POST /v1/traces`, envelope `otex.traces` em JSON/NDJSON |

Regras de conversão: strings são enviadas como texto; números são formatados sem notação científica; booleanos viram `1`/`0` quando o backend não aceita `bool`. O contexto da observação é preservado em `labels.context` (por padrão `host_name`). O adapter HTTP/JSON separa o lote em três payloads e usa o header `X-OTEX-Signal` com `metrics`, `logs` ou `traces`.

## 8. Política de mudança

A versão `2.0.0` é `MAJOR` em relação à `1.0.0`: o lote passou a transportar `logs` e `traces`, e novas entidades e descobertas foram adicionadas. Consumidores que rejeitam campos desconhecidos devem ser atualizados antes de receber o novo contrato.

- Novas métricas: `MINOR`, desde que não alterem nomes existentes.
- Novos campos opcionais: `MINOR`.
- Remoção/renomeação de métrica, mudança de unidade ou de discovery: `MAJOR`.
- Mudança na forma de `Batch`, `LogBatch` ou `TraceBatch`: `MAJOR`.
- Correção de documentação ou de formatação sem mudança de forma: `PATCH`.
- Toda mudança de contrato exige atualização deste arquivo, testes e release notes.

## 9. Não implementado de propósito

- OTLP/gRPC: use um OTel Collector na frente; o exporter implementa OTLP/HTTP JSON.
- Compressão no protocolo Zabbix sender: não necessária para o volume atual.
- Métricas com nomes arbitrários de imagem/container em rótulos: evitadas para controlar cardinalidade.
- Execução de comandos `podman` externos: o coletor usa apenas a API REST.
- Valores de segredos e configurações: apenas metadados são expostos.
- Coletas de cgroup do host: pertencem ao contrato Linux, não ao contrato Podman.

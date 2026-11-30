# Contrato de telemetria — `podman.inventory.v1.0.0`

Este documento é a fonte canônica do contrato entre `otex-podman` e consumidores (ZT, OpenTelemetry Collector, Prometheus, pipelines HTTP/JSON). O contrato é versionado com SemVer e é independente do Zabbix.

- **Versão do contrato:** `1.0.0`
- **Identificador estável:** `podman.inventory.v1.0.0`
- **Versão do módulo:** `0.1.0`
- **Frequência padrão:** 60 s (`interval_seconds`)
- **Cache padrão:** 30 s para endpoints de baixa volatilidade (`/info`, `/images/json`, `/volumes/json`, `/networks/json`, `/system/df`, `/containers/{id}/json`)
- **SemAntes de compatibilidade:** `MAJOR` quebra o formato; `MINOR` adiciona campos/métricas sem quebrar; `PATCH` corrige sem alterar forma.

## 1. Formato do lote

```json
{
  "source": "otex-podman",
  "contract_version": "podman.inventory.v1.0.0",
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
      "contract_version": "podman.inventory.v1.0.0",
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
  ]
}
```

### Regras obrigatórias

1. `source` é sempre `otex-podman`.
2. `contract_version` é sempre `podman.inventory.v1.0.0`.
3. `entity + id` identifica uma observação de forma única dentro do lote.
4. Nomes de métricas usam `snake_case`: `[a-z][a-z0-9_]*`.
5. Valores permitidos: `string`, `bool`, `int64`, `float64`. `NaN` é proibido.
6. `labels` e `discovery.data` contêm apenas identificadores de baixa cardinalidade.
7. Strings de erro são truncadas na origem e nunca contêm credenciais.
8. Um lote inválido é rejeitado por `Batch.Validate()` antes de qualquer exportação.

## 2. Entidades

| Entity | ID | Descrição |
| --- | --- | --- |
| `host` | `host` | Nó Podman, disponibilidade da API e capacidade de storage |
| `container` | Container ID | Estado, saúde, recursos e rede agregada |
| `container_interface` | `<container_id>/<interface>` | Rede por interface |
| `pod` | Pod ID | Estado e contadores do pod |
| `image` | Image ID | Imagens locais |
| `volume` | Nome do volume | Volumes locais |
| `network` | Network ID | Redes Podman |

## 3. Estados e códigos

### `host.status`

| Valor | Significado |
| --- | --- |
| `ok` | Todos os endpoints habilitados responderam |
| `degraded` | Pelo menos um endpoint falhou; dados parciais foram preservados |

`api_available` é `1` quando `/_ping` responde `OK`, caso contrário `0`. `endpoint_failures` conta a quantidade de coletores com falha no ciclo.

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

O cliente usa `APIError` com `status_code`, `method`, `path` e corpo truncado. Retry com backoff exponencial e jitter é aplicado a erros de rede, `429` e `5xx`. Erros `4xx` (exceto `429`) não são repetidos. `Retry-After` é respeitado em `429`.

## 4. Catálogo de métricas

### `host`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `api_available` | gauge | boolean | `/_ping` |
| `api_error` | info | string | agregação de falhas |
| `endpoint_failures` | gauge | count | agregação de falhas |
| `podman_version` | info | string | `/info` |
| `podman_api_version` | info | string | `/info` |
| `os_name` | info | string | `/info` |
| `os_arch` | info | string | `/info` |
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

### Demais entidades

| Entity | Métricas (tipo/unidade) |
| --- | --- |
| `container_interface` | `rx_bytes`, `tx_bytes` (gauge/bytes); `rx_errors`, `tx_errors`, `rx_dropped`, `tx_dropped` (gauge/count) |
| `pod` | `created_timestamp` (gauge/seconds), `infra_containers` (gauge/boolean), `containers_total`, `restarts_total` (gauge/count), `namespace` (info/string) |
| `image` | `size_bytes` (gauge/bytes), `created_timestamp` (gauge/seconds) |
| `volume` | `driver`, `scope` (info/string) |
| `network` | `internal` (gauge/boolean), `containers_total` (gauge/count) |

## 5. Discovery

Todas as linhas usam chaves neutras. O adapter Zabbix converte `id` em `{#PODMAN.ID}`, `pod_name` em `{#PODMAN.POD_NAME}` etc.

| Nome | Chaves | Cardinalidade controlada por |
| --- | --- | --- |
| `container` | `id`, `name`, `pod_id`, `pod_name`, `image`, `state` | `container_name_include/exclude` |
| `mount` | `container_id`, `container_name`, `destination`, `type` | `inspect_max_per_cycle` e filtro de container |
| `container_interface` | `container_id`, `interface` | interfaces presentes em `/containers/stats` |
| `pod` | `id`, `name`, `namespace` | `pod_name_include/exclude` |
| `image` | `id`, `tag` | nenhuma tag arbitrária é emitida |
| `volume` | `name`, `driver` | nenhum rótulo livre é emitido |
| `network` | `id`, `name` | nenhum rótulo livre é emitido |

## 6. Mapeamento para Zabbix

| contrato | chave Zabbix |
| --- | --- |
| `host` + `api_available` | `podman.host.api_available` |
| `container` + `cpu_percent` + `id=abc` | `podman.container.cpu_percent[abc]` |
| discovery `container` | `podman.container.discovery` |

O host do item é `labels.context` (por padrão `host_name`). Strings são enviadas como texto; números são formatados sem notação científica; booleanos viram `1`/`0`.

## 7. Política de mudança

- Novas métricas: `MINOR`, desde que não alterem nomes existentes.
- Novos campos opcionais: `MINOR`.
- Remoção/renomeação de métrica, mudança de unidade ou de discovery: `MAJOR`.
- Correção de documentação ou de formatação sem mudança de forma: `PATCH`.
- Toda mudança de contrato exige atualização deste arquivo, testes e release notes.

## 8. Não implementado de propósito

- OTLP/gRPC: use um OTel Collector na frente; o exporter implementa OTLP/HTTP JSON.
- Compressão no protocolo Zabbix sender: não necessária para o volume atual.
- Métricas com nomes arbitrários de imagem/container em rótulos: evitadas para controlar cardinalidade.
- Execução de comandos `podman` externos: o coletor usa apenas a API REST.

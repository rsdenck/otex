# Contrato de telemetria: `proxmox_ve.inventory.v1.0.0`

Este documento é a fonte canônica do contrato entre `otex-proxmox-ve` e qualquer consumidor: OTLP, Zabbix APM, Coroot, Prometheus e pipelines HTTP/JSON. O contrato é versionado com SemVer e é independente de backend.

- **Versão do contrato:** `1.0.0`
- **Identificador estável:** `proxmox_ve.inventory.v1.0.0`
- **Versão do módulo:** `0.1.0`
- **SDK Go:** `github.com/rsdenck/otex/sdk/go` `0.1.0`
- **Frequência padrão:** 60 s (`interval_seconds`)
- **Cache padrão:** 30 s para endpoints de baixa volatilidade (`/version`, `/cluster/options`, `/cluster/subscription`, `/access/roles`, `/cluster/metrics/server`)
- **Semântica de compatibilidade:** `MAJOR` muda a forma do lote; `MINOR` adiciona campos ou métricas sem quebrar consumidores; `PATCH` corrige sem alterar a forma.

## 1. Formato do lote

```json
{
  "source": "otex-proxmox-ve",
  "contract_version": "proxmox_ve.inventory.v1.0.0",
  "timestamp": 1796000000,
  "timestamp_ns": 1796000000123456789,
  "observations": [
    {
      "entity": "vm",
      "id": "100",
      "name": "vm1",
      "timestamp": 1796000000,
      "timestamp_ns": 1796000000123456789,
      "source": "otex-proxmox-ve",
      "contract_version": "proxmox_ve.inventory.v1.0.0",
      "status": "running",
      "labels": { "context": "pve-node", "node": "pve" },
      "metrics": {
        "cpu_usage": { "name": "cpu_usage", "type": "gauge", "unit": "fraction", "value": 0.25 }
      }
    }
  ],
  "discoveries": [
    {
      "name": "vm",
      "data": [{ "id": "100", "vmid": "100", "name": "vm1", "kind": "qemu", "node": "pve", "status": "running" }]
    }
  ],
  "logs": [
    {
      "entity": "task",
      "id": "UPID:pve:0002:1764000200:replication:root@pam:",
      "timestamp": 1796000000,
      "timestamp_ns": 1796000000123456789,
      "severity": "WARN",
      "severity_number": 9,
      "body": "task finished with status ERROR",
      "source": "otex-proxmox-ve",
      "contract_version": "proxmox_ve.inventory.v1.0.0",
      "attributes": { "node": "pve" }
    }
  ],
  "traces": [
    {
      "trace_id": "1a2b3c4d5e6f708192a3b4c5d6e7f809",
      "span_id": "0a1b2c3d4e5f6071",
      "name": "collect.version",
      "kind": "INTERNAL",
      "start_timestamp_ns": 1796000000123456789,
      "end_timestamp_ns": 1796000000456789123,
      "source": "otex-proxmox-ve",
      "contract_version": "proxmox_ve.inventory.v1.0.0",
      "status_code": "STATUS_CODE_OK",
      "attributes": { "collector": "version" }
    }
  ]
}
```

### Regras obrigatórias

1. `source` é sempre `otex-proxmox-ve`.
2. `contract_version` é sempre `proxmox_ve.inventory.v1.0.0`, inclusive em cada registro de log e cada span.
3. `entity + id` identifica uma observação de forma única dentro do lote.
4. Nomes de métricas usam `snake_case`: `[a-z][a-z0-9_]*`.
5. Valores permitidos: `string`, `bool`, `int`, `int64` e `float64`. `NaN` é proibido.
6. `labels` e `discovery.data` contêm apenas identificadores de baixa cardinalidade.
7. Registros de log exigem `timestamp_ns`, `body` não vazio, `severity` e `severity_number` (`5` DEBUG, `9` INFO/WARN, `13` ERROR, `17` FATAL).
8. Spans exigem `trace_id`, `span_id`, `name` e `end_timestamp_ns >= start_timestamp_ns`; falhas usam `STATUS_CODE_ERROR` com mensagem curta.
9. Strings de erro são truncadas e passam por redaction antes de entrar no lote.
10. `Batch.Validate()` do SDK valida observações, descobertas, logs e traces antes de qualquer exportação.

## 2. Entidades

| Entity | ID | Descrição |
| --- | --- | --- |
| `cluster` | `cluster` | Versão do PVE, quórum, nós, opções, subscription, ACL, ACME, replicação e falhas do coletor |
| `node` | nome do nó | Status, CPU, memória, storage, load average e contadores de tarefas |
| `vm` | vmid | QEMU: recursos, configuração, snapshots e contagens de disco/rede |
| `vm_disk` | `<vmid>/<chave>` | Discos QEMU (`scsi0`, `virtio0`, `ide0`, `sata0`, `nvme0`) |
| `vm_interface` | `<vmid>/<chave>` | Interfaces QEMU e LXC (`net0`, `net1`, ...), sem endereços IP |
| `container` | vmid | LXC: recursos, configuração, snapshots e contagens de disco/rede |
| `container_disk` | `<vmid>/<chave>` | `rootfs` e `mp<n>` de containers |
| `storage` | `<node>/<storage>` ou `storage/<id>` | Storage por nó e recursos do cluster |
| `network` | `<node>/<iface>` | Interfaces de rede dos nós |
| `disk` | `<node>/<id>` | Discos físicos listados por nó |
| `task` | UPID | Tarefas do nó, com status e janelas de início/fim |
| `backup` | volid ou id do job | Arquivos `vzdump` e jobs de backup do cluster |
| `ha_resource` | sid | Recursos HA, estado e limites de relocate/restart |
| `firewall_rule` | `rule/<pos>` | Regras de firewall do cluster, sem endereços ou comentários |
| `user_metadata` | userid | Somente metadados de usuários: `enable`, `expiry`, `key_count` |
| `role` | roleid | Papéis, contagem de privilégios e flags |
| `certificate` | filename | Certificados do cluster: tipo e janelas de validade |
| `metric_server` | tipo normalizado | Servidores de métricas do cluster, sem host ou credenciais |

Logs usam entidades de sinal `task`, `snapshot` e `collector`. Esses registros não duplicam observações.

## 3. Estados e códigos

### `cluster.status`

| Valor | Significado |
| --- | --- |
| `ok` | Todos os endpoints habilitados responderam |
| `degraded` | Pelo menos um endpoint falhou; dados parciais foram preservados |

`api_available` é `1` quando `/version` responde, caso contrário `0`. `collector_failures` conta a quantidade de coletores com falha no ciclo. `collector_error` reúne as falhas em uma string curta e redacionada.

### Erros de API

O cliente usa `APIError` com `status_code`, `method`, `path` e corpo truncado e redacionado. Retry com backoff exponencial e jitter é aplicado a erros de rede, `429` e `5xx`. Erros `4xx` (exceto `429`) não são repetidos. `Retry-After` é respeitado em `429`. Falhas em um coletor geram um span com `STATUS_CODE_ERROR` e não descartam as demais observações.

## 4. Catálogo de métricas

### `cluster`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `api_available` | gauge | boolean | `/version` |
| `collector_failures` | gauge | count | agregação de falhas |
| `collector_error` | info | string | agregação de falhas redacionadas |
| `pve_version`, `pve_release`, `pve_repoid` | info | string | `/version` |
| `pve_cors_enabled` | gauge | boolean | `/version` |
| `cluster_name`, `cluster_id` | info | string | `/cluster/status` |
| `cluster_version`, `nodes_total`, `nodes_online` | gauge | count | `/cluster/status` |
| `quorate` | gauge | boolean | `/cluster/status` |
| `acl_entries_total`, `acl_paths_total` | gauge | count | `/access/acl` |
| `acme_plugins_total`, `acme_plugins_disabled` | gauge | count | `/cluster/acme/plugins` |
| `cluster_options_total`, `cluster_next_id`, `cluster_max_workers` | gauge | count | `/cluster/options` |
| `subscription_status`, `subscription_level` | info | string | `/cluster/subscription` |
| `subscription_active` | gauge | boolean | `/cluster/subscription` |
| `subscription_next_due`, `subscription_last_check` | gauge | seconds | `/cluster/subscription` |
| `replication_jobs_total`, `replication_jobs_disabled` | gauge | count | `/cluster/replication` |

A chave de subscription e qualquer valor de proxy configurado em `/cluster/options` não são publicados.

### `node`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `cpus`, `tasks_total`, `tasks_failed` | gauge | count | `/nodes`, `/nodes/{node}/tasks` |
| `memory_total_bytes`, `memory_used_bytes`, `memory_free_bytes` | gauge | bytes | `/nodes`, `/nodes/{node}/status` |
| `disk_total_bytes`, `disk_used_bytes` | gauge | bytes | `/nodes`, `/nodes/{node}/status` |
| `rootfs_total_bytes`, `rootfs_used_bytes`, `rootfs_free_bytes` | gauge | bytes | `/nodes/{node}/status` |
| `swap_total_bytes`, `swap_used_bytes`, `swap_free_bytes` | gauge | bytes | `/nodes/{node}/status` |
| `uptime_seconds` | gauge | seconds | `/nodes`, `/nodes/{node}/status` |
| `cpu_usage`, `iowait`, `idle` | gauge | fraction | `/nodes/{node}/status` |
| `load_average_1m`, `load_average_5m`, `load_average_15m` | gauge | load | `/nodes/{node}/status` |
| `pve_version` | info | string | `/nodes/{node}/status` |
| `level` | gauge | boolean | `/nodes` |

### `vm` e `container`

| Métrica | Tipo | Unidade | Origem |
| --- | --- | --- | --- |
| `vmid`, `cpus`, `maxcpu`, `pid` | gauge | count | resources, lista e `status/current` |
| `cpu_usage` | gauge | fraction | resources, lista e `status/current` |
| `memory_usage_bytes`, `memory_max_bytes`, `memory_configured_bytes` | gauge | bytes | resources, lista, status e config |
| `disk_usage_bytes`, `disk_max_bytes` | gauge | bytes | resources, lista e status |
| `uptime_seconds` | gauge | seconds | resources, lista e status |
| `net_in_bytes`, `net_out_bytes` | gauge | bytes | resources e status |
| `disk_read_bytes`, `disk_write_bytes` | gauge | bytes | resources e status |
| `template`, `agent_enabled` | gauge | boolean | resources e status |
| `cores`, `sockets`, `disks_total`, `interfaces_total` | gauge | count | config |
| `snapshots_total`, `snapshots_with_state` | gauge | count | snapshot |

### Demais entidades

| Entity | Métricas (tipo/unidade) |
| --- | --- |
| `vm_disk` / `container_disk` | `size_bytes` (gauge/bytes), `backup_enabled`, `readonly` (gauge/boolean); rótulos `guest_id`, `node`; info `storage` |
| `vm_interface` | `mtu` (gauge/count), `firewall` (gauge/boolean); info `model`, `bridge`; rótulos `guest_id`, `node` |
| `storage` | `total_bytes`, `used_bytes`, `available_bytes` (gauge/bytes), `enabled`, `active`, `shared` (gauge/boolean); info `storage_type`, `content` |
| `network` | `mtu` (gauge/count), `active` (gauge/boolean); info `interface_type`, `method` |
| `disk` | `size_bytes` (gauge/bytes), `rpm` (gauge/count), `rotational` (gauge/boolean); info `model`, `vendor`, `disk_type`, `health` |
| `task` | `start_timestamp`, `end_timestamp` (gauge/seconds), `success` (gauge/boolean); info `task_type` |
| `backup` | `size_bytes` (gauge/bytes), `created_timestamp` (gauge/seconds), `enabled` (gauge/boolean); info `mode`, `schedule`, `format` |
| `ha_resource` | `max_relocate`, `max_restart` (gauge/count), `ha_configured` (gauge/boolean); info `ha_state`, `ha_type` |
| `firewall_rule` | `position` (gauge/count), `enabled` (gauge/boolean); info `rule_action`, `rule_type` |
| `user_metadata` | `expiry_timestamp` (gauge/seconds), `key_count` (gauge/count), `enabled` (gauge/boolean) |
| `role` | `privileges_total` (gauge/count), `propagate`, `special` (gauge/boolean) |
| `certificate` | `not_before_timestamp`, `not_after_timestamp` (gauge/seconds); info `certificate_type` |
| `metric_server` | `port` (gauge/count), `timeout` (gauge/seconds), `enabled` (gauge/boolean) |

Séries ausentes são omitidas, nunca inventadas. Nenhum valor de senha, chave SSH, token de API, endereço de rede em interfaces ou comentário de firewall é publicado.

## 5. Logs e traces no lote

| Sinal | Conteúdo | Configuração |
| --- | --- | --- |
| Logs | tarefas com status diferente de `OK`, snapshots e falhas de coletores | `collectors.tasks`, `collectors.qemu_snapshots`, `collectors.lxc_snapshots` |
| Traces | um span `collect.<nome>` por coletor, com duração, atributo `collector` e status de erro | gerado automaticamente a cada ciclo |

Um ciclo com falha parcial mantém `cluster.status=degraded`, incrementa `collector_failures` e marca o span correspondente como `STATUS_CODE_ERROR`. Todo texto de erro passa por redaction antes de virar log ou atributo de span.

## 6. Descoberta de entidades

| Nome | Chaves |
| --- | --- |
| `vm` | `id`, `vmid`, `name`, `kind`, `node`, `status` |
| `container` | `id`, `vmid`, `name`, `kind`, `node`, `status` |
| `storage` | `id`, `node`, `storage`, `type` |
| `node_disk` | `id`, `node`, `type`, `model` |
| `network` | `id`, `node`, `interface`, `type` |
| `task` | `upid`, `node`, `type`, `status` |
| `backup` | `id`, `node`, `storage`, `format` |
| `ha_resource` | `id`, `sid`, `type`, `node`, `status` |
| `firewall_rule` | `id`, `pos`, `type`, `action` |

Descobertas adicionais: `node`, `vm_disk`, `vm_interface`, `container_disk`, `guest_snapshot`, `backup_job`, `role`, `certificate`, `metric_server` e `replication`. Todas as linhas usam chaves neutras e identificadores de baixa cardinalidade. Cada backend decide como representar a lista.

## 7. Mapeamento para backends

| Contrato | Chave estável | Tipo de sinal |
| --- | --- | --- |
| `cluster` + `api_available` | `otex-proxmox-ve.cluster.api_available` | gauge (métrica) |
| `vm` + `cpu_usage` + `id=100` | `otex-proxmox-ve.vm.cpu_usage[100]` | gauge (métrica) |
| descoberta `vm` | `vm.discovery` | labels/lista (identificadores) |
| `labels` de uma observação | `otex-proxmox-ve.<entity>.labels` | labels (dimensões) |
| `logs[]` | `logs` em `LogBatch` | log |
| `traces[]` | `traces` em `TraceBatch` | trace |

Regras de conversão: strings são enviadas como texto; números são formatados sem notação científica; booleanos viram `1`/`0` quando o backend não aceita `bool`. O adapter HTTP/JSON separa o lote em três payloads e usa o header `X-OTEX-Signal` com `metrics`, `logs` ou `traces`.

## 8. Política de mudança

- Novas métricas: `MINOR`, desde que não alterem nomes existentes.
- Novos campos opcionais: `MINOR`.
- Remoção/renomeação de métrica, mudança de unidade ou de discovery: `MAJOR`.
- Mudança na forma de `Batch`, `LogBatch` ou `TraceBatch`: `MAJOR`.
- Correção de documentação ou formatação sem mudança de forma: `PATCH`.
- Toda mudança de contrato exige atualização deste arquivo, testes e release notes.

## 9. Não implementado de propósito

- OTLP/gRPC: use um OTel Collector na frente; o exporter implementa OTLP/HTTP JSON.
- Compressão no protocolo Zabbix sender: não necessária para o volume atual.
- Métricas RRD do PVE: séries históricas pertencem ao backend de telemetria.
- Execução de comandos externos ou chamadas de guest agent: somente `GET` em endpoints documentados.
- Valores de credenciais: apenas metadados são expostos.
- Escrita em qualquer endpoint do PVE.

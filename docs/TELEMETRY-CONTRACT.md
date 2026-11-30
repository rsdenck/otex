# Contrato de telemetria OTEX

Este documento define a fronteira entre os exporters OTEX e qualquer backend que consume sua telemetria: OTLP, Prometheus, Zabbix APM, Coroot, HTTP/JSON ou outro consumer compatível.

## Princípio

OTEX produz **dados brutos normalizados**. O backend decide como armazenar, correlacionar e apresentar esses dados. Nenhum exporter OTEX conhece a estrutura interna do consumidor.

## Contrato mínimo de dados

Todo dado publicado por OTEX deve declarar:

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | string | sim | Módulo OTEX que produziu o dado, ex.: `otex-podman` |
| `contract_version` | string | sim | Versão SemVer do contrato, ex.: `podman.inventory.v2.0.0` ou `linux.inventory.v1.0.0` |
| `entity` | string | sim | Tipo lógico da entidade (`container`, `pod`, `service`, `host`, etc.) |
| `id` | string | sim | Identificador estável da entidade dentro da fonte |
| `timestamp` | ISO-8601 ou Unix | sim | Momento da coleta |
| `name` | string | não | Nome legível |
| `metrics` | objeto | sim | Séries primitivas (number/string/bool), com tipo e unidade |
| `labels` | objeto | não | Dimensões de baixa cardinalidade usadas para agrupar séries |
| `traces` | array | não | Spans no formato OTLP quando a fonte produz rastreamento |
| `logs` | array | não | Registros estruturados no formato OTLP quando a fonte produz logs |

No SDK Go, a unidade publicada é `Batch`: `source`, `contract_version`, `timestamp`, `timestamp_ns`, `observations`, `discoveries`, `logs` e `traces`. Para quem consome apenas um sinal, há `LogBatch` (com `records`) e `TraceBatch` (com `spans`). Cada registro carrega `source` e `contract_version` iguais aos do lote.

Regras:

- valores de `metrics` e `labels` devem ser primitivos; objetos complexos são achatados com nomes determinísticos;
- nomes de campos e métricas usam `snake_case`;
- unidades são explícitas (`bytes`, `seconds`, `percent`, `count`);
- `entity` + `id` identifica uma observação de forma única dentro do lote;
- campos opcionais ausentes devem ser omitidos ou `null`, nunca inventados;
- um campo removido ou renomeado só pode sair em nova versão major;
- credenciais e mensagens de erro não são publicadas no contrato.

## Sinais suportados

| Sinal | Representação no contrato | Exemplo de destino |
| --- | --- | --- |
| Métricas | `observations[].metrics` com `name`, `type`, `unit` e `value` | Prometheus, OTLP, Zabbix APM, Coroot |
| Rótulos | `observations[].labels` e `discoveries[]` com IDs estáveis | OTLP resource attributes, Prometheus labels, HTTP/JSON |
| Traces | `traces[]` com `trace_id`, `span_id`, `name`, `kind`, tempos e `status_code` | Zabbix APM, Coroot, collectors OTLP |
| Logs | `logs[]` com `severity`, `severity_number`, `body`, `entity`, `id` e `attributes` | Coroot, pipelines OTLP, HTTP/JSON |

Os adapters OTLP são independentes: `otlp` envia métricas para `/v1/metrics`, `otlp_logs` envia registros para `/v1/logs` e `otlp_traces` envia spans para `/v1/traces`. Cada um pode ser habilitado com um endpoint próprio.

## Canais suportados

| Canal | Quando usar | Exemplo |
| --- | --- | --- |
| OTLP/HTTP | telemetria de aplicação (traces/métricas/logs) | `POST /v1/metrics`, `POST /v1/logs`, `POST /v1/traces` |
| Prometheus | scraping local de métricas | `GET /metrics` |
| Zabbix APM | telemetria de aplicação via OTLP ou sender em Go puro | collector OTLP → Zabbix APM |
| Coroot | correlação de métricas, logs e traces via OTLP | exporter → Coroot |
| HTTP/JSON | integrações próprias e arquivamento dos três sinais | `POST /telemetry` com header `X-OTEX-Signal: metrics|logs|traces` |
| Arquivo JSON | ambientes sem rede para o backend | `stdout` ou arquivo, com JSON ou NDJSON |

## Versionamento

`contract_version` segue Semantic Versioning (SemVer):

- `MAJOR`: remove ou renomeia campo, muda unidade ou forma do lote;
- `MINOR`: adiciona métrica, campo opcional ou sinal sem quebrar consumidores;
- `PATCH`: corrige documentação ou formatação sem alterar a forma.

Consumidores devem declarar a versão mínima do contrato que aceitam. A versão é sempre explícita no lote, inclusive quando o módulo ainda está em `0.x`. O contrato Podman passou de `podman.inventory.v1.0.0` para `v2.0.0` como `MAJOR` porque a forma do lote passou a incluir `logs` e `traces` e novas entidades e listas de descoberta; consumidores que validam a estrutura do lote precisam ser atualizados.

## Fluxo de uma nova integração

```text
Nova necessidade de observabilidade
        │
        ▼
OTEX consegue coletar/normalizar? ── não ──► implementar novo módulo OTEX
        │ sim
        ▼
Já existe adapter para o backend? ── não ──► adicionar adapter OTEX
        │ sim
        ▼
Lote normalizado publicado para o backend escolhido
```

## Contratos publicados

| Módulo | Contrato | Observações |
| --- | --- | --- |
| `otex-podman` `0.2.0` | `podman.inventory.v2.0.0` | `host`, `container`, `container_interface`, `container_process`, `pod`, `pod_process`, `image`, `volume`, `network`, `event`, `secret`, `config`; descobertas incluem `container_fs_change` e `network_subnet` |
| `otex-linux` `0.1.0` | `linux.inventory.v1.0.0` | `host`, `process`, `interface`, `block_device`, `filesystem`, `cgroup`, `cgroup_io_device`; descobertas incluem `systemd_unit` |

O catálogo completo do módulo Podman está em [`../otex-podman/contract/README.md`](../otex-podman/contract/README.md); o do módulo Linux está no README de `otex-linux/`. O mesmo lote pode ser enviado a OTLP, Prometheus, Zabbix APM, Coroot ou HTTP/JSON sem alterar a forma do contrato.

## Regras de acoplamento

- OTEX não conhece nomes de hosts, macros ou configurações internas de um backend.
- Backends não importam código Go dos módulos OTEX; consomem apenas o contrato de dados.
- Exemplos podem mostrar um backend específico, mas não criam dependência de build.
- Todo adapter converte o contrato para o formato de destino sem modificar a fonte.

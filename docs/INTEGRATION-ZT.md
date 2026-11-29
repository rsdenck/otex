# Contrato de integração OTEX ↔ ZT

Este documento define a fronteira entre instrumentação (OTEX) e monitoramento no Zabbix (ZT).

## Princípio

OTEX produz **dados**. ZT produz **interpretação operacional** desses dados.

## Contrato mínimo de dados

Todo dado publicado por OTEX para consumo por ZT deve declarar:

| Campo | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `entity` | string | sim | Tipo lógico da entidade (`container`, `pod`, `service`, `host`, etc.) |
| `id` | string | sim | Identificador estável da entidade |
| `name` | string | não | Nome legível |
| `timestamp` | ISO-8601 ou Unix | sim | Momento da coleta |
| `source` | string | sim | Módulo OTEX que produziu o dado |
| `contract_version` | string | sim | Versão do contrato, ex.: `1.0.0` |
| `metrics` | objeto | sim | Métricas primitivas (number/string/bool) |

Regras:

- valores devem ser primitivos; objetos complexos devem ser achatados com nomes determinísticos;
- nomes de campos usam `snake_case`;
- unidades são explícitas (`bytes`, `seconds`, `percent`, `count`);
- campos opcionais ausentes devem ser `null`, nunca inventados;
- um campo removido só pode sair em nova versão major do contrato.

## Canais suportados

| Canal | Quando usar | Exemplo |
| --- | --- | --- |
| Zabbix Agent 2 | coleta local no host, sem agente dentro do container | `web.page.get[...]`, `docker.*` |
| HTTP/JSON | API REST ou exporter local | `/v6.0.0/libpod/containers/json` |
| OTLP | telemetria de aplicação (traces/métricas/logs) | Collector → Zabbix APM |
| Zabbix sender | pushes periódicos quando polling não é adequado | `zabbix_sender -z ...` |
| Arquivo JSON | ambientes sem rede local para API | `/var/lib/otex/podman.json` |

## Versionamento

- `contract_version` segue Semantic Versioning.
- Mudança compatível: nova versão minor (ex.: `1.0.0` → `1.1.0`).
- Mudança que remove/renomeia campo: nova versão major.
- O template ZT correspondente deve declarar a versão mínima do contrato que consome.

## Fluxo de decisão

```text
Nova necessidade de observabilidade
        │
        ▼
OTEX consegue coletar/normalizar? ── não ──► implementar módulo OTEX
        │ sim
        ▼
Dado já existe em canal suportado? ── não ──► adicionar adapter OTEX
        │ sim
        ▼
ZT consome via template da família adequada (zt-ct-*, zt-db-*, ...)
```

## Caso Podman (primeiro template ZT)

- OTEX define o contrato `podman.inventory.v1` (futuro) para agregar múltiplos contextos rootful/rootless.
- Enquanto esse módulo não existe, o template `zt-ct-podman` consome diretamente a API REST nativa do Podman via Agent 2, um contexto por endpoint.
- O template não duplica instrumentação: ele apenas traduz campos já expostos pelo Podman em itens/triggers Zabbix.

## Regras de acoplamento

- OTEX não conhece nomes de templates, hosts ou macros do Zabbix.
- ZT não importa código Go/Node/Python do OTEX; consome apenas o contrato de dados.
- Exemplos podem referenciar ambos, mas não criam dependência de build.

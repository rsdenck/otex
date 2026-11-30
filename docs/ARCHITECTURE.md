# Arquitetura OTEX

## Propósito

OTEX (Open Telemetry Exporter) é a coleção pessoal de exporters Go mantida por `rsdenck` para coletar telemetria de aplicações e sistemas e exportá-la para qualquer backend, inclusive Zabbix APM e coroot.com.

## Escopo

- receivers e collectors em Go;
- SDKs e instrumentação de aplicações;
- contratos de dados versionados e normalização de sinais;
- adapters de saída para OTLP, Prometheus, Zabbix APM, Coroot e HTTP/JSON;
- empacotamento (binários, installers, units Linux) e CI/CD.

## Pipeline

```text
Fonte (aplicação ou sistema)
    │  API, socket, arquivo, processo
    ▼
Collectors Go (um por domínio: host, containers, sessões, ...)
    │  parsing + normalização
    ▼
Contrato versionado (source, contract_version, entity, id, timestamp,
    │                 metrics, labels, traces, logs)
    ▼
Exporters / adapters
    ├── OTLP/HTTP JSON (gRPC via OTel Collector)
    ├── Prometheus text exposition
    ├── Zabbix APM (OTLP ou sender em Go puro)
    ├── Coroot (OTLP)
    └── HTTP/JSON
    ▼
Backend escolhido pelo operador
```

Cada etapa é independente: um collector não conhece o destino final e um exporter não conhece os detalhes da fonte. O contrato é a única fronteira entre eles.

O pipeline já entrega os três sinais: o lote `Batch` carrega `observations`, `discoveries`, `logs` (`LogRecord`) e `traces` (`TraceSpan`). Cada coletor registra um span `collect.<nome>` com duração e falha, e condições como pouca memória disponível ou uso alto de disco geram registros de log. Os adapters de metrics, logs e traces são configurados de forma separada e enviam cada sinal ao seu endpoint OTLP.

## Convenções de módulo

Todo exporter usa o nome lógico `otex-<tecnologia>`, conforme [`docs/standards/naming.md`](standards/naming.md). Diretórios, binários e tags atuais podem permanecer curtos por compatibilidade, mas documentação, contratos e releases usam o nome oficial.

Cada tecnologia deve ter um diretório próprio, com:

- `README.md` descrevendo escopo, requisitos e segurança;
- `schema/` ou `contract/` quando houver contrato versionado;
- `cmd/`, `internal/`, `examples/` quando houver código Go;
- testes de parsing/coleta sempre que possível.

Módulos que hoje contêm apenas catálogos `.md` devem evoluir para essa estrutura como implementações Go independentes. `sdk/go/` é um módulo Go real (`github.com/rsdenck/otex/sdk/go`, `0.1.0`) que concentra o contrato compartilhado, a configuração dos adapters e todos os adapters de saída. `otex-podman` (`otex-podman/`, `0.2.0`, contrato `podman.inventory.v2.0.0`) e `otex-linux` (`otex-linux/`, `0.1.0`, contrato `linux.inventory.v1.0.0`) são módulos Go independentes que consomem o SDK; ambos incluem units de serviço em `examples/`.

## Independência de runtime

Nenhum exporter depende de interpretador externo: não são necessários Python, Bash, Node.js, Rust, PowerShell nem o binário `zabbix_sender` em runtime. Cada módulo é compilado em um binário estático e usa apenas a biblioteca padrão e dependências Go declaradas em seu `go.mod`.

## Regras de contrato

1. Nomes de métricas, campos e chaves são contratos; mudanças quebráveis exigem nova versão major do `contract_version`.
2. Unidades e tipos são explícitos; valores ausentes não são inventados.
3. Cardinalidade é controlada por identificadores estáveis e filtros na coleta.
4. Credenciais e segredos nunca são embedados em código ou exemplos.
5. `Batch.Validate()` verifica observações, descobertas, logs e traces antes de qualquer exportação.

## Compatibilidade

- Go 1.23+ para build dos módulos novos; `otex-gglobal` declara `go 1.25.0`.
- OTLP 1.x para os backends APM, incluindo Zabbix APM e Coroot.
- Zabbix 8.0+ quando usado como backend.
- Agent 2 8.0+ quando um plugin nativo for usado no host.

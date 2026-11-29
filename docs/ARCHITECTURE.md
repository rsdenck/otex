# Arquitetura OTEX

## Propósito

OTEX é a camada de **instrumentação e telemetria**. Sua função é tornar observável uma tecnologia, independentemente do backend que consumirá os dados.

## Escopo

- receivers e collectors;
- SDKs e auto-instrumentação;
- OpenTelemetry Collectors e pipelines;
- adapters de saída (OTLP, Prometheus, Zabbix sender/HTTP, JSON);
- normalização e versionamento de contratos de dados;
- empacotamento (binários, installers, imagens) e CI/CD.

## Limites de responsabilidade

OTEX **não** possui templates Zabbix como responsabilidade principal. A construção de LLD, itens, triggers, macros, gráficos e dashboards é feita no repositório ZT.

Se um exporter precisar expor um dado para Zabbix, ele deve fazê-lo por um contrato público e estável. O template correspondente no ZT decide como esse dado será traduzido em item/trigger.

## Camadas lógicas

```text
Fonte (app/sistema)
   │
   ▼
Instrumentação / Collector OTEX
   │  normalização + contrato versionado
   ▼
Exporter / Adapter
   │  OTLP | Prometheus | Zabbix sender/HTTP | JSON
   ▼
Consumidor (ZT, Prometheus, APM, etc.)
```

## Convenções de módulo

Cada tecnologia deve ter um diretório próprio, com:

- `README.md` descrevendo escopo, requisitos e segurança;
- `schema/` ou `contract/` quando houver contrato versionado;
- `cmd/`, `internal/`, `examples/` quando houver código;
- testes de parsing/coleta sempre que possível.

Módulos que hoje contêm apenas catálogos `.md` devem evoluir para essa estrutura sem virar templates Zabbix.

## Regras de independência

1. Nenhum módulo OTEX pode importar ou depender de arquivos do ZT.
2. Nenhum template ZT pode ser a única forma de consultar um dado OTEX.
3. Nomes de métricas e campos são contratos; mudanças quebráveis exigem `contract_version`.
4. Credenciais e segredos nunca são embedados em código ou exemplos.

## Compatibilidade

- Zabbix 8.0+ para consumidores via ZT.
- Agent 2 8.0+ quando um plugin nativo for usado no host.
- OTLP 1.x para integrações APM.

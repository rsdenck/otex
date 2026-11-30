# OTEX — OpenTelemetry Exporters Hub

OTEX é a camada de instrumentação e telemetria da plataforma. Ele reúne módulos independentes e reutilizáveis para coletar, normalizar e exportar sinais (métricas, logs e traces) de tecnologias como Node.js, Java/Spring Boot, .NET, Python, Go, PostgreSQL, Redis, MongoDB, Nginx, Ceph, VMware, Proxmox e Veeam.

O projeto **não** é uma coleção de templates Zabbix. Templates, discovery, triggers, macros, gráficos e dashboards vivem no repositório **[ZT](https://github.com/rsdenck/zt)**.

## Responsabilidades

| Camada | Repositório | Responsabilidade |
| --- | --- | --- |
| Instrumentação/coleta | OTEX | Exporters, receivers, SDKs, auto-instrumentação, Collectors, adapters e normalização de telemetria |
| Monitoramento/observabilidade | ZT | Templates Zabbix, LLD, itens, triggers, macros, gráficos, dashboards e integração com dados coletados |

### OTEX faz

- expõe telemetria em formatos abertos (OTLP, Prometheus, Zabbix sender/HTTP, JSON normalizado);
- mantém módulos desacoplados, com contratos de dados versionados;
- fornece binários/installers e pipelines de build/release;
- documenta requisitos de permissão e configuração de cada fonte.

### OTEX não faz

- não define templates Zabbix como responsabilidade principal;
- não duplica LLD/triggers/dashboards já mantidos no ZT;
- não exige Zabbix como backend obrigatório — o acoplamento é feito por adapters.

## Contrato de integração OTEX ↔ ZT

O contrato está documentado em [`docs/INTEGRATION-ZT.md`](docs/INTEGRATION-ZT.md). Resumo:

1. OTEX publica dados com **nomes estáveis**, **tipos primitivos** e **metadados explícitos** (`entity`, `source`, `id`, `timestamp`).
2. ZT consome esses dados por Agent/Agent 2, HTTP, SNMP, APIs ou consultas APM/OTLP.
3. Mudanças de contrato são versionadas; quebras exigem nova versão do template no ZT.
4. Nenhum módulo OTEX depende da estrutura interna de um template ZT.

## Estrutura atual

```text
otex/
├── README.md
├── docs/
│   ├── ARCHITECTURE.md
│   ├── INTEGRATION-ZT.md
│   └── LEGACY-TEMPLATES.md
├── graphon/                 # exporter Go goglobal (gg-exporter)
│   ├── cmd/exporter/
│   ├── internal/
│   ├── installer/windows/
│   ├── zt/                  # legado: ver docs/LEGACY-TEMPLATES.md
│   └── README.md
├── podman/                  # exporter Go Podman (otex-podman)
│   ├── cmd/podman-exporter/
│   ├── internal/{client,collector,config,contract,exporter}/
│   ├── contract/            # contrato versionado podman.inventory.v1.0.0
│   ├── examples/            # config.json e units systemd
│   └── README.md
├── otel-zabbix-agent/       # scaffolding OpenTelemetry
├── ceph/
├── fortianalyzrer/
├── scvmm/
├── vcloud/
└── veeam/
```

Módulos com apenas `.md` são catálogos de métricas/requisitos; implementações devem ser adicionadas como módulos independentes, sem transformar o repositório em uma coleção de templates.

## Build local

Requisitos: Go 1.23+ para módulos novos. O módulo legado `graphon` declara `go 1.25.0` em seu `go.mod`.

```bash
cd graphon
go mod tidy
go build -o gg-exporter ./cmd/exporter
```

Para o exporter Podman:

```bash
cd podman
go test -race ./...
go build -o podman-exporter ./cmd/podman-exporter
./podman-exporter -version
```

O contrato consumido pelo ZT está em [`podman/contract/README.md`](podman/contract/README.md). Releases são publicadas por tags `podman/vX.Y.Z`, independentes dos outros módulos.

Para o scaffolding OTEL:

```bash
cd otel-zabbix-agent
go mod tidy
go build ./...
```

## Distribuição

Os workflows em `.github/workflows/` e `graphon/.github/workflows/` geram binários Linux/Windows e publicam releases. Não há dependência de ARGO CD ou Kubernetes no ambiente de produção atual.

## Compatibilidade

- Zabbix: 8.0+ quando o dado for consumido por templates ZT atuais.
- Agent 2: 8.0+ para plugins nativos.
- Formatos: OTLP/HTTP, OTLP/gRPC, JSON, Zabbix sender.

## Contribuição

- Use nomes de métricas estáveis e documentados.
- Adicione testes para parsing/normalização ao introduzir uma fonte.
- Não adicione templates Zabbix aqui; abra uma issue/PR no ZT.

## Licença

Consulte o arquivo `LICENSE` do repositório quando presente.

## Contato

Mantido por `rsdenck` no GitHub. Use issues/PRs para propostas e correções.

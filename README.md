# OTEX - Open Telemetry Exporter

OTEX é a coleção pessoal de exporters Go mantida por `rsdenck` para instrumentar aplicações e sistemas e exportar sua telemetria via OTLP para qualquer backend, inclusive **Zabbix APM** e **coroot.com**.

O projeto é independente de backend: nenhum módulo exige um destino específico. Cada exporter publica sinais padronizados (métricas, logs e traces) e deixa a escolha do consumidor para quem opera a aplicação.

## Responsabilidades

O OTEX cuida de toda a cadeia entre a fonte e o backend:

- **coleta:** leitura de APIs, sockets, arquivos e processos de tecnologias como Go, Node.js, Java/Spring Boot, .NET, Python, PostgreSQL, Redis, MongoDB, Nginx, Ceph, VMware e Veeam;
- **normalização:** conversão de dados brutos em séries com nomes estáveis, unidades explícitas e identificadores de baixa cardinalidade;
- **contrato:** versão pública e documentada do formato de cada fonte, com regras claras de compatibilidade;
- **exportação:** adapters independentes para OTLP, Prometheus, Zabbix APM, Coroot e HTTP/JSON;
- **distribuição:** binários, installers, units de serviço, CI, changelog e releases versionadas por módulo;
- **documentação:** requisitos de permissão, configuração, segurança e catálogo de métricas de cada fonte.

O OTEX **não** define regras de apresentação, agrupamento ou interpretação operacional dos dados. Essas decisões pertencem ao backend escolhido.

## Backends suportados

| Backend | Formato de entrada | Uso típico |
| --- | --- | --- |
| OTLP | OTLP/HTTP JSON (gRPC via OTel Collector) | pipelines OpenTelemetry e APM |
| Prometheus | text exposition | scraping de métricas locais |
| Zabbix APM | OTLP ou Zabbix sender em Go puro | telemetria de aplicações e infraestrutura no Zabbix |
| Coroot | OTLP | correlação entre métricas, logs e traces |
| HTTP/JSON | POST de lote normalizado | integrações próprias e arquivamento |

O contrato genérico de telemetria está em [`docs/TELEMETRY-CONTRACT.md`](docs/TELEMETRY-CONTRACT.md). Os contratos versionados estão em [`podman/contract/README.md`](podman/contract/README.md) (`podman.inventory.v2.0.0`) e no README do módulo Linux (`linux.inventory.v1.0.0`).

## Estrutura

```text
otex/
├── README.md
├── docs/
│   ├── ARCHITECTURE.md
│   ├── TELEMETRY-CONTRACT.md
│   └── standards/
│       └── naming.md
├── graphon/                     # otex-gglobal, exporter Go goglobal (gg-exporter)
│   ├── cmd/exporter/
│   ├── internal/
│   ├── installer/windows/
│   └── README.md
├── sdk/go/                      # módulo Go compartilhado (github.com/rsdenck/otex/sdk/go)
│   ├── config/                  # configuração dos adapters
│   ├── contract/                # lote, observações, logs, traces e validação
│   ├── exporter/                # adapters OTLP, Prometheus, Zabbix, HTTP/JSON e JSON
│   └── README.md
├── podman/                      # exporter Go Podman (otex-podman 0.2.0)
│   ├── cmd/podman-exporter/
│   ├── internal/{client,collector,config,contract,exporter}/
│   ├── contract/                # podman.inventory.v2.0.0
│   ├── examples/                # config.json e units systemd
│   ├── CHANGELOG.md
│   ├── RELEASE_NOTES.md
│   └── README.md
├── linux/                       # exporter Go Linux (otex-linux 0.1.0)
│   ├── cmd/linux-exporter/
│   ├── internal/{collector,config,contract,exporter}/
│   ├── examples/                # config.json e unit systemd
│   ├── CHANGELOG.md
│   ├── RELEASE_NOTES.md
│   └── README.md
├── otel-zabbix-agent/           # scaffolding OpenTelemetry
├── ceph/
├── fortianalyzrer/
├── scvmm/
├── vcloud/
└── veeam/
```

Diretórios com apenas `.md` são catálogos de métricas e requisitos; implementações são adicionadas como módulos Go independentes.

## Nomes oficiais dos exporters

Todo exporter segue o padrão `otex-<tecnologia>`. A regra completa está em [`docs/standards/naming.md`](docs/standards/naming.md). Diretórios, binários e tags atuais podem permanecer curtos por compatibilidade, mas documentação, contratos, releases e catálogos usam sempre o nome oficial.

| Nome oficial | Diretório | Estado |
| --- | --- | --- |
| `otex-gglobal` | `graphon/` | ativo, binário legado `gg-exporter` |
| `otex-podman` | `podman/` | ativo |
| `otex-linux` | `linux/` | ativo |
| `otex-nginx` | reservado | planejado |
| `otex-jmx` | reservado | planejado |
| `otex-postgres` | reservado | planejado |
| `otex-ceph` | `ceph/` | catálogo de métricas |
| `otex-docker` | reservado | planejado |
| `otex-kubernetes` | reservado | planejado |
| `otex-proxmox-ve` | reservado | planejado |
| `otex-proxmox-pbs` | reservado | planejado |

## Build local

Requisitos: Go 1.23+ para os módulos novos. O módulo `graphon` declara `go 1.25.0` em seu `go.mod`. Os módulos Podman e Linux usam um `replace` local para o SDK, então não é preciso publicá-lo antes de compilar.

SDK Go compartilhado:

```bash
cd sdk/go
go vet ./...
go test -race ./...
```

Para o exporter Podman:

```bash
cd podman
go test -race ./...
go build -o podman-exporter ./cmd/podman-exporter
./podman-exporter -version
```

Para o exporter Linux:

```bash
cd linux
go test -race ./...
go build -o linux-exporter ./cmd/linux-exporter
./linux-exporter -version
```

Para o exporter Graphon:

```bash
cd graphon
go mod tidy
go build -o gg-exporter ./cmd/exporter
```

Para o scaffolding OTEL:

```bash
cd otel-zabbix-agent
go mod tidy
go build ./...
```

## Release

Cada módulo é versionado e publicado de forma independente, com changelog e notas próprias:

| Módulo | Tag | Conteúdo publicado |
| --- | --- | --- |
| SDK Go | `sdk/go/vX.Y.Z` | código-fonte em arquivo, `checksums.txt` (SHA-256) e changelog; não há binário |
| Podman | `podman/vX.Y.Z` | binários `podman-exporter-linux-amd64` e `podman-exporter-linux-arm64`, `checksums.txt`, changelog e release notes |
| Linux | `linux/vX.Y.Z` | binários `linux-exporter-linux-amd64` e `linux-exporter-linux-arm64`, `checksums.txt`, changelog e release notes |

Uma mudança `MAJOR` no contrato exige nova versão do módulo e atualização dos consumidores; mudanças `MINOR` e `PATCH` preservam os consumidores existentes. As versões atuais são SDK Go `0.1.0`, Podman `0.2.0` (contrato `podman.inventory.v2.0.0`) e Linux `0.1.0` (contrato `linux.inventory.v1.0.0`).

Os workflows em `.github/workflows/` e `graphon/.github/workflows/` geram os binários Linux/Windows e publicam as releases. Não há dependência de ARGO CD ou Kubernetes no ambiente de produção atual.

## Compatibilidade

- Go 1.23+ para build dos módulos novos.
- OTLP 1.x para integrações APM, inclusive Zabbix APM e Coroot.
- Prometheus text exposition para scraping.
- Zabbix 8.0+ quando usado como backend.
- Agent 2 8.0+ quando um plugin nativo for usado no host.

Nenhum exporter depende de interpretador externo: não são necessários Python, Bash, Node.js, Rust nem o binário `zabbix_sender` em runtime.

## Contribuição

Contribuições são bem-vindas:

- use nomes de métricas e chaves estáveis, documentados no contrato da fonte;
- adicione testes de parsing e normalização ao introduzir uma nova fonte;
- mantenha os adapters desacoplados e sem dependência de um backend específico;
- descreva permissões mínimas e segredos por variável de ambiente ou arquivo;
- abra uma issue ou PR com propostas, correções e novos exporters.

## Licença

Consulte o arquivo `LICENSE` do repositório quando presente.

## Contato

Mantido por `rsdenck` no GitHub. Use issues/PRs para propostas e correções.

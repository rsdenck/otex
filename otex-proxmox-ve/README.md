# otex-proxmox-ve

Exporter Go completo para **Proxmox VE** (PVE 8.x e 9.x). Faz parte da coleção OTEX de exporters independentes e entrega telemetria normalizada para os backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON sem exigir Python, Bash, Node.js, Rust ou qualquer runtime externo. O binário é Go puro e não executa comandos externos. Os adapters vêm do SDK Go compartilhado.

- **Versão:** `0.1.0`
- **Contrato:** [`proxmox_ve.inventory.v1.0.0`](contract/README.md)
- **Runtime:** binário estático Linux AMD64/ARM64
- **Go mínimo:** 1.23
- **SDK Go:** `github.com/rsdenck/otex/sdk/go` `0.1.0`
- **API PVE suportada:** `/api2/json` documentada do PVE 8.x/9.x (`api_base` configurável)

## 1. Escopo

O exporter consulta somente a API REST documentada do PVE. Cada endpoint é um coletor independente: uma falha parcial é registrada em `collector_failures`, gera um span com erro e não descarta os dados já obtidos dos demais endpoints.

| Área | Dados coletados |
| --- | --- |
| Versão e cluster | `/version`, `/cluster/status`, `/cluster/options`, `/cluster/subscription` |
| Recursos | `/cluster/resources?type=vm` e `?type=storage` |
| Nós | `/nodes`, `/nodes/{node}/status` |
| QEMU | lista, `status/current`, `config`, `snapshot` |
| LXC | lista, `status/current`, `config`, `snapshot` |
| Armazenamento | `/nodes/{node}/storage`, conteúdo de backups, `/cluster/backup` |
| Discos e rede | `/nodes/{node}/disks/list`, `/nodes/{node}/network` |
| Tarefas | `/nodes/{node}/tasks`, com contagem de falhas e logs de status |
| HA | `/cluster/ha/status/current`, `/cluster/ha/resources` |
| Firewall | `/cluster/firewall/rules` |
| Acesso | `/access/users`, `/access/roles`, `/access/acl`, sem valores de credenciais |
| Certificados e ACME | `/cluster/certificates`, `/cluster/acme/plugins` |
| Telemetria e replicação | `/cluster/metrics/server`, `/cluster/replication` |
| Observabilidade do coletor | um span `collect.<nome>` por coletor, logs estruturados e `collector_failures` |

Entidades publicadas: `cluster`, `node`, `vm`, `vm_disk`, `vm_interface`, `container`, `container_disk`, `storage`, `network`, `disk`, `task`, `backup`, `ha_resource`, `firewall_rule`, `user_metadata`, `role`, `certificate` e `metric_server`.

Descobertas publicadas: `vm`, `container`, `storage`, `node_disk`, `network`, `task`, `backup`, `ha_resource` e `firewall_rule`. Descobertas adicionais de baixa cardinalidade (`node`, `vm_disk`, `vm_interface`, `container_disk`, `guest_snapshot`, `backup_job`, `role`, `certificate`, `metric_server`, `replication`) também são emitidas quando os dados existem.

## 2. Arquitetura

```text
PVE REST API (/api2/json)
      │  client: TLS verificado, token, timeout, retry/backoff, cache, context
      ▼
collector (coletores independentes por endpoint)
      │  contract.Batch validado com observations, discoveries, logs e traces
      ▼
adapters do SDK Go (desacoplados)
      ├── zabbix       sender protocol em Go puro
      ├── otlp         OTLP/HTTP JSON de métricas (/v1/metrics)
      ├── otlp_logs    OTLP/HTTP JSON de logs (/v1/logs)
      ├── otlp_traces  OTLP/HTTP JSON de traces (/v1/traces)
      ├── prometheus   text exposition
      ├── http         POST de JSON normalizado, com X-OTEX-Signal
      └── json         stdout ou arquivo, com suporte a NDJSON
```

O exporter publica apenas o contrato versionado. Ele é consumido de forma independente pelos backends OTLP, Zabbix APM, Coroot, Prometheus e HTTP/JSON.

## 3. Build e execução

```bash
cd otex-proxmox-ve
go test -race ./...
go build -o otex-proxmox-ve ./cmd/otex-proxmox-ve

./otex-proxmox-ve -version
./otex-proxmox-ve -config examples/config.json -once
```

`-version` imprime `otex-proxmox-ve 0.1.0 contract proxmox_ve.inventory.v1.0.0`.

Variáveis de ambiente úteis:

| Variável | Finalidade |
| --- | --- |
| `OTEX_PROXMOX_VE_CONFIG` | caminho padrão do arquivo de configuração |
| `OTEX_PROXMOX_VE_ENDPOINT` | substitui `endpoint` |
| `OTEX_PROXMOX_VE_API_BASE` | substitui `api_base` |
| `OTEX_PROXMOX_VE_HOST` | substitui `host_name` |
| `OTEX_PROXMOX_VE_LOG_LEVEL` | substitui `log_level` |
| `OTEX_PROXMOX_VE_INTERVAL_SECONDS` | substitui `interval_seconds` |
| `OTEX_PROXMOX_VE_TIMEOUT_SECONDS` | substitui `timeout_seconds` |
| `OTEX_PROXMOX_VE_MAX_NODES` | substitui `collectors.max_nodes_per_cycle` |
| `OTEX_PROXMOX_VE_MAX_GUESTS` | substitui `collectors.max_guests_per_cycle` |
| `OTEX_PROXMOX_VE_MAX_TASKS` | substitui `collectors.max_tasks_per_cycle` |
| `OTEX_PROXMOX_VE_TOKEN_ENV` | nome da variável que contém o token PVE |
| `OTEX_PROXMOX_VE_TOKEN_FILE` | arquivo contendo o token PVE |
| `OTEX_PROXMOX_VE_ZABBIX_SERVER` | substitui `exporters.zabbix.server` |
| `OTEX_PROXMOX_VE_ZABBIX_ENABLED` | `true`/`false` para habilitar o adapter Zabbix |

O valor lido de `token_env` ou `token_file` é o cabeçalho completo no formato `PVEAPIToken=user@realm!tokenid=secret`. Um valor sem o prefixo `PVEAPIToken=` é aceito e prefixado pelo cliente. Nenhuma credencial é gravada no JSON.

Flags:

```text
-config string   arquivo de configuração JSON
-once            coleta/exporta um lote e encerra
-version         imprime versão do módulo e do contrato
```

## 4. Configuração

Copie [`examples/config.json`](examples/config.json) e ajuste. Nos defaults do código nenhum exporter é habilitado; no exemplo apenas `zabbix` está habilitado. `tls.insecure_skip_verify` é `false` por padrão e exige opt-in explícito. O arquivo deve ter permissão `0600`.

| Campo | Padrão | Função |
| --- | --- | --- |
| `endpoint` | `https://127.0.0.1:8006` | base HTTPS da API PVE |
| `api_base` | `/api2/json` | raiz versionada da API |
| `interval_seconds` | `60` | periodo entre ciclos |
| `timeout_seconds` | `10` | timeout por requisição |
| `cache_ttl_seconds` | `30` | cache de endpoints de baixa volatilidade |
| `retry.max_attempts` | `3` | tentativas por requisição |
| `retry.initial_backoff_ms` | `200` | backoff inicial com jitter |
| `retry.max_backoff_ms` | `5000` | teto do backoff |
| `tls.ca_file` | vazio | CA para validar o certificado do PVE |
| `tls.cert_file` / `tls.key_file` | vazios | certificado de cliente mTLS |
| `tls.min_version` | `1.2` | versão mínima de TLS |
| `auth.token_env` | `OTEX_PROXMOX_VE_API_TOKEN` | variável que contém o token |
| `auth.token_file` | vazio | alternativa ao env var |

Coletores são habilitados individualmente em `collectors`: `version`, `cluster_status`, `cluster_resources`, `nodes`, `node_status`, `qemu`, `qemu_status`, `qemu_config`, `qemu_snapshots`, `lxc`, `lxc_status`, `lxc_config`, `lxc_snapshots`, `node_disks`, `node_network`, `node_storage`, `storage_content`, `tasks`, `backups`, `ha`, `firewall`, `access`, `acl`, `certificates`, `acme`, `metric_servers`, `cluster_options`, `subscription` e `replication`. Limites: `max_nodes_per_cycle`, `max_guests_per_cycle`, `max_tasks_per_cycle` e `backup_lookback_seconds`. Filtros `filters.node_name_*` e `filters.guest_name_*` usam expressões regulares para controlar cardinalidade.

### Adapters

| Adapter | Configuração mínima | Observação |
| --- | --- | --- |
| `zabbix` | `server`, `host`, `enabled` | protocolo sender na porta 10051; `tls=true` habilita TLS com verificação |
| `otlp` | `enabled`, `endpoint` | métricas em `POST /v1/metrics` |
| `otlp_logs` | `enabled`, `endpoint` | registros em `POST /v1/logs` |
| `otlp_traces` | `enabled`, `endpoint` | spans em `POST /v1/traces` |
| `prometheus` | `listen`, `path` | última janela coletada em texto Prometheus |
| `http` | `url` | JSON normalizado, com `X-OTEX-Signal` por sinal e headers configuráveis |
| `json` | `path` | `stdout` ou arquivo; `ndjson=true` ativa uma linha por sinal |

O sufixo `/v1/<sinal>` é acrescentado automaticamente quando o endpoint OTLP termina na base do coletor.

## 5. Permissões mínimas do token PVE

Crie no PVE um token de API com permissão de leitura. O principal precisa de `PVEAuditor` em `/` (ou um papel personalizado equivalente com apenas `Sys.Audit`, `VM.Audit`, `Datastore.Audit`, `Permissions.Read` e `Sys.Incoming`). Para as áreas opcionais de administração, conceda leitura adicional conforme necessário:

- `VM.Audit` em `/vms` para QEMU e LXC, configurações e snapshots.
- `Datastore.Audit` em `/storage` para storage e conteúdo de backups.
- `Sys.Audit` em `/nodes` para status, discos, rede e tarefas.
- `Permissions.Read` em `/access` para usuários, papéis e ACL.
- `Sys.Audit` em `/cluster` para HA, firewall, certificados, ACME, métricas, opções, subscription e replicação.

Nunca conceda `Sys.Modify`, `VM.PowerMgmt`, `VM.Console` ou qualquer permissão de escrita: o exporter somente executa `GET`. O segredo do token não aparece em logs, erros, metadados exportados, arquivos do módulo ou no JSON de configuração. Apenas metadados de credenciais são publicados (por exemplo `key_count` e `enabled`).

## 6. Segurança e confiabilidade

- TLS com verificação por padrão. `insecure_skip_verify` requer opt-in explícito e não é usado nos testes de aceitação.
- CA e certificado de cliente configuráveis por arquivo, com permissões restritas.
- Token lido somente de env var ou arquivo, nunca do JSON.
- Redaction de `PVEAPIToken=`, `Authorization: Bearer`, `password`, `token`, `secret` e `api_key` aplicada a corpos de erro, logs e qualquer texto livre antes da exportação.
- Chaves de configuração de guest com valores sensíveis (`cipassword`, `password`, `sshkeys`, `ssh-public-keys`, `ciuser`, `api_key`) são ignoradas; apenas contagens e identificadores são publicados.
- Timeout por requisição, cancelamento por `context`, sinais `SIGINT`/`SIGTERM`.
- Retry com backoff exponencial, jitter e `Retry-After`; erros `4xx` não são repetidos.
- Cache em memória para endpoints de baixa volatilidade.
- Logs estruturados via `log/slog` e spans por coletor.
- Validação do lote antes da exportação, inclusive dos sinais de log e trace.
- Unidade systemd de exemplo com `EnvironmentFile`, `User=otex` e `Group=otex`, sem execução como root. O arquivo de ambiente deve ser `0600`.

## 7. Contrato

O contrato `proxmox_ve.inventory.v1.0.0` é neutro em relação ao backend e documentado em [`contract/README.md`](contract/README.md). As chaves estáveis usadas pelos adapters seguem o padrão `otex-proxmox-ve.<entidade>.<metrica>[<id>]`, e listas de entidades usam `<nome>.discovery`. strings são enviadas como texto, números sem notação científica e booleanos como `1`/`0` quando o backend não aceita `bool`. O contexto da observação fica em `labels.context` (por padrão `host_name`).

## 8. Testes

```bash
go test -race ./...
go vet ./...
gofmt -l .
```

Os testes cobrem:

- validação e merge do contrato, incluindo logs e traces;
- carregamento de configuração, env overrides e segredos por arquivo/env;
- cliente HTTP/TLS/token/retry/cache/cancelamento com `httptest`;
- redaction de token e de padrões de credenciais em logs e erros;
- coletores com API mockada, incluindo todas as entidades e descobertas obrigatórias;
- degradação parcial e filtros de descoberta;
- adapters Zabbix, OTLP (métricas, logs e traces), Prometheus, HTTP e JSON;
- `-version` e o ciclo de exportação no binário.

Os testes usam fixtures mockadas. Não houve validação contra um servidor PVE real nesta release; não declare compatibilidade além do que foi testado.

## 9. Release 0.1.0

A versão `0.1.0` é publicada com a tag `otex-proxmox-ve/v0.1.0`. Cada release contém:

- changelog e release notes;
- binários `otex-proxmox-ve-linux-amd64` e `otex-proxmox-ve-linux-arm64`;
- `checksums.txt` com SHA-256 dos binários;
- versão do contrato e SDK Go `0.1.0`.

Build reproducível dos artefatos:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o otex-proxmox-ve-linux-amd64 ./cmd/otex-proxmox-ve
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o otex-proxmox-ve-linux-arm64 ./cmd/otex-proxmox-ve
sha256sum otex-proxmox-ve-linux-* > checksums.txt
```

Rollback: substitua o binário pela tag anterior e restaure o JSON de configuração usado naquela versão. Não existe tag anterior neste módulo; em caso de falha, interrompa o serviço, mantenha o token fora do host afetado e reinstale a versão `0.1.0` conferindo `checksums.txt`.

## 10. Limitações conhecidas

- OTLP/gRPC não é implementado diretamente; use um OTel Collector.
- A API RRD do PVE (`/cluster/rrd` e afins) não é consultada: séries históricas pertencem ao backend de telemetria, não ao contrato de inventário.
- Comandos de guest agent e executores internos do PVE não são usados; somente endpoints documentados e somente leitura.
- Configurações de guest são contadas e convertidas em discos/interfaces; valores livres de `Env`, `Cmd`, `sshkeys` e senhas não são publicados.
- `backup_lookback_seconds` filtra arquivos de backup por `ctime`; relógios dessincronizados no PVE podem afetar o filtro.
- Releases são versionadas de forma independente dos demais módulos OTEX.

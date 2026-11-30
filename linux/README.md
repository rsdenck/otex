# otex-linux

Exporter Go para **Linux** (RHEL e derivados). Faz parte da coleção OTEX de exporters independentes e publica telemetria normalizada em `linux.inventory.v1.0.0` através dos adapters do SDK Go compartilhado. O binário `linux-exporter` lê apenas arquivos de `/proc`, `/sys`, `/etc` e `/run`: não executa comandos externos, não usa D-Bus e não depende de interpretadores.

- **Versão:** `0.1.0`
- **Contrato:** `linux.inventory.v1.0.0`
- **Runtime:** binário estático Linux AMD64/ARM64, `linux-exporter`
- **Go mínimo:** 1.23
- **SDK Go:** `github.com/rsdenck/otex/sdk/go` `0.1.0`

## 1. O que é coletado

| Coletor | Fontes e dados |
| --- | --- |
| `os` | `/etc/os-release`, `/etc/redhat-release`, kernel via `/proc/sys/kernel/osrelease`, processo init, uptime e boot time |
| `cpu` | `/proc/stat`: jiffies por modo e percentual de ocupação calculado por delta entre ciclos |
| `memory` | `/proc/meminfo`: total, livre, disponível, buffers, cache, swap e percentual de uso; alerta quando disponível cai abaixo de 10% |
| `load` | `/proc/loadavg`: médias de 1/5/15 minutos, threads executáveis, total de threads e último PID |
| `processes` | `/proc/<pid>/stat` e `/proc/<pid>/status`: estado, PPID, CPU, threads, RSS, memória virtual e nice; sem `cmdline` |
| `network` | `/proc/net/dev` e `/sys/class/net/<iface>/statistics`: bytes, pacotes, erros, descartes e estado operacional |
| `block` | `/proc/diskstats` e `/sys/block`: leituras, escritas, setores, tempos, fila, descarte, modelo e flag `rotational` |
| `filesystems` | `/proc/mounts` e `syscall.Statfs`: capacidade, livre, disponível, inodes e uso percentual; alerta acima de 90% |
| `cgroup` | `/sys/fs/cgroup` (v2): `cpu.stat`, `cpu.max`, `memory.current`, `memory.max`, `pids.current`, `pids.max` e `io.stat` por dispositivo |
| `systemd` | presença do serviço do sistema e contagem de unidades em `/etc/systemd/system` e `/run/systemd/system`; sem chamada à API do systemd |
| `security` | SELinux (`/sys/fs/selinux/enforce`) e metadados DMI (`/sys/class/dmi/id`) |
| `entropy` | `/proc/sys/kernel/random/entropy_avail` e `poolsize` |
| `file_descriptors` | `/proc/sys/fs/file-nr`: descritores alocados, máximo e percentual usado |

Cada coletor gera um span `collect.<nome>` com duração e status. Falhas parciais são registradas em `collector_failures`, no campo `error` do host e como spans `STATUS_CODE_ERROR`; os demais dados seguem no lote. O lote é validado pelo SDK antes de qualquer exportação.

## 2. Arquitetura

```text
/proc, /sys, /etc, /run  (arquivos e syscalls)
     │  roots configuráveis
     ▼
collector (13 coletores independentes, filesystem-based)
     │  contract.Batch validado com observations, discoveries, logs e traces
     ▼
adapters do SDK Go
     ├── zabbix       sender protocol em Go puro
     ├── otlp         OTLP/HTTP JSON de métricas (/v1/metrics)
     ├── otlp_logs    OTLP/HTTP JSON de logs (/v1/logs)
     ├── otlp_traces  OTLP/HTTP JSON de traces (/v1/traces)
     ├── prometheus   text exposition
     ├── http         POST de JSON normalizado, com X-OTEX-Signal
     └── json         stdout ou arquivo, com suporte a NDJSON
```

## 3. Build e execução

```bash
cd linux
go test -race ./...
go build -o linux-exporter ./cmd/linux-exporter

./linux-exporter -version
./linux-exporter -config examples/config.json -once
```

Variáveis de ambiente úteis:

| Variável | Finalidade |
| --- | --- |
| `OTEX_LINUX_CONFIG` | caminho padrão do arquivo de configuração |
| `OTEX_LINUX_HOST` | substitui `host_name` |
| `OTEX_LINUX_INTERVAL_SECONDS` | substitui `interval_seconds` |
| `OTEX_LINUX_PROC_ROOT` | substitui `proc_root` |
| `OTEX_LINUX_SYS_ROOT` | substitui `sys_root` |
| `OTEX_LINUX_ETC_ROOT` | substitui `etc_root` |
| `OTEX_LINUX_RUN_ROOT` | substitui `run_root` |
| `OTEX_LINUX_LOG_LEVEL` | substitui `log_level` |
| `OTEX_LINUX_ZABBIX_SERVER` | substitui `exporters.zabbix.server` |
| `OTEX_LINUX_ZABBIX_HOST` | substitui `exporters.zabbix.host` |
| `OTEX_LINUX_ZABBIX_ENABLED` | `true`/`false` para habilitar o adapter Zabbix |

Flags:

```text
-config string   arquivo de configuração JSON
-once            coleta/exporta um lote e encerra
-version         imprime versão do módulo e do contrato
```

## 4. Configuração

Copie [`examples/config.json`](examples/config.json) e ajuste. O exemplo mantém todos os adapters desligados e usa os roots padrão de um sistema Linux normal.

### Roots e intervalo

| Campo | Padrão | Finalidade |
| --- | --- | --- |
| `host_name` | `linux-host` | identidade do host e rótulo `context` das observações |
| `interval_seconds` | `60` | intervalo entre ciclos |
| `proc_root` | `/proc` | raiz de leitura do procfs |
| `sys_root` | `/sys` | raiz de leitura do sysfs |
| `etc_root` | `/etc` | raiz de arquivos de release e unidades systemd |
| `run_root` | `/run` | raiz de arquivos de runtime do systemd |
| `log_level` | `info` | `debug`, `info`, `warn` ou `error` |

Os roots são configuráveis para que testes possam usar diretórios com dados fictícios sem tocar o filesystem do host.

### Coletores

Todos os campos em `collectors` são booleanos e começam habilitados: `os`, `cpu`, `memory`, `load`, `processes`, `network`, `block`, `filesystems`, `cgroup`, `systemd`, `security`, `entropy` e `file_descriptors`.

### Limites

| Campo em `limits` | Padrão | Finalidade |
| --- | --- | --- |
| `processes` | `50` | máximo de processos por ciclo, ordenados por RSS |
| `interfaces` | `100` | máximo de interfaces de rede |
| `mounts` | `200` | limite de montagens e de unidades systemd em descoberta |
| `log_tail_lines` | `100` | reservado para consumidores que leem logs com `tail` |

### Permissões mínimas

- Linux com `/proc` e `/sys` montados; leitura mundial é suficiente para a maioria dos arquivos.
- `/proc/<pid>/status` e `/proc/<pid>/stat` de processos de outros usuários podem exigir `root` ou capacidade `CAP_SYS_PTRACE`, dependendo da configuração do kernel.
- O servidor systemd unit de exemplo aplica `NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome` e `ReadOnlyPaths=/proc /sys /etc`.
- Arquivo de configuração com permissão `0600`, sem credenciais.
- O exporter não executa comandos externos nem abre sockets do systemd; ajuste os roots para ambientes em contêiner.

### Exporters

| Adapter | Configuração mínima | Observação |
| --- | --- | --- |
| `zabbix` | `server`, `host`, `enabled` | protocolo sender na porta 10051; `tls=true` habilita TLS com verificação |
| `otlp` | `enabled`, `endpoint` | métricas em `POST /v1/metrics` |
| `otlp_logs` | `enabled`, `endpoint` | registros em `POST /v1/logs` |
| `otlp_traces` | `enabled`, `endpoint` | spans em `POST /v1/traces` |
| `prometheus` | `listen`, `path` | últimas observações em texto Prometheus |
| `http` | `url` | JSON normalizado, com `X-OTEX-Signal` por sinal e headers configuráveis |
| `json` | `path` | `stdout` ou arquivo; `ndjson=true` ativa uma linha por sinal |

O sufixo `/v1/<sinal>` é acrescentado automaticamente quando o endpoint OTLP termina na raiz do coletor.

## 5. Sinais e contrato

O lote `batch` usa `source=otex-linux` e `contract_version=linux.inventory.v1.0.0`. As entidades publicadas são `host`, `process`, `interface`, `block_device`, `filesystem`, `cgroup` e `cgroup_io_device`. As listas de descoberta cobrem `process`, `interface`, `block_device`, `filesystem`, `cgroup_io_device` e `systemd_unit`.

Logs são gerados quando memória disponível fica abaixo de 10%, uso de filesystem passa de 90% ou uso de memória do cgroup passa de 90%. Traces são spans `collect.<nome>` com o atributo `collector` e duração de cada execução. O catálogo completo de nomes, tipos e unidades segue as métricas descritas na seção 1 e o contrato comum em [`../docs/TELEMETRY-CONTRACT.md`](../docs/TELEMETRY-CONTRACT.md).

## 6. Segurança e confiabilidade

- Leitura somente de arquivos e syscalls; nenhum shell, comando externo ou D-Bus.
- `/proc/<pid>/cmdline` não é lido, evitando publicar argumentos de processos.
- Roots configuráveis permitem isolar o coletor em ambientes de teste e contêineres.
- Limites de processos, interfaces e montagens controlam cardinalidade e custo de coleta.
- Falha em um coletor não descarta os demais: o host passa a `status=degraded` e o erro é truncado.
- Validação do lote antes da exportação, inclusive logs e traces.
- Adapters com timeout, `context.Context` e verificação TLS por padrão; segredos nunca são gravados na configuração.

## 7. Testes

```bash
go test -race ./...
go vet ./...
```

Os testes cobrem parsing de `/proc` e `/sys` com diretórios fictícios, deltas de CPU, limites de cardinalidade, carregamento e validação de configuração, overrides por ambiente, geração de logs e spans, e os adapters do SDK.

## 8. Limitações conhecidas

- Apenas cgroup v2 é lido; o caminho é `/sys/fs/cgroup` e pode ser remapeado via `sys_root`.
- O coletor `systemd` conta arquivos de unidade; não consulta o estado dos serviços via D-Bus.
- Sem `/proc` e `/sys` o coletor não produz a maioria das métricas; `-once` com um diretório de dados fictícios facilita testes.
- Não há leitura de `cmdline`, portanto nomes de comando completos não são exportados.
- Releases são versionadas de forma independente dos demais módulos OTEX.

## 9. Release

Tags seguem o padrão `linux/vX.Y.Z` (atual: `linux/v0.1.0`). Cada release publica:

- changelog e release notes;
- binários `linux-exporter-linux-amd64` e `linux-exporter-linux-arm64`;
- `checksums.txt` (SHA-256);
- versão do contrato e requisitos de leitura de `/proc` e `/sys`.

Rollback: substitua o binário pela tag anterior. A primeira release usa o contrato `linux.inventory.v1.0.0`; mudanças futuras que alterem a forma do lote exigem nova versão `MAJOR` do contrato.

# Release notes — otex-linux 0.2.0

Data: 2026-11-30

## Resumo

Release de padronização do exporter Go para Linux. O binário `otex-linux` lê procfs e sysfs, normaliza os dados em `linux.inventory.v1.0.0` e os envia pelos adapters do SDK Go: Zabbix sender em Go puro, OTLP/HTTP JSON para métricas, logs e traces, Prometheus text, HTTP/JSON e JSON/NDJSON. Nenhum comando externo, interpretador ou D-Bus é necessário.

## Novidades

- Treze coletores: sistema operacional, CPU com percentual por delta, memória, load, processos, rede, block, filesystems, cgroup v2, systemd por arquivos de unidade, segurança, entropy e descritores de arquivo.
- Roots configuráveis (`proc_root`, `sys_root`, `etc_root`, `run_root`) para testes e ambientes em contêiner.
- Limites de processos, interfaces e montagens e degradação parcial quando um coletor falha.
- Logs estruturados e spans por coletor no mesmo lote validado.
- Flags `-config`, `-once` e `-version` e unit systemd com `NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome` e `ReadOnlyPaths`.
- Binários Linux AMD64 e ARM64 com `checksums.txt` (SHA-256).

## Compatibilidade

| Componente | Versão |
| --- | --- |
| `otex-linux` | 0.2.0 |
| Contrato | `linux.inventory.v1.0.0` |
| SDK Go | `github.com/rsdenck/otex/sdk/go` 0.1.0 |
| Go para build | 1.23+ |
| Sistema operacional | Linux com `/proc` e `/sys` disponíveis |
| Cgroup | v2 em `/sys/fs/cgroup` |
| Sistemas testados em CI | Linux AMD64, Linux ARM64 |
| Backends suportados | OTLP, Zabbix APM, Coroot, Prometheus, HTTP/JSON |

## Atualização

1. Baixe `otex-linux-amd64` ou `otex-linux-arm64` da tag `otex-linux/v0.2.0` e confira `checksums.txt`.
2. Instale o binário em `/usr/local/bin/otex-linux` e copie `examples/config.json` para `/etc/otex/linux.json`, ajustando `host_name`, roots e exporters.
3. Instale `examples/otex-linux.service` com `Environment=OTEX_LINUX_CONFIG=/etc/otex/linux.json` e recarregue o systemd.
4. Confira a versão com `./otex-linux -version` antes de iniciar o serviço.

## Rollback

Volte ao binário da tag `linux/v0.1.0` e mantenha o contrato `linux.inventory.v1.0.0`. O conteúdo funcional e o contrato são equivalentes; a mudança é de nomenclatura, diretório, módulo Go e binário.

## Problemas conhecidos

- O coletor `systemd` conta arquivos de unidade; não consulta o estado dos serviços via D-Bus.
- Cgroup v1 não é suportado; o caminho padrão é `/sys/fs/cgroup` e pode ser alterado via `sys_root`.
- A leitura de processos de outros usuários pode exigir privilégios adicionais dependendo do kernel.
- Os testes usam roots fictícios; não houve validação em uma frota real nesta release.

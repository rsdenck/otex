# Changelog — otex-linux

Todas as mudanças relevantes são documentadas aqui. Formato baseado em Keep a Changelog e SemVer.

## [0.1.0] - 2026-11-30

### Added

- Módulo Go `github.com/rsdenck/otex/linux` com versão própria (`0.1.0`), binário `linux-exporter` e tag de release `linux/v0.1.0`.
- Contrato versionado `linux.inventory.v1.0.0` com entidades `host`, `process`, `interface`, `block_device`, `filesystem`, `cgroup` e `cgroup_io_device` e descobertas correspondentes.
- Treze coletores filesystem-based, sem comandos externos nem D-Bus: `os`, `cpu`, `memory`, `load`, `processes`, `network`, `block`, `filesystems`, `cgroup`, `systemd`, `security`, `entropy` e `file_descriptors`.
- Leitura configurável de `/proc`, `/sys`, `/etc` e `/run` por `proc_root`, `sys_root`, `etc_root` e `run_root`, com overrides por variáveis de ambiente.
- Cálculo de percentual de CPU por delta entre ciclos, limites de cardinalidade para processos, interfaces e montagens e degradação parcial por coletor.
- Logs estruturados para condições de memória, filesystem e cgroup, além de um span `collect.<nome>` por coletor.
- Configuração externa JSON com validação, exporters do SDK Go (incluindo `otlp_logs` e `otlp_traces`), flags `-config`, `-once` e `-version`.
- Exemplo de configuração, unit systemd com endurecimento, documentação de instalação, segurança e release.
- Testes com roots fictícios para parsing, configuração, contrato e adapters, executados com `go test -race ./...`.

### Security

- Nenhum comando externo, shell, D-Bus ou leitura de `/proc/<pid>/cmdline`.
- Configuração sem credenciais e adapters com verificação TLS por padrão.

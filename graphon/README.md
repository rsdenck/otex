OTEX - Hub de Exporters para OpenTelemetry (OTEL)

> Este README descreve o módulo Graphon/gg-exporter. A visão atual de responsabilidades do projeto está no [README raiz](../../README.md); templates Zabbix são mantidos no repositório [ZT](https://github.com/rsdenck/zt).

Visão geral
- OTEX é um hub para exporters de OpenTelemetry. O objetivo é facilitar a integração de diferentes exporters com backends diversos, começando pelo goglobal exporter, que envia métricas para Zabbix via zabbix_sender.

Arquitetura do projeto
- Exporter goglobal (gg-exporter) faz a coleta de métricas em várias camadas e envia para o Zabbix usando zabbix_sender.
- Metricas cobertas: ver seção de métricas abaixo.
- Instalação: instala o gg-exporter como binário Windows (.exe) via installer; distribuição de artefatos via Release no GitHub.
- CI/CD: pipeline continua para build de binários (Linux/Windows), publicando o .exe no Release. Sem ARGO CD/K8s no pipeline (conforme ajuste solicitado).

Como instalar (Windows)
- Baixe o instalador gg-exporter-installer.exe a partir do Release do repositório.
- Execute o instalador e siga as instruções (padrão: diretório de instalação, criação de atalho, opção de iniciar com Windows).
- Após a instalação, execute o gg-exporter.exe com parâmetros básicos:
  -gg-exporter.exe -server "<zabbix_server>" -host "<host>" -interval 60
- Para alterações de configuração, ajuste as variáveis de ambiente ou use uma flag de linha de comando conforme necessário.

Como compilar localmente (para desenvolvimento)
- Requisitos: Go 1.20+.
- Comandos:
  - go mod tidy
  - go build -o gg-exporter.exe ./graphon/cmd/exporter

Métricas suportadas (resumo por camada)
- Camada: Host metrics
  - goglobal.host.cpu_usage_percent
  - goglobal.host.memory_usage_percent
  - goglobal.host.memory_available_bytes
  - goglobal.host.swap_usage_percent
  - goglobal.host.disk_usage_percent
  - goglobal.host.disk_latency_ms
  - goglobal.host.network_rx_bytes
  - goglobal.host.network_tx_bytes
  - goglobal.host.processes_active
  - goglobal.host.threads_active
- Camada: Session Limits (extremamente crítico)
  - goglobal.host.max_sessions_per_user
  - goglobal.host.max_sessions_total
  - goglobal.host.sessions_used
  - goglobal.host.sessions_free
  - goglobal.host.sessions_utilization_percent
- Camada: Licencing Metrics
  - goglobal.license.total
  - goglobal.license.used
  - goglobal.license.available
  - goglobal.license.utilization_percent
  - goglobal.license.expiration_days
  - goglobal.license.type
  - goglobal.license.version
- Camada: User Session Analytics
  - goglobal.user.sessions
  - goglobal.user.cpu_usage
  - goglobal.user.memory_usage
  - goglobal.user.network_usage
  - goglobal.user.session_duration_seconds
  - goglobal.user.input_latency_ms
  - goglobal.user.bandwidth_bytes
- Camada: Application Runtime
  - goglobal.app.sessions
  - goglobal.app.cpu_usage
  - goglobal.app.memory_usage
  - goglobal.app.process_count
  - goglobal.app.start_failures
  - goglobal.app.launch_time_ms
  - goglobal.app.crash_count
- Camada: Process Analytics
  - goglobal.processes.total
  - goglobal.process.cpu_usage
  - goglobal.process.memory_usage
  - goglobal.process.io_read_bytes
  - goglobal.process.io_write_bytes
  - goglobal.process.start_time
  - goglobal.process.crash_total
- Camada: Memory Safety Limits
  - goglobal.host.min_physical_memory
  - goglobal.host.min_virtual_memory
  - goglobal.host.physical_memory_available
  - goglobal.host.virtual_memory_available
  - goglobal.host.memory_pressure_percent
- Camada: Network Telemetry
  - goglobal.network.bandwidth_usage_bytes
  - goglobal.network.packet_loss_percent
  - goglobal.network.latency_ms
  - goglobal.network.retransmits_total
  - goglobal.network.connections_active
- Camada: Application Publishing
  - goglobal.apps.published_total
  - goglobal.apps.active_sessions
  - goglobal.apps.launch_success_total
  - goglobal.apps.launch_failure_total
  - goglobal.apps.disabled_total
- Health Metrics
  - goglobal.service.status
  - goglobal.service.uptime_seconds
  - goglobal.service.restart_total
  - goglobal.service.crash_total

Notas finais
- Este README é o guia principal para o OTEX como Hub de Exporters para OTEL. A ideia é manter a simplicidade de distribuição com um instalador Windows, sem dependência de ARGO CD/K8s no pipeline de produção atual.

OTEX - Hub de Exporters para OpenTelemetry (OTEL)

Visão geral
- OTEX é um hub para exporters de OpenTelemetry. O objetivo é facilitar a integração de diferentes exporters com backends diversos, começando pelo goglobal exporter, que envia métricas para Zabbix via zabbix_sender.
- Não é necessário depender de ARGO CD/K8s no pipeline de produção atual; o foco é build, distribuição e instalação direta em ambientes Windows.

Arquitetura principal (nível alto)
- Exporters conectados ao OTEL Collector, com um hub (OTEX) que agrega métricas de várias camadas e as envia para backends suportados.
- Primeiro exporter implementado: goglobal (gg-exporter) que envia métricas para Zabbix via zabbix_sender.

Métricas suportadas (principalmente as solicitadas)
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
- Camada: Session Limits (extremely critical)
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

Instalação (Windows)
- Instale o instalador gg-exporter-installer.exe disponível nas Releases do repositório.
- O instalador cria o diretório padrão (por exemplo: C:\Program Files\gg-exporter), instala o gg-exporter.exe, cria atalho e opção de iniciar pelo Windows Run.
- Inicie o executável com as opções: -server, -host e -interval (ex.: 60)

Compilação local (para desenvolvimento)
- Requisitos: Go 1.20+.
- Comandos:
  - go mod tidy
  - go build -o gg-exporter.exe ./graphon/cmd/exporter

Distribuição e Release
- O repositório utiliza GitHub Actions para builds e releases.
- Ao criar uma tag (ex.: v1.0.0), um release é criado e o Windows binary (gg-exporter-windows-amd64.exe) é publicado como asset no Release correspondente.

Notas finais
- Este README serve como visão geral do OTEX como hub de exporters para OTEL. Não usamos ARGO CD no pipeline de produção atual; o foco está em distribuição confiável via releases e instaladores.
- Se desejar, posso acrescentar um patch de instalação para outros sistemas operacionais no futuro (Linux/macOS).

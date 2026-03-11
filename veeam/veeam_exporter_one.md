# Camada: Backup Infrastructure
- Backup Server
| Métrica                                    | Tipo  |
| ------------------------------------------ | ----- |
| `veeam_backup_server_status`               | gauge |
| `veeam_backup_server_cpu_usage_percent`    | gauge |
| `veeam_backup_server_memory_usage_percent` | gauge |
| `veeam_backup_server_active_sessions`      | gauge |
| `veeam_backup_server_pending_tasks`        | gauge |
| `veeam_backup_server_db_latency_ms`        | gauge |
| `veeam_backup_server_db_connections`       | gauge |
# Camada: Jobs Analytics
- Job performance
| Métrica                                 |
| --------------------------------------- |
| `veeam_job_duration_seconds`            |
| `veeam_job_data_processed_bytes`        |
| `veeam_job_data_read_bytes`             |
| `veeam_job_data_written_bytes`          |
| `veeam_job_compression_ratio`           |
| `veeam_job_dedup_ratio`                 |
| `veeam_job_throughput_bytes_per_second` |
| `veeam_job_processing_rate_mb_s`        |
# Job reliability
| Métrica                   |
| ------------------------- |
| `veeam_job_success_total` |
| `veeam_job_failure_total` |
| `veeam_job_warning_total` |
| `veeam_job_retry_total`   |
| `veeam_job_sla_violation` |
# Camada: VM Protection Metrics
- Veeam ONE monitora cada VM protegida.
| Métrica                            |
| ---------------------------------- |
| `veeam_vm_last_backup_timestamp`   |
| `veeam_vm_backup_size_bytes`       |
| `veeam_vm_restore_points_total`    |
| `veeam_vm_rpo_seconds`             |
| `veeam_vm_backup_duration_seconds` |
| `veeam_vm_backup_read_bytes`       |
| `veeam_vm_backup_write_bytes`      |
- Labels típicas:
vm_name
vm_id
cluster
datastore
job_name
# Camada: Proxy Analytics
- Proxy utilization
| Métrica                            |
| ---------------------------------- |
| `veeam_proxy_cpu_usage_percent`    |
| `veeam_proxy_memory_usage_percent` |
| `veeam_proxy_tasks_running`        |
| `veeam_proxy_tasks_max`            |
| `veeam_proxy_task_queue`           |
- Proxy transport
| Métrica                            |
| ---------------------------------- |
| `veeam_proxy_transport_mode`       |
| `veeam_proxy_hotadd_mount_time`    |
| `veeam_proxy_nbd_latency_ms`       |
| `veeam_proxy_directsan_latency_ms` |
# Camada: Data Transfer Pipeline
- Pipeline: VM → Proxy → Network → Repository
# Source read
| Métrica                        |
| ------------------------------ |
| `veeam_source_read_latency_ms` |
| `veeam_source_read_iops`       |
| `veeam_source_read_bytes`      |
# Proxy processing
| Métrica                         |
| ------------------------------- |
| `veeam_proxy_processing_rate`   |
| `veeam_proxy_compression_ratio` |
| `veeam_proxy_dedup_ratio`       |
# Network
| Métrica                             |
| ----------------------------------- |
| `veeam_network_transfer_rate_bytes` |
| `veeam_network_latency_ms`          |
| `veeam_network_packet_loss`         |
| `veeam_network_retransmits_total`   |
# Repository write
| Métrica                             |
| ----------------------------------- |
| `veeam_repository_write_latency_ms` |
| `veeam_repository_write_iops`       |
| `veeam_repository_write_bytes`      |
# Bottleneck Detection Model
| Métrica                            |
| ---------------------------------- |
| `veeam_bottleneck_source_percent`  |
| `veeam_bottleneck_proxy_percent`   |
| `veeam_bottleneck_network_percent` |
| `veeam_bottleneck_target_percent`  |
- Esses valores vêm de análise de tempo gasto em cada estágio.
# Repository Analytics
- Capacity
| Métrica                                 |
| --------------------------------------- |
| `veeam_repository_capacity_total_bytes` |
| `veeam_repository_capacity_used_bytes`  |
| `veeam_repository_capacity_free_bytes`  |
- Performance
| Métrica                             |
| ----------------------------------- |
| `veeam_repository_iops_read`        |
| `veeam_repository_iops_write`       |
| `veeam_repository_latency_read_ms`  |
| `veeam_repository_latency_write_ms` |
| `veeam_repository_queue_depth`      |
# Scale-Out Repository (SOBR)
| Métrica                                |
| -------------------------------------- |
| `veeam_sobr_extent_capacity_bytes`     |
| `veeam_sobr_extent_used_bytes`         |
| `veeam_sobr_extent_latency_ms`         |
| `veeam_sobr_offload_rate_bytes`        |
| `veeam_sobr_object_storage_latency_ms` |
# Backup Window Efficiency
| Métrica                                   |
| ----------------------------------------- |
| `veeam_backup_window_duration_seconds`    |
| `veeam_backup_window_utilization_percent` |
| `veeam_backup_concurrency_level`          |
| `veeam_backup_idle_time_seconds`          |
# Restore Analytics
| Métrica                              |
| ------------------------------------ |
| `veeam_restore_duration_seconds`     |
| `veeam_restore_data_bytes`           |
| `veeam_restore_throughput_bytes`     |
| `veeam_restore_vm_boot_time_seconds` |
# Change Rate Analytics
| Métrica                        |
| ------------------------------ |
| `veeam_vm_change_rate_percent` |
| `veeam_vm_daily_change_bytes`  |
| `veeam_vm_weekly_change_bytes` |
# Capacity Forecast
| Métrica                                  |
| ---------------------------------------- |
| `veeam_repository_growth_rate_bytes_day` |
| `veeam_repository_days_until_full`       |
| `veeam_repository_predicted_usage_bytes` |
# Visão geral da arquitetura
Veeam Infrastructure
   │
   ├─ Backup Server (VBR)
   ├─ Backup Proxies
   ├─ Repositories
   ├─ Hypervisors
   │
   ▼
Telemetry Agents (Go exporters)
   │
   ▼
OpenTelemetry Collector Layer
   │
   ├─ Metrics pipeline
   ├─ Logs pipeline
   ├─ Traces pipeline
   │
   ▼
Observability Platform
   ├─ Metrics DB
   ├─ Logs DB
   └─ Traces DB
# Layout de deployment
Backup Server
 └─ veeam-exporter

Proxies
 └─ proxy-exporter

Repositories
 └─ storage exporter

OTEL Layer
 ├─ otel-collector-1
 ├─ otel-collector-2
 └─ otel-collector-3

Observability
 ├─ Prometheus
 ├─ Tempo
 ├─ Loki
 └─ Grafana
 
# Change-rate analytics
veeam_vm_change_rate
( Usada para prever crescimento de storage. )
# Backup pipeline efficiency
veeam_backup_pipeline_efficiency
Comparação:
(effective_throughput / theoretical_max)
# Backup infrastructure saturation
veeam_proxy_saturation
veeam_repository_saturation

# Criar cada Componente.
- Você terá 4 tipos principais de exporters em Go:
| Exporter                    | Coleta                  | Onde instalar   |
| --------------------------- | ----------------------- | --------------- |
| `veeam-core-exporter`       | jobs, sessões, VMs, SLA | servidor VBR    |
| `veeam-proxy-exporter`      | CPU, tasks, transporte  | cada proxy      |
| `veeam-repository-exporter` | storage, IOPS, latência | cada repository |
| `veeam-network-exporter`    | tráfego proxy↔repo      | proxies         |

# Layout final da infraestrutura
Backup Server (VBR)
 ├─ veeam-core-exporter
 └─ otel-collector-agent

Backup Proxy 01
 ├─ veeam-proxy-exporter
 ├─ veeam-network-exporter
 └─ otel-collector-agent

Backup Proxy 02
 ├─ veeam-proxy-exporter
 ├─ veeam-network-exporter
 └─ otel-collector-agent

Repository 01
 ├─ veeam-repository-exporter
 └─ otel-collector-agent

Central Observability
 ├─ OTEL Collector Gateway
 ├─ Metrics DB
 ├─ Traces DB
 └─ Dashboards
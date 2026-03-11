# Métricas de Job (Backup / Replication)
| Métrica                              | Tipo    | Descrição                                                    |
| ------------------------------------ | ------- | ------------------------------------------------------------ |
| `veeam_job_status`                   | gauge   | estado atual (0=idle,1=running,2=success,3=warning,4=failed) |
| `veeam_job_duration_seconds`         | gauge   | duração da última execução                                   |
| `veeam_job_start_timestamp`          | gauge   | timestamp de início                                          |
| `veeam_job_end_timestamp`            | gauge   | timestamp de fim                                             |
| `veeam_job_retry_count`              | counter | número de retries                                            |
| `veeam_job_vm_count`                 | gauge   | número de VMs no job                                         |
| `veeam_job_processed_vms`            | gauge   | VMs processadas                                              |
| `veeam_job_failed_vms`               | gauge   | VMs falhadas                                                 |
| `veeam_job_warning_vms`              | gauge   | VMs com warning                                              |
| `veeam_job_throughput_bytes_per_sec` | gauge   | throughput médio                                             |
| `veeam_job_data_read_bytes`          | counter | dados lidos                                                  |
| `veeam_job_data_written_bytes`       | counter | dados escritos                                               |
| `veeam_job_backup_size_bytes`        | gauge   | tamanho do backup                                            |
| `veeam_job_dedup_ratio`              | gauge   | taxa de deduplicação                                         |
| `veeam_job_compression_ratio`        | gauge   | compressão                                                   |
| `veeam_job_change_rate`              | gauge   | taxa de mudança dos dados                                    |
| `veeam_job_queue_time_seconds`       | gauge   | tempo esperando execução                                     |
- Labels recomendadas
job_name
job_type
repository
proxy
vm

# Métricas de Sessão de Backup
| Métrica                          | Tipo    | Descrição          |
| -------------------------------- | ------- | ------------------ |
| `veeam_session_status`           | gauge   | estado da sessão   |
| `veeam_session_duration_seconds` | gauge   | duração            |
| `veeam_session_vm_count`         | gauge   | VMs na sessão      |
| `veeam_session_throughput_bytes` | counter | dados transferidos |
| `veeam_session_avg_speed`        | gauge   | velocidade média   |
| `veeam_session_tasks_running`    | gauge   | tarefas ativas     |
| `veeam_session_tasks_pending`    | gauge   | tarefas pendentes  |
| `veeam_session_tasks_failed`     | gauge   | tarefas falhadas   |


# Métricas de VM Task
| Métrica                            | Tipo |
| ---------------------------------- | ---- |
| `veeam_task_duration_seconds`      |      |
| `veeam_task_read_bytes`            |      |
| `veeam_task_write_bytes`           |      |
| `veeam_task_status`                |      |
| `veeam_task_latency_ms`            |      |
| `veeam_task_snapshot_time_seconds` |      |
| `veeam_task_hotadd_mount_time`     |      |
- Labels
vm_name
job_name
proxy
datastore

# Métricas de Proxy
| Métrica                        | Tipo    | Descrição                |
| ------------------------------ | ------- | ------------------------ |
| `veeam_proxy_status`           | gauge   | online/offline           |
| `veeam_proxy_cpu_usage`        | gauge   | CPU                      |
| `veeam_proxy_memory_usage`     | gauge   | memória                  |
| `veeam_proxy_active_tasks`     | gauge   | tasks ativas             |
| `veeam_proxy_max_tasks`        | gauge   | limite de tasks          |
| `veeam_proxy_network_rx_bytes` | counter | dados recebidos          |
| `veeam_proxy_network_tx_bytes` | counter | dados enviados           |
| `veeam_proxy_transport_mode`   | gauge   | hotadd / nbd / directsan |
| `veeam_proxy_queue_depth`      | gauge   | fila de tasks            |
| `veeam_proxy_io_latency_ms`    | gauge   | latência de IO           |
| `veeam_proxy_data_rate_bytes`  | gauge   | taxa de transferência    |
| `veeam_proxy_disk_read_bytes`  | counter |                          |
| `veeam_proxy_disk_write_bytes` | counter |                          |
- Labels
proxy_name
transport_mode
host
datacenter

# Comunicação Proxy ↔ Repository
| Métrica                                  | Tipo    | Descrição      |
| ---------------------------------------- | ------- | -------------- |
| `veeam_proxy_repository_latency_ms`      | gauge   | latência       |
| `veeam_proxy_repository_bandwidth_bytes` | gauge   | bandwidth      |
| `veeam_proxy_repository_packet_loss`     | gauge   | perda          |
| `veeam_proxy_repository_retransmits`     | counter | retransmissões |
| `veeam_proxy_repository_queue`           | gauge   | fila           |
| `veeam_proxy_repository_transfer_rate`   | gauge   | taxa           |
- Labels
proxy
repository
network_path
transport_mode

# Métricas de Repository
| Métrica                             | Tipo |
| ----------------------------------- | ---- |
| `veeam_repository_capacity_bytes`   |      |
| `veeam_repository_used_bytes`       |      |
| `veeam_repository_free_bytes`       |      |
| `veeam_repository_iops_read`        |      |
| `veeam_repository_iops_write`       |      |
| `veeam_repository_latency_ms`       |      |
| `veeam_repository_queue_depth`      |      |
| `veeam_repository_throughput_bytes` |      |
| `veeam_repository_health`           |      |
| `veeam_repository_tasks_active`     |      |

# Métricas de SOBR (Scale-Out Repository)
| Métrica                             | Tipo |
| ----------------------------------- | ---- |
| `veeam_sobr_extent_used_bytes`      |      |
| `veeam_sobr_extent_free_bytes`      |      |
| `veeam_sobr_extent_latency_ms`      |      |
| `veeam_sobr_rebalance_progress`     |      |
| `veeam_sobr_offload_rate`           |      |
| `veeam_sobr_object_storage_latency` |      |

# Métricas de Network
| Métrica                               |
| ------------------------------------- |
| `veeam_network_throughput_bytes`      |
| `veeam_network_latency_ms`            |
| `veeam_network_tcp_retransmits`       |
| `veeam_network_connections_active`    |
| `veeam_network_bandwidth_utilization` |

# Métricas de Storage Bottleneck
| Métrica                    |
| -------------------------- |
| `veeam_bottleneck_source`  |
| `veeam_bottleneck_proxy`   |
| `veeam_bottleneck_network` |
| `veeam_bottleneck_target`  |
- Valores:
0 normal
1 warning
2 critical

# Métricas de SLA
| Métrica                            |
| ---------------------------------- |
| `veeam_sla_backup_delay_seconds`   |
| `veeam_sla_last_success_timestamp` |
| `veeam_sla_violation`              |
| `veeam_rpo_seconds`                |
| `veeam_rto_seconds`                |

# Métricas de Restore
| Métrica                          |
| -------------------------------- |
| `veeam_restore_duration_seconds` |
| `veeam_restore_data_bytes`       |
| `veeam_restore_status`           |
| `veeam_restore_throughput`       |

# Métricas do Servidor VBR
| Métrica                      |
| ---------------------------- |
| `veeam_server_cpu_usage`     |
| `veeam_server_memory_usage`  |
| `veeam_server_disk_latency`  |
| `veeam_server_disk_queue`    |
| `veeam_server_network_usage` |

# Exemplo de modelo OTEL
- Metric:
veeam_proxy_repository_latency_ms
- Attributes:
proxy="proxy01"
repository="repo01"
transport="hotadd"
datacenter="dc1"
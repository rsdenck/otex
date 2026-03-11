# Métricas críticas para o Zabbix
- Host metrics
| Métrica                                |
| -------------------------------------- |
| `goglobal.host.cpu_usage_percent`      |
| `goglobal.host.memory_usage_percent`   |
| `goglobal.host.memory_available_bytes` |
| `goglobal.host.swap_usage_percent`     |
| `goglobal.host.disk_usage_percent`     |
| `goglobal.host.disk_latency_ms`        |
| `goglobal.host.network_rx_bytes`       |
| `goglobal.host.network_tx_bytes`       |
| `goglobal.host.processes_active`       |
| `goglobal.host.threads_active`         |


# Session limits (crítico)
| Métrica                          |
| -------------------------------- |
| `goglobal.sessions.total`        |
| `goglobal.sessions.active`       |
| `goglobal.sessions.idle`         |
| `goglobal.sessions.disconnected` |
| `goglobal.sessions.connecting`   |
| `goglobal.sessions.failed`       |
| `goglobal.sessions.reconnecting` |
| `goglobal.sessions.terminated`   |

# Métricas de sessão por estado
| Métrica                                   |
| ----------------------------------------- |
| `goglobal.sessions.cpu_usage_avg`         |
| `goglobal.sessions.memory_usage_avg`      |
| `goglobal.sessions.network_latency_ms`    |
| `goglobal.sessions.bandwidth_usage_bytes` |

# Camada: Session Limits (extremamente crítico)
| Métrica                                      |
| -------------------------------------------- |
| `goglobal.host.max_sessions_per_user`        |
| `goglobal.host.max_sessions_total`           |
| `goglobal.host.sessions_used`                |
| `goglobal.host.sessions_free`                |
| `goglobal.host.sessions_utilization_percent` |
- Exemplo:
sessions_utilization = sessions_used / max_sessions_total

# Camada: Licensing Metrics (FOCO PRINCIPAL)
| Métrica                                |
| -------------------------------------- |
| `goglobal.license.total`               |
| `goglobal.license.used`                |
| `goglobal.license.available`           |
| `goglobal.license.utilization_percent` |
| `goglobal.license.expiration_days`     |
| `goglobal.license.type`                |
| `goglobal.license.version`             |

# Licenciamento por host
| Métrica                       |
| ----------------------------- |
| `goglobal.license.host_limit` |
| `goglobal.license.host_usage` |

# Camada: User Session Analytics
| Métrica                                  |
| ---------------------------------------- |
| `goglobal.user.sessions`                 |
| `goglobal.user.cpu_usage`                |
| `goglobal.user.memory_usage`             |
| `goglobal.user.network_usage`            |
| `goglobal.user.session_duration_seconds` |
| `goglobal.user.input_latency_ms`         |
| `goglobal.user.bandwidth_bytes`          |

# Camada: Application Runtime
| Métrica                       |
| ----------------------------- |
| `goglobal.app.sessions`       |
| `goglobal.app.cpu_usage`      |
| `goglobal.app.memory_usage`   |
| `goglobal.app.process_count`  |
| `goglobal.app.start_failures` |
| `goglobal.app.launch_time_ms` |
| `goglobal.app.crash_count`    |
- Exemplo:
goglobal.app.chrome.sessions
goglobal.app.wordpad.sessions

# Camada: Process Analytics
| Métrica                           |
| --------------------------------- |
| `goglobal.processes.total`        |
| `goglobal.process.cpu_usage`      |
| `goglobal.process.memory_usage`   |
| `goglobal.process.io_read_bytes`  |
| `goglobal.process.io_write_bytes` |
| `goglobal.process.start_time`     |
| `goglobal.process.crash_total`    |

# Camada: Memory Safety Limits
| Métrica                                   |
| ----------------------------------------- |
| `goglobal.host.min_physical_memory`       |
| `goglobal.host.min_virtual_memory`        |
| `goglobal.host.physical_memory_available` |
| `goglobal.host.virtual_memory_available`  |
| `goglobal.host.memory_pressure_percent`   |

# Camada: Network Telemetry
| Métrica                                  |
| ---------------------------------------- |
| `goglobal.network.bandwidth_usage_bytes` |
| `goglobal.network.packet_loss_percent`   |
| `goglobal.network.latency_ms`            |
| `goglobal.network.retransmits_total`     |
| `goglobal.network.connections_active`    |

# Camada: Application Publishing
| Métrica                              |
| ------------------------------------ |
| `goglobal.apps.published_total`      |
| `goglobal.apps.active_sessions`      |
| `goglobal.apps.launch_success_total` |
| `goglobal.apps.launch_failure_total` |
| `goglobal.apps.disabled_total`       |

# Health Metrics
| Métrica                           |
| --------------------------------- |
| `goglobal.service.status`         |
| `goglobal.service.uptime_seconds` |
| `goglobal.service.restart_total`  |
| `goglobal.service.crash_total`    |

# --------------------------------------
# Previsão de saturação
license_usage_rate
license_growth_per_hour
license_exhaustion_prediction

# Métricas:
goglobal.license.utilization_percent
goglobal.license.consumption_rate
goglobal.license.predicted_exhaustion_minutes

# Estrutura do projeto
- goglobal-exporter

# Estrutura:
cmd/
   exporter/

internal/
   collectors/
       host.go
       sessions.go
       licenses.go
       apps.go
       processes.go

   goglobal/
       parser.go
       metrics.go

   zabbix/
       sender.go

# Métricas críticas para o Zabbix

# Objetivo do exporter
# Logs OTEL
fortigate.traffic.log
- Campos
src.ip
dst.ip
src.port
dst.port
policy.id
protocol
action
bytes
duration

# Firewall performance
| Métrica                                           |
| ------------------------------------------------- |
| `fortigate.firewall.sessions_active`              |
| `fortigate.firewall.sessions_limit`               |
| `fortigate.firewall.sessions_utilization_percent` |
| `fortigate.firewall.cpu_usage_percent`            |
| `fortigate.firewall.memory_usage_percent`         |

# Throughput
| Métrica                                |
| -------------------------------------- |
| `fortigate.traffic.bytes_total`        |
| `fortigate.traffic.bytes_per_second`   |
| `fortigate.traffic.packets_total`      |
| `fortigate.traffic.packets_per_second` |

# Policy analytics
| Métrica                          |
| -------------------------------- |
| `fortigate.policy.matches_total` |
| `fortigate.policy.denied_total`  |
| `fortigate.policy.allowed_total` |
| `fortigate.policy.top_hits`      |

# Interface metrics
| Métrica                                   |
| ----------------------------------------- |
| `fortigate.interface.rx_bytes`            |
| `fortigate.interface.tx_bytes`            |
| `fortigate.interface.errors`              |
| `fortigate.interface.drops`               |
| `fortigate.interface.utilization_percent` |

# VPN telemetry
| Métrica                            |
| ---------------------------------- |
| `fortigate.vpn.tunnels_active`     |
| `fortigate.vpn.bytes_in`           |
| `fortigate.vpn.bytes_out`          |
| `fortigate.vpn.handshake_failures` |

# Security telemetry
| Métrica                                     |
| ------------------------------------------- |
| `fortigate.security.ips_events_total`       |
| `fortigate.security.av_events_total`        |
| `fortigate.security.webfilter_blocks_total` |
| `fortigate.security.dlp_events_total`       |

# Session analytics
| Métrica                                |
| -------------------------------------- |
| `fortigate.sessions.active`            |
| `fortigate.sessions.new_per_second`    |
| `fortigate.sessions.closed_per_second` |
| `fortigate.sessions.duration_avg`      |


# Network analytics
| Métrica                              |
| ------------------------------------ |
| `fortigate.traffic.top_sources`      |
| `fortigate.traffic.top_destinations` |
| `fortigate.traffic.top_ports`        |
| `fortigate.traffic.top_protocols`    |

# Network traces

O exporter pode reconstruir o ciclo da conexão.

Trace:

fortigate.connection.trace

Spans:

session_start
policy_evaluation
nat_translation
utm_inspection
traffic_forward
session_end

Isso permite ver:

qual policy aplicou
quanto tempo demorou inspeção
se houve bloqueio
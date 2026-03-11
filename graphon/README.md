# Graphon Goglobal Exporter

This repository contains the goglobal exporter for Zabbix via zabbix_sender.
It collects metrics across multiple layers (Host, Sessions, Licenses, Apps, Processes)
and pushes them to a Zabbix server using the zabbix_sender utility.

Build notes:
- Requires Go 1.20+ and github.com/shirou/gopsutil/v3 for system metrics.
- Run: go run ./graphon/cmd/exporter -server <zabbix-server> -host <host> -interval 60

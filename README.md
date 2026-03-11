OTEX - OpenTelemetry Exporters Hub

Resumo
- OTEX é um hub para exporters de OpenTelemetry (OTEL). Facilita a integração de exporters com backends diversos através de uma arquitetura plugável, com distribuição simples e pipeline de CI/CD que gera releases estáveis. Não depende de ARGO CD/Kubernetes no ambiente de produção atual.
- O objetivo é suportar rapidamente novos exporters, padronizar nomes de métricas e simplificar a entrega de binários e installers para clientes.

Arquitetura (visão rápida)
- Exporters plugáveis: módulos que coletam métricas de fontes específicas e expõem em um formato comum.
- Hub OTEX: agrega métricas de múltiplos exporters e envia aos backends via adapters.
- Adapters back-end: conectores que enviam métricas para backends (ex.: Zabbix) no formato exigido.
- Distribuição: binários Windows e Linux, com installer Windows para facilitar a adoção.

Métricas (visão resumida, prefixo goglobal.*)
- Host: goglobal.host.* (cpu, memory, network, disk, processes, threads, etc.)
- Sessions: goglobal.sessions.* (total, active, idle, disconnected, connecting, failed, reconnecting, terminated)
- Licenses: goglobal.license.* (total, used, available, utilization_percent, expiration_days, type, version)
- User & Apps: goglobal.user.*, goglobal.app.*, goglobal.apps.* (publishing, runtime, health, etc.)
- Processes: goglobal.process.*
- Network: goglobal.network.*
- Health: goglobal.service.*

Como usar (Windows)
- Installer: graphon/installer/windows/gg-exporter-installer.nsi (gg-exporter-installer.exe)
- Run direto: gg-exporter.exe -server "<zabbix_server>" -host "<host>" -interval 60

Build local
- Requisitos: Go 1.20+
- Comandos:
  go mod tidy
  go build -o gg-exporter.exe ./graphon/cmd/exporter

Distribuição e Release
- CI/CD gera binários e releases no GitHub.
- Em releases, publica o Windows binary gg-exporter-windows-amd64.exe como asset.

Contribuição
- Contribuições são bem-vindas. Padronize nomes de métricas sob goglobal.* e adicione exporters/backends.

Licença
- Veja LICENSE no repositório (se aplicável).

Contato
- Este projeto é mantido no repositório rsdenck/otex no GitHub. Abra issues/PRs para propostas e correções.

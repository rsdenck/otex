# Changelog - otex-podman

## v0.1.0

- Implementação inicial do agente OTEX para Podman
- Servidor HTTP com endpoints /metrics, /health e /discovery/containers
- Estrutura base para coleta de métricas de containers Podman
- Configuração via variáveis de ambiente (OTEX_PODMAN_SOCKET, OTEX_LISTEN_ADDR)
- Build para Linux AMD64 e ARM64
- Logs estruturados
- Timeouts e graceful shutdown

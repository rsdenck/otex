# Release notes — otex-podman 0.1.0

Data: 2026-11-29

## Resumo

Primeira release do exporter Go para Podman. O módulo coleta disponibilidade, host, containers, pods, imagens, volumes, redes, storage e métricas de stats da API REST do Podman, normaliza tudo no contrato `podman.inventory.v1.0.0` e exporta via adapters independentes.

## Novidades

- Binário único para Linux AMD64 e ARM64, sem runtime adicional.
- Zabbix sender em Go puro: não é necessário instalar `zabbix_sender`.
- OTLP/HTTP JSON, Prometheus text, HTTP/JSON e JSON normalizado.
- Retry, TLS, token, cache, context/cancelamento e logs estruturados.
- Degradação parcial: falha em um endpoint não descarta os demais.
- Filtros regex para limitar containers e pods em discovery.
- Testes automatizados para cliente, coletores, contrato e todos os exporters.

## Compatibilidade

| Componente | Versão |
| --- | --- |
| `otex-podman` | 0.1.0 |
| Contrato | `podman.inventory.v1.0.0` |
| API Podman | `v6.0.0` (padrão, configurável) |
| Go para build | 1.23+ |
| Zabbix | 8.0+ quando consumido por templates ZT |
| Sistemas testados em CI | Linux AMD64, Linux ARM64 |

## Atualização

Não há release anterior. Para atualizar no futuro:

1. Substitua o binário pelo da nova tag.
2. Compare a versão do contrato em `./podman-exporter -version`.
3. Se a versão `MAJOR` mudar, atualize os templates ZT antes de reiniciar o coletor em produção.

## Rollback

Volte ao binário da tag anterior (`podman/v0.1.0` nesta release). O contrato `1.0.0` permanece válido para patch/minor.

## Problemas conhecidos

- OTLP/gRPC não é suportado diretamente.
- Métricas de load average e uptime dependem da leitura de `/proc`.
- Nenhuma validação foi feita contra um endpoint Podman real nesta release; os testes usam mocks HTTP completos.

# Release notes — otex-podman 0.2.0

Data: 2026-11-30

## Resumo

Segunda release do exporter Go para Podman. O módulo passa a publicar o contrato `podman.inventory.v2.0.0`, com logs e traces no mesmo lote, novas entidades e mais de 20 coletores. Os adapters de saída agora vêm do SDK Go compartilhado, incluindo OTLP/HTTP JSON separado para métricas, logs e traces. Nenhum valor de segredo é exportado.

## Novidades

- `/version` completo, stats detalhado por container, logs de stdout/stderr, `top` e mudanças no filesystem de containers.
- Inspect, stats e processos de pods; inspect e histórico de imagens; inspect de volumes e redes com subredes.
- Eventos com contadores e registros de log; segredos e configurações apenas como metadados.
- Span `collect.<nome>` por coletor e registros de log estruturados para stdout/stderr e eventos.
- Redaction de padrões de credenciais em logs e limites configuráveis de linhas, bytes, processos e inspeções por ciclo.
- Adapters `otlp_logs` e `otlp_traces` com endpoints próprios; HTTP/JSON separa os três sinais com `X-OTEX-Signal`.
- Novos campos de configuração e variáveis de ambiente para intervalo, timeout, nível de log, API version e limites de coleta.
- Binário único para Linux AMD64 e ARM64, sem runtime adicional, e `checksums.txt` (SHA-256).

## Compatibilidade

| Componente | Versão |
| --- | --- |
| `otex-podman` | 0.2.0 |
| Contrato | `podman.inventory.v2.0.0` |
| SDK Go | `github.com/rsdenck/otex/sdk/go` 0.1.0 |
| API Podman | `v6.0.0` (padrão, configurável) |
| Go para build | 1.23+ |
| Zabbix APM | 8.0+ quando usado como backend |
| Sistemas testados em CI | Linux AMD64, Linux ARM64 |
| Backends suportados | OTLP, Zabbix APM, Coroot, Prometheus, HTTP/JSON |

## Atualização

1. Substitua o binário pelo da tag `podman/v0.2.0` (`podman-exporter-linux-amd64` ou `podman-exporter-linux-arm64`) e confira `checksums.txt`.
2. Atualize `examples/config.json`: inclua os novos campos de `collectors` e os blocos `otlp_logs` e `otlp_traces` se quiser enviar os sinais separadamente.
3. Confirme a versão do contrato em `./podman-exporter -version`.
4. A passagem de `podman.inventory.v1.0.0` para `v2.0.0` é `MAJOR`: consumidores que validam a estrutura do lote devem ser atualizados antes de receber logs e traces. Quem consome apenas métricas existentes pode manter as chaves atuais.

## Rollback

Volte ao binário da tag `podman/v0.1.0` e restaure a configuração anterior. Como o contrato mudou de forma, consumidores que passaram a aceitar `v2.0.0` devem voltar a declarar `podman.inventory.v1.0.0` junto com o binário antigo.

## Problemas conhecidos

- OTLP/gRPC não é suportado diretamente; use um OTel Collector.
- A remoção de segredos em logs é baseada em padrões comuns e pode não cobrir formatos específicos de aplicação.
- `started_at_timestamp` e `created_timestamp` dependem da API fornecer valores numéricos.
- Métricas de load average e uptime dependem da leitura de `/proc`.
- Os testes usam API e endpoints HTTP mockados; não houve validação contra um endpoint Podman real nesta release.

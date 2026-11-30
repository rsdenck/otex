# Release notes - otex-proxmox-ve 0.1.0

Data: 2026-11-30

## Resumo

Primeira release do exporter Go para Proxmox VE. O módulo publica o contrato `proxmox_ve.inventory.v1.0.0`, cobre os endpoints documentados de inventário e status do PVE 8.x/9.x e usa os adapters do SDK Go compartilhado. Nenhum valor de credencial é exportado.

## Novidades

- Cliente HTTP com TLS verificado por padrão, token PVE no header `Authorization`, timeout configurável, retry com backoff e jitter, `Retry-After`, cache, context e logs estruturados.
- Coletores independentes para cluster, nós, QEMU, LXC, discos, rede, storage, backups, tarefas, HA, firewall, acesso, certificados, ACME, servidores de métricas, opções, subscription e replicação.
- Degradação parcial: falha em um endpoint não aborta o lote e é registrada em `collector_failures`, em logs e em spans de erro.
- 18 entidades e descobertas para `vm`, `container`, `storage`, `node_disk`, `network`, `task`, `backup`, `ha_resource` e `firewall_rule`, além de descobertas adicionais de baixa cardinalidade.
- Adapters Zabbix, OTLP métricas/logs/traces, Prometheus, HTTP/JSON e JSON/NDJSON vindos do SDK Go `0.1.0`.
- Redaction de token e de padrões de segredos em erros e logs; metadados de credenciais sem valores.
- Binário único para Linux AMD64 e ARM64, sem runtime adicional, e `checksums.txt` (SHA-256).

## Compatibilidade

| Componente | Versão |
| --- | --- |
| `otex-proxmox-ve` | 0.1.0 |
| Contrato | `proxmox_ve.inventory.v1.0.0` |
| SDK Go | `github.com/rsdenck/otex/sdk/go` 0.1.0 |
| API PVE | `/api2/json` do PVE 8.x/9.x (`api_base` configurável) |
| Go para build | 1.23+ |
| Sistemas testados em CI | Linux AMD64, Linux ARM64 (build) |
| Backends suportados | OTLP, Zabbix APM, Coroot, Prometheus, HTTP/JSON |

## Instalação

1. Baixe `otex-proxmox-ve-linux-amd64` ou `otex-proxmox-ve-linux-arm64` da tag `otex-proxmox-ve/v0.1.0` e valide com `sha256sum -c checksums.txt`.
2. Instale em `/usr/local/bin/otex-proxmox-ve` e copie `examples/otex-proxmox-ve.service` para `/etc/systemd/system/`.
3. Copie `examples/config.json` para `/etc/otex/otex-proxmox-ve/config.json` e configure `tls.ca_file` com a CA do PVE.
4. Crie `/etc/otex/proxmox-ve.env` com permissão `0600` contendo `OTEX_PROXMOX_VE_API_TOKEN` no formato `PVEAPIToken=user@realm!tokenid=secret`.
5. Crie o usuário `otex`, habilite o serviço e confirme com `./otex-proxmox-ve -version`.

## Rollback

Não existe versão anterior publicada neste módulo. Em caso de falha, pare o serviço, mantenha o token fora do host afetado e reinstale a versão `0.1.0` da tag `otex-proxmox-ve/v0.1.0` após conferir `checksums.txt`.

## Problemas conhecidos

- Os testes usam API e endpoints HTTP mockados. Não houve validação contra um servidor PVE real nesta release.
- OTLP/gRPC não é suportado diretamente; use um OTel Collector.
- Endpoints RRD e resultados de guest agent não são consultados.
- A remoção de segredos em texto é baseada em padrões comuns e no conhecimento do token configurado; não substitui revisão de dados sensíveis na origem.
- `backup_lookback_seconds` depende de `ctime` correto no PVE.

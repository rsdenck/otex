# Changelog

## 0.1.1

- Corrigido o header `Authorization` para `PBSAPIToken=userid!tokenid:secret`, conforme documentacao oficial do PBS.
- Entradas com `=` continuam aceitas e sao normalizadas para `:`.
- Validado contra Proxmox Backup Server 3.4 no LXC 950.

## 0.1.0

- Release inicial do exporter `otex-proxmox-pbs`.
- Contrato `proxmox_pbs.inventory.v1.0.0` com `source=otex-proxmox-pbs`.
- Cliente HTTP com TLS verificado, timeout, retry, context, logs estruturados e redaction de segredos.
- Coleta de inventário e telemetria de PBS com degradação parcial, `collector_failures`, `endpoint_failures` e spans de erro.
- Entidades e descobertas exigidas pela especificação.
- Configuração JSON, credencial por variável de ambiente ou arquivo, systemd unit e exemplo de config.
- Testes unitários com API HTTP simulada e validação do contrato.

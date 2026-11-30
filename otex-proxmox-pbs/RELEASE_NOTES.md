# Release Notes 0.1.1

Correção de compatibilidade de autenticação com a API real do Proxmox Backup Server 3.4.

## O que está incluído

- Exporter Go autocontido para Proxmox Backup Server.
- Contrato `proxmox_pbs.inventory.v1.0.0` e `source=otex-proxmox-pbs`.
- Coleta de versão, datastores, nodes, snapshots, tasks, jobs, remotes, tape, acesso, certificados, subscription e métricas.
- Falhas parciais de endpoint são registradas sem abortar o lote.
- Segredos de token, subscription e certificados não são exportados nem registrados em log.
- Binários para Linux amd64 e arm64 e arquivo `checksums.txt`.

## Atualização

Atualize o binário da tag `otex-proxmox-pbs/v0.1.1`, mantenha o contrato `proxmox_pbs.inventory.v1.0.0` e reinicie o serviço. O formato de configuração não mudou.

## Problemas conhecidos

- Chunks são exportados como estatísticas agregadas de GC.
- A autenticação foi validada contra PBS 3.4 real; a coleta completa ainda depende dos endpoints habilitados para o token.
- O modo stdout é destinado a desenvolvimento; em produção, use os adapters Zabbix, OTLP ou HTTP/JSON.

## Rollback

Remova a tag `otex-proxmox-pbs/v0.1.1`, restaure o binário e a configuração anteriores e reinicie o serviço.

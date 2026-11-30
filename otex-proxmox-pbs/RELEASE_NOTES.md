# Release Notes 0.1.0

Primeira release pública do `otex-proxmox-pbs`.

## O que está incluído

- Exporter Go autocontido para Proxmox Backup Server.
- Contrato `proxmox_pbs.inventory.v1.0.0` e `source=otex-proxmox-pbs`.
- Coleta de versão, datastores, nodes, snapshots, tasks, jobs, remotes, tape, acesso, certificados, subscription e métricas.
- Falhas parciais de endpoint são registradas sem abortar o lote.
- Segredos de token, subscription e certificados não são exportados nem registrados em log.
- Binários para Linux amd64 e arm64 e arquivo `checksums.txt`.

## Atualização

Não há versão anterior. Instale o binário, configure o token e o arquivo JSON e inicie o serviço systemd.

## Problemas conhecidos

- Chunks são exportados como estatísticas agregadas de GC.
- Os testes cobrem apenas respostas simuladas da API; compatibilidade com versões reais de PBS não foi validada.
- O modo stdout é destinado a desenvolvimento; em produção, configure um exporter OTex apropriado.

## Rollback

Remova a tag `otex-proxmox-pbs/v0.1.0`, restaure o binário e a configuração anteriores e reinicie o serviço.

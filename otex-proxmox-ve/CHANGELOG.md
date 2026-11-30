# Changelog - otex-proxmox-ve

Todas as mudanças relevantes são documentadas aqui. Formato baseado em Keep a Changelog e SemVer.

## [0.1.0] - 2026-11-30

### Added

- Cliente Go da API Proxmox VE com `http://`/`https://`, API token `PVEAPIToken=user@realm!tokenid=secret`, TLS verificado por padrão, timeout, retry com backoff e jitter, `Retry-After`, cache e cancelamento por contexto.
- Coletores independentes para `/version`, `/cluster/status`, `/cluster/resources`, `/nodes`, status de nó, QEMU (lista, status, config e snapshots), LXC (lista, status, config e snapshots), discos, rede, storage, conteúdo de backups, tarefas, backups do cluster, HA, firewall, usuários, papéis, ACL, certificados, ACME, servidores de métricas, opções do cluster, subscription e replicação.
- Contrato versionado `proxmox_ve.inventory.v1.0.0` com 18 entidades, descobertas obrigatórias e adicionais, catálogo de métricas, regras para logs/traces e política SemVer.
- Adapters de exportação desacoplados do SDK Go compartilhado: Zabbix sender em Go puro, OTLP/HTTP JSON (métricas, logs e traces), Prometheus text, HTTP/JSON e JSON stdout/arquivo com NDJSON.
- Configuração externa JSON com overrides por variáveis de ambiente e segredos somente por env var/arquivo.
- Logs estruturados com `log/slog`, spans `collect.<nome>` por coletor, degradação parcial com `collector_failures` e validação do lote antes da exportação.
- Testes unitários e de integração com API e endpoints HTTP mockados, incluindo redaction de token, contrato, coletores e `-version`.
- Unidade systemd de exemplo com `EnvironmentFile` e usuário não root.
- Documentação de escopo, segurança, permissões mínimas do token PVE, configuração, contrato, release e rollback.

### Security

- Nenhum segredo é gravado no código, no JSON de configuração, em logs, em erros ou em metadados exportados.
- Redaction de `PVEAPIToken=`, `Authorization: Bearer`, `password`, `token`, `secret` e `api_key` em corpos de erro e texto livre.
- Chaves sensíveis de configuração de guest são ignoradas; somente metadados de credenciais são publicados.
- TLS com verificação habilitada por padrão; `insecure_skip_verify` exige opt-in.

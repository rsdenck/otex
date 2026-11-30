# Versionamento - Projeto OTEX

## Política

Cada agente OTEX adota versionamento Semantic Versioning (SemVer) independente.

Formato: `MAJOR.MINOR.PATCH`

- **MAJOR**: mudanças incompatíveis na API ou contrato de telemetria
- **MINOR**: novas funcionalidades retrocompatíveis
- **PATCH**: correções de bugs retrocompatíveis

## Agentes e versões atuais

| Agente | Versão | Template ZT correspondente |
|--------|--------|---------------------------|
| otex-podman | v0.1.0 | zt-container-podman |
| otex-proxmox-ve | v0.1.0 | zt-virt-proxmox-ve |
| otex-proxmox-pbs | v0.1.0 | zt-backup-proxmox-pbs |
| otex-postgres | v0.1.0 | zt-db-postgresql |
| otex-docker | v0.1.0 | zt-container-docker |
| otex-kubernetes | v0.1.0 | zt-container-kubernetes |
| otex-ceph | v0.1.0 | zt-stg-ceph |
| otex-etcd | v0.1.0 | zt-db-etcd |
| otex-clickhouse | v0.1.0 | zt-db-clickhouse |
| otex-redis | v0.1.0 | zt-db-redis |
| otex-zeek | v0.1.0 | zt-sec-zeek |
| otex-suricata | v0.1.0 | zt-sec-suricata |

## Processo de release

Cada release deve conter:

1. Tag Git no formato `otex-<agente>/vMAJOR.MINOR.PATCH`
2. CHANGELOG.md atualizado
3. Release notes
4. Binários compilados para Linux AMD64 e ARM64
5. Checksums SHA-256
6. Documentação de atualização e rollback

## Contratos de telemetria

Os contratos de telemetria entre OTEX e ZT possuem versionamento independente e são documentados em `otex/pkg/contracts/`.

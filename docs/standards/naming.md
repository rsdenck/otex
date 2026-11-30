# Padrão de nomenclatura dos exporters OTEX

Esta convenção é obrigatória para nomes lógicos de exporters, documentação, contratos, releases e catálogos do repositório `rsdenck/otex`.

## Regra canônica

Todo exporter OTEX possui nome oficial no formato `otex-<tecnologia>`.

| Elemento | Padrão | Exemplo |
| --- | --- | --- |
| Nome lógico | `otex-<tecnologia>` | `otex-podman` |
| Identificador de origem | igual ao nome lógico | `source=otex-podman` |
| Título do README | nome lógico | `# otex-podman` |
| Notas de release | nome lógico e versão | `otex-podman 0.2.0` |

Regras:

- usar apenas letras minúsculas, dígitos e hífen;
- iniciar sempre com `otex-`;
- usar o nome da tecnologia monitorada, não o nome do backend;
- manter o mesmo nome em README, contrato, changelog, release notes e catálogo;
- não criar apelidos diferentes para a mesma tecnologia sem justificativa arquitetural;
- não usar o nome do repositório consumidor como parte do nome do exporter.

## Exemplos oficiais

| Nome OTEX | Tecnologia | Estado |
| --- | --- | --- |
| `otex-gglobal` | goglobal | ativo |
| `otex-podman` | Podman | ativo |
| `otex-linux` | Linux e RHEL | ativo |
| `otex-nginx` | Nginx | reservado |
| `otex-jmx` | JMX | reservado |
| `otex-postgres` | PostgreSQL | reservado |
| `otex-ceph` | Ceph | planejado |
| `otex-docker` | Docker | planejado |
| `otex-kubernetes` | Kubernetes | planejado |
| `otex-proxmox-ve` | Proxmox VE | planejado |
| `otex-proxmox-pbs` | Proxmox Backup Server | planejado |

Estado `reservado` significa que o nome canônico está definido, mas o módulo ainda não foi implementado. Estado `planejado` indica correspondência futura sem contrato publicado. Nenhum desses estados autoriza métricas inventadas.

## Módulos existentes

Por compatibilidade com releases já publicadas, os módulos atuais mantêm diretórios, caminhos de módulo Go, binários e tags curtos. O nome lógico oficial continua sendo `otex-*`.

| Nome oficial | Diretório | Módulo Go | Binário | Tag |
| --- | --- | --- | --- | --- |
| `otex-podman` | `podman/` | `github.com/rsdenck/otex/podman` | `podman-exporter` | `podman/vX.Y.Z` |
| `otex-linux` | `linux/` | `github.com/rsdenck/otex/linux` | `linux-exporter` | `linux/vX.Y.Z` |
| `otex-gglobal` | `graphon/` | `github.com/otex/gg-exporter` | `gg-exporter` | `graphon/vX.Y.Z` |

Novos módulos devem usar o padrão completo desde a primeira release:

```text
otex-<tecnologia>/
├── cmd/otex-<tecnologia>/
├── internal/
├── contract/ ou schema/
├── examples/
├── README.md
├── CHANGELOG.md
└── RELEASE_NOTES.md
```

Para novos módulos, o caminho do módulo Go deve ser `github.com/rsdenck/otex/otex-<tecnologia>`, o binário deve se chamar `otex-<tecnologia>` e a tag de release deve seguir `otex-<tecnologia>/vX.Y.Z`.

## Contrato de telemetria

O campo `source` do lote é sempre o nome oficial `otex-<tecnologia>`. Um módulo não deve publicar dados com um apelido diferente do declarado em seu README e contrato.

Mudanças no nome oficial são incompatíveis e exigem nova versão major do contrato de telemetria do módulo.

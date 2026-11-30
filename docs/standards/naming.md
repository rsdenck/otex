# Padrao de nomenclatura dos exporters OTEX

Esta convencao e obrigatoria para nomes logicos, diretorios, modulos Go, binarios, tags, documentacao, contratos, releases e catalogos do repositorio `rsdenck/otex`.

## Regra canonica

Todo exporter OTEX possui nome oficial no formato `otex-<tecnologia>`.

| Elemento | Padrao | Exemplo |
| --- | --- | --- |
| Nome logico | `otex-<tecnologia>` | `otex-podman` |
| Diretorio | `otex-<tecnologia>/` | `otex-podman/` |
| Modulo Go | `github.com/rsdenck/otex/otex-<tecnologia>` | `github.com/rsdenck/otex/otex-podman` |
| Binario | `otex-<tecnologia>` | `otex-podman` |
| Tag de release | `otex-<tecnologia>/vX.Y.Z` | `otex-podman/v0.3.0` |
| Campo `source` | igual ao nome logico | `source=otex-podman` |

Regras:

- usar apenas letras minusculas, digitos e hifen;
- iniciar sempre com `otex-`;
- usar o nome da tecnologia monitorada, nao o nome do backend;
- manter o mesmo nome em README, contrato, changelog, release notes e catalogo;
- nao criar apelidos diferentes para a mesma tecnologia sem justificativa arquitetural;
- nao usar o nome do repositorio consumidor como parte do nome do exporter.

## Exemplos oficiais

| Nome OTEX | Tecnologia | Estado |
| --- | --- | --- |
| `otex-gglobal` | goglobal | ativo |
| `otex-podman` | Podman | ativo |
| `otex-linux` | Linux e RHEL | ativo |
| `otex-proxmox-ve` | Proxmox VE | ativo |
| `otex-proxmox-pbs` | Proxmox Backup Server | ativo |
| `otex-traefik` | Traefik | reservado |
| `otex-springboot` | Spring Boot | reservado |
| `otex-nginx` | Nginx | reservado |
| `otex-jmx` | JMX | reservado |
| `otex-postgres` | PostgreSQL | reservado |

O catálogo completo por tecnologia está em [`zabbix-technology-catalog.md`](zabbix-technology-catalog.md).

Estado `reservado` significa que o nome canonico esta definido, mas o modulo ainda nao foi implementado. Nenhum nome reservado autoriza metricas inventadas.

## Modulos ativos

| Nome oficial | Diretorio | Modulo Go | Binario | Tag atual |
| --- | --- | --- | --- | --- |
| `otex-gglobal` | `otex-gglobal/` | `github.com/rsdenck/otex/otex-gglobal` | `otex-gglobal` | `otex-gglobal/v0.1.0` |
| `otex-podman` | `otex-podman/` | `github.com/rsdenck/otex/otex-podman` | `otex-podman` | `otex-podman/v0.3.0` |
| `otex-linux` | `otex-linux/` | `github.com/rsdenck/otex/otex-linux` | `otex-linux` | `otex-linux/v0.2.0` |
| `otex-proxmox-ve` | `otex-proxmox-ve/` | `github.com/rsdenck/otex/otex-proxmox-ve` | `otex-proxmox-ve` | `otex-proxmox-ve/v0.1.0` |
| `otex-proxmox-pbs` | `otex-proxmox-pbs/` | `github.com/rsdenck/otex/otex-proxmox-pbs` | `otex-proxmox-pbs` | `otex-proxmox-pbs/v0.1.1` |

O SDK Go compartilhado permanece em `sdk/go/` com o modulo `github.com/rsdenck/otex/sdk/go`. Ele e uma biblioteca, nao um exporter, e por isso nao usa o prefixo `otex-`.

## Estrutura obrigatoria de um modulo

```text
otex-<tecnologia>/
├── cmd/otex-<tecnologia>/
├── internal/
├── contract/ ou schema/
├── examples/
├── README.md
├── CHANGELOG.md
├── RELEASE_NOTES.md
└── VERSION
```

## Contrato de telemetria

O campo `source` do lote e sempre o nome oficial `otex-<tecnologia>`. Um modulo nao deve publicar dados com um apelido diferente do declarado em seu README e contrato.

Mudancas no nome oficial sao incompativeis e exigem nova versao major do modulo.

## Tags antigas

As tags `graphon/v*`, `podman/v*`, `linux/v*` e `sdk/go/v*` permanecem no historico do GitHub somente para rollback das versoes anteriores a padronizacao. Novos consumidores devem usar exclusivamente as tags `otex-*/v*`.

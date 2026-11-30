# Release notes - otex-gglobal 0.1.0

Primeira release com o nome oficial `otex-gglobal`. O modulo permanece funcionalmente equivalente ao antigo `gg-exporter`, mas agora segue o padrao de nomenclatura `otex-<tecnologia>` do repositorio.

## Versoes

| Componente | Versao |
| --- | --- |
| `otex-gglobal` | 0.1.0 |

## Assets

- `otex-gglobal` (Linux AMD64)
- `otex-gglobal.exe` (Windows AMD64)
- `checksums.txt` (SHA-256)

## Instalacao

1. Baixe os binarios da tag `otex-gglobal/v0.1.0` e confira `checksums.txt`.
2. No Windows, use `otex-gglobal-installer.exe` ou execute `otex-gglobal.exe` diretamente.
3. No Linux, execute `./otex-gglobal -help` para ver os parametros disponiveis.

## Rollback

As versoes anteriores publicadas como `graphon/` e `gg-exporter` permanecem disponiveis para rollback. Use o binario antigo caso precise restore exato do estado anterior.

## Limites conhecidos

- O modulo ainda nao usa o SDK Go compartilhado e nao possui contrato de telemetria versionado.
- Nao ha validacao ao vivo nesta release, apenas build e testes automatizados existentes.

# Templates legados no OTEX

## Situação

O arquivo `graphon/zt/zt-gglobal.yaml` existe no repositório desde os primeiros commits. Ele foi mantido para não remover funcionalidade já publicada.

## Decisão arquitetural

Com a separação formal de responsabilidades:

- **OTEX** = instrumentação, coleta e normalização;
- **ZT** = templates, LLD, triggers, macros, dashboards e integração com Zabbix.

O template acima é tratado como **artefato de compatibilidade**, não como local canônico de templates.

## Regras

1. Não excluir o arquivo sem autorização explícita.
2. Não adicionar novos templates Zabbix ao OTEX.
3. Novos templates e versões devem ser publicados em `rsdenck/zt`.
4. Quando o template goglobal precisar evoluir, crie `zt-db-gglobal` ou equivalente no ZT e mantenha o arquivo antigo apenas como histórico.

## Orientação para consumidores

Use o repositório ZT como fonte canônica. O arquivo deste diretório serve apenas para referência histórica e não garante compatibilidade com Zabbix 8.x.

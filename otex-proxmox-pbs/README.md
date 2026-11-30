# otex-proxmox-pbs

Exporter Go para Proxmox Backup Server (PBS). Ele lê a API PBS, aplica o contrato `proxmox_pbs.inventory.v1.0.0` e publica observações pelos adapters do SDK OTex.

## Escopo

Coleta:

- versão do servidor, nodes, discs, interfaces e serviços;
- datastores, namespaces, snapshots, grupos de backup, estatísticas agregadas de chunks e verificação;
- tasks, jobs de sync, jobs de verify, remotes e jobs de tape;
- tape drives, media, pools e changers;
- usuários, roles, ACL, certificados, configuração global e por node;
- subscription e métricas de status;
- descobertas de datastore, namespace, snapshot, task, remote, sync job, verify job, tape drive, tape media e node disk.

Todas as entidades usam `source=otex-proxmox-pbs`.

Falhas em um endpoint não abortam o lote. O observador `server` recebe as métricas `collector_failures` e `endpoint_failures`, além do campo `api_error` com texto sanitizado, e cada coleta afetada gera um span com `STATUS_CODE_ERROR`.

O módulo não gerencia o PBS, não executa backups e não lê arquivos locais do servidor. Toda a coleta é feita por HTTP.

## Segurança

- TLS é verificado por padrão. `tls.insecure_skip_verify` deve ser usado somente em teste.
- O token é enviado apenas no header `Authorization: PBSAPIToken=user@pbs!tokenid=secret`.
- O valor do token não aparece em logs, erros, spans, entidades, descobertas ou métricas.
- Logs estruturados usam `slog` e registram apenas a origem da credencial (`env`, `file` ou `none`).
- O cliente usa timeout, `context`, retry com backoff e redaction centralizada.
- A configuração não contém o valor do token: `auth.token_env` ou `auth.token_file` aponta para a credencial.
- `key`, `signature` e `pem` de subscription/certificados são deliberadamente ignorados.
- Não há runtime externo nem execução de comandos pelo binário.

## Permissões mínimas do token PBS

Use um token de usuário PBS (`userid@pbs`) com permissões somente de leitura:

- `datastore.audit` em `/datastore` para datastores, namespaces, snapshots, grupos, GC e verify;
- `remote.audit` em `/remote` para remotes;
- `tape.audit` em `/tape` para drives, media, pools e changers;
- `access.audit` em `/access` para usuários, roles e ACL;
- `system.audit` em `/system` para versão, config, subscription, métricas e certificados;
- `node.audit` em `/nodes` para tasks, disks, rede, serviços e config por node.

Evite tokens de `root@pam`. O exporter não solicita permissões de escrita.

## Instalação

Requisitos: Go 1.23 ou superior para compilar e um PBS com API HTTPS acessível.

```bash
git clone https://github.com/rsdenck/otex.git
cd otex/otex-proxmox-pbs
go build -o otex-proxmox-pbs ./cmd/otex-proxmox-pbs
sudo install -m 0755 otex-proxmox-pbs /usr/local/bin/otex-proxmox-pbs
sudo install -d -m 0750 /etc/otex
sudo install -m 0640 examples/config.json /etc/otex/proxmox-pbs.json
sudo install -m 0644 examples/otex-proxmox-pbs.service /etc/systemd/system/otex-proxmox-pbs.service
```

Defina o token fora do JSON:

```bash
printf '%s' 'COLOQUE_O_TOKEN_AQUI' | sudo tee /etc/otex/proxmox-pbs.token >/dev/null
sudo chmod 0600 /etc/otex/proxmox-pbs.token
```

Ajuste `auth.token_file` no JSON para `/etc/otex/proxmox-pbs.token`, ou mantenha `auth.token_env` e use `OTEX_PROXMOX_PBS_API_TOKEN` no EnvironmentFile da unit.

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now otex-proxmox-pbs
```

## Configuração

O exemplo completo está em `examples/config.json`. Campos principais:

| Campo | Descrição | Padrão |
| --- | --- | --- |
| `endpoint` | URL base do PBS, sem exigir o root da API. | `https://127.0.0.1:8007` |
| `api_root` | Root da API, anexado ao `endpoint` quando ausente. | `/api2/json` |
| `interval_seconds` | Intervalo do modo contínuo. | `60` |
| `timeout_seconds` | Timeout de requisição. | `10` |
| `cache_ttl_seconds` | TTL do cache para endpoints pouco mutáveis. | `30` |
| `retry` | `max_attempts`, `initial_backoff_ms` e `max_backoff_ms`. | `3`, `200`, `5000` |
| `tls` | CA, certificado/cliente, `insecure_skip_verify` e versão mínima. | verificação ativa |
| `auth` | `token_env` e `token_file`. Nunca armazene o token no JSON. | `OTEX_PROXMOX_PBS_API_TOKEN` |
| `collectors` | Habilita coletores e limites de cardinalidade. | todos habilitados |
| `filters` | Expressões regulares de include/exclude para datastores e nodes. | `.*` |
| `exporters` | Adapters habilitados do SDK. | nenhum habilitado |

Variáveis de ambiente suportadas incluem `OTEX_PROXMOX_PBS_ENDPOINT`, `OTEX_PROXMOX_PBS_API_ROOT`, `OTEX_PROXMOX_PBS_INTERVAL_SECONDS`, `OTEX_PROXMOX_PBS_TIMEOUT_SECONDS`, `OTEX_PROXMOX_PBS_TOKEN_ENV`, `OTEX_PROXMOX_PBS_TOKEN_FILE`, `OTEX_PROXMOX_PBS_ZABBIX_SERVER` e `OTEX_PROXMOX_PBS_ZABBIX_ENABLED`.

O exemplo habilita o adapter Zabbix do SDK; configure `server` e `host` antes de usá-lo. Nenhum adapter é habilitado nos defaults do módulo.

## Execução

```bash
otex-proxmox-pbs -version
# otex-proxmox-pbs 0.1.0 contract proxmox_pbs.inventory.v1.0.0

otex-proxmox-pbs -config /etc/otex/proxmox-pbs.json -once
otex-proxmox-pbs -config /etc/otex/proxmox-pbs.json
```

Flags:

- `-config`: caminho do JSON de configuração.
- `-once`: executa um ciclo e sai.
- `-version`: imprime versão e contrato.

O processo encerra com graceful shutdown em `SIGINT` ou `SIGTERM`.

## Contrato

Contrato público: `proxmox_pbs.inventory.v1.0.0`. Cada lote contém `source`, `contract_version`, `observations`, `discoveries` e `traces`.

Entidades:

`server`, `datastore`, `datastore_namespace`, `snapshot`, `backup_group`, `chunk`, `task`, `remote`, `sync_job`, `verify_job`, `tape_job`, `tape_drive`, `tape_media`, `tape_pool`, `tape_changer`, `node`, `disk`, `interface`, `service`, `user_metadata`, `role`, `certificate`.

Descobertas:

`datastore`, `namespace`, `snapshot`, `task`, `remote`, `sync_job`, `verify_job`, `tape_drive`, `tape_media`, `node_disk`.

O pacote `contract/` reexporta tipos, construtores, validação e helpers do SDK e fixa a versão do módulo.

## Adapters do SDK

- `github.com/rsdenck/otex/sdk/go/config`: configuração e aliases dos adapters.
- `github.com/rsdenck/otex/sdk/go/contract`: tipos, `Validate`, `MergeObservation`, `Float` e `String`.
- `github.com/rsdenck/otex/sdk/go/exporter`: `Build`, `StartAll`, `CloseAll`, `ExportAll` e adapters por backend.
- `internal/client` e `internal/collector`: implementação específica da API PBS sobre esses contratos.

O módulo usa `replace ../sdk/go` no `go.mod` para desenvolvimento local.

## Release 0.1.0

Tag: `otex-proxmox-pbs/v0.1.0`.

Artefatos:

- `otex-proxmox-pbs-linux-amd64`
- `otex-proxmox-pbs-linux-arm64`
- `checksums.txt`

Publicação:

```bash
git tag otex-proxmox-pbs/v0.1.0
git push origin otex-proxmox-pbs/v0.1.0
GOOS=linux GOARCH=amd64 go build -o otex-proxmox-pbs-linux-amd64 ./cmd/otex-proxmox-pbs
GOOS=linux GOARCH=arm64 go build -o otex-proxmox-pbs-linux-arm64 ./cmd/otex-proxmox-pbs
sha256sum otex-proxmox-pbs-linux-* > checksums.txt
```

Rollback:

1. Remover a tag local e remota com `git tag -d otex-proxmox-pbs/v0.1.0` e `git push origin :refs/tags/otex-proxmox-pbs/v0.1.0`.
2. Parar o serviço com `sudo systemctl stop otex-proxmox-pbs`.
3. Restaurar o binário anterior em `/usr/local/bin/otex-proxmox-pbs`.
4. Restaurar a configuração anterior em `/etc/otex/proxmox-pbs.json`.
5. Recarregar e iniciar com `sudo systemctl daemon-reload && sudo systemctl start otex-proxmox-pbs`.

## Limitações

- A API PBS não enumera chunks individualmente; a entidade `chunk` usa estatísticas agregadas de GC.
- Não há endpoint `/config/global`; a configuração global é lida de `/config` e dos endpoints `/config/...`.
- Subscription expõe apenas status e datas; `key` e `signature` são ignorados.
- Certificados expõem apenas metadados; `pem` é ignorado.
- ACL é contabilizada, mas não é avaliada quanto à criticidade de permissões.
- Os testes cobrem apenas respostas simuladas da API; compatibilidade com versões reais de PBS não foi validada.
- O adapter JSON em `stdout` é útil para desenvolvimento; configure um backend apropriado em produção.

## Testes

```bash
gofmt -l .
go vet ./...
go test -race ./...
go build -o otex-proxmox-pbs ./cmd/otex-proxmox-pbs
./otex-proxmox-pbs -version
```

Os testes usam `httptest` com envelopes `{"data": ...}` e credenciais obviamente falsas. Nenhuma credencial real é necessária.

## Licença

MIT.

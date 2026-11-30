# otex-podman

Exporter Go completo para **Podman**. Faz parte da família OTEX de exporters independentes e entrega telemetria normalizada para Zabbix, OpenTelemetry, Prometheus e HTTP/JSON sem exigir Python, Bash, Node.js, Rust ou o binário `zabbix_sender` em runtime.

- **Versão:** `0.1.0`
- **Contrato:** [`podman.inventory.v1.0.0`](contract/README.md)
- **Runtime:** binário estático Linux AMD64/ARM64
- **Go mínimo:** 1.23
- **API Podman suportada:** `/v6.0.0/libpod` (configurável via `api_version`)

## 1. O que é coletado

| Área | Dados |
| --- | --- |
| Disponibilidade | `/_ping`, contagem de endpoints falhos, status `ok`/`degraded` |
| Host | versão, kernel/SO/arquitetura, CPUs, memória, swap, storage, load average e uptime de `/proc` |
| Containers | estado, exit code, restarts, health, runtime, privilégio, limites, montagens, portas, redes |
| Stats | CPU, memória, PIDs, uptime, block I/O, rede agregada e por interface |
| Pods | estado, namespace, containers, restarts |
| Imagens | ID, tag, tamanho, data de criação |
| Volumes | nome, driver, scope |
| Redes | ID, nome, internal, containers conectados |
| Storage | imagens, camadas, volumes e bytes usados via `/system/df` |

Falhas parciais são preservadas: se `/containers/stats` falhar, os demais dados ainda são exportados e o host passa a `status=degraded` com `endpoint_failures`.

## 2. Arquitetura

```text
Podman REST API
    │  client: TLS, token, timeout, retry/backoff, cache, context
    ▼
collector (10 coletores independentes)
    │  contract.Batch validado
    ▼
exporters (adapters desacoplados)
    ├── zabbix   sender protocol em Go puro
    ├── otlp     OTLP/HTTP JSON
    ├── prometheus text exposition
    ├── http     POST de JSON normalizado
    └── json     stdout ou arquivo
```

O exporter não escreve templates Zabbix. O contrato é consumido pelo repositório ZT, que mantém templates `zt-virt-proxmox-ve` e `zt-backup-proxmox-pbs` e, quando aplicável, um template Podman dedicado.

## 3. Build e execução

```bash
cd podman
go test -race ./...
go build -o podman-exporter ./cmd/podman-exporter

./podman-exporter -version
./podman-exporter -config examples/config.json -once
```

Variáveis de ambiente úteis:

| Variável | Finalidade |
| --- | --- |
| `OTEX_PODMAN_CONFIG` | caminho padrão do arquivo de configuração |
| `OTEX_PODMAN_ENDPOINT` | substitui `endpoint` |
| `OTEX_PODMAN_HOST` | substitui `host_name` |
| `OTEX_PODMAN_TOKEN` | token bearer quando a API exigir autenticação |
| `OTEX_PODMAN_TOKEN_ENV` | nome da variável que contém o token |
| `OTEX_PODMAN_TOKEN_FILE` | arquivo contendo o token (alternativa à env var) |
| `OTEX_PODMAN_ZABBIX_SERVER` | substitui `exporters.zabbix.server` |
| `OTEX_PODMAN_ZABBIX_ENABLED` | `true`/`false` para habilitar o adapter Zabbix |

Flags:

```text
-config string   arquivo de configuração JSON
-once            coleta/exporta um lote e encerra
-version         imprime versão do módulo e do contrato
```

## 4. Configuração

Copie [`examples/config.json`](examples/config.json) e ajuste. Nenhum exporter é habilitado por padrão, nenhum segredo é gravado no JSON e `tls.insecure_skip_verify` é `false` por padrão.

### Endpoint

| Formato | Uso típico |
| --- | --- |
| `unix:///run/podman/podman.sock` | rootful, padrão |
| `unix:///run/user/1000/podman/podman.sock` | rootless |
| `tcp://127.0.0.1:8899` | API TCP local sem TLS |
| `https://podman.example:8899` | API TCP remota com TLS |

### Permissões mínimas

- **Unix socket rootless:** o usuário do exporter precisa de acesso de leitura/escrita ao socket do usuário.
- **Unix socket rootful:** usar um usuário dedicado no grupo dono do socket ou executar o exporter como `root` apenas se não houver alternativa.
- **API TCP:** token somente com escopo de leitura (`view`) quando suportado; certificado de cliente mTLS quando exigido.
- **`/proc/loadavg` e `/proc/uptime`:** leitura mundial em Linux; desabilite `collectors.host_proc` se não desejar esses dados.
- **Arquivo de configuração:** `0600`, sem tokens.
- **Arquivo de token:** `0600`, fora do controle de versão.

### Exporters

| Adapter | Configuração mínima | Observação |
| --- | --- | --- |
| `zabbix` | `server`, `host`, `enabled` | protocolo sender na porta 10051; `tls=true` habilita TLS com verificação |
| `otlp` | `endpoint` | `POST /v1/metrics` em OTLP/HTTP JSON |
| `prometheus` | `listen`, `path` | última janela coletada em texto Prometheus |
| `http` | `url` | JSON normalizado assinado por headers configuráveis |
| `json` | `path` | `stdout` ou arquivo; modo `-once` facilita testes |

## 5. Exemplo de uso com Zabbix

1. Habilite apenas `exporters.zabbix` no config.
2. Configure `host_name` com o mesmo host cadastrado no Zabbix.
3. Importe o template ZT Podman correspondente (quando publicado no repositório ZT).
4. O LLD usa `podman.<entity>.discovery`; os itens usam `podman.<entity>.<métrica>[<id>]`.

Chaves e macros são documentadas em [`contract/README.md`](contract/README.md).

## 6. Segurança e confiabilidade

- TLS com verificação por padrão; `insecure_skip_verify` requer opt-in explícito.
- CA e certificado de cliente configuráveis por arquivo.
- Token lido somente de env var ou arquivo, nunca do JSON.
- Timeout por requisição, cancelamento por `context`, sinais `SIGINT`/`SIGTERM`.
- Retry com backoff, jitter e `Retry-After`; erros `4xx` não são repetidos.
- Cache em memória para endpoints de baixa volatilidade.
- Logs estruturados via `log/slog`.
- Validação rigorosa do lote antes da exportação.
- Cardinalidade limitada por filtros regex e pelos IDs usados nas chaves.

## 7. Testes

```bash
go test -race ./...
go vet ./...
```

Os testes cobrem:

- validação e merge do contrato;
- carregamento de configuração, env overrides e segredos;
- cliente HTTP/TLS/token/retry/cache/cancelamento;
- todos os coletores com API mockada;
- falha parcial e filtros de discovery;
- protocolo Zabbix sender, OTLP, Prometheus, HTTP e JSON.

## 8. Limitações conhecidas

- OTLP/gRPC não é implementado diretamente; use um OTel Collector.
- `started_at_timestamp` e `created_timestamp` são emitidos como valores numéricos quando a API fornece números; strings RFC3339 são ignoradas para evitar parse dependente de versão.
- `/proc` é específico de Linux; em outros sistemas essas métricas simplesmente não aparecem.
- O exporter não executa comandos `podman` externos.
- Releases são versionadas de forma independente dos demais módulos OTEX.

## 9. Release

Tags seguem o padrão `podman/vX.Y.Z`. Cada release publica:

- changelog e release notes;
- binários `podman-exporter-linux-amd64` e `podman-exporter-linux-arm64`;
- `checksums.txt` (SHA-256);
- versão do contrato e versões suportadas da API Podman.

Rollback: substitua o binário pela tag anterior e mantenha o mesmo contrato `1.0.0` enquanto não houver mudança `MAJOR`.

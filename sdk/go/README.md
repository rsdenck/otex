# SDK Go - OTEX

Biblioteca compartilhada dos exporters Go da coleção OTEX. Define o contrato de telemetria, a configuração dos adapters e todos os adapters de saída usados por `otex-podman` e `otex-linux`. O SDK não coleta dados e não escolhe backend: ele transforma um lote validado nos formatos esperados pelos consumidores.

- **Módulo:** `github.com/rsdenck/otex/sdk/go`
- **Versão:** `0.1.0`
- **Go mínimo:** 1.23
- **Tag de release:** `sdk/go/v0.1.0`

## 1. Contrato compartilhado

O pacote `contract` é a fronteira entre coletores e adapters:

| Tipo | Função |
| --- | --- |
| `Observation` | uma entidade em um instante: `entity`, `id`, `name`, timestamps, `status`, `error`, `labels` e `metrics` |
| `Discovery` | lista de identificadores de baixa cardinalidade (`name` e `data`) |
| `LogRecord` | registro estruturado com `entity`, `id`, severidade textual/numérica, `body` e `attributes` |
| `TraceSpan` | span com `trace_id`, `span_id`, `parent_span_id`, nome, tipo, tempos, status e atributos |
| `Batch` | lote completo: `source`, `contract_version`, timestamps, `observations`, `discoveries`, `logs` e `traces` |
| `LogBatch` | lote somente de logs, com `records` |
| `TraceBatch` | lote somente de traces, com `spans` |

`NewBatch`, `NewObservation`, `NewLogRecord`, `NewTraceSpan`, `NewLogBatch` e `NewTraceBatch` preenchem timestamps e versão. `MergeObservation` e `AddDiscovery` evitam duplicatas; `AddLog` e `AddTrace` acrescentam os sinais; `SortedObservations` dá ordem determinística. `Validate()` rejeita lote sem `source`/`contract_version`, observações duplicadas, nomes de métricas fora de `[a-z][a-z0-9_]*`, tipos inválidos, `NaN` e sinais inconsistentes. `LogBatch.Validate()` e `TraceBatch.Validate()` fazem o mesmo para sinais isolados.

Cada módulo mantém seu próprio identificador de contrato, por exemplo `podman.inventory.v2.0.0` ou `linux.inventory.v1.0.0`; o SDK não impõe esse valor, apenas exige que ele esteja presente e seja igual em todos os sinais do lote.

## 2. Adapters

O pacote `exporter` expõe a interface `Exporter` (`Name`, `Start`, `Export`, `Close`) e a função `Build`, que cria apenas os adapters habilitados. `ExportAll` envia um sinal a todos os adapters e registra falhas individuais sem interromper a coleta; `StartAll` e `CloseAll` cuidam do ciclo de vida.

| Adapter | Configuração | Formato de saída |
| --- | --- | --- |
| `zabbix` | `server`, `host`, `tls`, `batch_size` | protocolo sender em Go puro, na porta 10051 |
| `otlp` | `endpoint`, `headers` | OTLP/HTTP JSON de métricas em `POST /v1/metrics` |
| `otlp_logs` | `endpoint`, `headers` | OTLP/HTTP JSON de logs em `POST /v1/logs` |
| `otlp_traces` | `endpoint`, `headers` | OTLP/HTTP JSON de traces em `POST /v1/traces` |
| `prometheus` | `listen`, `path` | últimas observações em text exposition |
| `http` | `url`, `headers` | JSON normalizado, um POST por sinal com header `X-OTEX-Signal: metrics|logs|traces` |
| `json` | `path`, `ndjson` | stdout ou arquivo, envelopes `otex.metrics`, `otex.logs` e `otex.traces` |

O endpoint OTLP pode ser informado na raiz do coletor: o SDK acrescenta `/v1/metrics`, `/v1/logs` ou `/v1/traces` conforme o adapter. `SplitSignals` separa um `Batch` completo em lote de métricas, `LogBatch` e `TraceBatch`, sem duplicar os sinais. Nenhum adapter exige binário externo, interpretador ou dependência de backend específico.

## 3. Configuração

O pacote `config` define `ExportersConfig`, incorporada pelos módulos. Chaves JSON:

```json
{
  "exporters": {
    "zabbix": { "enabled": false, "server": "127.0.0.1:10051", "host": "meu-host", "tls": false, "tls_ca_file": "", "tls_insecure_skip_verify": false, "batch_size": 100 },
    "otlp": { "enabled": false, "endpoint": "", "headers": {} },
    "otlp_logs": { "enabled": false, "endpoint": "", "headers": {} },
    "otlp_traces": { "enabled": false, "endpoint": "", "headers": {} },
    "prometheus": { "enabled": false, "listen": "127.0.0.1:9100", "path": "/metrics" },
    "http": { "enabled": false, "url": "", "headers": {} },
    "json": { "enabled": false, "path": "stdout", "ndjson": false }
  }
}
```

Os módulos carregam o JSON, aplicam defaults e validações próprias. O SDK apenas constrói os adapters; nenhum é habilitado por ele sem `enabled: true` explícito.

## 4. Uso mínimo em Go

```go
package main

import (
	"context"
	"log/slog"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
	"github.com/rsdenck/otex/sdk/go/exporter"
)

func main() {
	ctx := context.Background()
	logger := slog.Default()

	batch := contract.NewBatch("meu-coletor", "meu.dominio.v1.0.0")
	obs := contract.NewObservation("service", "api-1", "api")
	obs.Set("up", contract.TypeGauge, "boolean", true)
	batch.MergeObservation(obs)

	if err := batch.Validate(); err != nil {
		logger.Error("invalid batch", "error", err)
		return
	}

	adapters, err := exporter.Build(config.ExportersConfig{
		JSON: config.JSONConfig{Enabled: true, Path: "stdout", NDJSON: true},
	}, logger)
	if err != nil {
		logger.Error("failed to build exporters", "error", err)
		return
	}
	defer exporter.CloseAll(adapters)

	if err := exporter.StartAll(ctx, adapters); err != nil {
		logger.Error("failed to start exporters", "error", err)
		return
	}
	exporter.ExportAll(ctx, adapters, &batch, logger)
}
```

Para ambientes locais, use um `replace github.com/rsdenck/otex/sdk/go => ../sdk/go` no `go.mod` do módulo consumidor, como fazem `otex-podman` (`otex-podman/`) e `otex-linux` (`otex-linux/`).

## 5. Versionamento

O SDK segue SemVer de forma independente. A versão em `contract.Version` e a tag de release devem coincidir: `0.1.0` e `sdk/go/v0.1.0`. A release publica o código-fonte em arquivo e `checksums.txt` (SHA-256); não há binário, pois o SDK é uma biblioteca. Consumidores devem referenciar a versão exata, por exemplo `go get github.com/rsdenck/otex/sdk/go@v0.1.0`.

Mudanças que alteram a forma de `Batch`, `LogBatch`, `TraceBatch` ou a assinatura dos adapters exigem versão `MAJOR`. Novos adapters ou campos opcionais de configuração são `MINOR`; correções sem mudança de forma são `PATCH`.

## 6. Segurança

- Nenhuma credencial é gravada no SDK ou nos exemplos; tokens e chaves devem vir de variáveis de ambiente, arquivos protegidos ou cofre externo.
- Os adapters usam `http.Client` com timeout e propagam `context.Context`; falhas de um destino não impedem os demais.
- `zabbix.tls` usa verificação por padrão; `tls_insecure_skip_verify` requer opt-in explícito.
- O adapter JSON cria arquivos com permissão `0600`.
- Corpos de log e spans são transformados sem interpretação de comandos; o SDK não executa processos externos.

## 7. Testes

```bash
cd sdk/go
gofmt -l .
go vet ./...
go test -race ./...
```

Os testes cobrem validação do contrato, merge e ordenação, conversão para OTLP/HTTP JSON dos três sinais, Prometheus text, protocolo Zabbix sender, fan-out HTTP/JSON e escrita JSON/NDJSON.

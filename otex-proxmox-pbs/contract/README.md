# Contract

Pacote público do contrato `proxmox_pbs.inventory.v1.0.0`.

Este pacote reexporta os tipos e helpers de `github.com/rsdenck/otex/sdk/go/contract` e fixa as constantes:

- `Source`: `otex-proxmox-pbs`
- `ContractVersion`: `proxmox_pbs.inventory.v1.0.0`
- `ModuleVersion`: `0.1.0`

Tipos e constantes reexportados: `Metric`, `MetricType`, `Observation`, `Discovery`, `Batch`, `LogRecord`, `TraceSpan`, `LogBatch`, `TraceBatch`, `TypeGauge`, `TypeCounter` e `TypeInfo`.

Funções reexportadas: `NewBatch`, `NewObservation`, `NewLogRecord`, `NewTraceSpan`, `Float` e `String`. A validação e o merge de lotes ficam nos métodos `Validate` e `MergeObservation` de `Batch`, implementados no SDK.

Uma observação válida contém `entity`, `id`, `source`, `contract_version` e timestamps positivos. O nome de cada métrica deve usar apenas letras minúsculas, dígitos e underscore.

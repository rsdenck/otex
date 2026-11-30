# otex-podman

Agente OTEX especializado em instrumentação OpenTelemetry para containers Podman.

## Objetivo

Transformar containers Podman em recursos observáveis por OpenTelemetry, fornecendo ao Zabbix 8 APM uma visão integrada de infraestrutura, aplicações, recursos, eventos e comunicação entre containers.

Este agente NÃO é um Zabbix Agent em Go. É uma plataforma de instrumentação OpenTelemetry com agentes especializados e arquitetura extensível.

## Tecnologias suportadas

- Podman (runtime de containers OCI)
- OpenTelemetry (metrics, traces, logs)
- OTLP/gRPC (protocolo de exportação)
- Zabbix 8 APM (destino final via ClickHouse)

## Requisitos

- Go 1.21+
- Acesso ao socket do Podman (`/run/podman/podman.sock`)
- Linux AMD64 ou ARM64
- Zabbix Proxy 8.0 com APM habilitado (zbx-proxy-apm-01)
- ClickHouse para armazenamento de telemetria APM

## Instalação

### Via Docker

```bash
docker run -d \
  --name otex-podman \
  --restart always \
  -v /run/podman/podman.sock:/run/podman/podman.sock \
  -v /etc/otex-podman/config.yaml:/etc/otex-podman/config.yaml:ro \
  -p 9595:9595 \
  ghcr.io/rsdenck/otex-podman:v0.1.0
```

### Via binário

```bash
# Compilar
cd otex-podman
go build -o otex-podman ./cmd/otex-podman

# Instalar
sudo install otex-podman /usr/local/bin/

# Criar usuário otex
sudo useradd -r -s /bin/false otex

# Instalar serviço systemd
sudo install otex-podman.service /etc/systemd/system/
sudo mkdir -p /etc/otex-podman
sudo install config.yaml.example /etc/otex-podman/config.yaml

# Habilitar e iniciar
sudo systemctl daemon-reload
sudo systemctl enable otex-podman
sudo systemctl start otex-podman
```

## Configuração

Editar `/etc/otex-podman/config.yaml`:

```yaml
host_id: "zbx-db"
host_name: "zbx-db"
otlp:
  endpoint: "10.190.90.60:4317"  # zbx-proxy-apm-01
```

## Endpoints

| Endpoint | Método | Descrição |
|----------|--------|-----------|
| `/health` | GET | Health check do agente |
| `/metrics` | GET | Métricas de containers em JSON (Zabbix HTTP Agent) |
| `/discovery/containers` | GET | Descoberta LLD para Zabbix |

## Métricas coletadas

| Métrica | Tipo | Unidade | Descrição |
|---------|------|---------|-----------|
| `container.state` | gauge | boolean | 1=executando, 0=parado |
| `container.cpu.usage` | gauge | percent | Uso de CPU |
| `container.memory.usage` | gauge | bytes | Uso de memória |
| `container.memory.limit` | gauge | bytes | Limite de memória |
| `container.memory.utilization` | gauge | percent | Percentual de memória |
| `container.network.rx.bytes` | counter | bytes | Bytes recebidos |
| `container.network.tx.bytes` | counter | bytes | Bytes transmitidos |
| `container.io.read.bytes` | counter | bytes | Leitura de I/O |
| `container.io.write.bytes` | counter | bytes | Escrita de I/O |
| `container.process.count` | gauge | count | Número de processos |
| `container.restart.count` | counter | count | Reinicializações |
| `container.uptime` | gauge | seconds | Tempo de atividade |
| `container.health.status` | gauge | boolean | Status de saúde |

## Sinais OpenTelemetry

- **Metrics**: métricas de recursos, containers, redes e runtime
- **Logs**: logs de containers, eventos e falhas
- **Traces**: spans de aplicações instrumentadas (quando disponíveis)

## Exportação

Telemetria é exportada via OTLP/gRPC para o Zabbix Proxy APM:

```
otex-podman → OTLP/gRPC → zbx-proxy-apm-01 (4317) → ClickHouse → Zabbix APM
```

## Segurança

- Execução com usuário não-root (`otex`)
- Acesso ao socket do Podman via grupo suplementar (999)
- Nenhuma credencial embutida no código
- Apenas observador: não modifica containers, redes ou volumes
- TLS configurável para exportação OTLP

## Limitações

- Coleta de logs via streaming do Podman requer implementação adicional
- Observabilidade de rede (conntrack/eBPF) desabilitada por padrão
- Não instrumenta aplicações dentro dos containers (requer SDK OTEX nas aplicações)

## Versionamento

Semantic Versioning (SemVer). Versão atual: v0.1.0

## Licença

Projeto rsdenck/otex - ecossistema ZT + OTEX para Zabbix 8.0

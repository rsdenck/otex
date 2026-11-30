# otex-podman

Agente OTEX especializado em monitoramento de ambientes Podman.

## Objetivo
Coletar métricas, descoberta dinâmica e telemetria de containers Podman, sem dependência do Zabbix Agent.

## Tecnologias suportadas
Podman (runtime de containers OCI)

## Requisitos
- Go 1.21+
- Acesso ao socket do Podman (/run/podman/podman.sock)
- Linux AMD64 ou ARM64

## Instalação
```bash
go build -o otex-podman ./otex-podman
sudo install otex-podman /usr/local/bin/
```

## Configuração
Configuração via variáveis de ambiente:
- OTEX_PODMAN_SOCKET: caminho do socket do Podman (padrão: /run/podman/podman.sock)
- OTEX_LISTEN_ADDR: endereço de escuta HTTP (padrão: :9595)

## Autenticação
Nenhuma autenticação necessária para socket local Unix.

## Permissões
O usuário que executa o otex-podman precisa de acesso ao grupo do socket do Podman.

## Métricas coletadas
- Estado dos containers (executando, parado, com falha)
- CPU por container
- Memória por container
- Reinicializações
- Uptime
- Imagens
- Pods
- Networks
- Volumes
- Health checks

## Discovery
Endpoint /discovery/containers retorna lista de containers para LLD do Zabbix.

## Endpoints
- GET /metrics - métricas em JSON
- GET /health - health check
- GET /discovery/containers - descoberta de containers

## Integração com Zabbix
O Zabbix consulta via HTTP Agent os endpoints expostos pelo otex-podman.

Template correspondente: zt-container-podman

## Segurança
- Execução com privilégios mínimos
- Socket do Podman com permissões restritas
- Não expõe endpoints publicamente

## Limitações
- Requer acesso ao socket do Podman
- Não monitora containers remotos sem túnel SSH

## Compatibilidade
Podman 4.x+

## Versionamento
Semantic Versioning (SemVer)

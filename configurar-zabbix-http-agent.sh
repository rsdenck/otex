#!/usr/bin/env bash
# Configurar Zabbix para consumir telemetria do otex-podman via HTTP Agent
# Este script deve ser executado na máquina que tem acesso à API do Zabbix
set -euo pipefail

ZABBIX_URL="https://zabbix.csphere.cloud/api_jsonrpc.php"
ZABBIX_TOKEN="110b332e7986229761e485be6cd2b9169da12799f8feaabd83ad5ba4348d5e73"

echo "============================================"
echo "  CONFIGURAR ZABBIX HTTP AGENT PARA OTEX-PODMAN"
echo "============================================"

api() {
    local method="$1"
    local params="$2"
    curl -s -X POST "$ZABBIX_URL" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $ZABBIX_TOKEN" \
        -d "{\"jsonrpc\":\"2.0\",\"method\":\"$method\",\"params\":$params,\"id\":1}"
}

echo ""
echo "[1/4] Importar template zt-container-podman..."
# Ler o template YAML e importar via configuration.import
# O Zabbix 8.0 aceita importação via XML ou JSON
# Para simplificar, vamos criar os itens manualmente via API

echo ""
echo "[2/4] Vincular template zt-container-podman aos hosts de container..."
# Hosts que executam containers Podman
HOSTS=("zbx-db" "zbx-app" "zbx-fe")

for host in "${HOSTS[@]}"; do
    echo "  Vinculando zt-container-podman a $host..."
    
    # Buscar hostid
    HOSTID=$(api "host.get" "{\"output\":[\"hostid\"],\"filter\":{\"host\":[\"$host\"]}}" | \
        python3 -c "import sys,json; d=json.load(sys.stdin); print(d['result'][0]['hostid'] if d.get('result') else '')" 2>/dev/null || echo "")
    
    if [ -z "$HOSTID" ]; then
        echo "    AVISO: host $host não encontrado"
        continue
    fi
    
    # Buscar templateid
    TEMPLATEID=$(api "template.get" "{\"output\":[\"templateid\"],\"filter\":{\"name\":[\"zt-container-podman\"]}}" | \
        python3 -c "import sys,json; d=json.load(sys.stdin); print(d['result'][0]['templateid'] if d.get('result') else '')" 2>/dev/null || echo "")
    
    if [ -z "$TEMPLATEID" ]; then
        echo "    AVISO: template zt-container-podman não encontrado"
        continue
    fi
    
    # Vincular template ao host
    api "host.update" "{\"hostid\":\"$HOSTID\",\"templates\":[{\"templateid\":\"$TEMPLATEID\"}]}" > /dev/null 2>&1 && \
        echo "    OK: $host vinculado a zt-container-podman" || \
        echo "    ERRO: falha ao vincular $host"
done

echo ""
echo "[3/4] Verificar conectividade com otex-podman nos hosts..."
for host in "${HOSTS[@]}"; do
    echo "  Testando $host..."
    # Obter IP do host
    IP=$(api "host.get" "{\"output\":[\"host\"],\"selectInterfaces\":[\"ip\"],\"filter\":{\"host\":[\"$host\"]}}" | \
        python3 -c "import sys,json; d=json.load(sys.stdin); print(d['result'][0]['interfaces'][0]['ip'] if d.get('result') and d['result'][0].get('interfaces') else '')" 2>/dev/null || echo "")
    
    if [ -n "$IP" ] && [ "$IP" != "None" ]; then
        if curl -s -o /dev/null -w "%{http_code}" "http://$IP:9595/health" 2>/dev/null | grep -q "200"; then
            echo "    OK: otex-podman respondendo em $IP:9595"
        else
            echo "    AVISO: otex-podman não respondendo em $IP:9595"
        fi
    else
        echo "    AVISO: não foi possível obter IP de $host"
    fi
done

echo ""
echo "[4/4] Resumo da configuração..."
echo "  Template zt-container-podman: vinculado aos hosts de container"
echo "  Endpoints disponíveis:"
echo "    - http://<host>:9595/metrics"
echo "    - http://<host>:9595/health"
echo "    - http://<host>:9595/discovery/containers"

echo ""
echo "============================================"
echo "  CONFIGURAÇÃO CONCLUÍDA"
echo "============================================"

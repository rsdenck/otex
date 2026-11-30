#!/usr/bin/env bash
# Deploy do otex-podman nas VMs
# Compila o agente Go e instala como serviço systemd
set -euo pipefail

echo "============================================"
echo "  DEPLOY OTEX-PODMAN NAS VMs"
echo "============================================"

# Verificar se Go está instalado
if ! command -v go &> /dev/null; then
    echo "Go não encontrado. Instalando..."
    dnf install -y golang 2>/dev/null || echo "AVISO: não foi possível instalar Go via dnf"
fi

# Variáveis
OtexDir="/opt/otex-podman"
BinaryDir="/usr/local/bin"
ServiceDir="/etc/systemd/system"

echo ""
echo "[1/4] Criando diretórios..."
mkdir -p "$OtexDir" "$BinaryDir"

echo ""
echo "[2/4] Copiando binário e arquivos de configuração..."
if [ -f "/opt/zabbix/pt/otex/agents/podman/otex-podman" ]; then
    cp /opt/zabbix/pt/otex/agents/podman/otex-podman "$BinaryDir/otex-podman"
else
    echo "AVISO: binário não encontrado. Compile com: cd /opt/zabbix/pt/otex/agents/podman && go build -o otex-podman ./cmd/otex-podman"
fi

cp /opt/zabbix/pt/otex/agents/podman/otex-podman.service "$ServiceDir/otex-podman.service"

echo ""
echo "[3/4] Configurando socket do Podman para o usuário otex..."
# Garantir que o socket do Podman seja acessível
if [ -S /run/podman/podman.sock ]; then
    chmod 660 /run/podman/podman.sock
    chgrp otex /run/podman/podman.sock 2>/dev/null || true
else
    echo "AVISO: socket do Podman não encontrado em /run/podman/podman.sock"
    echo "       Certifique-se de que podman.socket está ativo e habilitado"
fi

echo ""
echo "[4/4] Habilitando e iniciando serviço otex-podman..."
systemctl daemon-reload
systemctl enable otex-podman 2>/dev/null || true
systemctl start otex-podman 2>/dev/null || true

# Verificar status
sleep 2
if systemctl is-active --quiet otex-podman; then
    echo ""
    echo "✅ otex-podman está rodando!"
    echo "   Teste: curl http://localhost:9595/health"
    echo "   Métricas: curl http://localhost:9595/metrics"
    echo "   Discovery: curl http://localhost:9595/discovery/containers"
else
    echo ""
    echo "⚠️  otex-podman pode não estar rodando. Verifique:"
    echo "   systemctl status otex-podman"
    echo "   journalctl -u otex-podman -f"
fi

echo ""
echo "============================================"
echo "  DEPLOY CONCLUÍDO"
echo "============================================"

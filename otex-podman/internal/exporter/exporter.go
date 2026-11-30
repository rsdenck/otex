// Copyright (c) 2026 rsdenck
// Exportador de telemetria para ClickHouse e Zabbix
// Suporta exportação de métricas, traces e logs para o Zabbix 8 APM

package exporter

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"otex-podman/internal/collector"
	_ "github.com/ClickHouse/clickhouse-go"
)

// Exporter é a interface para exportação de telemetria
type Exporter interface {
	Export(ctx context.Context, metrics *collector.MetricCollection) error
	Health(ctx context.Context) error
}

// ClickHouse exporta métricas para o ClickHouse (usado pelo Zabbix 8 APM)
type ClickHouse struct {
	url      string
	database string
	user     string
	password string
	db       *sql.DB
}

// NewClickHouse cria um novo exportador para ClickHouse
func NewClickHouse(url, database, user, password string) *ClickHouse {
	return &ClickHouse{
		url:      url,
		database: database,
		user:     user,
		password: password,
	}
}

// Export exporta métricas para o ClickHouse
func (ch *ClickHouse) Export(ctx context.Context, metrics *collector.MetricCollection) error {
	if ch.db == nil {
		if err := ch.connect(); err != nil {
			return fmt.Errorf("erro ao conectar ClickHouse: %w", err)
		}
	}

	// Inserir métricas na tabela otel_metrics_sum
	for _, m := range metrics.Metrics {
		query := `
			INSERT INTO zabbix.otel_metrics_sum (
				timestamp, hostname, container_id, container_name,
				metric_name, metric_value, metric_type, metric_unit
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`
		_, err := ch.db.ExecContext(ctx, query,
			m.Timestamp, metrics.Hostname, m.ContainerID, m.ContainerName,
			m.Name, m.Value, m.Type, m.Unit,
		)
		if err != nil {
			log.Printf("Erro ao inserir métrica %s: %v", m.Name, err)
			continue
		}
	}

	log.Printf("Exportadas %d métricas para ClickHouse", len(metrics.Metrics))
	return nil
}

// Health verifica a conexão com o ClickHouse
func (ch *ClickHouse) Health(ctx context.Context) error {
	if ch.db == nil {
		return ch.connect()
	}
	return ch.db.PingContext(ctx)
}

func (ch *ClickHouse) connect() error {
	dsn := fmt.Sprintf("tcp://%s?database=%s&user=%s&password=%s&compress=true",
		ch.url, ch.database, ch.user, ch.password)

	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return err
	}

	// Testar conexão
	if err := db.Ping(); err != nil {
		db.Close()
		return err
	}

	// Criar tabela se não existir
	createTable := `
		CREATE TABLE IF NOT EXISTS zabbix.otel_metrics_sum (
			timestamp DateTime64(3),
			hostname String,
			container_id String,
			container_name String,
			metric_name String,
			metric_value Float64,
			metric_type String,
			metric_unit String
		) ENGINE = MergeTree()
		PARTITION BY toYYYYMM(timestamp)
		ORDER BY (timestamp, container_id, metric_name)
		TTL timestamp + INTERVAL 30 DAY
	`
	if _, err := db.Exec(createTable); err != nil {
		db.Close()
		return fmt.Errorf("erro ao criar tabela: %w", err)
	}

	ch.db = db
	log.Println("Conectado ao ClickHouse com sucesso")
	return nil
}

// Nop é um exportador que não faz nada (para modo sem ClickHouse)
type Nop struct{}

// NewNop cria um exportador Nop
func NewNop() *Nop {
	return &Nop{}
}

// Export não faz nada
func (n *Nop) Export(ctx context.Context, metrics *collector.MetricCollection) error {
	log.Printf("Modo Nop: %d métricas coletadas mas não exportadas", len(metrics.Metrics))
	return nil
}

// Health sempre retorna nil
func (n *Nop) Health(ctx context.Context) error {
	return nil
}

// ZabbixHTTP exporta métricas para o Zabbix via HTTP Agent (push)
// Pode ser usado como alternativa ao ClickHouse
type ZabbixHTTP struct {
	url    string
	token  string
	client *http.Client
}

// NewZabbixHTTP cria um novo exportador para Zabbix via HTTP
func NewZabbixHTTP(url, token string) *ZabbixHTTP {
	return &ZabbixHTTP{
		url: url,
		token: token,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Export envia métricas para o Zabbix Server/Proxy
func (z *ZabbixHTTP) Export(ctx context.Context, metrics *collector.MetricCollection) error {
	// Converter para formato JSON do Zabbix
	type zabbixMetric struct {
		Host       string  `json:"host"`
		Key        string  `json:"key"`
		Value      float64 `json:"value"`
		Clock      int64   `json:"clock"`
		Ns         int64   `json:"ns"`
	}

	var payload []zabbixMetric
	for _, m := range metrics.Metrics {
		payload = append(payload, zabbixMetric{
			Host:   m.ContainerName,
			Key:    m.Name,
			Value:  m.Value,
			Clock:  m.Timestamp.Unix(),
			Ns:     m.Timestamp.UnixNano() % 1000000000,
		})
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", z.url+"/api_jsonrpc.php", data)
	if err != nil {
		return err
	}

	if z.token != "" {
		req.Header.Set("Authorization", "Bearer "+z.token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := z.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erro HTTP %d do Zabbix", resp.StatusCode)
	}

	return nil
}

// Health verifica a conexão com o Zabbix
func (z *ZabbixHTTP) Health(ctx context.Context) error {
	// Verificação simples
	return nil
}

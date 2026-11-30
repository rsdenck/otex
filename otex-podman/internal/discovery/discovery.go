// Copyright (c) 2026 rsdenck
// Descoberta dinâmica de containers Podman para LLD do Zabbix 8

package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"otex-podman/internal/collector"
)

// Discovery é responsável por descobrir containers para LLD do Zabbix
type Discovery struct {
	ctx    context.Context
	coll   *collector.Collector
}

// ContainerDiscovery representa um container para discovery LLD
type ContainerDiscovery struct {
	ContainerID   string `json:"{#CONTAINER.ID}"`
	ContainerName string `json:"{#CONTAINER.NAME}"`
	ContainerImage string `json:"{#CONTAINER.IMAGE}"`
	ContainerState string `json:"{#CONTAINER.STATE}"`
}

// New cria um novo descobridor
func New(ctx context.Context, coll *collector.Collector) *Discovery {
	return &Discovery{
		ctx: ctx,
		coll: coll,
	}
}

// Discover executa a descoberta dinâmica de containers
func (d *Discovery) Discover() ([]ContainerDiscovery, error) {
	collection, err := d.coll.Collect(d.ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao coletar containers para discovery: %w", err)
	}

	var result []ContainerDiscovery
	for _, container := range collection.Containers {
		name := ""
		if len(container.Names) > 0 {
			name = container.Names[0]
			if len(name) > 0 && name[0] == '/' {
				name = name[1:]
			}
		}

		result = append(result, ContainerDiscovery{
			ContainerID:      container.ID[:12], // ID truncado para exibição
			ContainerName:    name,
			ContainerImage:   container.Image,
			ContainerState:   container.State,
		})
	}

	log.Printf("Descoberta: %d containers encontrados", len(result))
	return result, nil
}

// ToJSON converte a descoberta para JSON no formato esperado pelo Zabbix LLD
func (d *Discovery) ToJSON() ([]byte, error) {
	discoveries, err := d.Discover()
	if err != nil {
		return nil, err
	}

	// Formato Zabbix LLD: {"data": [...]}
	type zabbixLDD struct {
		Data []ContainerDiscovery `json:"data"`
	}

	result := zabbixLDD{Data: discoveries}
	return json.Marshal(result)
}

// Handler retorna um handler HTTP para o endpoint de discovery
func (d *Discovery) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		data, err := d.ToJSON()
		if err != nil {
			log.Printf("Erro ao gerar discovery JSON: %v", err)
			http.Error(w, "erro interno", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}
}

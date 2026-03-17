package main

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric/global"
)

// Minimal OpenTelemetry bootstrap scaffold as requested.
func initOtel(ctx context.Context) {
	// Obtain a Meter provider to ensure OTEL init path exists.
	_ = otel.GetMeterProvider()
	// Acquire a global Meter for future instrumentation.
	_ = global.Meter("otel-zabbix-agent")
}

func main() {
	ctx := context.Background()
	initOtel(ctx)
	log.Println("OTEL scaffolding initialized (no metrics emitted yet).")
}

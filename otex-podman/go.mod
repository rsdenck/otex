module otex-podman

go 1.21

require (
	github.com/containers/podman/v4 v4.4.0
	github.com/godbus/dbus/v5 v5.1.0
	go.opentelemetry.io/otel v1.24.0
	go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc v1.24.0
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc v1.24.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.24.0
	go.opentelemetry.io/otel/sdk v1.24.0
	go.opentelemetry.io/otel/trace v1.24.0
	gopkg.in/yaml.v3 v3.0.1
)

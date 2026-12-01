// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package bigqueryexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter"

import (
	"context"

	bqotel "github.com/GoogleCloudPlatform/BQ-OTEL-Exporter"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/exporter"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter/internal/metadata"
)

// NewFactory creates a factory for the BigQuery exporter.
func NewFactory() exporter.Factory {
	return exporter.NewFactory(
		metadata.Type,
		createDefaultConfig,
		exporter.WithTraces(createTracesExporter, metadata.TracesStability),
		exporter.WithLogs(createLogsExporter, metadata.LogsStability),
		exporter.WithMetrics(createMetricsExporter, metadata.MetricsStability),
	)
}

// createDefaultConfig returns the wrapped library's defaults with the sending
// queue default that metadata.yaml declares.
func createDefaultConfig() component.Config {
	cfg := bqotel.NewFactory().CreateDefaultConfig().(*Config)
	cfg.QueueSettings = metadata.NewDefaultSendingQueueConfig()
	return cfg
}

// The create functions delegate to the wrapped library's factory, which owns
// the export path: the Storage Write API client, the table schema, and the
// exporterhelper timeout, queue, and retry settings carried by cfg. Both
// factories use the component type "bigquery", so the settings pass the
// library factory's component type check unchanged.

func createTracesExporter(ctx context.Context, set exporter.Settings, cfg component.Config) (exporter.Traces, error) {
	return bqotel.NewFactory().CreateTraces(ctx, set, cfg)
}

func createLogsExporter(ctx context.Context, set exporter.Settings, cfg component.Config) (exporter.Logs, error) {
	return bqotel.NewFactory().CreateLogs(ctx, set, cfg)
}

func createMetricsExporter(ctx context.Context, set exporter.Settings, cfg component.Config) (exporter.Metrics, error) {
	return bqotel.NewFactory().CreateMetrics(ctx, set, cfg)
}

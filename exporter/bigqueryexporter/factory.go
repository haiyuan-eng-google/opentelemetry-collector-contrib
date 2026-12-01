// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package bigqueryexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter"

import (
	"context"
	"errors"

	bqotel "github.com/GoogleCloudPlatform/BQ-OTEL-Exporter"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/exporter"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter/internal/metadata"
)

// errNotImplemented is what every create function returns until the export
// path is added. Refusing to build an exporter is deliberate: a skeleton that
// accepted telemetry and discarded it would lose data without telling anyone.
var errNotImplemented = errors.New("the bigquery exporter cannot export yet: this component version has no export path")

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

func createTracesExporter(context.Context, exporter.Settings, component.Config) (exporter.Traces, error) {
	return nil, errNotImplemented
}

func createLogsExporter(context.Context, exporter.Settings, component.Config) (exporter.Logs, error) {
	return nil, errNotImplemented
}

func createMetricsExporter(context.Context, exporter.Settings, component.Config) (exporter.Metrics, error) {
	return nil, errNotImplemented
}

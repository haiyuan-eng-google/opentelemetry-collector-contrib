// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package bigqueryexporter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/exporter/exportertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter/internal/metadata"
)

func TestCreateDefaultConfig(t *testing.T) {
	cfg := NewFactory().CreateDefaultConfig()
	require.NotNil(t, cfg)
	assert.NoError(t, componenttest.CheckConfigStruct(cfg))
	assert.Equal(t, metadata.NewDefaultSendingQueueConfig(), cfg.(*Config).QueueSettings)
}

// Creating an exporter needs neither credentials nor the network, and an
// exporter that was created but never started shuts down cleanly.
func TestCreateExporters(t *testing.T) {
	factory := NewFactory()
	cfg := factory.CreateDefaultConfig().(*Config)
	cfg.Project = "my-project"
	cfg.Dataset = "otel"
	set := exportertest.NewNopSettings(metadata.Type)

	traces, err := factory.CreateTraces(t.Context(), set, cfg)
	require.NoError(t, err)
	assert.NoError(t, traces.Shutdown(t.Context()))

	logs, err := factory.CreateLogs(t.Context(), set, cfg)
	require.NoError(t, err)
	assert.NoError(t, logs.Shutdown(t.Context()))

	metrics, err := factory.CreateMetrics(t.Context(), set, cfg)
	require.NoError(t, err)
	assert.NoError(t, metrics.Shutdown(t.Context()))
}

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

func TestCreateExportersIsRefused(t *testing.T) {
	factory := NewFactory()
	cfg := factory.CreateDefaultConfig().(*Config)
	cfg.Project = "my-project"
	cfg.Dataset = "otel"
	set := exportertest.NewNopSettings(metadata.Type)

	_, err := factory.CreateTraces(t.Context(), set, cfg)
	assert.ErrorIs(t, err, errNotImplemented)
	_, err = factory.CreateLogs(t.Context(), set, cfg)
	assert.ErrorIs(t, err, errNotImplemented)
	_, err = factory.CreateMetrics(t.Context(), set, cfg)
	assert.ErrorIs(t, err, errNotImplemented)
}

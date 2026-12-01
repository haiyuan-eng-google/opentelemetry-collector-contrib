// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package bigqueryexporter

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/confmap"
	"go.opentelemetry.io/collector/confmap/confmaptest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter/internal/metadata"
)

func TestLoadConfig(t *testing.T) {
	cm, err := confmaptest.LoadConf(filepath.Join("testdata", "config.yaml"))
	require.NoError(t, err)

	tests := []struct {
		id          component.ID
		expected    component.Config
		errContains string
	}{
		{
			id: component.NewID(metadata.Type),
			expected: func() component.Config {
				cfg := createDefaultConfig().(*Config)
				cfg.Project = "my-project"
				cfg.Dataset = "otel"
				return cfg
			}(),
		},
		{
			id: component.NewIDWithName(metadata.Type, "customname"),
			expected: func() component.Config {
				cfg := createDefaultConfig().(*Config)
				cfg.Project = "my-project"
				cfg.Dataset = "otel_custom"
				cfg.TimeoutSettings.Timeout = 20 * time.Second
				cfg.Traces.Table = "spans"
				cfg.Logs.Table = "logs"
				cfg.Metrics.Table = "metrics"
				return cfg
			}(),
		},
		{
			id:          component.NewIDWithName(metadata.Type, "missing_dataset"),
			errContains: "dataset must be specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.id.String(), func(t *testing.T) {
			cfg := createDefaultConfig()
			sub, err := cm.Sub(tt.id.String())
			require.NoError(t, err)
			require.NoError(t, sub.Unmarshal(cfg))

			if tt.errContains != "" {
				assert.ErrorContains(t, confmap.Validate(cfg), tt.errContains)
				return
			}
			require.NoError(t, confmap.Validate(cfg))
			assert.Equal(t, tt.expected, cfg)
		})
	}
}

// Project and dataset have no safe default, so the default configuration must
// fail validation instead of guessing a destination.
func TestDefaultConfigRequiresDestination(t *testing.T) {
	err := confmap.Validate(createDefaultConfig())
	assert.ErrorContains(t, err, "project must be specified")
	assert.ErrorContains(t, err, "dataset must be specified")
}

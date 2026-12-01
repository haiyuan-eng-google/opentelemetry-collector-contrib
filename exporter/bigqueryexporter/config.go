// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package bigqueryexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/bigqueryexporter"

import (
	bqotel "github.com/GoogleCloudPlatform/BQ-OTEL-Exporter"
)

// Config defines the configuration of the BigQuery exporter.
//
// It is the configuration type of the library this component wraps, so every
// key, default, and validation rule is defined once, in that library. That
// includes the standard exporterhelper settings: timeout, sending_queue, and
// retry_on_failure.
type Config = bqotel.Config

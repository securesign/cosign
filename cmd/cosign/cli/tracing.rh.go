//
// Copyright 2026 The Sigstore Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// This file carries a downstream-only (RHTAS) addition: OpenTelemetry tracing
// startup for the cosign CLI. It is deliberately kept in a dedicated file so
// the customization is easy to identify and causes minimal conflicts in files
// maintained upstream.

package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/securesign/sigstore-observability-instrumentation/tracing"
	itracing "github.com/sigstore/cosign/v3/internal/tracing"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/trace"
	"sigs.k8s.io/release-utils/version"
)

// tracingConfig holds the shared tracing flags of the root command. Flag
// values are bound directly to this struct by addTracingFlags.
var tracingConfig = tracing.DefaultConfig()

// addTracingFlags registers the shared tracing flags on the root command.
func addTracingFlags(cmd *cobra.Command) {
	tracingConfig.AddFlags(cmd.PersistentFlags())
}

// setupTracing initializes tracing from the parsed flags. It is a no-op when
// tracing is disabled, but still registers a shutdown hook so pending spans
// are flushed on both success and failure paths. When tracing is enabled it
// also wraps http.DefaultTransport so outgoing HTTP requests (to Fulcio,
// Rekor, TSA, etc.) propagate the trace context.
func setupTracing(cmd *cobra.Command) error {
	shutdown, err := tracing.Setup(
		cmd.Context(),
		tracingConfig,
		tracing.WithServiceName("cosign"),
		tracing.WithServiceVersion(version.GetVersionInfo().GitVersion),
	)
	if err != nil {
		return fmt.Errorf("setting up tracing: %w", err)
	}

	// OnFinalize also runs when command execution returns an error, so the
	// shutdown function does not need to be wired into PersistentPostRun.
	cobra.OnFinalize(func() {
		_ = shutdown(context.Background())
	})

	if !tracingConfig.Enabled {
		return nil
	}

	// DefaultHTTPTransport is the *http.Transport http.DefaultTransport held
	// before this wrapper replaced it; code that needs a concrete
	// *http.Transport keeps working through that reference.
	http.DefaultTransport = &tracingTransport{
		base: tracing.NewTransport(itracing.DefaultHTTPTransport),
	}
	return nil
}

// tracingTransport injects the active trace context into outgoing HTTP requests
// that were created without context (http.NewRequest instead of http.NewRequestWithContext).
type tracingTransport struct {
	base http.RoundTripper
}

func (t *tracingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if itracing.ActiveCtx != nil {
		// Inject the active span into the request context so otelhttp
		// creates child spans under the root operation span.
		// Preserve any deadline/values from the original request context.
		req = req.WithContext(trace.ContextWithSpan(req.Context(), trace.SpanFromContext(itracing.ActiveCtx)))
	}
	return t.base.RoundTrip(req)
}

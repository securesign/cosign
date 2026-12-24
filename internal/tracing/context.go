// Copyright 2026 The Sigstore Authors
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

package tracing

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel"
)

// ActiveCtx holds the context with the active span so that HTTP requests
// created without context (e.g. inside sigstore-go) can inherit trace context.
var ActiveCtx context.Context

// DefaultHTTPTransport holds the *http.Transport that http.DefaultTransport
// contained before the tracing wrapper replaced it (see
// cmd/cosign/cli/tracing.rh.go). Code that needs a concrete *http.Transport,
// e.g. to clone and customize it, must use this instead of type-asserting
// http.DefaultTransport, which panics while tracing is enabled.
var DefaultHTTPTransport = http.DefaultTransport.(*http.Transport)

// StartRootSpan starts a span for a cosign operation and records the resulting
// context as active so outgoing HTTP requests created without context can
// inherit the trace context (see tracingTransport in cmd/cosign/cli/tracing.rh.go).
func StartRootSpan(ctx context.Context, name string) (context.Context, func()) {
	ctx, span := otel.Tracer("cosign").Start(ctx, name)
	ActiveCtx = ctx
	return ctx, func() { span.End() }
}

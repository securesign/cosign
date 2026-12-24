## cosign upload

Provides utilities for uploading artifacts to a registry

### Options

```
  -h, --help   help for upload
```

### Options inherited from parent commands

```
      --output-file string           log output to a file
  -t, --timeout duration             timeout for commands (default 3m0s)
      --tracing-enabled              enable OpenTelemetry tracing
      --tracing-endpoint string      OTLP gRPC collector endpoint (default: localhost:4317 via OTEL_EXPORTER_OTLP_ENDPOINT)
      --tracing-insecure             use insecure gRPC connection to the collector (default true)
      --tracing-sample-ratio float   fraction of new traces to sample, between 0 and 1 (default 1)
      --tracing-stdout               export traces to stdout instead of OTLP (for debugging)
  -d, --verbose                      log debug output
```

### SEE ALSO

* [cosign](cosign.md)	 - A tool for Container Signing, Verification and Storage in an OCI registry.
* [cosign upload blob](cosign_upload_blob.md)	 - Upload one or more blobs to the supplied container image address.
* [cosign upload wasm](cosign_upload_wasm.md)	 - Upload a wasm module to the supplied container image reference


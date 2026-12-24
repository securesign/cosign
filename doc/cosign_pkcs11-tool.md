## cosign pkcs11-tool

Provides utilities for retrieving information from a PKCS11 token.

### Options

```
  -h, --help       help for pkcs11-tool
  -f, --no-input   skip warnings and confirmations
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
* [cosign pkcs11-tool list-keys-uris](cosign_pkcs11-tool_list-keys-uris.md)	 - list-keys-uris lists URIs of all keys in a PKCS11 token
* [cosign pkcs11-tool list-tokens](cosign_pkcs11-tool_list-tokens.md)	 - list-tokens lists all PKCS11 tokens linked to a PKCS11 module


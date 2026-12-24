## cosign piv-tool attestation

attestation contains commands to manage a hardware token

```
cosign piv-tool attestation [flags]
```

### Options

```
  -h, --help            help for attestation
  -o, --output string   format to output attestation information in. (text|json) (default "text")
      --slot string     Slot to use for generated key (authentication|signature|card-authentication|key-management)
```

### Options inherited from parent commands

```
  -f, --no-input                     skip warnings and confirmations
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

* [cosign piv-tool](cosign_piv-tool.md)	 - Provides utilities for managing a hardware token


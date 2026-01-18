# Go Health Check Binary

A minimal, statically-compiled Go binary for Docker container health checks. Works in scratch/distroless images with no dependencies.

## Features

- Single static binary, no CGO, no external dependencies
- Multi-architecture: `linux/amd64` and `linux/arm64`
- Minimal binary size (stripped debug info)
- Uses only Go standard library
- Docker health check compatible exit codes

## Installation

### Build from source

```bash
# Build for both architectures
make all

# Build for current architecture only
make build-local

# Create symlink to appropriate binary for current architecture
make link
```

### Binary files

After building:
- `healthcheck-amd64` - Linux x86_64 binary
- `healthcheck-arm64` - Linux ARM64 binary

## Usage

```
healthcheck [options] <url>
```

### Options

| Flag | Default | Description |
|------|---------|-------------|
| `-timeout` | `5s` | Request timeout (Go duration format: `5s`, `500ms`) |
| `-status` | `200` | Expected HTTP status code (0 = accept any 2xx) |
| `-json-field` | `` | JSON field to check (dot notation: `status` or `data.health`) |
| `-json-value` | `` | Expected value for the JSON field |
| `-version` | | Print version and exit |

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Health check passed |
| `1` | Health check failed (connection error, wrong status, JSON mismatch) |

## Examples

### Simple status check

```bash
healthcheck http://localhost:8080/health
```

### With custom timeout

```bash
healthcheck -timeout=2s http://localhost:8080/health
```

### Expect specific status code

```bash
healthcheck -status=201 http://localhost:8080/ready
```

### Accept any 2xx status

```bash
healthcheck -status=0 http://localhost:8080/health
```

### Validate JSON response

Check that `{"status": "ok"}` is returned:

```bash
healthcheck -json-field=status -json-value=ok http://localhost:8080/health
```

### Nested JSON validation

Check `{"data": {"ready": "true"}}`:

```bash
healthcheck -json-field=data.ready -json-value=true http://localhost:8080/health
```

### Boolean JSON values

For `{"ready": true}` (boolean), use string `"true"`:

```bash
healthcheck -json-field=ready -json-value=true http://localhost:8080/health
```

## Docker Compose Integration

Mount the binary into containers where you don't control the Dockerfile:

```yaml
services:
  myservice:
    image: some-minimal-image:latest
    volumes:
      - ./healthcheck-amd64:/healthcheck:ro  # or healthcheck-arm64 for ARM
    healthcheck:
      test: ["/healthcheck", "-timeout=3s", "http://localhost:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s
```

### Multi-architecture setup

For environments with mixed architectures, mount the appropriate binary:

```yaml
services:
  myservice:
    image: some-minimal-image:latest
    volumes:
      - ./healthcheck-${TARGETARCH:-amd64}:/healthcheck:ro
    healthcheck:
      test: ["/healthcheck", "http://localhost:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

## Error Messages

The binary outputs concise error messages to stderr on failure:

- Connection refused: `connection refused to <url>`
- Timeout: `timeout after <duration>`
- Wrong status: `expected status <expected>, got <actual>`
- JSON field missing: `field '<field>' not found in response`
- JSON value mismatch: `field '<field>' expected '<expected>', got '<actual>'`

## Development

### Run tests

```bash
make test
```

### Build for local testing

```bash
make build-local
./healthcheck http://localhost:8080/health
```

### Clean build artifacts

```bash
make clean
```

## License

See [LICENSE](LICENSE) file.

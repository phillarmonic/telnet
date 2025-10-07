# Telnet Client

A modern, pure Go command-line telnet client with TLS support and port testing capabilities. Built with **zero C dependencies** (CGO_ENABLED=0) for maximum portability and easy cross-compilation.

## Features

✨ **Interactive Telnet Mode** - Full duplex communication with remote hosts  
🔒 **Secure TELNETS** - TLS/SSL support with certificate verification  
🔍 **Port Testing** - Quick connectivity checks with timeout support  
🚀 **Pure Go** - No C dependencies, single static binary  
📦 **Cross-Platform** - Easy compilation for macOS, Linux, Windows  
⚡ **Fast & Lightweight** - Minimal resource footprint

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/phillarmonic/telnet.git
cd telnet

# Build (creates a pure Go binary with no C dependencies)
make build

# Install to $GOPATH/bin
make install
```

### Cross-Compilation

Build for all platforms:

```bash
make cross-compile
```

This creates binaries for:
- macOS (amd64, arm64)
- Linux (amd64, arm64)
- Windows (amd64)

All binaries are static and have no external dependencies.

## Usage

### Basic Telnet Connection

```bash
# Connect to a telnet server
telnet example.com 23

# Connect to a specific service
telnet localhost 8080
```

### Secure Connection (TLS)

```bash
# Secure telnet connection
telnet --tls secure.example.com 992

# With custom certificate
telnet --tls --cert /path/to/cert.pem --key /path/to/key.pem example.com 992

# Skip certificate verification (insecure)
telnet --tls --insecure example.com 992
```

### Port Testing

```bash
# Test if port is open
telnet --test example.com 80

# Test with custom timeout
telnet --test --timeout 3s 192.168.1.1 22
```

## Command-Line Options

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--tls` | `-s` | bool | false | Use secure TELNETS (TLS) connection |
| `--test` | `-t` | bool | false | Port test mode (no persistent connection) |
| `--timeout` | `-T` | duration | 10s | Connection timeout |
| `--insecure` | `-k` | bool | false | Skip TLS certificate verification |
| `--cert` | `-c` | string | "" | Path to TLS certificate file |
| `--key` | `-K` | string | "" | Path to TLS key file |
| `--help` | `-h` | bool | false | Show help message |
| `--version` | `-v` | bool | false | Show version information |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success (connection established and closed normally) |
| 1 | General error (invalid arguments, etc.) |
| 2 | Connection failed (host unreachable, port closed, timeout) |
| 3 | TLS/SSL error |
| 130 | Interrupted by user (Ctrl+C) |

## Examples

### Interactive Sessions

```bash
# Connect to telnet server
telnet towel.blinkenlights.nl 23

# Connect to local development server
telnet localhost 3000

# Secure connection to mail server
telnet --tls mail.example.com 993
```

### Port Testing

```bash
# Check if web server is running
telnet --test example.com 80

# Check SSH port with timeout
telnet --test --timeout 5s server.local 22

# Check HTTPS port
telnet --test example.com 443
```

### Scripting

Use in scripts for connectivity checks:

```bash
#!/bin/bash
if telnet --test --timeout 2s database.local 5432 > /dev/null 2>&1; then
    echo "Database is up"
    exit 0
else
    echo "Database is down"
    exit 1
fi
```

## Build Details

This project is built with **pure Go** and has **zero C dependencies**:

```bash
# Verify no C dependencies
make verify-pure-go

# Build with explicit CGO_ENABLED=0
CGO_ENABLED=0 go build -o telnet ./cmd/telnet
```

The resulting binary:
- Is statically linked
- Has no external dependencies
- Can be copied to any system
- Works in minimal containers (scratch, distroless)
- Is easy to cross-compile

## Architecture

```
telnet/
├── cmd/
│   └── telnet/
│       └── main.go          # CLI entry point
├── internal/
│   ├── client/
│   │   ├── client.go        # Telnet client implementation
│   │   ├── tls.go           # TLS configuration
│   │   └── tester.go        # Port testing logic
│   └── ui/
│       └── terminal.go      # Terminal I/O handling
├── Makefile
├── README.md
└── go.mod
```

## Dependencies

All dependencies are pure Go with no C requirements:

- [github.com/reiver/go-telnet](https://github.com/reiver/go-telnet) - Pure Go telnet implementation
- [github.com/spf13/pflag](https://github.com/spf13/pflag) - POSIX/GNU-style flags

## Development

### Prerequisites

- Go 1.21 or later

### Building

```bash
# Download dependencies
make deps

# Build
make build

# Run tests
make test

# Verify pure Go build
make verify-pure-go
```

### Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Test against a real server
./bin/telnet towel.blinkenlights.nl 23
```

## Security Considerations

- TLS certificate verification is **enabled by default**
- Use `--insecure` flag only when necessary and understand the risks
- Telnet transmits data unencrypted - use TLS mode for sensitive connections
- No credentials or sensitive data are stored by this client

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

See [LICENSE](LICENSE) file for details.

## References

- [go-telnet Library](https://pkg.go.dev/github.com/reiver/go-telnet)
- [RFC 854 - Telnet Protocol Specification](https://tools.ietf.org/html/rfc854)
- [RFC 2818 - HTTP Over TLS](https://tools.ietf.org/html/rfc2818)

## Acknowledgments

- Built with [reiver/go-telnet](https://github.com/reiver/go-telnet)
- CLI parsing with [spf13/pflag](https://github.com/spf13/pflag)


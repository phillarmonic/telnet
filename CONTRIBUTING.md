# Contributing to Telnet Client

Thank you for your interest in contributing to this project! This document provides guidelines for contributing.

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/yourusername/telnet.git
   cd telnet
   ```
3. **Create a branch** for your changes:
   ```bash
   git checkout -b feature/my-new-feature
   ```

## Development Setup

### Prerequisites

- Go 1.21 or later
- Git

### Install Dependencies

```bash
make deps
```

### Build the Project

```bash
make build
```

### Run Tests

```bash
make test
```

## Code Style

- Follow standard Go conventions
- Run `go fmt` on your code
- Ensure all tests pass
- Add tests for new functionality
- Update documentation as needed

## Pure Go Requirement

**IMPORTANT**: This project maintains **zero C dependencies** (CGO_ENABLED=0).

- All new dependencies must be pure Go
- Test with `make verify-pure-go` before submitting
- Do not introduce any packages that require CGO

## Pull Request Process

1. **Update tests**: Add tests for any new functionality
2. **Update documentation**: Update README.md, godoc comments, etc.
3. **Ensure tests pass**: Run `make test` and `make verify-pure-go`
4. **Create a pull request** with a clear description of changes
5. **Address review comments** promptly

### Pull Request Checklist

- [ ] Code follows Go conventions and style
- [ ] All tests pass (`make test`)
- [ ] Pure Go build verified (`make verify-pure-go`)
- [ ] Documentation updated
- [ ] Commit messages are clear and descriptive
- [ ] No C dependencies introduced

## Reporting Issues

When reporting issues, please include:

- Go version (`go version`)
- Operating system and architecture
- Steps to reproduce the issue
- Expected vs actual behavior
- Any relevant logs or error messages

## Testing

### Unit Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestName ./internal/client
```

### Manual Testing

Test the binary against real services:

```bash
# Build
make build

# Test port check
./bin/telnet --test google.com 80

# Test interactive mode (requires a telnet server)
./bin/telnet towel.blinkenlights.nl 23
```

## Code Organization

```
telnet/
├── cmd/
│   └── telnet/        # Main application entry point
├── internal/
│   ├── client/        # Core telnet client logic
│   │   ├── client.go
│   │   ├── tls.go
│   │   └── tester.go
│   └── ui/           # Terminal UI utilities
└── Makefile          # Build and test automation
```

## Commit Messages

Use clear, descriptive commit messages:

- Use present tense ("Add feature" not "Added feature")
- Use imperative mood ("Move cursor to..." not "Moves cursor to...")
- Limit first line to 72 characters
- Reference issues and PRs liberally

Example:
```
Add TLS certificate validation option

- Implement certificate verification
- Add --insecure flag to skip verification
- Update documentation with security notes

Fixes #123
```

## Questions?

Feel free to open an issue for any questions or clarifications needed.

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (see LICENSE file).


# Agent Guidelines for Go Deploy X

Guidelines for AI agents working on this Go project. Follow these conventions for consistency.

## Project Overview
- **Module**: `go_deploy_x`
- **Go version**: 1.24.1
- **Project type**: New Go module (initialized February 27, 2026)

## Build and Development Commands

### Basic Commands
```bash
go build ./...                 # Build entire module
go build ./path/to/package     # Build specific package
go mod tidy                    # Install dependencies
go mod download                # Download modules
```

### Testing
```bash
go test ./...                  # All tests
go test -v ./...               # Verbose output
go test ./path/to/package      # Specific package
go test -v -run TestName ./pkg # Single test
go test -race ./...            # Race detector
go test -coverprofile=c.out ./... && go tool cover -html=c.out  # Coverage
go test -bench=. ./...         # Benchmarks
```

### Code Quality
```bash
gofmt -w .                     # Format code
gofmt -d .                     # Check formatting
go vet ./...                   # Static analysis
staticcheck ./...              # Advanced linting (if installed)
golangci-lint run              # Comprehensive lint (if configured)
```

### Module Management
```bash
go get github.com/pkg@version  # Add dependency
go get -u ./... && go mod tidy # Update dependencies
go list -u -m all              # Check for updates
```

## Code Style Guidelines

### Import Ordering
1. Standard library imports
2. Third-party imports
3. Local imports (project modules)

Example:
```go
import (
    "fmt"
    "os"
    "github.com/pkg/errors"
    "go_deploy_x/internal/config"
)
```

### Formatting
- Use `gofmt` (enforced)
- Line length: 80-100 chars
- Tabs for indentation
- No trailing whitespace

### Naming Conventions
- **Packages**: lowercase, single-word
- **Interfaces**: `-er` suffix (Reader, Writer)
- **Variables**: camelCase
- **Constants**: camelCase or PascalCase (exported)
- **Exported**: PascalCase
- **Unexported**: camelCase
- **Acronyms**: all caps (HTTP, URL, JSON)

### Error Handling
- Never ignore errors with `_`
- Use `errors.New()` or `fmt.Errorf()`
- Consider `github.com/pkg/errors` for stack traces
- Return errors; don't panic in production
- Use named returns when appropriate

Example:
```go
func Process(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return fmt.Errorf("open: %w", err)
    }
    defer f.Close()
    return nil
}
```

### Types and Structs
- Meaningful type names
- JSON tags for API structs
- `Validate()` methods for complex structs

### Functions and Methods
- Small, focused functions
- Document exported functions with Go doc
- Use receiver methods for type operations
- Prefer returning values over modifying pointers

### Testing Conventions
- Test files: `_test.go`
- Test functions: `Test` prefix
- Table-driven tests encouraged
- Use `t.Run()` for sub-tests
- Mock interfaces, not concrete implementations

## Project Structure
Consider standard Go layout:
```
go_deploy_x/
├── cmd/          # Application entry points
├── internal/     # Private code
├── pkg/          # Public library code
├── api/          # OpenAPI specs
├── scripts/      # Build/deployment scripts
├── go.mod
└── README.md
```

## Git Practices
- Conventional commits
- Atomic commits
- Descriptive messages
- Run tests before commit
- Feature branches for development

## Agent Workflow
1. **Before changes**: Run existing tests
2. **During dev**: Follow style guidelines
3. **After changes**: Run `go fmt`, `go vet`, `go test ./...`
4. **Before commit**: Ensure tests pass, code formatted

## Configuration Notes
No Cursor rules (`.cursor/rules/` or `.cursorrules`) or Copilot instructions (`.github/copilot-instructions.md`) currently. Incorporate if added later.

## Additional Tools
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
go install github.com/securego/gosec/v2/cmd/gosec@latest
```

---

*Generated February 27, 2026. Update as project evolves.*
# Go Deploy X

A comprehensive CLI tool for building, packaging, and deploying Go applications with support for cross-compilation and remote deployment via SSH.

## Features

- **Cross-compilation**: Build Go applications for multiple platforms (Linux, macOS, Windows, ARM, etc.)
- **Packaging**: Create distribution packages (tar.gz, zip) with SHA256 checksums
- **Version management**: Semantic versioning with patch/minor/major increment support
- **Local deployment**: Copy packages to local directories
- **Remote deployment**: Deploy packages to remote servers via SSH
- **Configuration**: YAML-based configuration with CLI flag overrides
- **Dry-run**: Simulate deployments without making changes

## Installation

### From Source
```bash
git clone <repository-url>
cd go_deploy_x
go build -o go-deploy-x ./cmd/go-deploy-x
sudo mv go-deploy-x /usr/local/bin/
```

### Go Install
```bash
go install go_deploy_x/cmd/go-deploy-x@latest
```

## Quick Start

1. **Initialize configuration**
   ```bash
   go-deploy-x init
   ```
   This creates a `.go-deploy-x.yaml` configuration file.

2. **Review and customize configuration**
   ```bash
   go-deploy-x config
   ```
   Edit `.go-deploy-x.yaml` to match your project structure.

3. **Build for multiple platforms**
   ```bash
   go-deploy-x build -v
   ```

4. **Create distribution packages**
   ```bash
   go-deploy-x package -v
   ```

5. **Deploy locally**
   ```bash
   go-deploy-x deploy --dry-run -v  # Simulate first
   go-deploy-x deploy -v
   ```

6. **Manage versions**
   ```bash
   go-deploy-x version          # Show current version
   go-deploy-x version patch    # Increment patch version
   go-deploy-x version minor    # Increment minor version
   go-deploy-x version major    # Increment major version
   ```

## Configuration

The configuration file `.go-deploy-x.yaml` includes:

```yaml
config_version: "1.0"
project:
  name: "myapp"
  main: "./cmd/myapp"
  output: "./dist"
build:
  platforms:
    - "linux/amd64"
    - "darwin/amd64"
    - "windows/amd64"
    - "linux/arm64"
  ldflags: "-X main.Version={{.Version}}"
  tags: []
package:
  format: "tar.gz"
  include_files:
    - "README.md"
  compress: true
deploy:
  local: "/usr/local/bin"
  remote:
    - host: "server1.example.com"
      user: "deploy"
      path: "/opt/myapp"
      ssh_key: "~/.ssh/id_rsa"
      port: 22
app_version:
  current: "1.0.0"
  auto_increment: "patch"
```

## Commands

### `go-deploy-x init`
Initialize a new configuration file.

### `go-deploy-x config`
Display current configuration in JSON format.

### `go-deploy-x build`
Cross-compile the Go application for configured platforms.

**Flags:**
- `-v, --verbose`: Verbose output

### `go-deploy-x package`
Build and create distribution packages.

**Flags:**
- `--skip-build`: Skip building and only package existing binaries
- `-v, --verbose`: Verbose output

### `go-deploy-x deploy`
Build, package and deploy application.

**Flags:**
- `--skip-build`: Skip building
- `--skip-package`: Skip packaging
- `--dry-run`: Simulate deployment without making changes
- `--remote-only`: Only deploy to remote targets
- `-v, --verbose`: Verbose output

### `go-deploy-x version [patch|minor|major]`
Manage application version. Without arguments, shows current version.

## Project Structure

```
go_deploy_x/
├── cmd/go-deploy-x/          # CLI entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── builder/            # Cross-compilation logic
│   ├── packager/           # Archive creation
│   ├── deployer/           # Local + SSH deployment
│   └── version/            # Semantic versioning
├── pkg/archive/            # Reusable archive utilities
├── examples/               # Sample configurations
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

- [cobra](https://github.com/spf13/cobra): CLI framework
- [viper](https://github.com/spf13/viper): Configuration management
- [golang.org/x/crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh): SSH client for remote deployment
- [golang.org/x/sync/errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup): Concurrent build execution

## Development

### Build
```bash
go build ./cmd/go-deploy-x
```

### Test
```bash
go test ./...
```

### Format
```bash
gofmt -w .
```

### Lint
```bash
go vet ./...
```

## License

[MIT](LICENSE)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit changes
4. Push to the branch
5. Create a Pull Request
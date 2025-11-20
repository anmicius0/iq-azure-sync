# IQ Azure Sync

[![Go Version](https://img.shields.io/badge/go-1.25.4-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

A Go application that synchronizes Azure DevOps projects with Sonatype Nexus IQ Server applications. It automatically creates IQ applications for Azure projects, configures source control settings, and initiates security scans.

## Features

- Synchronizes Azure DevOps projects to Nexus IQ Server applications
- Automatically creates new IQ applications for discovered Azure projects
- Configures source control integration for repositories
- Initiates security scans for applications
- Supports multiple organizations via configurable mapping
- Comprehensive logging with configurable levels
- Cross-platform binaries (macOS, Linux, Windows)

## Prerequisites

- Go 1.25.4 or later
- Access to Azure DevOps organization with appropriate permissions
- Access to Sonatype Nexus IQ Server with API credentials
- Environment variables or `.env` file for configuration

## Installation

### From Source

1. Clone the repository:

   ```bash
   git clone https://github.com/anmicius0/iq-azure-sync.git
   cd iq-azure-sync
   ```

2. Install dependencies:

   ```bash
   make deps
   ```

3. Build the application:
   ```bash
   make build
   ```

### Pre-built Binaries

Download the appropriate binary for your platform from the [releases](https://github.com/anmicius0/iq-azure-sync/releases) page:

- `iq-sync-darwin-arm64` (macOS ARM64)
- `iq-sync-linux-amd64` (Linux AMD64)
- `iq-sync-windows-amd64.exe` (Windows AMD64)

## Configuration

The application requires configuration through environment variables or a `.env` file in the `config/` directory.

### Required Environment Variables

- `AZURE_DEVOPS_TOKEN`: Personal Access Token for Azure DevOps
- `AZURE_DEVOPS_ORGANIZATION`: Azure DevOps organization name
- `IQ_SERVER_URL`: Nexus IQ Server base URL
- `IQ_USERNAME`: IQ Server username
- `IQ_PASSWORD`: IQ Server password

### Optional Environment Variables

- `DEFAULT_BRANCH`: Default branch for source control (default: `master`)
- `STAGE_ID`: Scan stage ID (default: `source`)
- `LOG_LEVEL`: Logging level (default: `INFO`)
- `VERIFY_SSL`: Verify SSL certificates (default: `false`)
- `AZURE_PROJECT_DESCRIPTION_TEMPLATE`: Template for Azure project descriptions (default: `權責部門：{}`)
- `ORGANIZATIONS_FILE_PATH`: Path to organizations JSON file (default: `config/organizations.json`)

### Organizations Configuration

Create a `config/organizations.json` file mapping organization names to IQ Server organization IDs:

```json
{
  "Organization Name 1": "iq-org-id-1",
  "Organization Name 2": "iq-org-id-2"
}
```

An example configuration file is provided at `config/organizations.example.json`.

## Usage

1. Set up your configuration as described above.

2. Run the application:

   ```bash
   ./bin/iq-sync-darwin-arm64  # or appropriate binary
   ```

   Or if running from source:

   ```bash
   make run
   ```

The application will:

- Fetch all projects from the configured Azure DevOps organization
- For each project, check if a corresponding IQ application exists
- Create new IQ applications if they don't exist
- Configure source control settings for each application
- Initiate security scans

## Development

### Building

```bash
make build  # Builds for all platforms
```

### Running Tests

```bash
go test ./...
```

### Cleaning

```bash
make clean
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

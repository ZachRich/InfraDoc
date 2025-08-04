# InfraDoc - Infrastructure Documentation Automation Tool

Automatically generate comprehensive documentation from Terraform and Ansible infrastructure code.

## Features

- 📝 Parse Terraform HCL files to extract resources, modules, variables, and outputs
- 🎭 Parse Ansible playbooks to identify tasks, roles, and configurations
- 💾 Store infrastructure metadata in PostgreSQL database
- 📊 Generate Markdown documentation with resource summaries and dependencies
- 🎨 Create visual infrastructure diagrams
- 🔄 GitHub Actions integration for automated documentation updates
- 🐳 Docker support for easy deployment

## Quick Start

### Using Docker Compose

```bash
# Start services
docker-compose -f docker/docker-compose.yml up -d

# Access the web interface
open http://localhost
```

### Local Installation

```bash
# Install Go dependencies
go mod download

# Install Python dependencies
pip install -r python/requirements.txt

# Build the application
go build -o infradoc cmd/infradoc/main.go

# Run a scan
./infradoc scan ./example -o ./docs
```

## Architecture

- **Parser Engine**: Go-based Terraform parser, Python-based Ansible parser
- **Database**: PostgreSQL for metadata, Redis for caching
- **API**: RESTful API with WebSocket support
- **Web UI**: React-based dashboard
- **Visualization**: Python diagrams library for infrastructure visualization

## Documentation

See the [docs](./docs) directory for detailed documentation.

## License

MIT License

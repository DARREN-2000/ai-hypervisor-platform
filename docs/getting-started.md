# Getting Started with onVMs

This guide will walk you through setting up a local development environment to experiment with the AI Hypervisor Platform (onVMs).

## Prerequisites

Before you begin, ensure you have the following installed:
- Go 1.21 or later
- Docker and Docker Compose
- `make`

*Note: For a production deployment on bare-metal, see the [Installation Guide](installation.md).*

## 1. Clone the Repository

```bash
git clone https://github.com/ai-hypervisor/platform.git
cd platform
```

## 2. Setup Development Dependencies

Run the setup target to install required Go linting and formatting tools:

```bash
make setup-dev
```

## 3. Start Infrastructure Dependencies

onVMs relies on PostgreSQL (state), Redis (caching), and NATS JetStream (messaging). We provide a Docker Compose file to spin these up locally.

```bash
docker-compose up -d
```

Verify that the containers are running:
```bash
docker-compose ps
```

## 4. Build the Platform Services

Compile all the necessary microservices (`api-server`, `scheduler`, `vm-manager`, etc.):

```bash
make build
```
Binaries will be placed in the `bin/` directory.

## 5. Run the API Server

Start the API Server using the sample configuration file.

```bash
./bin/api-server --config config/sample-config.yaml
```

The API will now be listening on `http://localhost:8080`.

## Next Steps

- **Deploy a VM:** See the [Examples](examples.md) page for API payloads to provision your first GPU virtual machine.
- **Understand the Architecture:** Read the [Architecture Guide](architecture.md) to learn how the components interact.
<div align="center">

<img src="docs/site/animations/ai-hypervisor-hero.svg" alt="AI Hypervisor Platform Logo" width="100%" />

# AI Hypervisor Platform

**An opinionated, production-grade virtualization control plane for bare-metal GPU clusters.**

[![Build Status](https://img.shields.io/github/actions/workflow/status/ai-hypervisor/platform/go.yml?branch=main&style=flat-square&logo=github&color=4ade80)](https://github.com/ai-hypervisor/platform/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/ai-hypervisor/platform?style=flat-square)](https://goreportcard.com/report/github.com/ai-hypervisor/platform)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square&color=facc15)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/go-1.21-blue.svg?style=flat-square&logo=go&color=60a5fa)](https://golang.org)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=flat-square&color=a855f7)](http://makeapullrequest.com)

[Getting Started](docs/getting-started.md) · [Architecture](docs/architecture.md) · [API Docs](docs/api.md) · [Discord Community](https://discord.gg/aihypervisor)

</div>

<br/>

AI Hypervisor Platform (onVMs) provides service operators with a unified control plane to provision, schedule, and observe virtual machines tailored specifically for GPU-accelerated workloads (inference and training). It marries bare-metal performance with cloud-native operational primitives, delivering strict multi-tenant isolation, intelligent NUMA-aware scheduling, and deep telemetry out-of-the-box.

Your AI infrastructure deserves determinism. Traditional virtualization adds unacceptable latency to NVLink and GPU direct memory access; bare-metal orchestration is inflexible for true multi-tenancy. AI Hypervisor bridges this gap.

## ⚡ Core Features

<div align="center">
  <img src="docs/site/animations/features.svg" alt="Core Features Animation" width="100%" />
</div>

- **Intelligent GPU Orchestration:** Advanced scheduling engine supporting bin-packing, spread policies, and strict NUMA node affinity for optimal PCIe lane utilization.
- **Hardware-Native Virtualization:** Secure, low-overhead VM lifecycle management directly interfacing with KVM/QEMU via Libvirt. Zero CPU throttling during provisioning.
- **Distributed Control Plane:** Asynchronous, event-driven architecture using NATS JetStream, eliminating single points of failure and bottlenecking.
- **Built-in Observability:** Native emission of Prometheus metrics and OpenTelemetry (OTLP) distributed traces. Deep NVML integration for real-time GPU telemetry.
- **Enterprise Multi-Tenancy:** Strict resource boundaries, role-based access control (RBAC), and logical namespace isolation.

---

## 🏗️ Architecture Overview

<div align="center">
  <img src="docs/site/animations/architecture.svg" alt="Architecture Animation" width="100%" />
</div>

The system is composed of modular, loosely coupled microservices communicating via an event-driven message bus. PostgreSQL serves as the authoritative state store, while Redis handles ephemeral state, locking, and fast-path scheduler caching.

```mermaid
graph TD
    %% Core Services
    Client[API Client / CLI]
    API[API Server]
    Scheduler[Scheduler]
    VMManager[VM Manager]
    GPUOrch[GPU Orchestrator]
    TaskExec[Task Executor]
    ResMonitor[Resource Monitor]

    %% Infrastructure
    NATS[NATS JetStream]
    DB[(PostgreSQL)]
    Cache[(Redis)]
    Prom[(Prometheus / OTEL)]

    %% Host Agents
    subgraph Nodes[Bare-Metal GPU Cluster]
        Agent1[Host Agent]
        Agent2[Host Agent]
    end

    %% Connections
    Client -->|REST/WS| API
    API --> DB
    API <--> NATS

    Scheduler <--> NATS
    Scheduler <--> Cache

    VMManager <--> NATS
    VMManager <--> DB

    GPUOrch <--> NATS
    GPUOrch <--> DB

    TaskExec <--> NATS

    ResMonitor --> Prom
    ResMonitor <--> NATS

    Agent1 <--> NATS
    Agent2 <--> NATS

    style Client fill:#3b82f6,stroke:#1d4ed8,color:#fff
    style NATS fill:#8b5cf6,stroke:#5b21b6,color:#fff
    style DB fill:#10b981,stroke:#047857,color:#fff
```

*For a deep dive into the system internals, refer to the [Architecture Guide](docs/architecture.md).*

---

## 🚀 Quick Start

### 1. Requirements
- Linux environment (tested on Ubuntu 22.04)
- Go 1.21+
- Make
- Docker & Docker Compose (for local infra dependencies)

### 2. Setup Development Environment
Clone the repository and install necessary tooling:

```bash
git clone https://github.com/ai-hypervisor/platform.git
cd platform
make setup-dev
```

### 3. Start Infrastructure
Launch NATS, PostgreSQL, and Redis locally:

```bash
docker-compose up -d
```

### 4. Build and Run
Build the microservice binaries and start the API server using the sample configuration:

```bash
make build
./bin/api-server --config config/sample-config.yaml
```

*See [Installation](docs/installation.md) for detailed Kubernetes/Helm deployment instructions.*

---

## 📂 Project Structure

A clean, modular layout standardizing Go development practices:

- `cmd/`: Entry points for all microservices (e.g., `api-server`, `host-agent`).
- `internal/`: Core business logic, domain models, and service implementations (private).
- `pkg/`: Public libraries intended for reuse (telemetry, common errors).
- `config/`: Configuration file templates.
- `deploy/`: Manifests, Helm charts, and Dockerfiles.
- `docs/`: Comprehensive technical documentation.
- `docs/site/`: React/Vite-powered documentation frontend (deployed to GitHub Pages).

---

## 📈 Performance & Scale

<div align="center">
  <img src="docs/site/animations/performance.svg" alt="Performance Animation" width="100%" />
</div>

Designed to impose near-zero overhead on workloads.
- **Latency:** Sub-millisecond API response times via Redis caching.
- **Throughput:** Capable of scheduling and orchestrating thousands of concurrent VM provisioning events using asynchronous NATS workers.
- **GPU Utilization:** NUMA-aware scheduling guarantees workloads are pinned to the optimal CPU socket, avoiding QPI/UPI bottlenecking to the GPU.

---

## 🤝 Contributing

We welcome contributions of all sizes! Whether you are fixing a typo, adding a new hardware connector, or optimizing the scheduling algorithm, we'd love your help.

Please review our [Contributing Guide](CONTRIBUTING.md) and [Code of Conduct](CODE_OF_CONDUCT.md).

Check out [Good First Issues](https://github.com/ai-hypervisor/platform/labels/good%20first%20issue) to get started!

---

## 📜 License

Licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<div align="center">
  <b>Built for AI Infrastructure.</b> <br/>
  <i>Maintained by the onVMs Platform Engineering Team.</i>
</div>
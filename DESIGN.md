# Design Principles & Philosophy

The AI Hypervisor Platform (onVMs) is built upon several core design principles that prioritize reliability, performance, and deterministic behavior for high-value AI workloads.

## 1. Zero Overhead for AI

Virtualization typically introduces latency. onVMs is designed to minimize this impact:
- **Direct Hardware Passthrough:** GPU devices and NVLink fabrics are passed directly to the VM, avoiding software emulation layers.
- **NUMA Pinning:** The scheduler ensures that VM virtual CPUs and memory are pinned to the same physical NUMA node as the assigned GPU, preventing costly cross-socket memory accesses via QPI/UPI.
- **CPU Isolation:** Control plane components run on dedicated or isolated cores, preventing interference with guest workloads.

## 2. Event-Driven & Asynchronous

Traditional synchronous API architectures bottleneck under heavy load (e.g., mass VM provisioning). onVMs uses an event-driven architecture powered by **NATS JetStream**.
- **Loose Coupling:** Services communicate via events (e.g., `vm.provision.requested`) rather than direct RPC calls.
- **Resilience:** If a service (like `task-executor`) crashes, NATS retains the message until it is successfully acknowledged, ensuring no dropped tasks.
- **Scalability:** Multiple instances of a service can form a queue group, dynamically distributing the processing load.

## 3. Database as the Source of Truth

While NATS handles the transition of state, **PostgreSQL** is the absolute source of truth for the desired state of the cluster.
- **Idempotency:** State reconciliation loops constantly compare the desired state in Postgres with the actual state reported by the `host-agent` via NATS, correcting any drift.
- **Auditability:** Every state change is recorded relationally, providing a clear audit log of cluster mutations.

## 4. Secure by Default

Multi-tenancy requires strict isolation.
- **Namespace Isolation:** Resources are scoped to namespaces, preventing cross-tenant visibility.
- **KVM/QEMU Hardening:** Leveraging libvirt's security features (sVirt, AppArmor/SELinux profiles) to ensure VM escapes are mitigated.
- **Network Isolation:** eBPF-based networking rules enforce strict tenant boundaries at the host level.

## 5. First-Class Observability

AI infrastructure requires deep visibility to diagnose performance regressions.
- **Standardized Telemetry:** The platform natively instruments all control plane components with OpenTelemetry for distributed tracing.
- **Unified Scraping:** The `resource-monitor` aggregates hardware metrics (via NVML) and software metrics into a single, Prometheus-compatible endpoint per cluster.
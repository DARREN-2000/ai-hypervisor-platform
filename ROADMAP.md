# onVMs Platform Roadmap

The roadmap outlines the strategic direction and upcoming features for the AI Hypervisor Platform (onVMs). It is updated quarterly.

## Q3 2024 (Current Quarter)
- **Advanced MIG Support:** Full lifecycle management for NVIDIA Multi-Instance GPU (MIG) slicing, allowing fractional GPU allocation.
- **eBPF Network Isolation:** Implementing a high-performance, eBPF-based datapath for zero-trust tenant network isolation.
- **Improved React Frontend:** Launching v2 of the `docs/site` control panel UI with enhanced real-time websocket telemetry.

## Q4 2024
- **Live Migration (Beta):** Enabling seamless, stateful migration of running GPU VMs across physical nodes without disrupting active inference streams.
- **ML-Driven Scheduler:** Integrating historical usage telemetry to predict resource contention and proactively rebalance workloads.
- **AMD & Intel GPU Support:** Expanding hardware compatibility beyond NVIDIA via ROCm and oneAPI integrations in the `host-agent`.

## Q1 2025
- **Multi-Cluster Federation:** Managing multiple distinct geographical or logical clusters through a single, federated API control plane.
- **Automated Remediation:** Self-healing capabilities for hardware failures, automatically rescheduling affected VMs to healthy nodes.
- **Spot Instances:** Preemptible VM lifecycle mechanics for low-priority batch training workloads.

*Note: Roadmap items are subject to change based on community feedback and emerging hardware capabilities.*
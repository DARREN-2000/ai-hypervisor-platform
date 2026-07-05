# Project Internals

This section provides a deeper look into the internal mechanics of the AI Hypervisor Platform.

## The Scheduling Algorithm

The `scheduler` service evaluates a set of nodes for a given VM request. It operates in two phases:
1. **Filtering (Predicates):** Nodes that do not have enough available resources (CPUs, RAM, specific GPU models, or exact MIG profiles) are immediately discarded. In `internal/scheduler/service.go`, in-memory fast-path checks like `fitsResources` are executed before any expensive database queries.
2. **Scoring (Priorities):** The remaining nodes are scored based on the selected policy:
   - **Bin-Packing:** Prefers nodes that are already heavily utilized to minimize fragmentation and leave entire nodes empty for larger distributed training jobs.
   - **Spread:** Distributes VMs evenly across all available nodes to maximize available PCIe bandwidth and reduce thermal density.
   - **NUMA Affinity:** Nodes where the requested CPU/RAM can be pinned to the exact same NUMA node as the allocated GPU receive a massive score boost.

## The Host Agent Loop

The `host-agent` runs continuously on the bare-metal node. Its main loop consists of:
- **Telemetry Scraping:** Polling `libvirt` for VM CPU/network stats and `NVML` for GPU utilization, temperatures, and power draw, then publishing this to NATS.
- **Task Execution:** Listening on its specific NATS JetStream subject for tasks (e.g., `agent.<node_id>.vm.start`).
- **State Reconciliation:** Periodically publishing its total known state (running domains) so the `vm-manager` can detect if a VM crashed out-of-band.

## Database Schema Overview

The PostgreSQL database maintains the following core tables:
- `vms`: Desired state, configuration, and current status of all virtual machines.
- `nodes`: Information about bare-metal nodes, their capacity, and health status.
- `gpu_allocations`: A ledger tracking exactly which physical GPUs (or MIG slices) are assigned to which VMs, preventing double-booking.
- `namespaces`: Logical groupings for RBAC and isolation.

*For more details on contributing to the codebase, see the [Developer Guide](contributing.md).*
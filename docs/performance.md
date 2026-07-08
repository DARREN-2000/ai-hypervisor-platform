# Performance Tuning

onVMs is designed for bare-metal performance, but specific configuration tuning is required to achieve absolute minimal latency for AI workloads.

## Control Plane Performance

- **Redis Caching:** Ensure the `scheduler` has access to a low-latency Redis instance. The `fitsResources` check relies heavily on fast cache lookups to avoid hammering PostgreSQL during mass scheduling events.
- **NATS Tuning:** For clusters exceeding 100 nodes, ensure NATS JetStream is configured with adequate memory limits and file storage IOPS.

## Data Plane / Host Tuning

To achieve true bare-metal performance for your GPU VMs, the underlying host OS must be tuned:

### CPU Isolation (Isolcpus)
You must prevent the host OS scheduler from using the CPUs that will be allocated to your VMs.
1. Update `/etc/default/grub` with: `GRUB_CMDLINE_LINUX_DEFAULT="... isolcpus=1-31,33-63"` (adjust based on your physical cores).
2. Run `update-grub` and reboot.

### IOMMU and PCIe Passthrough
Ensure IOMMU is enabled (`intel_iommu=on` or `amd_iommu=on`) and the vfio-pci driver is bound to the GPUs before the `host-agent` starts.

### Hugepages
For large memory footprints (typical in AI training), configure 1GB Hugepages to reduce TLB misses.
1. Update GRUB: `default_hugepagesz=1G hugepagesz=1G hugepages=100`

*Note: The onVMs Scheduler automatically detects Hugepage availability and configures libvirt domains accordingly.*
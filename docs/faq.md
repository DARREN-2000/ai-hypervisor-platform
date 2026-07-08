# Frequently Asked Questions (FAQ)

### What is the difference between onVMs and standard Kubernetes?
Kubernetes is a container orchestration system. onVMs is a virtual machine orchestration control plane designed specifically to handle the hardware-level constraints of GPUs, NUMA topologies, and PCIe passthrough. You can deploy onVMs *on* Kubernetes to manage your bare-metal GPU VMs.

### Does onVMs support AMD or Intel GPUs?
Currently, onVMs is optimized for NVIDIA GPUs (via NVML integration). Support for AMD (ROCm) and Intel (oneAPI) is on the roadmap.

### Can I run CPU-only VMs?
Yes, while onVMs is designed for GPU workloads, you can provision VMs with 0 GPUs requested.

### How does it handle networking?
onVMs currently relies on standard Linux bridging or MacVTap managed by libvirt. We are actively developing an eBPF-based CNI for advanced tenant isolation.

### Is live migration supported?
Not currently. Live migrating a VM with a passthrough PCIe device is technically complex as the hardware state must be synchronized. It is actively being researched for a future release.
# Glossary of Terms

- **onVMs:** The internal codename and official platform name for the AI Hypervisor Platform.
- **Control Plane:** The centralized set of microservices (API Server, Scheduler, VM Manager) responsible for orchestrating the cluster.
- **Data Plane:** The bare-metal nodes executing the virtual machines, managed locally by the Host Agent.
- **NUMA (Non-Uniform Memory Access):** A computer memory design where memory access time depends on the memory location relative to the processor. onVMs schedules VMs to ensure CPU, RAM, and GPU all reside on the same NUMA node for maximum performance.
- **MIG (Multi-Instance GPU):** An NVIDIA technology that allows a single physical GPU (like an A100 or H100) to be securely partitioned into multiple smaller, isolated GPU instances.
- **PCIe Passthrough:** A virtualization technique using IOMMU that allows a guest VM to have direct, exclusive access to a physical PCI hardware device (like a GPU), bypassing the hypervisor software stack entirely.
- **NATS JetStream:** The persistent, distributed event streaming platform onVMs uses for inter-service communication and task queueing.
- **Libvirt:** An open-source API, daemon, and management tool for managing platform virtualization (KVM/QEMU). The `host-agent` interacts directly with libvirt.
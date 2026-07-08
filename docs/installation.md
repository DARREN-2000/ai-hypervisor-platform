# Installation Guide

This guide covers the installation of the AI Hypervisor Platform in a production-like environment using Kubernetes.

## Architecture Prerequisites

onVMs consists of two main deployment tiers:
1. **The Control Plane:** Runs easily on a standard Kubernetes cluster (managed or self-hosted).
2. **The Data Plane (Host Agents):** Runs directly on your bare-metal GPU nodes.

## 1. Deploy the Control Plane (Kubernetes)

We provide standard Kubernetes manifests in the `deploy/kubernetes` directory.

Before applying the manifests, ensure you have a running PostgreSQL database, a Redis instance, and a NATS JetStream cluster accessible from your Kubernetes nodes.

```bash
# Update ConfigMaps with your infrastructure credentials
vim deploy/kubernetes/manifests.yaml

# Apply the control plane components
kubectl apply -f deploy/kubernetes/manifests.yaml
```

This will deploy the `api-server`, `scheduler`, `vm-manager`, `gpu-orchestrator`, `task-executor`, and `resource-monitor` as Deployments.

## 2. Prepare Bare-Metal Nodes

Every bare-metal node that will host VMs requires specific host-level configuration.

### Install Host Dependencies
The `host-agent` requires Libvirt, QEMU, and NVIDIA drivers (if using NVIDIA GPUs).

```bash
# Ubuntu/Debian example
sudo apt-get update
sudo apt-get install -y qemu-kvm libvirt-daemon-system libvirt-clients bridge-utils
```

Ensure the IOMMU is enabled in the host's GRUB configuration to allow for PCI passthrough.

### Install the Host Agent
The Host Agent must run as a Systemd service (or privileged DaemonSet) to interact with Libvirt and NVML directly.

```bash
# Build the agent
make build-host-agent

# Copy to bin
sudo cp bin/host-agent /usr/local/bin/

# Create a systemd service file (example provided in deploy/scripts/)
sudo cp deploy/scripts/host-agent.service /etc/systemd/system/
sudo systemctl enable --now host-agent
```

## 3. Verification

Once the control plane and host agents are running, you can query the API to see the registered nodes:

```bash
curl -H "Authorization: Bearer <token>" http://<api-server-ip>:8080/api/v1/nodes
```

You should see your bare-metal nodes listed with their available GPU capacity.
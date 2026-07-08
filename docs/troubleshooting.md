# Troubleshooting Guide

## VMs are stuck in 'Pending' state
If a VM remains pending, it means the `scheduler` cannot find a suitable node.
1. Check the scheduler logs: `kubectl logs -l app=scheduler`
2. Ensure you have nodes with sufficient free CPU, RAM, and the requested GPU type.
3. Verify that the `host-agent` on your bare-metal nodes is running and connected to NATS.

## Host Agent fails to start: "IOMMU group is not isolated"
You are attempting to passthrough a GPU that shares an IOMMU group with another device (like a USB controller).
- **Fix:** Move the GPU to a different PCIe slot, or look into ACS override patches (use with extreme caution in production).

## VM starts but no GPU is visible inside the guest
1. Ensure you used a base image with the appropriate NVIDIA drivers installed, or install them post-boot.
2. Check the `host-agent` logs. It may have failed to bind the `vfio-pci` driver to the GPU before launching QEMU.
3. Ensure the GPU isn't currently being held by the host's proprietary `nvidia` driver.

## Control Plane Services are CrashLooping
1. Verify database connectivity. Ensure Postgres is up and the credentials in the ConfigMap are correct.
2. Verify NATS connectivity. Ensure the `nats.url` is resolvable by the pods.
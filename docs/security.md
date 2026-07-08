# Security Architecture

The AI Hypervisor Platform is designed to support zero-trust, multi-tenant environments.

## API Security

- **Authentication:** All API requests must be authenticated via JSON Web Tokens (JWT). The API server validates the signature and expiration before processing any request.
- **Role-Based Access Control (RBAC):** Users are assigned roles (e.g., `viewer`, `editor`, `admin`) bounded by a specific namespace or globally. The API server enforces these roles.
- **TLS Everywhere:** It is strongly recommended to terminate TLS at your ingress controller or load balancer. Internal NATS communication can and should be configured to use mTLS.

## Host & VM Isolation

- **sVirt & AppArmor/SELinux:** The `host-agent` configures libvirt to use mandatory access control. Each VM is assigned a unique security context, preventing a compromised QEMU process from reading another VM's memory or accessing unassigned host files.
- **IOMMU:** PCI passthrough relies on hardware IOMMU. This ensures that a guest VM cannot use DMA (Direct Memory Access) from the GPU to read host memory or the memory of other VMs.

## Data Security

- **Database Encryption:** You should configure PostgreSQL for encryption at rest and in transit.
- **Secrets Management:** Do not store plain text passwords in `config.yaml`. Use environment variables injected via your orchestrator's secret management system (e.g., Kubernetes Secrets, HashiCorp Vault).
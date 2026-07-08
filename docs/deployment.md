# Deployment Strategy

This document outlines the recommended strategies for deploying the AI Hypervisor Platform (onVMs) in production environments.

## Deployment Topologies

### 1. Hybrid (Recommended)
- **Control Plane:** Hosted in a managed Kubernetes service (e.g., EKS, GKE) for high availability, automated backups (Postgres), and easy scaling.
- **Data Plane:** Host Agents running directly on bare-metal GPU nodes in your on-premises datacenter or colocation facility.
- **Connectivity:** Achieved via an encrypted VPN or direct interconnect (e.g., AWS Direct Connect).

### 2. Fully On-Premises
- Both the Control Plane (on a local Kubernetes cluster like RKE2 or Talos) and the Data Plane exist in the same datacenter.

## High Availability (HA)

To ensure the control plane remains available:
1. **API Server & Scheduler:** Deploy at least 3 replicas of `api-server` and `scheduler` behind a load balancer. They are stateless.
2. **PostgreSQL:** Use a clustered Postgres setup (e.g., Patroni) or a managed cloud database.
3. **NATS JetStream:** Deploy a NATS cluster with a minimum of 3 nodes to ensure event streaming survives node failure.

## Upgrades

onVMs components are backwards compatible within minor version releases.
1. Upgrade the Control Plane components first (API, Scheduler, VM Manager).
2. Upgrade the Host Agents progressively across the bare-metal fleet. Existing VMs will not be affected by a `host-agent` restart.
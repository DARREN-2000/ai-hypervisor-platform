# API Examples

This section provides practical examples of interacting with the onVMs API.

*Note: Replace `<token>` with your actual JWT and `localhost:8080` with your API server address.*

## 1. Provision a standard GPU VM

This creates a VM with 8 CPUs, 32GB RAM, and 1 full NVIDIA GPU attached via PCIe passthrough.

```bash
curl -X POST http://localhost:8080/api/v1/vms \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "inference-node-01",
    "namespace": "production",
    "cpu": 8,
    "memory_mb": 32768,
    "gpu": {
      "count": 1,
      "type": "nvidia.com/gpu"
    },
    "image": "ubuntu-22.04-gpu-optimized"
  }'
```

## 2. Provision a VM with an NVIDIA MIG Slice

If your hardware supports MIG (e.g., A100, H100), you can request a specific fractional profile.

```bash
curl -X POST http://localhost:8080/api/v1/vms \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "dev-workspace-01",
    "namespace": "development",
    "cpu": 4,
    "memory_mb": 16384,
    "gpu": {
      "count": 1,
      "type": "nvidia.com/mig-1g.5gb"
    },
    "image": "ubuntu-22.04-base"
  }'
```

## 3. Stream VM Telemetry (WebSocket)

Connect to the telemetry stream for a specific VM to receive real-time CPU and GPU metrics.

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/vms/inference-node-01/telemetry?token=<token>');

ws.onmessage = function(event) {
  console.log("Telemetry update:", JSON.parse(event.data));
};
```
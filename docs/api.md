# API Reference

The onVMs API is RESTful and uses standard HTTP methods and status codes. Authentication is handled via Bearer JWTs.

*Full OpenAPI 3.0 specification is available at `docs/api/openapi.yaml` (coming soon).*

## Virtual Machines (`/api/v1/vms`)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/vms` | List all virtual machines in the current namespace. |
| `POST` | `/vms` | Provision a new virtual machine. |
| `GET` | `/vms/{id}` | Get detailed information about a specific VM. |
| `DELETE` | `/vms/{id}` | Destroy a virtual machine and release its resources. |
| `POST` | `/vms/{id}/start` | Start a stopped virtual machine. |
| `POST` | `/vms/{id}/stop` | Gracefully shut down a virtual machine. |
| `WS` | `/vms/{id}/telemetry` | WebSocket stream for real-time VM metrics. |

## Nodes (`/api/v1/nodes`)

*Note: Requires administrative privileges.*

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/nodes` | List all bare-metal host nodes. |
| `GET` | `/nodes/{id}` | Get detailed hardware capability and capacity for a node. |
| `POST` | `/nodes/{id}/cordon` | Mark a node as unschedulable (drain). |

## Authentication

All endpoints require a valid JWT passed in the `Authorization` header.

```http
Authorization: Bearer eyJhbGciOiJIUzI1...
```
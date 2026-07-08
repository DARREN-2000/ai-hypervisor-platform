# Configuration

onVMs components are configured via YAML files, environment variables, or command-line flags. Environment variables take precedence over YAML files.

## Sample Configuration File

Below is a standard `config.yaml` used for the `api-server`.

```yaml
server:
  port: 8080
  address: "0.0.0.0"

database:
  host: "postgres-svc"
  port: 5432
  user: "onvms"
  password: "${DB_PASSWORD}" # Replaced via environment variable
  dbname: "onvmsdb"
  sslmode: "disable"

nats:
  url: "nats://nats-svc:4222"
  cluster_id: "onvms-cluster"
  client_id: "api-server-1"

redis:
  url: "redis://redis-svc:6379/0"

security:
  jwt_secret: "${JWT_SECRET}"
  rbac_enabled: true
```

## Environment Variables

All configuration keys can be overridden by environment variables by prefixing with `ONVMS_` and replacing `.` with `_`.

For example, to override `database.host`, set:
```bash
export ONVMS_DATABASE_HOST="192.168.1.100"
```

## Scheduler Policies

The scheduler can be configured to use different policies via its configuration file:

```yaml
scheduler:
  policy: "binpack" # Options: binpack, spread
  numa_weight: 100 # How heavily to prioritize NUMA alignment
```
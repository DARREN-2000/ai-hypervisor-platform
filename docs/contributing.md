# Developer Guide & Contributing

We love pull requests! Here's a quick guide on how to contribute to the onVMs Platform.

## Local Development Setup

1. **Prerequisites:** Go 1.21, Docker, `make`.
2. **Setup:** Run `make setup-dev` to download Go modules and install linters.
3. **Infrastructure:** Run `docker-compose up -d` to spin up Postgres, Redis, and NATS.
4. **Build:** Run `make build` to compile the microservices.

## Project Structure

- `cmd/`: Service entrypoints. Try not to put business logic here.
- `internal/`: Where the core logic lives (Scheduler, VM Manager, Host Agent).
- `pkg/`: Publicly importable packages (telemetry, common errors).

## Testing

Always write tests for new features. We use standard Go testing.

- Unit tests: `make test`
- Integration tests: `make test-integration` (Requires the docker-compose infra to be running).

## Pull Request Process

1. Fork the repository.
2. Create a feature branch (`git checkout -b feature/my-new-feature`).
3. Commit your changes.
4. Run `make lint` and `make test` locally to ensure everything passes.
5. Push to the branch and open a Pull Request against `main`.

A maintainer will review your PR, usually within 48 hours.

## Code Style

We strictly follow standard Go formatting. Run `make fmt` before committing.

*By contributing, you agree that your contributions will be licensed under its MIT License.*
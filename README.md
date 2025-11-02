# mq-lab — message-queue lab (Kafka vs RabbitMQ)

This repository is a small lab to compare producing and consuming messages with Kafka (via Redpanda) and RabbitMQ using Go services and Protobuf messages.

Overview
--------

- `services/api-producer` — HTTP API that publishes `Order` protobuf messages to Kafka and to RabbitMQ.
- `services/worker-kafka` — consumer that reads messages from Kafka and logs them.
- `services/worker-rabbit` — consumer that reads messages from RabbitMQ and logs them.
- `proto/order.proto` — protobuf definition for the `Order` message.
- `buf.yaml`, `buf.gen.yaml` — Buf configuration to generate Go code from `proto`.
- `shared/pb` — generated Go protobuf files (imported as `example.com/mq-lab/shared/pb`).
- `Makefile` — convenience targets (`make proto`, `make up`, `make down`).

Important note
--------------

The Go module path in `go.mod` is `example.com/mq-lab`. The `option go_package` in `proto/order.proto` is set to `example.com/mq-lab/shared/pb;pb`. If you rename the module path in `go.mod`, update `option go_package` accordingly and re-generate protobuf files (`make proto`).

Prerequisites
-------------

- Docker + docker-compose (used by `make proto` and to run the full environment).
- Go 1.20+ (project declares `go 1.22`).

Quick start (Docker)
--------------------

1. Generate protobuf sources (writes to `shared/pb`):

```bash
make proto
```

2. Start the stack (Redpanda, RabbitMQ, services):

```bash
docker compose up --build
```

3. Send a test message to the API producer:

```bash
curl -s -X POST http://localhost:8080/publish \
  -H "Content-Type: application/json" \
  -d '{"id":"ord-1","user_id":"u-42","amount_cents":1999}'
```

4. Check the terminal output for consumer logs. RabbitMQ management UI is available at `http://localhost:15672` (guest/guest).

Local build and run (without docker-compose)
-------------------------------------------

1. Ensure `shared/pb` exists (run `make proto`).
2. Sync module dependencies:

```bash
go mod tidy
```

3. Build all packages to verify imports:

```bash
go build ./...
```

4. Run a single service:

```bash
go run ./services/api-producer
```

You can also run `go run ./services/worker-kafka` and `go run ./services/worker-rabbit`, but make sure Redpanda and RabbitMQ are reachable.

Troubleshooting imports and protobuf
----------------------------------

- If Go reports it cannot find package `example.com/mq-lab/shared/pb` — protobuf sources were not generated. Run `make proto`.
- Make sure `option go_package` in `proto/order.proto` matches your `go.mod` module path and the expected import path.
- After generating protobuf, run `go mod tidy` to refresh `go.sum` and dependencies.

Useful commands
---------------

- `make proto` — generate protobuf Go sources (uses Buf container configured in Makefile).
- `docker compose up --build` — build images and start the full stack.
- `make down` or `docker compose down -v` — stop and remove volumes.
- `go build ./...` — check Go build and imports.
- `go mod tidy` — tidy module dependencies.

Next steps
----------

If you want, I can run `make proto` and `go build ./...` now and report any build/import issues and fix them. Tell me to proceed.

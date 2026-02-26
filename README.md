# Markets Platform (V1 Skeleton)

A deterministic event-driven trading stack with Coinbase Advanced ingest, NATS event bus, strategy runtime, OMS/risk stubs, Postgres schema, and a dark-mode React UI with a node-based strategy builder.

## Quickstart (local single node)

1. Start infra + services:
   ```bash
   docker-compose up -d nats postgres redis clickhouse
   ```

2. Copy `configs/local.yaml`, fill Coinbase Advanced API credentials and products.

3. Run services (separate shells):
   ```bash
   CONFIG=configs/local.yaml go run ./cmd/ingest   # market data ingest
   CONFIG=configs/local.yaml go run ./cmd/runtime  # strategy runtime
   CONFIG=configs/local.yaml go run ./cmd/api      # HTTP + WS fanout
   ```

4. Frontend:
   ```bash
   cd web
   npm install
   npm run dev   # VITE_API_WS=ws://localhost:8080
   ```

5. Visit http://localhost:5173 to see live trades/orderbook and build strategies. The UI streams from `/ws/stream?subject=...`.

## Services
- **ingest**: Coinbase Advanced WS -> canonical events -> NATS subjects `md.coinbase.<symbol>.trades|l2`.
- **runtime**: Subscribes to `md.>` and routes to strategies; publishes timers. Add strategies implementing `internal/strategy.Strategy`.
- **oms**: Stub for idempotent order submission + cancel; publishes to `oms.orders`.
- **api**: HTTP `/health` and WS `/ws/stream?subject=...` bridging NATS to UI.

## Data Contracts
- Canonical protobuf defined in `proto/canonical.proto` (mirrored as Go structs in `internal/types`). Subjects: `md.<venue>.<symbol>.trades`, `md.<venue>.<symbol>.l2`, `timer.*`, `oms.orders`, `oms.fills`, `risk.violations`.

## Persistence
- Postgres schema in `db/schema.sql` covering users, API keys, strategies, runs, orders, fills, positions, PnL snapshots, audit logs.
- Parquet/ClickHouse not wired yet—add writers in ingest for historical archiving.

## Determinism guardrails
- Event payloads are immutable envelopes with timestamps and sequence fields.
- Runtime avoids wall-clock usage inside strategies; timers emitted explicitly.
- Backtest replay stub in `internal/backtest` streams CSV trades through the same bus.

## Extending
- Add more venues by mirroring `internal/exchange/coinbase` with the same envelope outputs.
- Flesh out risk/OMS reconciliation and funding/fee modeling per exchange.
- Implement strategy compiler to transform UI DAG JSON into Go/WASM modules that satisfy `strategy.Strategy`.

## Dark mode UI
- Vite + React + ReactFlow with Space Grotesk typography; live stats, book/ trade feed panels, and a rule builder.

## Scripts
- `make proto` to generate Go from `proto/canonical.proto` (requires protoc + protoc-gen-go).
- `make tidy`, `make build`, `make test` for standard Go tasks.

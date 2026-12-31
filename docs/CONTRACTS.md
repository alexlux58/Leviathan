# Contracts v1

REST root `/v1`; OpenAPI lives in `api/openapi/openapi.json`. Errors are JSON `{ "error": "message" }`. Financial amounts are signed integer USD cents, quantities integer lots. JSON numbers stay below JavaScript's safe-integer bound. Never infer broker balances from simulated results.

Experiment configuration: `name`, `strategy` (`momentum`, `mean_reversion`, `moving_average`), `symbol` (`AAPL`, `BTC/USD`), `mode` (only `HISTORICAL_REPLAY`), `initial_cash_cents`, `quantity`, `window`, `threshold_bps`, `fee_bps`, `slippage_bps`, `max_order_cents`, `max_exposure_cents`, `max_loss_cents`. Values are bounded server-side. Data source is fixed `synthetic-v1`; arbitrary paths/uploads are not accepted.

POST `/v1/experiments` requires `Idempotency-Key` (8–128 ASCII alphanumeric/hyphen/underscore characters). Same key and canonical configuration return the stored experiment; different configuration is HTTP 409. Rejected/failed requests never produce a false successful record. Execution is synchronous and bounded; asynchronous scheduling/cancellation is deferred.

GET `/v1/experiments`, GET `/v1/experiments/{id}`, GET `/v1/markets`, GET `/v1/strategies`, GET `/v1/status`, GET `/v1/audit`, GET `/v1/health`, GET `/v1/ready`. POST `/v1/operations/emergency-stop` and `/v1/operations/reset` accept `{ "reason": "..." }`. Reset also requires `confirmation: "RESUME SIMULATION"`. POST `/v1/trading/activation-requests` always returns 403. Results contain schema and engine versions; browser downloads use the same persisted record.

Market CSV: `sequence,timestamp,symbol,price_cents`. Strictly contiguous sequence within each stream, strictly increasing RFC3339 timestamps, one symbol per selected stream, bounded positive integer prices. Any invalid record aborts the dataset before trading begins. Fixture is generated from deterministic arithmetic and is not historical exchange data.

Order states: PENDING → FILLED / REJECTED / EXPIRED. Duplicate order IDs with identical commands return the same order; conflicts fail. Broker-style partial fill/unknown/cancel/reconciliation states are deliberately not implemented yet. Filled quantities and fee debits commit together in the local simulator. For buys, risk reserves estimated notional at the signal price plus modeled slippage and fees. A future price can exceed that estimate. The simulator rechecks buy limits at fill time and releases reservations when the pending order reaches a terminal state.

Shared schemas must be reviewed before merged change. Proto market-event schema is an initial contract only; no gRPC service or generated bindings are claimed.


The local event lab uses a private teaching trace over standard output. Each JSON line identifies an event. Committed events include the saved record. The reporter correlates retries by job key and saved record ID. This trace has no public API or SQS delivery contract. The product rename preserves the `aegis.local.v1` and `aegis.result.v1` formats, replay engine identifier and draft Protobuf package. The draft Go import path follows the new module. Review shared metadata before merging.

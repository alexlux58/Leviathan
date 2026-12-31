# Sequenced backlog

- Foundation: canonical docs, threat model, architecture, ADRs and local contracts.
- Local deterministic slice: fixture validation, three strategies, next-event fills, fixed-point accounting, atomic risk reservations, independent stop, result hashes, durable idempotency, authenticated REST, React console, tests and measured benchmark.
- Learning exercise delivered in [the field guide](Leviathan.html). Run `make lab` for the isolated duplicate, price-gap and poison-message drills. Terraform uses mocks and Ansible stages files only on localhost.
- Next local exercise (proposed) — add a separately versioned synthetic quote stream, gap and snapshot recovery tests, and a size-limited fill model before an external subscription.
- M1 completion: authorized Kraken connector, bounded stream/backpressure, reconnect and gap drill, real recording/replay evidence.
- M2 completion: multi-instrument ledger, instrument precision/multipliers, accounting properties, checkpoint/recovery and out-of-sample framework.
- M3: Alpaca paper-only adapter and isolated Nautilus runtime, normalized paired dataset/clock and real divergence evidence. Validate versions/licenses first.
- M4: AWS Lambda/SQS schemas, durable inbox/outbox, real DLQ drill and protected redrive.
- M5: Terraform modules/plans, EKS enforcement, Helm, GitHub OIDC → ECR digest → reviewed GitOps → Argo sync. Explicit approval before expensive apply.
- M6: PostgreSQL migrations/transactions, S3 manifests/Parquet, optional justified DocumentDB.
- M7: complete dashboard backed by measured services; E2E tests.
- M8/M9: futures adapter validation, failure engineering, cloud security and recovery evidence.
- M10: separate approval and independent review required; live requests must continue to fail until then.

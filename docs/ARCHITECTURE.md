# Architecture

Leviathan has two local entry points. The persistent console and isolated [event-driven lesson](WALKTHROUGH.md) share Go code and use separate directories. See the [roadmap](TASKS.md) for proposed deployments.

```mermaid
flowchart TB
  UI[React console] -->|Authenticated HTTP| API[Go API]
  API -->|One active replay| Store[Console store]
  P[Lab producer] -->|Bounded channel| W[Lesson worker]
  W -->|JSON lines| Report[Python report]
  W -->|Isolated run| Temp[Temporary store]
  Store -->|Fresh key| Replay[Go replay code]
  Temp -->|Fresh key| Replay
  Fixture[Synthetic file] -->|Validated stream| Replay
  Replay -->|Resolve pending fill| Ledger[Cash and lots]
  Ledger -->|Mark position| Strategy[Target position]
  Strategy -->|Position change| Book[Order intent]
  Book -->|Submit| Gate[Stop gate and risk]
  Gate -->|Accepted until next event| Replay
```

In the lesson, one goroutine produces jobs. The worker handles each synchronously and emits a trace. A retained request models redelivery after the real file store is closed and reopened. The invalid job exhausts an in-memory retry budget. No queue or database call occurs inside the price loop. The [Terraform module](../infrastructure/terraform/modules/replay-queue/main.tf) has only mock plan tests. The [Ansible playbook](../infrastructure/ansible/replay.yml) stages three files on localhost.

One Go process owns each store. Replay uses exchange timestamps as virtual time; no wall clock, network, or randomness influences fills. An accepted signal at event N is eligible to fill at N+1. It may fail the next price check. A pending order expires without a subsequent event. Replay is long-only, whole lots, USD, one instrument, no margin/shorting/derivatives. Futures are visible as planned coverage and are rejected by the engine.

Results include the dataset SHA-256, configuration fingerprint, strategy revision, engine version, fill model version, fee/slippage assumptions, orders, positions, and complete equity curve. Canonical result hashes exclude run IDs, wall-clock metadata, and execution timings. Console records separately include executable and platform metadata. Lab records mark the executable hash unavailable. State is written with fsync + atomic rename; the directory is synced before success. This local store is explicitly not the PostgreSQL execution journal needed for broker trading. One process per data directory is enforced by an exclusive process lock.

Every API route except health/readiness and static assets requires a local operator bearer token. Administrative mutations also reject unexpected browser Origins. The HTTP server binds loopback by default, validates Host to resist DNS rebinding, applies body limits, deadlines, bounded histories, and explicit errors. Local tokens provide one role only; OIDC/RBAC/MFA is a later milestone.

The emergency stop and order acceptance share a mutex. Once stop returns, new simulated submissions are blocked; already accepted pending virtual orders may fill. Stop never implies cancellation or liquidation. Every restart starts stopped. Reset requires authenticated confirmation and a reason. There are no broker execution connectors in this slice.

The longer-term AWS proposal uses API Gateway JWT authorizer → VPC Link → internal ALB → EKS Go services; SQS/DLQ and Go Lambda control plane; RDS authoritative metadata and order journal; S3 immutable datasets; optional DocumentDB research. Dedicated live AWS account, reviewed GitOps, independent execution authorization. For private-only access, review the front door separately. A private integration alone does not restrict client access. The [guide](WALKTHROUGH.md) describes a smaller VPN and private reverse proxy option. No AWS resources are provisioned by the local lesson.

See DECISIONS.md for benefits, costs, complexity, latency, and alternatives.

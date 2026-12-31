# Decisions

| Decision | Benefit | Cost / complexity | Latency impact | Alternative |
|---|---|---|---|---|
| Modular Go process first | Auditable flow, cheap local setup | Single-process availability | In-memory per-event path | Premature microservices add network failure modes |
| Integer USD cents / whole lots for demo | Exact accounting and bounded arithmetic | Cannot model fractional crypto, FX or futures yet | Constant-time integer operations | Decimal library after instrument precision contract |
| Next-event fills | No signal-bar look-ahead | Coarse deterministic liquidity assumptions | One replay event | Tick/order-book simulation in M3 |
| Atomic local JSON snapshots | Runs without a managed database; durable job idempotency | Single writer, no broker journal, bounded record count | One fsync per completed experiment | PostgreSQL transactions in M6 |
| No external broker adapters yet | No accidental financial side effects | No live feed/paper connectivity evidence | None | Add validated paper adapter in M3 |
| Loopback operator token | Real local API authorization | No production identity / RBAC | Constant-time token comparison | API Gateway OIDC + service authorization in M4 |
| Emergency stop starts engaged | Fail-closed restarts | Manual simulator reset after restart | Mutex at order acceptance | Persisted auto-resume rejected |
| Isolated Go event lab with Python reporting | Makes a duplicate delivery and a failed buy observable | Retry and dead-letter behavior are local demonstrations | No changes to the per-price loop | A separate queue service would require more setup |
| Terraform queue module with mock provider | Test queue policy and retention without spending | Real delivery, alarms and identity controls are unverified | No runtime path | Defer real AWS deployment until approved |
| Stage a native worker with local Ansible | Demonstrate repeatable configuration on one host | Requires Ansible and a native build | Extra setup only | Run `make lab` directly |
| Retain v1 identifiers on rename | Existing records and hashes remain comparable | Older names are visible in raw records | None | Migrations would break the baseline without a mapping |

Current toolchain choices were checked using the official Go release manifest and npm registry; exact dependency versions are locked. Official sources: [Go releases](https://go.dev/dl/), [React versions](https://react.dev/versions), [Vite guide](https://vite.dev/guide/), [Alpaca paper](https://docs.alpaca.markets/docs/paper-trading), [Nautilus installation](https://nautilustrader.io/docs/latest/getting_started/installation/). Recheck broker permissions, licensing, paper order semantics, Nautilus stable versus prerelease APIs, and AWS versions at each integration milestone. This is not compatibility validation for unimplemented integrations.

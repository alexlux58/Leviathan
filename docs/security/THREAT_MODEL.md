# Threat model and present boundaries

Local assets: operator token, immutable experiment manifests, synthetic dataset, control audit. Trust boundaries: browser → authenticated loopback API; external/untrusted CSV → validated event stream; process → local filesystem. The local operator and workstation filesystem are trusted; this is not multi-tenant security.

| Threat | Implemented protection | Remaining requirement |
|---|---|---|
| Unauthorized real-money activation | No network execution adapter; API and replay reject live mode | M10 independent review, separate account, MFA, scoped expiring capability and execution recheck |
| Malicious browser / DNS rebinding | Loopback bind, Host/Origin allowlists, bearer token, no permissive CORS, CSP | Production TLS, OIDC, role/action authorization, CSRF review |
| Duplicate experiment / order | Persisted job key+config conflict check; stable order IDs; terminal transitions | PostgreSQL inbox/outbox and broker reconciliation, unknown-submission recovery |
| Forged market input / gaps | Input size/range limits; whole-stream sequence/timestamp validation | Authorized feed provenance, stale timers, reconnect and order-book gap drills |
| Inaccurate portfolio | Integer-cent ledger, next-event fills, cash/inventory invariants, risk reservations, gap recheck | Instrument precision, partial fills, settlement, corporate actions, multipliers, broker reconciliation |
| Filesystem failure / restart | Fsync + atomic rename + directory sync, advisory single-writer lock, stored result hash verification, fail-closed restart | Encrypted PostgreSQL journal, backups/restore, multi-AZ recovery |
| Compromised CI/CD | CI has contents-read only, pinned official action SHAs, no persisted checkout credentials, and no broker/AWS credentials | OIDC scoped role, SBOM/scans/signatures, protected promotion and Argo projects |
| Kubernetes privilege escalation | No cluster deployed | Enforced NetworkPolicy, restricted PSA, RBAC, private nodes, Pod Identity and negative tests |
| Stolen broker keys | No broker keys consumed anywhere | Paper/live credential isolation, Secrets Manager, restricted egress, rotation and incident drills |
| Malicious async message / DLQ redrive | No queue ingestion path exists | Versioned schemas, inbox idempotency, bounded retries, authenticated preview/approval/audit workflow |
| XSS / token theft | React escaping, no raw HTML insertion, same-origin bundle, tab-scoped token storage | Local token remains readable to same-origin JS; production HttpOnly session/auth design |
| Resource exhaustion | Bounded CSV, 16 KiB API body, event/window/quantity bounds, single replay admission, 100-record/5000-audit quotas | Gateway quotas, pagination, durable async scheduler, operational retention |

Storage checks detect accidental corruption, not malicious local tampering: hashes are not signatures. Local audit is not append-only against an OS administrator. Local bearer token is one operator role, without identity attribution across people. Never expose this local profile to an untrusted network.

Emergency stop semantics: serialized with acceptance; accepted pending simulated orders may fill, existing positions remain marked. Cancellation/liquidation are not implicit. A reset persists its audit record before opening the gate; a write failure closes the gate. Stop takes priority over replay persistence. Every process restart closes the gate.

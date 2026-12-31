# Local startup and recovery

1. Install Go 1.27.3 or newer and Node 24 or newer. Run `cd web && npm ci && npm run build`, then `bash scripts/start-local.sh` from repository root.
2. Open http://127.0.0.1:8787. Copy `.data/operator-token` into the console. On macOS `pbcopy < .data/operator-token` avoids printing it. Do not commit it.
3. Resume simulation with an audit reason and exact `RESUME SIMULATION` phrase. Run a baseline in Strategy Lab. Inspect orders, hashes, and JSON export.
4. Repeat with another strategy. In Simulation Center choose up to three records from the same instrument/dataset. The chart indexes starting equity to 100. Manually compare all other assumptions.
5. Engage stop in Risk Center. New runs fail with HTTP 409. Accepted pending fills are not canceled. Restart always starts stopped; idempotent retries of completed runs still return saved records.

For storage errors: stop the process, preserve the full `.data` directory, inspect permissions/disk space and `state.json`, and restore a known-good copy only after comparing hashes and audit records. Never delete an execution journal to hide a reconciliation problem. This slice has no external orders, so no broker recovery is claimed. A second writer is refused; process locks release on process exit.

For quota exhaustion: stop, export records, copy `.data` to a separately protected archive, verify it can be loaded in a disposable directory, then start with a fresh `-data-dir` and the existing operator token. No automatic audit deletion is provided.

Token rotation: stop service, replace `.data/operator-token` with `openssl rand -hex 32` under umask 077, restart, and reconnect. The previous token becomes invalid. Clear browser session storage on shared devices.

Native startup is verified separately from Docker. The optional Compose file uses host networking to preserve loopback-only HTTP; Docker Desktop needs host-networking support enabled. No paid infrastructure is needed. Do not run `terraform apply` without reviewed plans and explicit approval.

Failure drills implemented in tests: corrupted/missing stream, duplicate order, conflicting idempotency key, concurrent risk reservations, stop while acceptance is in flight, stale same-event fill rejection, replay cancellation, corrupt storage, failed atomic save, process restart and duplicate writer. Real SQS/DLQ, broker partial fills/unknown outcomes, EKS, IAM, Lambda, database and disaster recovery drills remain unimplemented. The [isolated lab](../WALKTHROUGH.md) demonstrates delivery failures locally and removes its own temporary state on normal exit.

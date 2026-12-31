# Leviathan

A local event-driven trading lab. Follow one synthetic market event, explain a simulated fill, then recover a completed experiment after a lost acknowledgment. Go runs the engine and the lesson worker. Python checks the simulated books. React shows the stored results.

**[Read the walkthrough with seven Mermaid diagrams](docs/WALKTHROUGH.md)** · [Architecture](docs/ARCHITECTURE.md) · [Verification](docs/PROGRESS.md)

![Leviathan running a simulated momentum strategy against synthetic prices](docs/images/console.jpg)

## Run your first replay

Use Go 1.27.3 or newer, Python 3, Make and Bash on macOS or Linux. The isolated exercise needs no broker account, cloud credentials or web server.

```sh
git clone https://github.com/alexlux58/Leviathan.git
cd Leviathan
make lab
```

Open [docs/Leviathan.html](docs/Leviathan.html) from the cloned folder in a browser for the interactive version. It works offline. Select **First signal**, step forward one event and switch the buy limit. Observe how the same price move changes the simulated fill.

| Command | What to inspect |
| --- | --- |
| `make lab` | Match the momentum ID across `committed`, `ack_lost` and `reused`. A duplicate delivery returns the original result. |
| `make lab LIMIT=184000` | The first buy passes its initial risk check. The next price pushes the order above the limit and the fill is rejected. |
| `make lab SLIPPAGE=20` | Compare modeled execution costs with the default 3 basis points. |

Each invocation starts with a temporary store. The worker saves three experiments and isolates one deliberately invalid job after three deliveries. All prices are synthetic. All orders, balances and returns are simulated.

Optional infrastructure exercises include `make stage-lab` with [local Ansible](infrastructure/ansible/replay.yml) and a [Terraform queue module](infrastructure/terraform/modules/replay-queue/main.tf) tested only with a mocked provider. See the guide for the exact checks. No AWS deployment is required.

## Run the persistent console

For the React dashboard, add Node 24 or newer, npm and OpenSSL. From the repository root, build the frontend and start the local service.

```sh
cd web
npm ci
npm run build
cd ..
bash scripts/start-local.sh
```

Open [the console](http://127.0.0.1:8787). Copy the generated `.data/operator-token` into its login field. On macOS, use a second terminal from the repository root.

```sh
pbcopy < .data/operator-token
```

**Keep the token private.** Avoid sharing local state, terminal logs, audit messages or experiment exports. Keep the service on loopback.

Resume simulation with an audit reason and the exact `RESUME SIMULATION` phrase. Run an experiment in **Strategy Lab**. Compare runs in **Simulation Center**, inspect decisions in **Execution**, export JSON in **Research**, and engage stop in **Risk Center**. Restart always engages stop. All balances, prices and fills in this profile are synthetic and simulated.

For frontend development, run the Go API plus `cd web && npm run dev`; Vite proxies `/v1` to the loopback API. The production bundle is served directly by Go. The optional [Compose profile](deployments/compose.yaml) uses host networking; native startup is recommended on macOS. Docker build/runtime has not been verified in this environment.

## Implemented

- Strict sequence/timestamp/range validation of a versioned 240-event-per-instrument fixture for AAPL and BTC/USD.
- Go momentum, mean-reversion and moving-average strategies; explicit fees and slippage; next-event fills; long-only whole-lot accounting and marked open positions.
- Atomic exposure reservations, fee-aware cash checks, order/exposure/replay-loss limits, fill-time gap checks, stable order IDs and terminal state validation.
- Independent stop gate; authenticated/audited reset; API and replay rejection of real-money modes.
- Durable local experiment idempotency and conflict handling, exclusive writer lock, integrity verification, fsync/atomic replacement and fail-closed storage errors.
- Dataset/config/result SHA-256, console executable hash and Go/OS/architecture metadata. Runtime image digest is explicitly unavailable for native builds.
- Ten dashboard views covering implemented research features and truthful integration readiness; comparison uses a common equity scale.
- Versioned [OpenAPI](api/openapi/openapi.json), draft Protobuf contract, Go tests/race/fuzz/benchmark, frontend tests/type/build checks, and a CI workflow pinned to official action commit SHAs.

## Verify

```sh
make check        # go vet, race tests, chart tests, TypeScript + Vite
make fuzz         # bounded CSV fuzz smoke
make benchmark    # 240-event replay including result serialization/hash
```

See [validation evidence](docs/PROGRESS.md), [architecture](docs/ARCHITECTURE.md), [decisions](docs/DECISIONS.md), [threat model](docs/security/THREAT_MODEL.md), [recovery runbook](docs/runbooks/LOCAL_RECOVERY.md), and [sequenced backlog](docs/TASKS.md).

## Scope and limitations

The engine supports single-instrument historical replay on a fixed synthetic dataset. Its three strategies use fixed rules. It has no live data feed, broker integration or real-money execution. Synthetic results cannot establish profitability.

Console jobs run synchronously and the local store permits one writer. It keeps up to 100 experiments and 5,000 audit events. The delivery lesson models retries with an in-memory channel and uses the real file store for recovery. Distributed scheduling, market depth, partial fills and broker reconciliation remain [future work](docs/TASKS.md).

## Rebuild the offline guide

The [guide renderer](presentation/scripts/guide.mjs) combines the Markdown, [HTML template](presentation/source/guide.html), three fresh synthetic runs and static Mermaid SVGs. Open the resulting HTML directly. To rebuild, make Node 24+, marked 17, Mermaid 11, Playwright and its Chromium browser available to the renderer, then run `node presentation/scripts/guide.mjs` from this directory. Optional `MERMAID_JS` and `CHROMIUM_PATH` point to an existing local library and browser. These build tools are separate from the dashboard.

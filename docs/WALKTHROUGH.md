# Leviathan

**An event-driven trading lab** · Synthetic prices, simulated USD balances and no broker connection.

A worker saves a result and crashes before acknowledging the message. Should a second worker start over? Follow one order through the Go engine, then watch what happens when the same job arrives twice.

## Start with one experiment

From the repository root on macOS or Linux, use Go 1.27.3 or newer, Make and Python 3. No server, operator token, containers, broker keys or Amazon Web Services (AWS) account are required.

```sh
make lab
```

Look at **lab-momentum**. The short ID alongside `committed`, `ack_lost`, `reused` and `ack` should be identical. The summary should show **three** saved experiments across the three strategies. The first deliberately invalid job has its own three delivery attempts and never becomes a saved experiment.

The ID changes each invocation. The default momentum result fingerprint starts with `79b216f27fa3` every time. The lab uses an isolated temporary store, removes it on normal exit and never opens the console’s `.data`. Running the command again resets the lesson. A forced process kill can leave a temporary `leviathan-eventlab-*` directory.

<!-- interactive-replay -->

**Try the replay inspector.** Open [the HTML edition](Leviathan.html) locally after cloning. In the inspector, select **First signal**, then **Next**. Change the buy limit at event 13. Compare lots held and cash across the three recorded runs. The gray curve is the complete saved run. Only prices up to the current event drove each decision.

**Two ways to practice.** Use the terminal above for delivery failures. Use the existing React console to inspect a persistent experiment. Each entry point owns a separate store and stop gate. The console never consumes lab messages.

```mermaid
flowchart TB
  UI["React console"] -->|"POST /v1/experiments"| API["Go HTTP handler"]
  API -->|"one run at a time"| A["Console store · .data"]
  P["Go lab producer"] -->|"one queued job"| W["Lab worker"]
  W -->|"one job at a time"| B["Temporary store"]
  A -->|"new key"| R["Shared replay code"]
  B -->|"new key"| R
  CSV["Synthetic CSV"] -->|"validated prices"| R
  W -->|"JSON lines"| PY["Python report"]
```

For the console, start in the same directory. On a clean checkout, install the locked dependencies first with `(cd web && npm ci)` using Node 24 or newer.

```sh
make web
bash scripts/start-local.sh
```

Copy the local token from `.data/operator-token` in a second terminal. On macOS, use `pbcopy < .data/operator-token` from the repository root. Paste it only into [the loopback console](http://127.0.0.1:8787). Select **Resume simulation**, give a reason and type `RESUME SIMULATION`. Open **Strategy Lab**, leave the defaults and run once. In **Execution**, rows are newest first. Scroll to the bottom for `000012`. Use **Emergency stop** before finishing. Press Control-C in the server terminal to shut down. The dashboard retains its own history.

**If it fails** · A connection refusal usually means the local server is down. A 401 points to the operator token. A 403 may indicate an unexpected Host or Origin. A 409 on a fresh run usually means the stop is engaged. A 429 can signal another replay or a full history. Check the returned reason before retrying. See [local recovery](runbooks/LOCAL_RECOVERY.md) before touching saved state.

## Read the code in execution order

Start at the job boundary. A **command** requests work, for example “run momentum with this configuration.” An **event** states what happened, for example “experiment saved.” A market price is also an event, but a price must stay in sequence with the next price for that instrument. Two independent experiments can finish in either order.

| Open this file | What to follow |
|---|---|
| [Console entry point](../cmd/leviathan/main.go) | `main` loads the fixture, opens the single-writer store, registers static assets and binds loopback. On shutdown it engages stop and drains requests. |
| [React interface](../web/src/main.tsx) | `initial` is the default configuration. `run` gives the request a unique key and keeps it in tab storage until success. `refresh` fetches status, results and audit history. |
| [Management API](../internal/management/http.go) | `ServeHTTP` validates the host, browser origin, bearer token, request key, JSON and configuration. One buffered slot limits concurrent requests. The application programming interface (API) responds after the run has been saved. |
| [Experiment store](../internal/experiments/store.go) | `Open` checks the lock, persisted hashes and both price streams. `Run` checks for an existing key before starting work. `commit` writes a temporary snapshot, syncs it, renames it and syncs the directory. |
| [Market reader](../internal/marketdata/replay.go) | `Parse` checks prices, symbol, timestamps and contiguous sequence numbers. The file hash covers the whole [synthetic fixture](../testdata/synthetic-v1.csv). |
| [Event loop](../internal/simulation/replay.go) | `Run` handles the previous pending decision at the next event, marks the portfolio, then asks for a new target. Inspect `pending`, `cash` and `qty`. |
| [Strategies](../internal/strategy/baseline.go) | `Target` answers “should we hold?” Momentum compares the newest price with the oldest in the window. Moving average compares it with the integer mean. Mean reversion reverses the direction of that mean-based signal. |
| [Orders](../internal/execution/orders.go) and [risk](../internal/risk/engine.go) | `Book.Accept` records an intent. `Gate.Submit` permits or blocks it. `Reserve` checks estimated buy exposure and cash. `Finish` records the outcome. `Release` frees the reservation. |
| [Domain types](../internal/domain/types.go) | `Config.Validate` restricts mode and input ranges. `CostBPS` computes charges. `Result` contains the orders, curve, assumptions, metrics and fingerprints. |
| [Lab command](../cmd/eventlab/main.go) and [Python reader](../scripts/lab_report.py) | `produce` sends jobs, `run` handles them, `recoverDelivery` tests a duplicate. `report` checks delivery IDs and `check` checks the simulated ledger. |

The dashboard uses synchronous Hypertext Transfer Protocol (HTTP). It creates a record with **201** and returns **200** for a repeat of the same key and configuration. A changed configuration under that key gets **409**. The console already has a retry mechanism. The terminal lesson makes those behaviors observable without any need to induce a real network outage.

## Trace the first buy and sell

The dataset has 240 one-minute observations per instrument. The AAPL and BTC/USD labels describe synthetic streams. This example follows only AAPL. The timestamps advance the simulation clock even if the whole run takes less than one second.

```mermaid
sequenceDiagram
    participant M as Market
    participant L as Replay loop
    participant S as Strategy
    participant R as Risk gate
    participant B as Virtual ledger
    M->>L: Event 12 at 18,388 cents
    L->>S: Window of 12 prices, flat
    S-->>L: Target is long
    L->>R: Check estimated buy plus fee
    R-->>L: Reserve and wait
    M->>L: Event 13 at 18,461 cents
    L->>L: Recheck cash and limits at new price
    alt Buy limit of 250,000 cents
        L->>B: Debit 184,763 cents and add 10 lots
        B-->>L: Equity 9,999,847 cents
    else Buy limit of 184,000 cents
        L->>L: Reject fill and leave cash unchanged
    end
    L->>R: Release reservation
    L->>S: Evaluate event 13 with updated position
```

1. **Signal at 14:41 UTC.** The oldest price in the 12-event window is 18,137 cents. The latest is 18,388. One basis point (bp) is 0.01 percentage point. The strategy checks `(18,388 − 18,137) × 10,000 > 18,137 × 30`. It is true, so the target changes from flat to long. Exactly on the threshold it would keep its previous position.
2. **Estimate before acceptance.** Slippage is the assumed difference between the observed price and the simulated execution price. The buy adds 3 basis points, rounded up to 6 cents per lot. Ten lots cost an estimated `(18,388 + 6) × 10 = 183,940` cents before the estimated 92-cent fee. The order limit covers notional, the price times quantity. The cash check includes fees.
3. **Fill at 14:42 UTC.** Event 13 is 18,461 cents. The simulated execution price is 18,467 cents. The fee is `ceil(184,670 × 5 / 10,000) = 93` cents. Starting with $100,000 of simulated cash leaves $98,152.37. Marking ten lots at $184.61 gives **$99,998.47** of equity. The immediate $1.53 difference is $0.60 of slippage plus $0.93 of fees.
4. **Exit.** Event 38 signals a sell. Event 39 fills ten lots at $186.21 each and charges $0.94. Cash is now $100,013.53 with zero lots. That completes one round trip. The rest of the stream continues.

The engine writes one equity point **after** resolving a pending order and **before** acting on that event’s new signal. This prevents filling a just-computed signal on the same observation. It models one event of delay irrespective of wall-clock speed.

```mermaid
stateDiagram-v2
    [*] --> Pending : Intent recorded
    Pending --> Rejected : Blocked
    Pending --> Rejected : Price gap
    Pending --> Filled : Checks pass
    Pending --> Expired : Dataset ends
    Filled --> [*]
    Rejected --> [*]
    Expired --> [*]
```

**Stop semantics matter.** A stop blocks new submissions including sells. It does not cancel a previously accepted fill or flatten a position. The replay loss threshold restricts new buys. An existing position can keep losing value. An experiment can be marked `COMPLETED` and contain rejected orders. An open position at the last price contributes unrealized gains or losses.

## Break the model on purpose

**Predict first.** An estimated $1,839.40 buy becomes a $1,846.70 buy at the next event. What happens with a $1,840 cap? Change only the cap, then change only slippage in a separate run.

```sh
make lab LIMIT=184000
make lab SLIPPAGE=20
make lab
```

| Synthetic momentum run | First outcome | Fills | Rejected | Net change | Largest drawdown |
|---|---|---:|---:|---:|---:|
| Default, 3 bp | Event 13 at $184.67 | 8 | 0 | $101.53 | $24.16 |
| Buy limit $1,840 | Rejected after price gap | 2 | 81 | $29.34 | $19.74 |
| Slippage 20 bp | Event 13 at $184.98 | 8 | 0 | $76.33 | $30.46 |

To verify the gap in the console, set **Max order (cents)** to `184000`. Look for `fill rejected: order limit after price gap` on row `000012`. The next buy fails earlier at reservation. Restore `250000`. The lab flags apply only to that invocation.

**Check the books.** A drawdown measures the decline from the highest equity reached so far. Profit and loss (P&L) includes open positions marked at the final price. For the default momentum run, the engine reconstructs gross P&L as $113.80. Subtract $7.47 in fees and $4.80 of slippage to get $101.53 net. The Python report checks each point against `cash + lots × observed price`. The default mean-reversion run ends with ten lots still open, so its final equity depends on the last observation.

The formatted results measure behavior on this fixture. The changes point to **execution assumptions** worth testing. This small synthetic sample cannot identify a profitable strategy.

## Follow a lost acknowledgment

A queue lets the sender hand work to a separate consumer. An **acknowledgment** (ack) tells the queue that processing succeeded. Between committing a result and acknowledging the message, the worker can fail. With **at-least-once delivery**, the queue may deliver the request again. **Idempotency** means handling that repeat without producing another business effect.

```mermaid
sequenceDiagram
    participant Q as Lesson harness
    participant W as Go worker
    participant S as Store on disk
    Q->>W: lab-momentum, attempt 1
    W->>S: Run with key and configuration
    S-->>W: Commit one record, ID X
    W--xQ: Acknowledgment lost
    W->>S: Close and reopen
    S-->>W: Stop engaged, records restored
    Q->>W: Same key and configuration
    W->>S: Look up key before gate
    S-->>W: Reuse X and original hash
    W->>S: Same key, changed window
    S-->>W: Conflict
    W->>S: Fresh key
    S-->>W: Stopped
    W-->>Q: Acknowledge X
```

The Go channel holds one waiting job. If the worker is busy and that slot is full, the producer waits. This is **backpressure**. The queue, delivery attempts and dead-letter list are in memory. The close, reopen, file lock, hash validation, stopped gate and record reuse are real. The exercise models a dropped acknowledgment in one process. It does not implement a durable queue, kill the operating-system process, wait on a visibility timer or contact AWS.

Look at the actual ordering in [`Store.Run`](../internal/experiments/store.go). After configuration and storage checks, the code effectively does this.

```go
for _, rec := range s.state.Records {
    if rec.Key == key {
        if rec.Result.ConfigSHA != domain.Hash(c) {
            return Record{}, false, ErrConflict
        }
        return rec, true, nil
    }
}
if s.Gate.Stopped() {
    return Record{}, false, risk.ErrStopped
}
```

Reading a completed record while stopped is safe. A new replay would require authorization. The mutex protects the local lookup and commit against concurrent writers. The file lock means two processes cannot both own the same data directory. Simply cloning this process behind a load balancer would either fail the lock or create independent histories.

| Identifier | Question it answers |
|---|---|
| Request key | Is this the same requested job? Reuse the key on a retry. |
| Experiment ID | Which saved record did the worker return? Two intentional runs can have different IDs and identical results. |
| Configuration fingerprint | Did the request change? Even the experiment name affects this hash. |
| Result fingerprint | Did this engine produce the same output, including assumptions and fixture hash? Wall time and experiment ID live outside it. |

**Failure drill.** The first job names an unknown strategy. The lab deliberately spends its three-attempt budget to demonstrate a dead-letter queue (DLQ), a place to isolate repeatedly failing messages. A production consumer should quarantine a known permanent error promptly, record its reason and retry only transient faults with bounded delays. Inspect the message before any recovery. A corrected configuration gets a new key linked to the failed request. The lab does not automatically redrive failed work.

**Try writing the next test.** Open [the lab tests](../cmd/eventlab/main_test.go). In a new test, set `c := baseline()` and `c.Slippage = 20`. Find the momentum commit in `events(t, c)`. Assert eight fills and `NetPnL == 7633`. Run `make test`. Then change one expected cent, predict the failing assertion and restore it. The [existing simulator tests](../internal/simulation/replay_test.go) show how to change future prices without changing earlier decisions.

## Move one boundary at a time

The first distributed version should queue **whole experiments**. Keep prices, strategy state, reservations and simulated fills in one Go worker per experiment. This separates the **control plane**, which schedules and observes work, from the time-sensitive **event loop**. The following is a proposed evolution. The current console still returns a completed result synchronously.

```mermaid
flowchart TB
  UI["Private dashboard"] -->|"Start a replay"| API["Authenticated Go API"]
  API -->|"One transaction"| DB["PostgreSQL · jobs and outbox"]
  API -->|"202 and job ID"| UI
  DB -->|"Unpublished rows"| Relay["Outbox relay"]
  Relay -->|"Job ID and version"| Q["Standard SQS queue"]
  Q -->|"Receive job"| W["Go simulation worker"]
  Q -->|"Repeated failure"| DLQ["Dead-letter queue"]
  S3["S3 · immutable artifacts"] -->|"Versioned data"| W
  W -->|"Result by checksum"| S3
  W -->|"Commit result"| DB
  W -.->|"Delete after commit"| Q
```

1. **Accept durably.** In a future, separately reviewed API, insert the job, its configuration fingerprint and an **outbox** row in one database transaction. The outbox is a table of messages still to publish. Return HTTP 202 and a job ID after commit. This avoids telling a caller its job exists when it was never saved.
2. **Deliver safely.** A relay publishes the job ID and schema version to Amazon Simple Queue Service (SQS). A crash before marking the outbox row sent can publish twice. The worker claims the job conditionally with an expiring lease and increasing attempt number. A stale worker must be unable to overwrite the newer attempt.
3. **Execute and commit.** Download the exact input revision from Amazon Simple Storage Service (S3), verify its checksum and run the Go loop. Save the result under a content-addressed key. Commit its location, terminal state and completion outbox row together, conditional on the active lease. Remove the SQS message only after that commit. A crash can leave an unreferenced object. Reconcile those later with a retention window. A duplicate finding a completed job skips computation.
4. **Operate.** A visibility timeout temporarily hides a received message. Measure job duration, renew the timeout and the database lease for long runs, and stop committing after lost ownership. Watch oldest message age, in-flight count, retries, stale leases, DLQ count and result mismatches. Trace a job ID across each boundary. [AWS delivery behavior](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues-at-least-once-delivery.html) and [visibility timeouts](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html) explain why duplicate handling is required.

### Practice Terraform and Ansible now

**Terraform** describes infrastructure. The [queue module](../infrastructure/terraform/modules/replay-queue/main.tf) defines encrypted standard job and dead-letter queues. Jobs get four days of retention, a 20-second long poll and an illustrative 120-second visibility timeout. The DLQ accepts only this source queue and retains messages for fourteen days. The receive budget is three. Standard queues can reorder independent jobs. The [mock tests](../infrastructure/terraform/modules/replay-queue/tests/queue.tftest.hcl) verify the policy links and reject invalid names. See [AWS dead-letter guidance](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html) and [Terraform provider mocks](https://developer.hashicorp.com/terraform/language/tests/mocking).

From the project root, run this optional exercise. Use Terraform 1.11 or newer for [plan-time mock overrides](https://github.com/hashicorp/terraform/blob/v1.11.0/internal/configs/mock_provider.go). A fresh initialization downloads the pinned provider from its registry. The mock tests use no AWS credentials or resources.

```sh
(
  cd infrastructure/terraform/modules/replay-queue &&
  terraform init -backend=false &&
  terraform fmt -check -recursive &&
  terraform validate &&
  terraform test
)
```

Expect `2 passed, 0 failed`. These tests check configuration. No queue is deployed or connected. Access policies, runtime roles, alarms, consumers and real delivery tests are future work. Stop at the mock tests.

**Ansible** configures a machine. [The playbook](../infrastructure/ansible/replay.yml) targets only localhost and copies the native Go worker, Python reporter and fixture into `.cache/replay-node`. It uses no elevated privileges, remote machines, tokens or services. Run twice with Ansible installed.

```sh
make stage-lab
make stage-lab
```

The second recap should show `changed=0` and `failed=0` unless an input changed. This is configuration idempotency. Compare it to the job key that makes experiment processing idempotent. To reset staging, move the generated `.cache/replay-node` directory to the Trash. Rerun the target to recreate it.

### Choose storage by the question

| Need | Recommendation | What would change the decision |
|---|---|---|
| One writer today | Keep the bounded local snapshot. | Move to PostgreSQL when several processes need consistent job transitions. Each local commit currently rewrites the snapshot. |
| Research notes and reports | Start with PostgreSQL [indexed JSONB](https://www.postgresql.org/docs/current/datatype-json.html) for flexible notes and S3 for large artifacts. | Evaluate DocumentDB against a real document workload and its [MongoDB differences](https://docs.aws.amazon.com/documentdb/latest/devguide/functional-differences.html). |
| Fast status lookup by job ID | Start with the indexed job table. For DynamoDB practice, project completed events into a disposable status view keyed by job ID. | Send versions 3, 2, 3. A [conditional update](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html) should accept only a newer version. Rebuild the view from the durable record. |
| Repeated expensive reads | Measure first. Add Redis for a short-lived leaderboard or summary keyed by result hash and report version. | Empty the cache. Only latency should change. Never cache the authority to trade, an exposure reservation or the only copy of an order. |
| Web traffic | Start with a private NGINX reverse proxy in the networking lab. Later balance stateless API replicas after shared state exists. | Compare one instance with two under load. Terminate one between request and response. The same key must return the same record from its peer. |

There is no current reason to operate both DocumentDB and DynamoDB. If the goal is to learn one, choose the DynamoDB exercise. You can demonstrate stale events, retries and rebuilding a read model with three messages.

## Trace a private request to AWS and back

**Proposed IPv4 lab only.** All addresses and routing identifiers are illustrative. The lab does not contact a router or cloud account. Use the virtual private network (VPN) for management. The eventual market feed and worker should communicate near each other so a home outage cannot interrupt their time-sensitive loop.

```mermaid
flowchart TB
  C["Home workstation · 10.60.10.20"] -->|"HTTPS to 10.80.1.20"| H["Home edge · AS 65010"]
  H <-->|"IPsec tunnel 1 · BGP"| V["AWS virtual private gateway · AS 64512"]
  H <-->|"IPsec tunnel 2 · BGP"| V
  V -->|"VPC local route"| N["Private NGINX · 10.80.1.20"]
  N -->|"Request"| A["Go management API"]
  A -->|"Status and request ID"| N
  N -.->|"Home /24 via gateway"| V
  H -.->|"Reply"| C
```

**Before building.** Reserve nonoverlapping networks for the home lab and AWS virtual private cloud (VPC). Confirm the edge supports two route-based Internet Protocol Security (IPsec) tunnels, Border Gateway Protocol (BGP) and separate autonomous system numbers. For the conventional pre-shared-key setup, check for a static public address and network address translation traversal if behind a router. Carrier-grade NAT or a dynamic address can change the design. Keep a separate management path. [AWS setup requirements](https://docs.aws.amazon.com/vpn/latest/s2svpn/SetUpVPNConnections.html)

1. **Learn both directions.** Advertise only `10.60.10.0/24` from the home lab. Permit the VPC prefix `10.80.0.0/16` at home. Check both BGP neighbor sessions, received routes, selected route and forwarding table. Confirm the private listener subnet’s route table has the home /24 pointing back to the virtual private gateway through propagation. Never export a home default route.
2. **Request.** The lab name must resolve privately to the listener. The client sends a Transmission Control Protocol (TCP) connection request from an ephemeral port to `10.80.1.20:443`. Home routes it into a tunnel without translating the inner source. The AWS gateway forwards it to the private subnet. Restrict the security group to the lab source and HTTPS. A stateless network access list must allow the request and return traffic.
3. **Authenticate.** Terminate Transport Layer Security (TLS) with a matching certificate. Require individual authenticated identities and authorize each operation in the API. The existing Go service deliberately binds to `127.0.0.1:8787` and allows only specific local Host and Origin values. A new lab hostname needs a reviewed allowlist and identity design. Keep the current service local. A private backend behind an API Gateway VPC Link alone does not make the client entry private. AWS [private REST APIs](https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-private-apis.html) use an interface endpoint and access policy.
4. **Response.** The API returns status through NGINX to the workstation’s original port. Verify the hop back to the home prefix and the home firewall’s state. AWS selects one primary outbound tunnel and may return over a different tunnel from the inbound path. A virtual private gateway does not load-balance across both paths. [AWS route selection](https://docs.aws.amazon.com/vpn/latest/s2svpn/vpn-route-priority.html)

| First symptom | First check |
|---|---|
| Tunnel up, no usable route | Check negotiated BGP families, received prefixes, import filters, selected routes and subnet propagation. |
| TCP requests repeat with no reply | Check outbound tunnel counters, VPC Flow Logs on the listener, the home return route, the stateless return rule and asymmetric firewall handling. [Flow log examples](https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs-records-examples.html) |
| TCP succeeds, TLS stalls | Verify certificate name and trust, then path maximum transmission unit and packet size. Compare a small response with a larger one. |
| HTTP 401 or 403 | Correlate the NGINX request ID with the API log. Check host, origin, user identity and permissions. The request reached an HTTP responder. |
| Healthy | Both tunnels available, correct prefixes, three-way TCP handshake, verified TLS, authorized HTTP 200 and matching request IDs in both logs. Tunnel counters alone cannot prove application health. |

For an approved future failover exercise, capture the working routes first. Disable one lab path at a time under independent management, verify the alternate route and repeat a read-only status request. Stop if management or unrelated routes change. Restore the saved policy, both neighbors and expected prefixes. Withdraw test routes before teardown and preserve protected state and research artifacts.

**Cost check.** AWS’s [Ohio pricing example](https://aws.amazon.com/vpn/pricing/) puts the standard 1.25 Gbps VPN connection alone at $0.05 per hour, or $36 for 720 hours. Region, public IPv4, transfers, compute, gateways, endpoints, storage and logs affect the total. Get a regional estimate, spending approval, budget alerts and an explicit cleanup plan before provisioning. Defer managed Kubernetes, multiple databases and always-on gateways until their lessons justify the bill.

## From replay to a research bot

**The most useful high-frequency trading (HFT) project here is a market microstructure simulator.** Market microstructure describes how quotes and orders interact to produce trades. One-minute prices lack bid and ask quotes, resting quantities and queue position. A fast in-memory benchmark cannot measure exchange-to-broker latency. Optimize for explaining a missed fill and reproducing a decision before optimizing speed.

```mermaid
flowchart TB
  T["Today · synthetic regression tests"] -->|"Validate feed integrity"| F["Recorded bid and ask events"]
  F -->|"Chronological evaluation"| R["Out-of-sample report"]
  R -->|"No order submission"| S["Shadow on real-time data"]
  S -->|"Reconcile behavior"| P["Broker paper sandbox"]
  P -->|"Document divergences"| X["Separate review · live execution locked"]
```

**Suggested build order**

1. **Record and replay a quote stream.** Start with a hand-built synthetic quote fixture and a separate, versioned reader. Keep the existing price-only baseline for comparison. Record venue, instrument, source sequence, exchange time, receive time, bid, ask and sizes. Prices need an explicit tick size and quantities need a lot size. A sequence gap should freeze new decisions until a fresh snapshot plus contiguous updates restore state. Test duplicates, out-of-order messages, stale quotes, a slow consumer and reconnect. Review data rights and feed-specific sequencing before any subscription.
2. **Make execution harder.** A buy crosses to the ask and a sell crosses to the bid. Simulate configurable delays, limited depth, partial fills and cancels. With bid $100.00, ask $100.02 and only three lots offered, a five-lot buy cannot assume five fills at $100.02. Decide what happens to the remaining two. Preserve the exact model version. Measure quote age, queue depth, dropped updates, rejections and median, 95th and 99th percentile decision latency separately from transport and acknowledgment time.
3. **Introduce Python research.** The current bot uses fixed rules. To train a model, first define a target such as next-interval price direction using only information known at decision time. Keep a no-trade control and the simple Go strategy. Train on an earlier time window, tune on the next and test on a later untouched window. Fit preprocessing only on training data. Leave a gap where prediction labels overlap. Roll forward and record every trial, including failures. For equal intervals, see [time-series splitting](https://scikit-learn.org/stable/modules/generated/sklearn.model_selection.TimeSeriesSplit.html). For irregular ticks, split by timestamps and session boundaries.
4. **Compare like with like.** Pin training data, feature code, configuration, model artifact, simulator and cost assumptions. Check the same test vectors in Python and Go. Reject missing or incompatible models. Include spread, fees, slippage, turnover, drawdown, time in position and an adverse-cost run. Treat any period used to select a winner as development data. For equities, account for sessions, splits, dividends, delistings and survivorship bias.
5. **Shadow, then paper.** Shadow mode observes real data and records hypothetical decisions without sending orders. Paper mode uses a separate sandbox account with isolated keys. Compare expected fills with broker reports. Exercise partial fills, stale data, disconnections and a lost acknowledgment. A timed-out broker order can already exist. Reconcile by stable client order ID, fills, positions and cash before considering another submission. [Alpaca’s paper-trading limits](https://docs.alpaca.markets/us/docs/paper-trading) include market impact, latency slippage and queue position.
6. **Keep real execution locked.** The current API returns 403 for live activation, the validator accepts only historical replay and there is no broker adapter. Training or a good backtest grants no execution authority. Any future real-money proposal needs separate approval and independent review, a segregated account, tested exposure and loss controls, stale-feed shutdown, reconciliation, durable audit, human supervision and rehearsed stop, cancel and recovery procedures. Losses remain possible. [FINRA’s engineering guidance for firms](https://www.finra.org/rules-guidance/notices/15-09) is useful background for testing and change control.

**One question to finish.** You receive two identical experiment requests after a restart. The first has its original key and the second has a fresh key. With stop engaged, which returns a result, and where would reversing two checks change the answer?

For the full project scope, see [architecture](ARCHITECTURE.md), [contracts](CONTRACTS.md), [design decisions](DECISIONS.md), [milestones](TASKS.md) and [validation evidence](PROGRESS.md).

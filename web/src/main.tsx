import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { chartPath } from "./chart.mjs";
import type { Audit, Config, Experiment, Status } from "./types";
import "./style.css";

const money = (v: number) =>
  new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(v / 100);
const pct = (v: number, base: number) =>
  (base ? (v / base) * 100 : 0).toFixed(2) + "%";
const date = (v: string) =>
  new Date(v).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
const names: Record<string, string> = {
  momentum: "Price momentum",
  mean_reversion: "Mean reversion",
  moving_average: "Moving average",
};
const initial: Config = {
  name: "Momentum · baseline",
  strategy: "momentum",
  symbol: "AAPL",
  mode: "HISTORICAL_REPLAY",
  initial_cash_cents: 10000000,
  quantity: 10,
  window: 12,
  threshold_bps: 30,
  fee_bps: 5,
  slippage_bps: 3,
  max_order_cents: 250000,
  max_exposure_cents: 1000000,
  max_loss_cents: 250000,
};
const pages = [
  ["Overview", "◫"],
  ["Market Explorer", "⌁"],
  ["Strategy Lab", "⌘"],
  ["Simulation Center", "⧉"],
  ["Execution", "⇄"],
  ["Risk Center", "◇"],
  ["Operations", "▤"],
  ["Research", "▧"],
  ["Deployment", "↗"],
  ["Trading Mode", "◉"],
];
function Icon() {
  return (
    <svg viewBox="0 0 40 40" aria-hidden="true">
      <path d="M8 5v20l12 10 13-11H19l-4-4V5l-7 5" />
      <path d="M21 18l6-10 6 10-6-3z" />
    </svg>
  );
}
function Tag({
  children,
  tone = "green",
}: {
  children: React.ReactNode;
  tone?: string;
}) {
  return (
    <span className={"tag " + tone}>
      <i />
      {children}
    </span>
  );
}
function Chart({
  runs,
  price = false,
}: {
  runs: Experiment[];
  price?: boolean;
}) {
  const [hover, setHover] = useState<number | null>(null);
  if (!runs.length)
    return (
      <div className="empty-chart">
        <span className="empty-icon">⌁</span>
        <h3>Your first experiment starts here</h3>
        <p>
          Run a deterministic replay to inspect equity, fills, and risk
          decisions.
        </p>
        <small>240 synthetic one-minute events · no market connection</small>
      </div>
    );
  const series = runs.map((r) =>
    r.result.curve.map((p) =>
      price
        ? p.price_cents
        : (p.equity_cents / r.result.metrics.initial_cash_cents) * 100,
    ),
  );
  const values = series.flat(),
    min = Math.min(...values),
    max = Math.max(...values),
    span = max - min || 1;
  const normalize = (v: number) =>
    min === max ? 50 : ((v - min) / span) * 100;
  const point = hover === null ? null : runs[0].result.curve[hover];
  return (
    <div className="chart-wrap">
      <div className="chart-y">
        {[max, (max + min) / 2, min].map((v, i) => (
          <span key={i}>{price ? money(v) : v.toFixed(2)}</span>
        ))}
      </div>
      <svg
        className="chart"
        viewBox="0 0 900 240"
        role="img"
        aria-label={
          price
            ? "Synthetic instrument price by replay event"
            : "Simulated equity indexed to starting capital of 100"
        }
        onMouseMove={(e) => {
          const box = e.currentTarget.getBoundingClientRect();
          setHover(
            Math.max(
              0,
              Math.min(
                series[0].length - 1,
                Math.round(
                  ((e.clientX - box.left) / box.width) * (series[0].length - 1),
                ),
              ),
            ),
          );
        }}
        onMouseLeave={() => setHover(null)}
      >
        <defs>
          <linearGradient id="fill" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stopColor="#58d9b4" stopOpacity=".18" />
            <stop offset="100%" stopColor="#58d9b4" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[12, 84, 156, 228].map((y) => (
          <line
            key={y}
            x1="12"
            y1={y}
            x2="888"
            y2={y}
            stroke="#202c39"
            strokeDasharray="3 6"
          />
        ))}
        <path
          d={
            chartPath(series[0].map(normalize), 900, 240, 12, 0, 100) +
            " L888,240 L12,240 Z"
          }
          fill="url(#fill)"
        />
        {series.map((v, i) => (
          <path
            key={i}
            d={chartPath(v.map(normalize), 900, 240, 12, 0, 100)}
            stroke={["#58d9b4", "#9d94ff", "#e9b974"][i % 3]}
            strokeWidth="2"
            fill="none"
          />
        ))}
        {hover !== null && (
          <line
            x1={12 + (hover / (series[0].length - 1)) * 876}
            x2={12 + (hover / (series[0].length - 1)) * 876}
            y1="10"
            y2="230"
            stroke="#8fa1b5"
            strokeDasharray="4 4"
          />
        )}
      </svg>
      <div className="chart-x">
        {["14:30 UTC", "15:30", "16:30", "17:30", "18:29"].map((t) => (
          <span key={t}>{t}</span>
        ))}
      </div>
      <div className="chart-caption">
        {point
          ? `Event ${point.sequence} · ${money(point.equity_cents)} equity · ${point.quantity} lots held`
          : "Jan 05, 2026 · Synthetic fixture v1 · Hover to inspect"}
      </div>
    </div>
  );
}
function App() {
  const [page, setPage] = useState("Overview"),
    [token, setToken] = useState(
      () => sessionStorage.getItem("aegis-token") || "",
    ),
    [entry, setEntry] = useState(""),
    [connected, setConnected] = useState(false),
    [status, setStatus] = useState<Status | null>(null),
    [runs, setRuns] = useState<Experiment[]>([]),
    [audit, setAudit] = useState<Audit[]>([]),
    [selected, setSelected] = useState(""),
    [config, setConfig] = useState<Config>(initial),
    [busy, setBusy] = useState(false),
    [error, setError] = useState(""),
    [notice, setNotice] = useState(""),
    [filter, setFilter] = useState("all"),
    [compare, setCompare] = useState<string[]>([]),
    [modal, setModal] = useState<"stop" | "resume" | null>(null),
    [reason, setReason] = useState(""),
    [confirmation, setConfirmation] = useState("");
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [page]);
  const engineLabel = status?.engine.replace("aegis-replay/", "Replay v");
  const request = async <T,>(
    path: string,
    body?: unknown,
    key?: string,
    credential = token,
  ): Promise<T> => {
    const response = await fetch("/v1/" + path, {
      method: body ? "POST" : "GET",
      headers: {
        Authorization: "Bearer " + credential,
        ...(body ? { "Content-Type": "application/json" } : {}),
        ...(key ? { "Idempotency-Key": key } : {}),
      },
      ...(body ? { body: JSON.stringify(body) } : {}),
    });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || "Request failed");
    return data;
  };
  const refresh = async (credential = token) => {
    const [s, r, a] = await Promise.all([
      request<Status>("status", undefined, undefined, credential),
      request<Experiment[]>("experiments", undefined, undefined, credential),
      request<Audit[]>("audit", undefined, undefined, credential),
    ]);
    setStatus(s);
    setRuns(r.slice().reverse());
    setAudit(a.slice().reverse());
    setConnected(true);
  };
  useEffect(() => {
    if (token)
      refresh().catch((e) => {
        setError(e.message);
        setConnected(false);
      });
  }, [token]);
  const active = runs.find((r) => r.id === selected) || runs[0];
  const metrics = active?.result.metrics;
  const notify = (text: string) => {
    setNotice(text);
    setTimeout(() => setNotice(""), 6000);
  };
  const run = async () => {
    setBusy(true);
    setError("");
    // Keep a failed request's key so a retry after a lost response cannot create a second job.
    const saved = sessionStorage.getItem("aegis-pending");
    let key = crypto.randomUUID();
    if (saved) {
      try {
        const p = JSON.parse(saved);
        if (JSON.stringify(p.config) === JSON.stringify(config)) key = p.key;
      } catch {
        /* replace malformed browser-local draft */
      }
    }
    sessionStorage.setItem("aegis-pending", JSON.stringify({ key, config }));
    try {
      const rec = await request<Experiment>("experiments", config, key);
      sessionStorage.removeItem("aegis-pending");
      await refresh();
      setSelected(rec.id);
      setPage("Overview");
      notify("Replay completed. Immutable result and provenance saved.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const control = async () => {
    setBusy(true);
    setError("");
    try {
      await request(
        "operations/" + (modal === "stop" ? "emergency-stop" : "reset"),
        { reason, confirmation },
      );
      setModal(null);
      setReason("");
      setConfirmation("");
      await refresh();
      notify(
        modal === "stop"
          ? "New simulated submissions are blocked. Existing accepted fills are unchanged."
          : "Local simulation resumed. Broker execution remains disabled.",
      );
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const download = (r: Experiment) => {
    const url = URL.createObjectURL(
      new Blob([JSON.stringify(r, null, 2)], { type: "application/json" }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = `leviathan-${r.id}.json`;
    a.click();
    URL.revokeObjectURL(url);
  };
  const change = <K extends keyof Config>(key: K, value: Config[K]) =>
    setConfig((c) => ({ ...c, [key]: value }));
  const compatibility = (list: Experiment[]) =>
    list.length < 2 ||
    list.every(
      (r) =>
        r.result.dataset_sha256 === list[0].result.dataset_sha256 &&
        r.result.config.symbol === list[0].result.config.symbol,
    );
  const chosen = runs.filter((r) => compare.includes(r.id));
  const summary = (
    <div className="stats">
      <Metric
        label="SIMULATED EQUITY"
        value={metrics ? money(metrics.equity_cents) : "—"}
        detail={
          metrics
            ? "Starting capital " + money(metrics.initial_cash_cents)
            : "No experiment selected"
        }
        icon="$"
      />
      <Metric
        label="NET RETURN"
        value={metrics ? money(metrics.net_pnl_cents) : "—"}
        detail={
          metrics
            ? pct(metrics.net_pnl_cents, metrics.initial_cash_cents) +
              " of starting capital"
            : "After modeled costs"
        }
        icon="↗"
        positive={!!metrics && metrics.net_pnl_cents >= 0}
      />
      <Metric
        label="MAX DRAWDOWN"
        value={metrics ? money(metrics.max_drawdown_cents) : "—"}
        detail="Peak-to-trough · absolute USD"
        icon="⌁"
      />
      <Metric
        label="FILLED ORDERS"
        value={metrics ? String(metrics.filled_orders) : "—"}
        detail={
          metrics
            ? `${metrics.rejected_orders} rejected · ${metrics.expired_orders} expired`
            : "Next-event fill model"
        }
        icon="⇄"
      />
    </div>
  );
  const orders = (full = false) => (
    <div className="table-scroll">
      <table>
        <thead>
          <tr>
            <th>Order / event</th>
            <th>Side</th>
            <th>Lots</th>
            <th>Fill price</th>
            <th>Fees</th>
            <th>State</th>
          </tr>
        </thead>
        <tbody>
          {(active?.result.orders || [])
            .slice()
            .reverse()
            .slice(0, full ? 1000 : 6)
            .map((o) => (
              <tr key={o.id}>
                <td>
                  <span className="mono">{o.id.slice(-6)}</span>
                  <small>
                    {o.reason ||
                      `Signal ${o.signal_sequence} → fill ${o.fill_sequence ?? "—"}`}
                  </small>
                </td>
                <td className={o.side === "BUY" ? "mint" : "purple"}>
                  {o.side}
                </td>
                <td>{o.quantity}</td>
                <td>{o.price_cents ? money(o.price_cents) : "—"}</td>
                <td>{money(o.fee_cents)}</td>
                <td>
                  <Tag
                    tone={
                      o.status === "FILLED"
                        ? "green"
                        : o.status === "REJECTED"
                          ? "red"
                          : "amber"
                    }
                  >
                    {o.status.toLowerCase()}
                  </Tag>
                </td>
              </tr>
            ))}
        </tbody>
      </table>
      {!active?.result.orders.length && (
        <div className="empty-row">
          No order decisions yet. Run a replay in Strategy Lab.
        </div>
      )}
    </div>
  );
  return (
    <div className="shell">
      <aside className="sidebar">
        <a
          className="brand"
          href="#"
          onClick={(e) => {
            e.preventDefault();
            setPage("Overview");
          }}
        >
          <Icon />
          <span>
            LEVIATHAN
            <small>TRADING LAB</small>
          </span>
        </a>
        <div className="workspace">
          <span className="workspace-icon">L</span>
          <div>
            Local workspace<small>Research environment</small>
          </div>
          <span className="muted">⌄</span>
        </div>
        <div className="nav-label">WORKSPACE</div>
        <nav aria-label="Main navigation">
          {pages.map(([p, i]) => (
            <button
              key={p}
              className={page === p ? "nav-item active" : "nav-item"}
              onClick={() => setPage(p)}
              aria-current={page === p ? "page" : undefined}
            >
              <span>{i}</span>
              {p}
              {p === "Trading Mode" && <span className="nav-dot" />}
            </button>
          ))}
        </nav>
        <div className="sidebar-bottom">
          <div className="environment">
            <i className={connected ? "dot green" : "dot amber"} />
            <span>
              {connected ? "Local API connected" : "Awaiting connection"}
              <small>{engineLabel || "Synthetic replay"}</small>
            </span>
          </div>
          <div className="profile">
            <span className="avatar">LO</span>
            <span>
              Local operator<small>Development access</small>
            </span>
            <button
              className="icon-button"
              title="Disconnect"
              aria-label="Disconnect local session"
              onClick={() => {
                sessionStorage.removeItem("aegis-token");
                setToken("");
                setEntry("");
                setConnected(false);
                setRuns([]);
                setAudit([]);
                setStatus(null);
                setCompare([]);
              }}
            >
              ↪
            </button>
          </div>
        </div>
      </aside>
      <div className="main-shell">
        <header className="topbar">
          <div className="breadcrumb">
            Workspace <span>/</span> <b>{page}</b>
          </div>
          <div className="topbar-right">
            <Tag tone="blue">HISTORICAL REPLAY</Tag>
            <span className="topbar-line" />
            <span className="mono version">LOCAL / DEV</span>
            <button
              className="icon-button"
              onClick={() =>
                refresh()
                  .then(() => notify("Status refreshed."))
                  .catch((e) => setError(e.message))
              }
              disabled={!connected}
              title="Refresh status"
              aria-label="Refresh status"
            >
              ⟳
            </button>
          </div>
        </header>
        <main>
          <div className="page-heading">
            <div>
              <div className="eyebrow">
                LEVIATHAN CONSOLE <span> / </span> {page.toUpperCase()}
              </div>
              <h1>{page === "Overview" ? "Platform overview" : page}</h1>
              <p>
                {page === "Overview"
                  ? "Trace a simulated order from its price signal to the final balance."
                  : page === "Strategy Lab"
                    ? "Turn an idea into a controlled, repeatable experiment."
                    : page === "Simulation Center"
                      ? "Compare strategy behavior under explicit assumptions."
                      : "Inspect your local research environment."}
              </p>
            </div>
            <div className="heading-actions">
              <button
                className="button secondary"
                onClick={() => {
                  setReason("");
                  setModal(status?.stopped ? "resume" : "stop");
                }}
                disabled={!connected}
              >
                {status?.stopped ? "◇ Resume simulation" : "⏹ Emergency stop"}
              </button>
              <button
                className="button primary"
                onClick={() => setPage("Strategy Lab")}
                disabled={!connected}
              >
                ＋ New experiment
              </button>
            </div>
          </div>
          <div className="safety-banner">
            <span className="shield">◇</span>
            <span>
              <b>Research environment</b>
              <span className="banner-divider">/</span>Synthetic market data.
              All balances and fills are simulated. No broker orders.
            </span>
            <span className="banner-end">
              <i className={"dot " + (status?.stopped ? "amber" : "green")} />
              {status?.stopped
                ? "STOP ENGAGED"
                : connected
                  ? "SIMULATION ENABLED"
                  : "DISCONNECTED"}
            </span>
          </div>
          {error && (
            <div className="alert error" role="alert">
              {error}
              <button aria-label="Dismiss error" onClick={() => setError("")}>
                ×
              </button>
            </div>
          )}
          {notice && (
            <div className="alert success" role="status">
              {notice}
            </div>
          )}
          {!connected ? (
            <section className="panel connect-panel">
              <div className="connect-symbol">
                <Icon />
              </div>
              <Tag tone="blue">LOCAL ACCESS</Tag>
              <h2>Connect your research console</h2>
              <p>
                Start the Go service, then paste your local operator token.
                <br />
                The token stays in this browser tab’s session storage.
              </p>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  setError("");
                  request<Status>("status", undefined, undefined, entry)
                    .then(() => {
                      sessionStorage.setItem("aegis-token", entry);
                      setToken(entry);
                    })
                    .catch((e) => setError(e.message));
                }}
              >
                <label htmlFor="token">Operator token</label>
                <input
                  id="token"
                  type="password"
                  autoComplete="off"
                  placeholder="Paste local operator token"
                  value={entry}
                  onChange={(e) => setEntry(e.target.value)}
                  required
                  minLength={24}
                />
                <button className="button primary" type="submit">
                  Connect to local API <span>→</span>
                </button>
              </form>
              <small>
                See README.md for the startup command. Live trading is disabled.
              </small>
            </section>
          ) : (
            <>
              {page === "Overview" && (
                <>
                  {summary}
                  <div className="overview-grid">
                    <section className="panel equity-panel">
                      <PanelTitle
                        title="Equity performance"
                        sub="SIMULATED PORTFOLIO"
                        right={
                          <select
                            aria-label="Select experiment"
                            value={active?.id || ""}
                            onChange={(e) => setSelected(e.target.value)}
                          >
                            {!runs.length && (
                              <option>No experiments yet</option>
                            )}
                            {runs.map((r) => (
                              <option key={r.id} value={r.id}>
                                {r.result.config.name}
                              </option>
                            ))}
                          </select>
                        }
                      />
                      <div className="chart-summary">
                        <strong>
                          {metrics ? money(metrics.equity_cents) : "—"}
                        </strong>
                        {metrics && (
                          <Tag
                            tone={metrics.net_pnl_cents >= 0 ? "green" : "red"}
                          >
                            {pct(
                              metrics.net_pnl_cents,
                              metrics.initial_cash_cents,
                            )}
                          </Tag>
                        )}
                        <span className="chart-legend">
                          <i className="dot green" />
                          {active
                            ? names[active.result.config.strategy]
                            : "Strategy equity"}
                        </span>
                      </div>
                      <Chart runs={active ? [active] : []} />
                      <div className="chart-footer">
                        <span>◷ Deterministic replay clock</span>
                        <span>
                          {active?.result.config.symbol || "AAPL"}{" "}
                          <span className="muted"> · </span> synthetic-v1
                        </span>
                      </div>
                    </section>
                    <section className="panel health-panel">
                      <PanelTitle
                        title="System health"
                        sub="LOCAL CAPABILITIES"
                      />
                      <Health name="Replay engine" value="Available" good />
                      <Health
                        name="Risk controls"
                        value={status?.stopped ? "Stop engaged" : "Active"}
                        good={!status?.stopped}
                      />
                      <Health
                        name="Experiment storage"
                        value={
                          status?.storage_healthy
                            ? "Local snapshots"
                            : "Unavailable"
                        }
                        good={status?.storage_healthy}
                      />
                      <Health name="Market data" value="Synthetic fixture" />
                      <Health name="Alpaca / Nautilus" value="Not integrated" />
                      <Health name="AWS / EKS" value="Not deployed" />
                      <button
                        className="text-button health-link"
                        onClick={() => setPage("Operations")}
                      >
                        View operations <span>→</span>
                      </button>
                    </section>
                  </div>
                  <div className="bottom-grid">
                    <section className="panel">
                      <PanelTitle
                        title="Recent order decisions"
                        sub="LOCAL FILL SIMULATOR"
                        right={
                          <button
                            className="text-button"
                            onClick={() => setPage("Execution")}
                          >
                            View all ↗
                          </button>
                        }
                      />
                      {orders()}
                    </section>
                    <section className="panel">
                      <PanelTitle
                        title="Experiment activity"
                        sub="IMMUTABLE RESEARCH RECORDS"
                      />
                      {runs.slice(0, 4).map((r) => (
                        <button
                          className={
                            "activity " +
                            (active?.id === r.id ? "selected" : "")
                          }
                          key={r.id}
                          onClick={() => setSelected(r.id)}
                        >
                          <span className="activity-icon">⧉</span>
                          <span>
                            <b>{r.result.config.name}</b>
                            <small>
                              {r.result.config.symbol} · {date(r.created_at)}
                            </small>
                          </span>
                          <span
                            className={
                              r.result.metrics.net_pnl_cents >= 0
                                ? "mint"
                                : "red-text"
                            }
                          >
                            {pct(
                              r.result.metrics.net_pnl_cents,
                              r.result.metrics.initial_cash_cents,
                            )}
                          </span>
                        </button>
                      ))}
                      {!runs.length && (
                        <div className="activity-empty">
                          <span>⧉</span>
                          <p>No experiments yet</p>
                          <button
                            className="text-button"
                            onClick={() => setPage("Strategy Lab")}
                          >
                            Create your first replay →
                          </button>
                        </div>
                      )}
                      <div className="panel-bottom">
                        Results reflect synthetic data and explicit fill
                        assumptions.
                      </div>
                    </section>
                  </div>
                </>
              )}
              {page === "Strategy Lab" && (
                <div className="lab-grid">
                  <section className="panel form-panel">
                    <PanelTitle
                      title="Configure experiment"
                      sub="BASELINE STRATEGIES · V1.0.0"
                    />
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run();
                      }}
                    >
                      <label>
                        Experiment name
                        <input
                          maxLength={80}
                          required
                          value={config.name}
                          onChange={(e) => change("name", e.target.value)}
                        />
                      </label>
                      <div className="field-grid">
                        <label>
                          Strategy
                          <select
                            value={config.strategy}
                            onChange={(e) => change("strategy", e.target.value)}
                          >
                            {Object.entries(names).map(([id, name]) => (
                              <option key={id} value={id}>
                                {name}
                              </option>
                            ))}
                          </select>
                        </label>
                        <label>
                          Instrument
                          <select
                            value={config.symbol}
                            onChange={(e) => {
                              const btc = e.target.value === "BTC/USD";
                              setConfig((c) => ({
                                ...c,
                                symbol: e.target.value,
                                quantity: btc ? 1 : 10,
                                max_order_cents: btc ? 8000000 : 250000,
                                max_exposure_cents: btc ? 9000000 : 1000000,
                              }));
                            }}
                          >
                            <option>AAPL</option>
                            <option>BTC/USD</option>
                          </select>
                        </label>
                      </div>
                      <div className="field-grid">
                        {(
                          [
                            [
                              "initial_cash_cents",
                              "Starting cash (cents)",
                              10000,
                              1000000000000,
                            ],
                            [
                              "quantity",
                              "Order quantity (whole lots)",
                              1,
                              1000,
                            ],
                            ["window", "Lookback events", 2, 100],
                            [
                              "threshold_bps",
                              "Signal threshold (bps)",
                              1,
                              2000,
                            ],
                            ["fee_bps", "Fee per fill (bps)", 0, 100],
                            [
                              "slippage_bps",
                              "Slippage per fill (bps)",
                              0,
                              1000,
                            ],
                            [
                              "max_order_cents",
                              "Max order (cents)",
                              1,
                              config.initial_cash_cents,
                            ],
                            [
                              "max_exposure_cents",
                              "Max exposure (cents)",
                              1,
                              config.initial_cash_cents,
                            ],
                            [
                              "max_loss_cents",
                              "Replay loss limit (cents)",
                              1,
                              config.initial_cash_cents,
                            ],
                          ] as const
                        ).map(([key, label, min, max]) => (
                          <label key={key}>
                            {label}
                            <input
                              type="number"
                              required
                              step="1"
                              min={min}
                              max={max}
                              value={config[key]}
                              onChange={(e) =>
                                change(key, Number(e.target.value))
                              }
                            />
                          </label>
                        ))}
                      </div>
                      <div className="form-actions">
                        <span>
                          {status?.stopped
                            ? "Resume simulation before running."
                            : "Local replay only · 240 events"}
                        </span>
                        <button
                          className="button primary"
                          type="submit"
                          disabled={busy || status?.stopped}
                        >
                          {busy ? "Running…" : "▶ Run experiment"}
                        </button>
                      </div>
                    </form>
                  </section>
                  <aside className="panel methodology">
                    <Tag tone="blue">REPLAY MANIFEST</Tag>
                    <h2>Know what you’re testing.</h2>
                    <p>
                      All three baseline strategies consume the same event
                      stream. An order generated at one event fills at the next.
                    </p>
                    <dl>
                      <dt>Dataset</dt>
                      <dd>synthetic-v1 / 240 events</dd>
                      <dt>Window</dt>
                      <dd>Jan 05, 2026 · 14:30–18:29 UTC</dd>
                      <dt>Execution model</dt>
                      <dd>Next-event price + explicit slippage</dd>
                      <dt>Accounting</dt>
                      <dd>USD cents · long-only · whole lots</dd>
                      <dt>End of replay</dt>
                      <dd>Open positions marked to final price</dd>
                      <dt>Reproducibility</dt>
                      <dd>Dataset, config, and result SHA-256</dd>
                    </dl>
                    <p className="method-note">
                      Synthetic data is a deterministic test fixture. It
                      provides no evidence of strategy profitability. Fractional
                      crypto, leverage, futures and market sessions are not
                      modeled.
                    </p>
                  </aside>
                </div>
              )}
              {page === "Simulation Center" && (
                <>
                  <section className="panel compare-panel">
                    <PanelTitle
                      title="Strategy comparison"
                      sub="LOCAL REPLAY · STARTING EQUITY INDEXED TO 100"
                    />
                    <div className="compare-picker">
                      {runs.map((r) => (
                        <label key={r.id}>
                          <input
                            type="checkbox"
                            checked={compare.includes(r.id)}
                            onChange={(e) =>
                              setCompare((c) =>
                                e.target.checked
                                  ? [...c.slice(-2), r.id]
                                  : c.filter((id) => id !== r.id),
                              )
                            }
                          />
                          {r.result.config.name}
                          <small>{r.result.config.symbol}</small>
                        </label>
                      ))}
                      {!runs.length && (
                        <p>
                          Run two strategy configurations in Strategy Lab to
                          compare their results.
                        </p>
                      )}
                    </div>
                    {!compatibility(chosen) ? (
                      <div className="alert error">
                        Select the same instrument and dataset for a controlled
                        comparison.
                      </div>
                    ) : (
                      <Chart runs={chosen} />
                    )}
                    {chosen.length > 0 && (
                      <div className="comparison-legend">
                        {chosen.map((r, i) => (
                          <span key={r.id}>
                            <i
                              style={{
                                background: ["#58d9b4", "#9d94ff", "#e9b974"][
                                  i
                                ],
                              }}
                            />
                            {r.result.config.name} ·{" "}
                            {money(r.result.metrics.net_pnl_cents)}
                          </span>
                        ))}
                      </div>
                    )}
                    <div className="method-note">
                      Only instrument and dataset equality are enforced here.
                      Review all parameters, capital, fees, limits, and fill
                      assumptions in exported manifests. Alpaca and Nautilus
                      comparisons are pending M3.
                    </div>
                  </section>
                  <ExperimentTable
                    runs={runs}
                    select={(id) => {
                      setSelected(id);
                      setPage("Overview");
                    }}
                    download={download}
                  />
                </>
              )}
              {page === "Execution" && (
                <>
                  {summary}
                  <section className="panel">
                    <PanelTitle
                      title="Order lifecycle"
                      sub="SIMULATED · PENDING → FILLED / REJECTED / EXPIRED"
                      right={
                        <select
                          aria-label="Execution experiment"
                          value={active?.id || ""}
                          onChange={(e) => setSelected(e.target.value)}
                        >
                          {runs.map((r) => (
                            <option key={r.id} value={r.id}>
                              {r.result.config.name}
                            </option>
                          ))}
                        </select>
                      }
                    />
                    {orders(true)}
                  </section>
                  <div className="info-note">
                    Positions are virtual. Accepted orders may finish after
                    stop; cancellation and liquidation are separate future
                    workflows. No broker order submission is implemented.
                  </div>
                </>
              )}
              {page === "Market Explorer" && (
                <>
                  <div className="market-tabs">
                    {["all", "US equities", "Cryptocurrency", "Futures"].map(
                      (f) => (
                        <button
                          key={f}
                          className={filter === f ? "selected" : ""}
                          onClick={() => setFilter(f)}
                        >
                          {f === "all" ? "All markets" : f}
                        </button>
                      ),
                    )}
                  </div>
                  <div className="market-grid">
                    {[
                      {
                        symbol: "AAPL",
                        name: "Apple Inc.",
                        market: "US equities",
                        supported: true,
                      },
                      {
                        symbol: "BTC/USD",
                        name: "Bitcoin / US Dollar",
                        market: "Cryptocurrency",
                        supported: true,
                      },
                      {
                        symbol: "ES",
                        name: "E-mini S&P 500",
                        market: "Futures",
                        supported: false,
                      },
                    ]
                      .filter((m) => filter === "all" || m.market === filter)
                      .map((m) => (
                        <section className="panel market-card" key={m.symbol}>
                          <div className="market-top">
                            <span className="asset-icon">
                              {m.symbol === "AAPL"
                                ? "A"
                                : m.symbol === "ES"
                                  ? "F"
                                  : "₿"}
                            </span>
                            <Tag tone={m.supported ? "blue" : "amber"}>
                              {m.supported ? "SYNTHETIC" : "UNAVAILABLE"}
                            </Tag>
                          </div>
                          <h2>{m.symbol}</h2>
                          <p>{m.name}</p>
                          <dl>
                            <dt>Coverage</dt>
                            <dd>
                              {m.supported
                                ? "240 replay events"
                                : "Adapter not validated"}
                            </dd>
                            <dt>Feed</dt>
                            <dd>
                              {m.supported ? "synthetic-v1" : "Not connected"}
                            </dd>
                            <dt>Order-book depth</dt>
                            <dd>Not available</dd>
                          </dl>
                          <button
                            className="button secondary"
                            disabled={!m.supported}
                            onClick={() => {
                              const btc = m.symbol === "BTC/USD";
                              setConfig((c) => ({
                                ...c,
                                symbol: m.symbol,
                                quantity: btc ? 1 : 10,
                                max_order_cents: btc ? 8000000 : 250000,
                                max_exposure_cents: btc ? 9000000 : 1000000,
                              }));
                              setPage("Strategy Lab");
                            }}
                          >
                            {m.supported
                              ? "Configure replay →"
                              : "Integration pending"}
                          </button>
                        </section>
                      ))}
                  </div>
                  {active && (
                    <section className="panel market-chart">
                      <PanelTitle
                        title={
                          active.result.config.symbol + " · fixture prices"
                        }
                        sub="SYNTHETIC DATA · USD"
                      />
                      <Chart runs={[active]} price />
                    </section>
                  )}
                </>
              )}
              {page === "Risk Center" && (
                <>
                  {summary}
                  <div className="risk-grid">
                    <section className="panel">
                      <PanelTitle
                        title="Experiment risk policy"
                        sub={
                          active?.result.config.name || "NO EXPERIMENT SELECTED"
                        }
                      />
                      {active ? (
                        <>
                          <Health
                            name="Maximum order"
                            value={money(active.result.config.max_order_cents)}
                            good
                          />
                          <Health
                            name="Maximum exposure"
                            value={money(
                              active.result.config.max_exposure_cents,
                            )}
                            good
                          />
                          <Health
                            name="Replay loss limit"
                            value={money(active.result.config.max_loss_cents)}
                            good
                          />
                          <Health
                            name="Final position"
                            value={metrics?.position_quantity + " whole lots"}
                          />
                          <Health
                            name="Final exposure"
                            value={money(metrics?.exposure_cents || 0)}
                          />
                          <div className="method-note">
                            Limits gate new exposure and are rechecked at fill.
                            A price move can exceed a limit on an already held
                            position. Automated liquidation is not implemented.
                          </div>
                        </>
                      ) : (
                        <div className="empty-row">
                          Run an experiment to inspect its risk policy.
                        </div>
                      )}
                    </section>
                    <section className="panel stop-panel">
                      <span className="risk-symbol">◇</span>
                      <h2>
                        {status?.stopped
                          ? "Emergency stop engaged"
                          : "Simulation is enabled"}
                      </h2>
                      <p>
                        The independent stop gate blocks new simulated order
                        acceptance. Restarting the Go service always engages the
                        stop.
                      </p>
                      <button
                        className={
                          "button " + (status?.stopped ? "primary" : "danger")
                        }
                        onClick={() =>
                          setModal(status?.stopped ? "resume" : "stop")
                        }
                      >
                        {status?.stopped
                          ? "Resume simulation"
                          : "Engage emergency stop"}
                      </button>
                      <small>
                        Stop does not cancel accepted orders or liquidate
                        positions.
                      </small>
                    </section>
                  </div>
                </>
              )}
              {page === "Operations" && (
                <>
                  <div className="stats three">
                    <Metric
                      label="API REQUESTS"
                      value={String(status?.requests || 0)}
                      detail="Since process startup"
                      icon="⇄"
                    />
                    <Metric
                      label="AUTH DENIALS"
                      value={String(status?.denied || 0)}
                      detail="Since process startup"
                      icon="◇"
                    />
                    <Metric
                      label="EXECUTION ENVIRONMENT"
                      value="Local"
                      detail={engineLabel || ""}
                      icon="▤"
                    />
                  </div>
                  <section className="panel">
                    <PanelTitle
                      title="Integration readiness"
                      sub="ACTUAL CONNECTION STATE"
                    />
                    {Object.entries(status?.integrations || {}).map(
                      ([key, value]) => (
                        <Health
                          key={key}
                          name={key.toUpperCase()}
                          value={value.replaceAll("_", " ")}
                        />
                      ),
                    )}
                    <div className="method-note">
                      No EKS, Lambda, queue, DLQ, Argo CD or database health is
                      inferred. Cloud telemetry appears only after those
                      services are deployed and verified.
                    </div>
                  </section>
                  <section className="panel audit-panel">
                    <PanelTitle
                      title="Operator audit trail"
                      sub="DURABLE LOCAL CONTROL EVENTS"
                    />
                    <div className="table-scroll">
                      <table>
                        <thead>
                          <tr>
                            <th>Time</th>
                            <th>Action</th>
                            <th>Reason / experiment</th>
                            <th>Actor</th>
                          </tr>
                        </thead>
                        <tbody>
                          {audit.map((a) => (
                            <tr key={a.sequence}>
                              <td>{date(a.timestamp)}</td>
                              <td className="mono">{a.action}</td>
                              <td>{a.reason}</td>
                              <td>{a.actor}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </section>
                </>
              )}
              {page === "Research" && (
                <>
                  <section className="panel research-intro">
                    <Tag tone="blue">REPLAY EVIDENCE</Tag>
                    <h2>Research you can reproduce.</h2>
                    <p>
                      Inspect immutable experiment manifests, compare parameter
                      choices, and export complete order and equity records.
                      Research annotations and DocumentDB integration are
                      scheduled for M6.
                    </p>
                  </section>
                  <ExperimentTable
                    runs={runs}
                    select={(id) => {
                      setSelected(id);
                      setPage("Overview");
                    }}
                    download={download}
                  />
                  {active && (
                    <section className="panel provenance">
                      <PanelTitle
                        title="Selected experiment provenance"
                        sub={active.id}
                      />
                      <dl>
                        {Object.entries({
                          "Dataset SHA-256": active.result.dataset_sha256,
                          "Configuration SHA-256": active.result.config_sha256,
                          "Result SHA-256": active.result.result_sha256,
                          "Strategy version": active.result.strategy_version,
                          "Fill model": active.result.fill_model,
                          Runtime:
                            active.runtime.go + " / " + active.runtime.platform,
                          "Binary SHA-256": active.runtime.binary_sha256,
                          "Image digest": active.runtime.image_digest,
                        }).map(([k, v]) => (
                          <React.Fragment key={k}>
                            <dt>{k}</dt>
                            <dd className="mono">{v}</dd>
                          </React.Fragment>
                        ))}
                      </dl>
                    </section>
                  )}
                </>
              )}
              {page === "Deployment" && (
                <section className="panel deployment-panel">
                  <Tag tone="amber">LOCAL DEVELOPMENT</Tag>
                  <h2>A deliberate path to production.</h2>
                  <p>
                    This console is served by a local Go process. AWS resources,
                    broker connectivity, and GitOps deployment are not active.
                  </p>
                  <div className="pipeline">
                    {[
                      "Go + React source",
                      "Local validation",
                      "GitHub Actions CI",
                      "ECR artifact",
                      "Reviewed GitOps",
                      "Argo CD / EKS",
                    ].map((p, i) => (
                      <div key={p} className={i === 0 ? "current" : ""}>
                        <span>{String(i + 1).padStart(2, "0")}</span>
                        <b>{p}</b>
                        <small>
                          {i === 0
                            ? "This checkout"
                            : i === 1
                              ? "See docs/PROGRESS.md"
                              : "Not deployed"}
                        </small>
                      </div>
                    ))}
                  </div>
                  <div className="method-note">
                    The repository includes a CI workflow. OIDC, infrastructure,
                    image promotion, and protected GitOps will be implemented
                    and tested in M5. Deployment cannot authorize live trading.
                  </div>
                </section>
              )}
              {page === "Trading Mode" && (
                <section className="panel modes-panel">
                  <PanelTitle
                    title="Execution modes"
                    sub="SERVER-ENFORCED CAPABILITIES"
                  />
                  {[
                    {
                      name: "Historical Replay",
                      detail:
                        "Archived synthetic events, virtual clock, local simulated fills.",
                      state: "Available",
                      enabled: true,
                    },
                    {
                      name: "Live Shadow",
                      detail:
                        "Authorized real-time feed with local fills. Connector pending M1.",
                      state: "Not implemented",
                      enabled: false,
                    },
                    {
                      name: "Paper Trading",
                      detail:
                        "Validated sandbox broker execution. Adapter pending M3.",
                      state: "Not implemented",
                      enabled: false,
                    },
                    {
                      name: "Live Trading",
                      detail:
                        "Separate environment, MFA, independent review and scoped authorization.",
                      state: "Locked · M10",
                      enabled: false,
                    },
                  ].map((m) => (
                    <div
                      className={
                        "mode-card " + (m.enabled ? "mode-active" : "")
                      }
                      key={m.name}
                    >
                      <span className="mode-radio">
                        {m.enabled ? "●" : "○"}
                      </span>
                      <div>
                        <h3>{m.name}</h3>
                        <p>{m.detail}</p>
                      </div>
                      <Tag tone={m.enabled ? "green" : "amber"}>{m.state}</Tag>
                    </div>
                  ))}
                  <div className="method-note">
                    LIVE_TRADING requests are always rejected by the API. This
                    UI has no go-live control because live authorization is not
                    implemented.
                  </div>
                </section>
              )}
            </>
          )}
          <footer>
            <span>
              LEVIATHAN <b>v0.1</b>
              <i />
              Deterministic by design.
            </span>
            <span>
              Local research <b>·</b> All values simulated <b>·</b> USD
            </span>
          </footer>
        </main>
      </div>
      {modal && (
        <div className="modal-backdrop">
          <section
            className="modal panel"
            role="dialog"
            aria-modal="true"
            aria-labelledby="control-title"
          >
            <button
              className="modal-close icon-button"
              aria-label="Close dialog"
              onClick={() => setModal(null)}
            >
              ×
            </button>
            <Tag tone={modal === "stop" ? "red" : "blue"}>OPERATOR CONTROL</Tag>
            <h2 id="control-title">
              {modal === "stop"
                ? "Engage emergency stop"
                : "Resume local simulation"}
            </h2>
            <p>
              {modal === "stop"
                ? "Block new simulated orders. Existing accepted orders may fill. No cancellation or liquidation occurs."
                : "Enable new synthetic replay experiments. Broker and real-money execution remain disabled."}
            </p>
            <label>
              Audit reason
              <input
                autoFocus
                minLength={5}
                maxLength={240}
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                placeholder="Why are you changing this control?"
              />
            </label>
            {modal === "resume" && (
              <label>
                Type RESUME SIMULATION
                <input
                  value={confirmation}
                  onChange={(e) => setConfirmation(e.target.value)}
                  placeholder="RESUME SIMULATION"
                />
              </label>
            )}
            <div className="modal-actions">
              <button
                className="button secondary"
                onClick={() => setModal(null)}
              >
                Cancel
              </button>
              <button
                className={
                  "button " + (modal === "stop" ? "danger" : "primary")
                }
                disabled={
                  busy ||
                  reason.trim().length < 5 ||
                  (modal === "resume" && confirmation !== "RESUME SIMULATION")
                }
                onClick={control}
              >
                {busy
                  ? "Saving audit…"
                  : modal === "stop"
                    ? "Engage stop"
                    : "Resume simulation"}
              </button>
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
function Metric({
  label,
  value,
  detail,
  icon,
  positive = false,
}: {
  label: string;
  value: string;
  detail: string;
  icon: string;
  positive?: boolean;
}) {
  return (
    <section className="metric">
      <div className="metric-label">
        {label}
        <span>{icon}</span>
      </div>
      <div className={"metric-value " + (positive ? "mint" : "")}>{value}</div>
      <small>{detail}</small>
    </section>
  );
}
function PanelTitle({
  title,
  sub,
  right,
}: {
  title: string;
  sub: string;
  right?: React.ReactNode;
}) {
  return (
    <div className="panel-title">
      <div>
        <h2>{title}</h2>
        <small>{sub}</small>
      </div>
      {right}
    </div>
  );
}
function Health({
  name,
  value,
  good = false,
}: {
  name: string;
  value: string;
  good?: boolean;
}) {
  return (
    <div className="health-row">
      <span>
        <i className={"dot " + (good ? "green" : "amber")} />
        {name}
      </span>
      <small className={good ? "mint" : ""}>{value}</small>
    </div>
  );
}
function ExperimentTable({
  runs,
  select,
  download,
}: {
  runs: Experiment[];
  select: (id: string) => void;
  download: (r: Experiment) => void;
}) {
  return (
    <section className="panel experiments-panel">
      <PanelTitle
        title="Experiment library"
        sub={`${runs.length} PERSISTED RECORDS · MAX 100 IN LOCAL PROFILE`}
      />
      <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th>Experiment</th>
              <th>Instrument</th>
              <th>Net P&L</th>
              <th>Costs</th>
              <th>Replay time</th>
              <th>Record</th>
            </tr>
          </thead>
          <tbody>
            {runs.map((r) => (
              <tr key={r.id}>
                <td>
                  <button className="text-button" onClick={() => select(r.id)}>
                    {r.result.config.name}
                  </button>
                  <small>
                    {names[r.result.config.strategy]} · {date(r.created_at)}
                  </small>
                </td>
                <td>{r.result.config.symbol}</td>
                <td
                  className={
                    r.result.metrics.net_pnl_cents >= 0 ? "mint" : "red-text"
                  }
                >
                  {money(r.result.metrics.net_pnl_cents)}
                </td>
                <td>
                  {money(
                    r.result.metrics.fees_cents +
                      r.result.metrics.slippage_cents,
                  )}
                </td>
                <td>{(r.duration_us / 1000).toFixed(2)} ms</td>
                <td>
                  <button
                    className="button small secondary"
                    onClick={() => download(r)}
                  >
                    Export JSON ↓
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {!runs.length && (
          <div className="empty-row">
            No stored experiments. Create a replay in Strategy Lab.
          </div>
        )}
      </div>
    </section>
  );
}
createRoot(document.getElementById("root")!).render(<App />);

"""Read the local Go lesson's JSON lines. No network, trading or float arithmetic."""

import json
import sys


def cents(value):
    if type(value) is not int:
        raise ValueError("expected integer cents")
    dollars, remainder = divmod(abs(value), 100)
    return f"{'-' if value < 0 else ''}${dollars:,}.{remainder:02d}"


def check(result):
    config, m = result["config"], result["metrics"]
    if config["mode"] != "HISTORICAL_REPLAY" or result["dataset"] != "synthetic-v1":
        raise ValueError("expected synthetic historical replay")
    for point in result["curve"]:
        if point["equity_cents"] != point["cash_cents"] + point["quantity"] * point["price_cents"]:
            raise ValueError("cash plus marked position must equal equity")
    if (m["gross_pnl_cents"] - m["fees_cents"] - m["slippage_cents"] != m["net_pnl_cents"]
            or m["net_pnl_cents"] != result["curve"][-1]["equity_cents"] - config["initial_cash_cents"]):
        raise ValueError("profit and loss do not reconcile")


def report(stream):
    print("LEVIATHAN  /  Synthetic AAPL · simulated USD · offline replay")
    results = {}
    ids = {}
    count = None
    for line in stream:
        event = json.loads(line)
        kind, key = event["event"], event.get("key", "")
        if count is not None:
            raise ValueError("unexpected event after completion")
        if kind == "finished":
            count = event["count"]
            continue
        if kind == "committed":
            record = event["record"]
            if key in ids or record["id"] != event["id"] or record["idempotency_key"] != key:
                raise ValueError("duplicate or inconsistent commit")
            check(record["result"])
            results[key] = record["result"]
            ids[key] = record["id"]
        if kind in ("ack", "ack_lost", "reused") and ids.get(key) != event["id"]:
            raise ValueError("delivery references a different record")
        detail = event.get("reason", event.get("id", "")[:10])
        attempt = f'#{event["attempt"]}' if "attempt" in event else ""
        print(f"{kind:17} {key:19} {attempt:2}  {detail}".rstrip())

    if count != len(results) or count != 3:
        raise ValueError("missing or incomplete lab trace")
    print("\nStrategy          Fills  Rejects  Open       Fees   Slippage        Net   Max drawdown")
    for result in results.values():
        m = result["metrics"]
        print(f'{result["config"]["strategy"]:17} {m["filled_orders"]:5} {m["rejected_orders"]:8}'
              f' {m["position_quantity"]:5} {cents(m["fees_cents"]):>10} {cents(m["slippage_cents"]):>10}'
              f' {cents(m["net_pnl_cents"]):>10} {cents(m["max_drawdown_cents"]):>14}')
    r = results["lab-momentum"]
    first = r["orders"][0]
    print(f'\nMomentum · buy limit {cents(r["config"]["max_order_cents"])} · '
          f'slippage {r["config"]["slippage_bps"]} bps')
    why = first.get("reason") or f'filled at event {first["fill_sequence"]} for {cents(first["price_cents"])} per lot'
    print(f'First signal at event {first["signal_sequence"]} → {why}')
    print(f'Result SHA-256  {r["result_sha256"]}')
    print(f'{count} stored experiments · temporary lab only · no broker orders')


if __name__ == "__main__":
    try:
        report(sys.stdin)
    except (ValueError, KeyError, TypeError, IndexError) as error:
        sys.exit(f"Cannot verify lab output — {error}")

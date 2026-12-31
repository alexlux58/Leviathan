export type Config = {
  name: string;
  strategy: string;
  symbol: string;
  mode: string;
  initial_cash_cents: number;
  quantity: number;
  window: number;
  threshold_bps: number;
  fee_bps: number;
  slippage_bps: number;
  max_order_cents: number;
  max_exposure_cents: number;
  max_loss_cents: number;
};
export type Point = {
  timestamp: string;
  sequence: number;
  price_cents: number;
  equity_cents: number;
  cash_cents: number;
  quantity: number;
};
export type Order = {
  id: string;
  side: string;
  quantity: number;
  signal_sequence: number;
  fill_sequence?: number;
  price_cents?: number;
  fee_cents: number;
  status: string;
  reason?: string;
};
export type Metrics = {
  initial_cash_cents: number;
  equity_cents: number;
  net_pnl_cents: number;
  gross_pnl_cents: number;
  fees_cents: number;
  slippage_cents: number;
  max_drawdown_cents: number;
  filled_orders: number;
  rejected_orders: number;
  expired_orders: number;
  position_quantity: number;
  exposure_cents: number;
};
export type Experiment = {
  id: string;
  created_at: string;
  duration_us: number;
  status: string;
  runtime: {
    go: string;
    platform: string;
    binary_sha256: string;
    image_digest: string;
  };
  result: {
    config: Config;
    config_sha256: string;
    result_sha256: string;
    dataset_sha256: string;
    strategy_version: string;
    fill_model: string;
    metrics: Metrics;
    curve: Point[];
    orders: Order[];
  };
};
export type Status = {
  mode: string;
  source: string;
  balance_type: string;
  account: string;
  stopped: boolean;
  storage_healthy: boolean;
  engine: string;
  requests: number;
  denied: number;
  integrations: Record<string, string>;
};
export type Audit = {
  sequence: number;
  timestamp: string;
  action: string;
  reason: string;
  actor: string;
};

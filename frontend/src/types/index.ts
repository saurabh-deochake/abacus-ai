export interface SpendEvent {
  id: string;
  provider: 'aws' | 'gcp' | 'datacenter';
  service: string;
  team_id: string;
  model?: string;
  tokens: number;
  compute_time: number;
  cost_usd: number;
  region: string;
  occurred_at: string;
  created_at: string;
  updated_at: string;
}

export interface SpendSummary {
  total_spend: number;
  period: string;
  by_provider: Record<string, number>;
  by_team: Record<string, number>;
  trend: 'up' | 'down' | 'stable';
}

export interface TeamSpend {
  team_id: string;
  team_name: string;
  total_spend: number;
  budget_used: number;
  budget_total: number;
  events: SpendEvent[];
}

export interface Budget {
  id: string;
  name: string;
  team_id: string;
  amount_usd: number;
  period: 'monthly' | 'quarterly' | 'yearly';
  start_date: string;
  end_date: string;
  growth_factor: number;
  cost_control_factor: number;
  variability_factor: number;
  historical_spend: number[];
  created_at: string;
  updated_at: string;
}

export interface CRBResult {
  recommended_spend_limit: number;
  available_budget: number;
  formula: string;
  factors: {
    growth: number;
    cost_control: number;
    variability: number;
  };
}

export interface BudgetEnforcementResult {
  action: 'allow' | 'warn' | 'block';
  current_spend: number;
  budget_limit: number;
  threshold: number;
  message: string;
}

export interface RoutingConfig {
  id: string;
  team_id: string;
  model_name: string;
  allocation_pct: number;
  max_cost_per_request: number;
  max_latency_ms: number;
  enabled: boolean;
  epsilon: number;
  created_at: string;
  updated_at: string;
}

export interface RoutingDecision {
  request_id: string;
  team_id: string;
  prompt_complexity: 'simple' | 'moderate' | 'complex';
  selected_model: string;
  cost_estimate: number;
  latency_estimate_ms: number;
  reason: string;
  bandit_reward: number;
  occurred_at: string;
}

export interface RoutingRequest {
  team_id: string;
  request_id: string;
  prompt_complexity: 'simple' | 'moderate' | 'complex';
}

export interface BanditStats {
  model: string;
  total_rewards: number;
  num_selections: number;
  average_reward: number;
  epsilon: number;
}

export interface Anomaly {
  id: string;
  team_id: string;
  model?: string;
  event_type: string;
  score: number;
  description: string;
  dismissed: boolean;
  dismissed_at?: string;
  dismissed_by?: string;
  created_at: string;
  updated_at: string;
}

export interface AnomalyDetectionRequest {
  team_id: string;
  lookback_days: number;
}

export interface AnomalyDetectionResponse {
  anomalies: Anomaly[];
  total_anomalies: number;
  detection_params: {
    contamination: number;
    threshold: number;
  };
}

export interface ForecastPoint {
  id: string;
  team_id: string;
  date: string;
  predicted: number;
  upper_bound: number;
  lower_bound: number;
  created_at: string;
}

export interface ForecastRequest {
  team_id: string;
  horizon_days: number;
}

export interface CacheStoreRequest {
  key: string;
  prompt: string;
  response: string;
  model: string;
  cost_usd: number;
  ttl_seconds?: number;
}

export interface CacheRetrieveRequest {
  prompt: string;
}

export interface CacheEntry {
  id: string;
  key: string;
  prompt_hash: string;
  embedding_hash: string;
  response: string;
  model: string;
  cost_usd: number;
  created_at: string;
  ttl_seconds: number;
  hit_count: number;
  expired_at: string;
}

export interface CacheStats {
  total_entries: number;
  active_entries: number;
  expired_entries: number;
  total_hits: number;
  hit_rate: number;
  total_cost_saved: number;
}

export interface ApiResponse<T> {
  data?: T;
  error?: string;
  code?: number;
}

import {
  ApiResponse,
  SpendEvent,
  SpendSummary,
  TeamSpend,
  Budget,
  RoutingConfig,
  RoutingDecision,
  RoutingRequest,
  BanditStats,
  Anomaly,
  AnomalyDetectionRequest,
  AnomalyDetectionResponse,
  ForecastPoint,
  ForecastRequest,
  CacheStoreRequest,
  CacheRetrieveRequest,
  CacheEntry,
  CacheStats,
  CRBResult,
  BudgetEnforcementResult,
} from '../types';

const API_BASE = process.env.REACT_APP_API_URL || 'http://localhost:8080';

async function fetch<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${endpoint}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: response.statusText }));
    throw new Error(error.error || response.statusText);
  }

  return response.json();
}

export const api = {
  spend: {
    list: (params?: { page?: number; page_size?: number; team_id?: string }) =>
      fetch<SpendEvent[]>('/api/v1/spend', {
        method: 'GET',
        headers: { 'Content-Type': 'application/json' },
      }),
    summary: (params?: { period?: string; team_id?: string }) =>
      fetch<SpendSummary>('/api/v1/spend/summary'),
    byTeam: (teamId: string) => fetch<TeamSpend>(`/api/v1/spend/team/${teamId}`),
  },
  budgets: {
    list: () => fetch<Budget[]>('/api/v1/budgets'),
    create: (budget: Omit<Budget, 'id' | 'created_at' | 'updated_at'>) =>
      fetch<Budget>('/api/v1/budgets', { method: 'POST', body: JSON.stringify(budget) }),
    update: (id: string, budget: Partial<Budget>) =>
      fetch<Budget>(`/api/v1/budgets/${id}`, { method: 'PUT', body: JSON.stringify(budget) }),
    delete: (id: string) => fetch<void>(`/api/v1/budgets/${id}`, { method: 'DELETE' }),
    calculateCRB: (id: string) =>
      fetch<CRBResult>(`/api/v1/budgets/${id}/calculate`, { method: 'POST' }),
    checkEnforcement: (id: string, currentSpend: number) =>
      fetch<BudgetEnforcementResult>(`/api/v1/budgets/${id}/check-enforcement`, {
        method: 'POST',
        body: JSON.stringify({ current_spend: currentSpend }),
      }),
  },
  routing: {
    getConfig: () => fetch<RoutingConfig[]>('/api/v1/routing/config'),
    updateConfig: (config: RoutingConfig) =>
      fetch<RoutingConfig>('/api/v1/routing/config', { method: 'PUT', body: JSON.stringify(config) }),
    decide: (request: RoutingRequest) =>
      fetch<RoutingDecision>('/api/v1/routing/decide', {
        method: 'POST',
        body: JSON.stringify(request),
      }),
    banditStats: () => fetch<BanditStats[]>('/api/v1/routing/bandit/stats'),
  },
  anomalies: {
    list: (params?: { team_id?: string; dismissed?: boolean }) =>
      fetch<Anomaly[]>('/api/v1/anomalies'),
    dismiss: (id: string) =>
      fetch<void>('/api/v1/anomalies/dismiss', { method: 'POST', body: JSON.stringify({ id }) }),
    runDetection: (request: AnomalyDetectionRequest) =>
      fetch<AnomalyDetectionResponse>('/api/v1/anomalies/run-detection', {
        method: 'POST',
        body: JSON.stringify(request),
      }),
  },
  forecast: {
    predict: (request: ForecastRequest) =>
      fetch<ForecastPoint[]>('/api/v1/forecast/predict', {
        method: 'POST',
        body: JSON.stringify(request),
      }),
    getById: (id: string) => fetch<ForecastPoint[]>(`/api/v1/forecast/${id}`),
  },
  cache: {
    store: (request: CacheStoreRequest) =>
      fetch<CacheEntry>('/api/v1/cache/store', {
        method: 'POST',
        body: JSON.stringify(request),
      }),
    retrieve: (request: CacheRetrieveRequest) =>
      fetch<CacheEntry | null>('/api/v1/cache/retrieve', {
        method: 'POST',
        body: JSON.stringify(request),
      }),
    stats: () => fetch<CacheStats>('/api/v1/cache/stats'),
  },
};

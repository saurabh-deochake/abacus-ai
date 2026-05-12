import { ApiResponse, SpendEvent, SpendSummary, TeamSpend, Budget, RoutingConfig, Anomaly, ForecastPoint } from '../types';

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
    list: () => fetch<SpendEvent[]>('/api/v1/spend'),
    summary: () => fetch<SpendSummary>('/api/v1/spend/summary'),
    byTeam: (teamId: string) => fetch<TeamSpend>(`/api/v1/spend/team/${teamId}`),
  },
  budgets: {
    list: () => fetch<Budget[]>('/api/v1/budgets'),
    create: (budget: Omit<Budget, 'id' | 'created_at' | 'updated_at'>) =>
      fetch<Budget>('/api/v1/budgets', { method: 'POST', body: JSON.stringify(budget) }),
    update: (id: string, budget: Partial<Budget>) =>
      fetch<Budget>(`/api/v1/budgets/${id}`, { method: 'PUT', body: JSON.stringify(budget) }),
    delete: (id: string) => fetch<void>(`/api/v1/budgets/${id}`, { method: 'DELETE' }),
  },
  routing: {
    getConfig: () => fetch<RoutingConfig[]>('/api/v1/routing/config'),
    updateConfig: (config: RoutingConfig) =>
      fetch<RoutingConfig>('/api/v1/routing/config', { method: 'PUT', body: JSON.stringify(config) }),
  },
  anomalies: {
    list: () => fetch<Anomaly[]>('/api/v1/anomalies'),
    dismiss: (id: string) =>
      fetch<void>('/api/v1/anomalies/dismiss', { method: 'POST', body: JSON.stringify({ id }) }),
  },
  forecast: {
    predict: (teamId: string, horizonDays: number) =>
      fetch<ForecastPoint[]>('/api/v1/forecast/predict', {
        method: 'POST',
        body: JSON.stringify({ team_id: teamId, horizon_days: horizonDays }),
      }),
  },
};

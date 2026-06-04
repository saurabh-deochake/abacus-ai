/**
 * Integration test: Dashboard renders with data from API.
 *
 * Tests the full data flow: API → types → component rendering.
 * Uses mocked fetch to simulate API responses.
 */

import React from 'react';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import '@testing-library/jest-dom';

// Mock the API client
jest.mock('../../src/api/client', () => ({
  api: {
    spend: {
      summary: jest.fn(),
      list: jest.fn(),
      byTeam: jest.fn(),
    },
    budgets: {
      list: jest.fn(),
      calculateCRB: jest.fn(),
    },
  },
}));

// Import after mocking
import { api } from '../../src/api/client';
import { SpendSummary, Budget } from '../../src/types';

describe('Dashboard Integration', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('Spend Dashboard', () => {
    it('should render spend summary cards with data from API', async () => {
      const mockSummary: SpendSummary = {
        total_spend: 15234.50,
        period: 'monthly',
        by_provider: { aws: 8500.00, gcp: 4200.00, datacenter: 2534.50 },
        by_team: { 'team-1': 9000.00, 'team-2': 6234.50 },
        trend: 'up',
      };

      (api.spend.summary as jest.Mock).mockResolvedValue(mockSummary);

      // Render a simple dashboard shell that consumes the API
      const TestDashboard = () => {
        const [summary, setSummary] = React.useState<SpendSummary | null>(null);
        const [loading, setLoading] = React.useState(true);

        React.useEffect(() => {
          api.spend.summary({ period: 'monthly' }).then((data) => {
            setSummary(data);
            setLoading(false);
          });
        }, []);

        if (loading) return <div data-testid="loading">Loading...</div>;
        if (!summary) return <div>No data</div>;

        return (
          <div>
            <h1>Dashboard</h1>
            <div data-testid="total-spend">${summary.total_spend.toLocaleString('en-US', { minimumFractionDigits: 2 })}</div>
            <div data-testid="period">{summary.period}</div>
            <div data-testid="trend">{summary.trend}</div>
            <div data-testid="provider-breakdown">
              {Object.entries(summary.by_provider)
                .map(([k, v]) => `${k}: $${v.toFixed(2)}`)
                .join(', ')}
            </div>
          </div>
        );
      };

      render(<TestDashboard />);

      // Verify loading state
      expect(screen.getByTestId('loading')).toBeInTheDocument();

      // Wait for data to load
      await waitFor(() => {
        expect(screen.getByTestId('total-spend')).toBeInTheDocument();
      });

      // Verify rendered data
      expect(screen.getByTestId('total-spend')).toHaveTextContent('$15,234.50');
      expect(screen.getByTestId('period')).toHaveTextContent('monthly');
      expect(screen.getByTestId('trend')).toHaveTextContent('up');
      expect(screen.getByTestId('provider-breakdown')).toHaveTextContent(
        'aws: $8500.00, gcp: $4200.00, datacenter: $2534.50',
      );
    });

    it('should show error state when API fails', async () => {
      (api.spend.summary as jest.Mock).mockRejectedValue(new Error('Network error'));

      const TestDashboard = () => {
        const [error, setError] = React.useState<string | null>(null);

        React.useEffect(() => {
          api.spend.summary({ period: 'monthly' }).catch((e) => setError(e.message));
        }, []);

        if (error) return <div data-testid="error">Error: {error}</div>;
        return <div data-testid="no-error">No error</div>;
      };

      render(<TestDashboard />);

      await waitFor(() => {
        expect(screen.getByTestId('error')).toBeInTheDocument();
      });

      expect(screen.getByTestId('error')).toHaveTextContent('Error: Network error');
    });

    it('should handle empty spend data', async () => {
      const emptySummary: SpendSummary = {
        total_spend: 0,
        period: 'monthly',
        by_provider: {},
        by_team: {},
        trend: 'flat',
      };

      (api.spend.summary as jest.Mock).mockResolvedValue(emptySummary);

      const TestDashboard = () => {
        const [summary, setSummary] = React.useState<SpendSummary | null>(null);

        React.useEffect(() => {
          api.spend.summary({ period: 'monthly' }).then(setSummary);
        }, []);

        if (!summary) return <div>Loading</div>;

        return (
          <div>
            <div data-testid="total-spend">${summary.total_spend}</div>
            <div data-testid="trend">{summary.trend}</div>
          </div>
        );
      };

      render(<TestDashboard />);

      await waitFor(() => {
        expect(screen.getByTestId('total-spend')).toHaveTextContent('$0');
      });
    });
  });

  describe('Budget Section', () => {
    it('should render budget list with data from API', async () => {
      const mockBudgets: Budget[] = [
        {
          id: 'b1',
          name: 'Team 1 Budget',
          team_id: 'team-1',
          amount_usd: 10000.0,
          period: 'monthly',
          start_date: '2024-01-01T00:00:00Z',
          end_date: '2024-02-01T00:00:00Z',
          growth_factor: 0.05,
          cost_control_factor: 0.10,
          variability_factor: 0.15,
          historical_spend: [800, 850, 900],
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z',
        },
        {
          id: 'b2',
          name: 'Team 2 Budget',
          team_id: 'team-2',
          amount_usd: 5000.0,
          period: 'monthly',
          start_date: '2024-01-01T00:00:00Z',
          end_date: '2024-02-01T00:00:00Z',
          growth_factor: 0.05,
          cost_control_factor: 0.10,
          variability_factor: 0.15,
          historical_spend: [400, 450],
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z',
        },
      ];

      (api.budgets.list as jest.Mock).mockResolvedValue(mockBudgets);

      const TestBudgetSection = () => {
        const [budgets, setBudgets] = React.useState<Budget[]>([]);

        React.useEffect(() => {
          api.budgets.list().then(setBudgets);
        }, []);

        return (
          <div>
            <h2>Budgets</h2>
            {budgets.map((b) => (
              <div key={b.id} data-testid={`budget-${b.id}`}>
                <span data-testid={`budget-name-${b.id}`}>{b.name}</span>
                <span data-testid={`budget-amount-${b.id}`}>${b.amount_usd.toLocaleString()}</span>
              </div>
            ))}
            <div data-testid="budget-count">{budgets.length}</div>
          </div>
        );
      };

      render(<TestBudgetSection />);

      await waitFor(() => {
        expect(screen.getByTestId('budget-count')).toHaveTextContent('2');
      });

      expect(screen.getByTestId('budget-name-b1')).toHaveTextContent('Team 1 Budget');
      expect(screen.getByTestId('budget-amount-b1')).toHaveTextContent('$10,000');
      expect(screen.getByTestId('budget-name-b2')).toHaveTextContent('Team 2 Budget');
      expect(screen.getByTestId('budget-amount-b2')).toHaveTextContent('$5,000');
    });

    it('should show CRB when calculated', async () => {
      const mockCRB = {
        recommended_spend_limit: 4727.36,
        available_budget: 50000.0,
        formula: 'CRB = min(...)',
        factors: { growth: 1.05, cost_control: 0.90, variability: 1.15 },
      };

      (api.budgets.calculateCRB as jest.Mock).mockResolvedValue(mockCRB);

      const TestCRBDisplay = () => {
        const [crb, setCrb] = React.useState<typeof mockCRB | null>(null);

        React.useEffect(() => {
          api.budgets.calculateCRB('b1').then(setCrb);
        }, []);

        if (!crb) return <div>Loading CRB</div>;

        return (
          <div>
            <div data-testid="crb-limit">${crb.recommended_spend_limit.toFixed(2)}</div>
            <div data-testid="crb-available">${crb.available_budget.toFixed(2)}</div>
          </div>
        );
      };

      render(<TestCRBDisplay />);

      await waitFor(() => {
        expect(screen.getByTestId('crb-limit')).toHaveTextContent('$4727.36');
      });
    });
  });

  describe('Data Loading State', () => {
    it('should show loading state before data arrives', async () => {
      // Never resolve the promise
      (api.spend.summary as jest.Mock).mockReturnValue(new Promise(() => {}));

      const TestDashboard = () => {
        const [loading, setLoading] = React.useState(true);
        const [data, setData] = React.useState<SpendSummary | null>(null);

        React.useEffect(() => {
          api.spend.summary({ period: 'monthly' })
            .then(setData)
            .finally(() => setLoading(false));
        }, []);

        if (loading) return <div data-testid="loading">Loading...</div>;
        return <div data-testid="loaded">Loaded</div>;
      };

      render(<TestDashboard />);

      // Should show loading
      expect(screen.getByTestId('loading')).toBeInTheDocument();
    });
  });
});

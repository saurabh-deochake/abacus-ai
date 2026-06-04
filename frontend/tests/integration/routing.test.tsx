/**
 * Integration test: Routing configuration update flows.
 *
 * Tests the full flow: fetch configs → update → verify → make routing decision.
 */

import React from 'react';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import '@testing-library/jest-dom';

// Mock the API client
jest.mock('../../src/api/client', () => ({
  api: {
    routing: {
      getConfig: jest.fn(),
      updateConfig: jest.fn(),
      decide: jest.fn(),
      banditStats: jest.fn(),
    },
  },
}));

import { api } from '../../src/api/client';
import { RoutingConfig, RoutingDecision } from '../../src/types';

describe('Routing Integration', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('Routing Config Management', () => {
    it('should fetch and display routing configs', async () => {
      const mockConfigs: RoutingConfig[] = [
        {
          id: 'rc-1',
          team_id: 'team-1',
          model_name: 'gpt-4',
          allocation_pct: 40,
          max_cost_per_request: 0.03,
          max_latency_ms: 3000,
          enabled: true,
          epsilon: 0.1,
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z',
        },
        {
          id: 'rc-2',
          team_id: 'team-1',
          model_name: 'gpt-3.5-turbo',
          allocation_pct: 60,
          max_cost_per_request: 0.002,
          max_latency_ms: 1000,
          enabled: true,
          epsilon: 0.05,
          created_at: '2024-01-01T00:00:00Z',
          updated_at: '2024-01-01T00:00:00Z',
        },
      ];

      (api.routing.getConfig as jest.Mock).mockResolvedValue(mockConfigs);

      const TestRoutingPanel = () => {
        const [configs, setConfigs] = React.useState<RoutingConfig[]>([]);

        React.useEffect(() => {
          api.routing.getConfig().then(setConfigs);
        }, []);

        return (
          <div>
            <h2>Routing Configs</h2>
            {configs.map((c) => (
              <div key={c.id}>
                <span data-testid={`config-model-${c.id}`}>{c.model_name}</span>
                <span data-testid={`config-allocation-${c.id}`}>{c.allocation_pct}%</span>
                <span data-testid={`config-enabled-${c.id}`}>{c.enabled ? 'enabled' : 'disabled'}</span>
              </div>
            ))}
          </div>
        );
      };

      render(<TestRoutingPanel />);

      await waitFor(() => {
        expect(screen.getByTestId('config-model-rc-1')).toBeInTheDocument();
      });

      expect(screen.getByTestId('config-model-rc-1')).toHaveTextContent('gpt-4');
      expect(screen.getByTestId('config-allocation-rc-1')).toHaveTextContent('40%');
      expect(screen.getByTestId('config-enabled-rc-1')).toHaveTextContent('enabled');
    });

    it('should update allocation percentage via UI', async () => {
      const initialConfig: RoutingConfig = {
        id: 'rc-1',
        team_id: 'team-1',
        model_name: 'gpt-4',
        allocation_pct: 40,
        max_cost_per_request: 0.03,
        max_latency_ms: 3000,
        enabled: true,
        epsilon: 0.1,
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      };

      const updatedConfig: RoutingConfig = {
        ...initialConfig,
        allocation_pct: 60,
        updated_at: '2024-01-02T00:00:00Z',
      };

      (api.routing.getConfig as jest.Mock).mockResolvedValue([initialConfig]);
      (api.routing.updateConfig as jest.Mock).mockResolvedValue(updatedConfig);

      const TestAllocationEditor = () => {
        const [config, setConfig] = React.useState<RoutingConfig | null>(null);

        React.useEffect(() => {
          api.routing.getConfig().then((configs) => setConfig(configs[0]));
        }, []);

        if (!config) return <div>Loading</div>;

        const handleAllocationChange = (newPct: number) => {
          api.routing.updateConfig({ ...config, allocation_pct: newPct }).then(setConfig);
        };

        return (
          <div>
            <div data-testid="current-allocation">{config.allocation_pct}%</div>
            <button
              data-testid="increase-btn"
              onClick={() => handleAllocationChange(config.allocation_pct + 10)}
            >
              Increase
            </button>
            <button
              data-testid="decrease-btn"
              onClick={() => handleAllocationChange(config.allocation_pct - 10)}
            >
              Decrease
            </button>
          </div>
        );
      };

      render(<TestAllocationEditor />);

      // Initial state
      expect(screen.getByTestId('current-allocation')).toHaveTextContent('40%');

      // Click increase
      fireEvent.click(screen.getByTestId('increase-btn'));

      await waitFor(() => {
        expect(screen.getByTestId('current-allocation')).toHaveTextContent('60%');
      });

      // Verify API was called with correct values
      expect(api.routing.updateConfig).toHaveBeenCalledWith(
        expect.objectContaining({ allocation_pct: 60 }),
      );
    });

    it('should toggle config enabled/disabled', async () => {
      const initialConfig: RoutingConfig = {
        id: 'rc-1',
        team_id: 'team-1',
        model_name: 'gpt-4',
        allocation_pct: 40,
        max_cost_per_request: 0.03,
        max_latency_ms: 3000,
        enabled: true,
        epsilon: 0.1,
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      };

      const disabledConfig: RoutingConfig = {
        ...initialConfig,
        enabled: false,
        allocation_pct: 0,
        epsilon: 0.0,
        updated_at: '2024-01-02T00:00:00Z',
      };

      (api.routing.getConfig as jest.Mock).mockResolvedValue([initialConfig]);
      (api.routing.updateConfig as jest.Mock).mockResolvedValue(disabledConfig);

      const TestToggle = () => {
        const [config, setConfig] = React.useState<RoutingConfig | null>(null);

        React.useEffect(() => {
          api.routing.getConfig().then((configs) => setConfig(configs[0]));
        }, []);

        if (!config) return <div>Loading</div>;

        const toggle = () => {
          const newState = !config.enabled;
          api
            .routing.updateConfig({
              ...config,
              enabled: newState,
              allocation_pct: newState ? config.allocation_pct : 0,
              epsilon: newState ? config.epsilon : 0.0,
            })
            .then(setConfig);
        };

        return (
          <div>
            <div data-testid="config-status">{config.enabled ? 'enabled' : 'disabled'}</div>
            <button data-testid="toggle-btn" onClick={toggle}>
              Toggle
            </button>
          </div>
        );
      };

      render(<TestToggle />);

      // Initially enabled
      expect(screen.getByTestId('config-status')).toHaveTextContent('enabled');

      // Toggle
      fireEvent.click(screen.getByTestId('toggle-btn'));

      await waitFor(() => {
        expect(screen.getByTestId('config-status')).toHaveTextContent('disabled');
      });

      expect(api.routing.updateConfig).toHaveBeenCalledWith(
        expect.objectContaining({ enabled: false, allocation_pct: 0, epsilon: 0.0 }),
      );
    });
  });

  describe('Routing Decision Flow', () => {
    it('should display routing decision from API', async () => {
      const mockDecision: RoutingDecision = {
        request_id: 'req-1',
        team_id: 'team-1',
        prompt_complexity: 'moderate',
        selected_model: 'gpt-3.5-turbo',
        cost_estimate: 0.006,
        latency_estimate_ms: 600,
        reason: 'Selected gpt-3.5-turbo (allocation: 60%, bandit avg reward: 5.0000)',
        bandit_reward: 5.0,
        occurred_at: '2024-01-15T10:00:00Z',
      };

      (api.routing.decide as jest.Mock).mockResolvedValue(mockDecision);

      const TestDecisionDisplay = () => {
        const [decision, setDecision] = React.useState<RoutingDecision | null>(null);

        React.useEffect(() => {
          api.routing.decide({
            team_id: 'team-1',
            request_id: 'req-1',
            prompt_complexity: 'moderate',
          }).then(setDecision);
        }, []);

        if (!decision) return <div>Loading decision</div>;

        return (
          <div>
            <div data-testid="selected-model">{decision.selected_model}</div>
            <div data-testid="cost-estimate">${decision.cost_estimate.toFixed(4)}</div>
            <div data-testid="latency-estimate">{decision.latency_estimate_ms}ms</div>
            <div data-testid="reason">{decision.reason}</div>
          </div>
        );
      };

      render(<TestDecisionDisplay />);

      await waitFor(() => {
        expect(screen.getByTestId('selected-model')).toBeInTheDocument();
      });

      expect(screen.getByTestId('selected-model')).toHaveTextContent('gpt-3.5-turbo');
      expect(screen.getByTestId('cost-estimate')).toHaveTextContent('$0.0060');
      expect(screen.getByTestId('latency-estimate')).toHaveTextContent('600ms');
    });

    it('should display bandit stats', async () => {
      const mockStats = [
        { model: 'gpt-4', total_rewards: 50.0, num_selections: 10, average_reward: 5.0, epsilon: 0.1 },
        { model: 'gpt-3.5-turbo', total_rewards: 30.0, num_selections: 15, average_reward: 2.0, epsilon: 0.05 },
      ];

      (api.routing.banditStats as jest.Mock).mockResolvedValue(mockStats);

      const TestBanditPanel = () => {
        const [stats, setStats] = React.useState<typeof mockStats>([]);

        React.useEffect(() => {
          api.routing.banditStats().then(setStats);
        }, []);

        return (
          <div>
            {stats.map((s) => (
              <div key={s.model}>
                <span data-testid={`bandit-model-${s.model}`}>{s.model}</span>
                <span data-testid={`bandit-reward-${s.model}`}>{s.average_reward.toFixed(2)}</span>
                <span data-testid={`bandit-choices-${s.model}`}>{s.num_selections}</span>
              </div>
            ))}
          </div>
        );
      };

      render(<TestBanditPanel />);

      await waitFor(() => {
        expect(screen.getByTestId('bandit-model-gpt-4')).toBeInTheDocument();
      });

      expect(screen.getByTestId('bandit-reward-gpt-4')).toHaveTextContent('5.00');
      expect(screen.getByTestId('bandit-choices-gpt-4')).toHaveTextContent('10');
      expect(screen.getByTestId('bandit-reward-gpt-3.5-turbo')).toHaveTextContent('2.00');
    });
  });

  describe('Full Config Update Flow', () => {
    it('should complete config update → display refresh cycle', async () => {
      const config1: RoutingConfig = {
        id: 'rc-1',
        team_id: 'team-1',
        model_name: 'gpt-4',
        allocation_pct: 40,
        max_cost_per_request: 0.03,
        max_latency_ms: 3000,
        enabled: true,
        epsilon: 0.1,
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      };

      const config2: RoutingConfig = {
        ...config1,
        allocation_pct: 60,
        epsilon: 0.15,
        updated_at: '2024-01-02T00:00:00Z',
      };

      (api.routing.getConfig as jest.Mock)
        .mockResolvedValueOnce([config1])
        .mockResolvedValueOnce([config2]);
      (api.routing.updateConfig as jest.Mock).mockResolvedValue(config2);

      const TestConfigEditor = () => {
        const [config, setConfig] = React.useState<RoutingConfig | null>(null);

        React.useEffect(() => {
          api.routing.getConfig().then((configs) => setConfig(configs[0]));
        }, []);

        if (!config) return <div>Loading</div>;

        const update = (newConfig: RoutingConfig) => {
          api.routing.updateConfig(newConfig).then(setConfig);
        };

        return (
          <div>
            <div data-testid="allocation">{config.allocation_pct}%</div>
            <button data-testid="update-btn" onClick={() => update({ ...config, allocation_pct: 60, epsilon: 0.15 })}>
              Update
            </button>
          </div>
        );
      };

      render(<TestConfigEditor />);

      // Initial
      expect(screen.getByTestId('allocation')).toHaveTextContent('40%');

      // Update
      fireEvent.click(screen.getByTestId('update-btn'));

      await waitFor(() => {
        expect(screen.getByTestId('allocation')).toHaveTextContent('60%');
      });
    });
  });
});

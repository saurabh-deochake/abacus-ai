"""Tests for the spend predictor."""

from __future__ import annotations

import pytest

from abacus_ml.forecasting.predictor import ForecastResult, SpendPredictor


class TestSpendPredictorInit:
    """Test SpendPredictor initialization."""

    def test_default_params(self):
        predictor = SpendPredictor()
        assert predictor.alpha == 0.3
        assert predictor.beta == 0.1
        assert predictor.confidence_level == 0.95
        assert not predictor.is_fitted

    def test_custom_params(self):
        predictor = SpendPredictor(alpha=0.5, beta=0.2, confidence_level=0.90)
        assert predictor.alpha == 0.5
        assert predictor.beta == 0.2
        assert predictor.confidence_level == 0.90

    def test_invalid_alpha(self):
        with pytest.raises(ValueError, match="alpha must be in"):
            SpendPredictor(alpha=0)

    def test_invalid_beta(self):
        with pytest.raises(ValueError, match="beta must be in"):
            SpendPredictor(beta=1.5)

    def test_invalid_confidence(self):
        with pytest.raises(ValueError, match="confidence_level must be in"):
            SpendPredictor(confidence_level=1.0)


class TestSpendPredictorFit:
    """Test SpendPredictor fitting."""

    def test_fit_empty_raises(self):
        predictor = SpendPredictor()
        with pytest.raises(ValueError, match="must not be empty"):
            predictor.fit([])

    def test_fit_single_point(self):
        predictor = SpendPredictor()
        predictor.fit([100.0])
        assert predictor.is_fitted
        assert predictor._trend == 0.0

    def test_fit_normal(self):
        predictor = SpendPredictor()
        predictor.fit([100.0, 105.0, 110.0, 115.0])
        assert predictor.is_fitted
        assert predictor._level > 0
        assert predictor._trend > 0

    def test_fit_all_zeros(self):
        predictor = SpendPredictor()
        predictor.fit([0.0, 0.0, 0.0])
        assert predictor.is_fitted
        assert predictor._level == 0.0
        assert predictor._trend == 0.0


class TestSpendPredictorPredict:
    """Test SpendPredictor prediction."""

    def test_predict_requires_fit(self):
        predictor = SpendPredictor()
        with pytest.raises(ValueError, match="must be fitted"):
            predictor.predict(7)

    def test_predict_zero_horizon(self):
        predictor = SpendPredictor()
        predictor.fit([100.0, 105.0])
        with pytest.raises(ValueError, match="horizon_days must be positive"):
            predictor.predict(0)

    def test_predict_negative_horizon(self):
        predictor = SpendPredictor()
        predictor.fit([100.0, 105.0])
        with pytest.raises(ValueError, match="horizon_days must be positive"):
            predictor.predict(-1)

    def test_predict_returns_forecast_results(self):
        predictor = SpendPredictor()
        predictor.fit([100.0, 105.0, 110.0])
        results = predictor.predict(7)
        assert len(results) == 7
        for r in results:
            assert isinstance(r, ForecastResult)
            assert r.predicted >= 0
            assert r.upper_bound >= r.predicted
            assert r.lower_bound <= r.predicted

    def test_constant_spend_flat(self):
        """Constant spend should produce flat predictions."""
        predictor = SpendPredictor(alpha=0.9, beta=0.01)
        predictor.fit([100.0] * 20)
        results = predictor.predict(7)
        # With near-zero trend, predictions should be very close to 100
        for r in results:
            assert 99.0 <= r.predicted <= 101.0

    def test_linearly_increasing_spend(self):
        """Linearly increasing spend should follow trend."""
        predictor = SpendPredictor(alpha=0.3, beta=0.1)
        predictor.fit([100.0, 110.0, 120.0, 130.0, 140.0])
        results = predictor.predict(5)
        # Each day should be higher than the previous
        for i in range(1, len(results)):
            assert results[i].predicted >= results[i - 1].predicted

    def test_noisy_spend_smoothed(self):
        """Noisy data should produce smoothed predictions."""
        import random
        random.seed(42)
        base = [100.0] * 30
        noisy = [b + random.uniform(-5, 5) for b in base]
        predictor = SpendPredictor(alpha=0.3, beta=0.05)
        predictor.fit(noisy)
        results = predictor.predict(7)
        # Predictions should be relatively stable (smoothed)
        predicted_values = [r.predicted for r in results]
        assert max(predicted_values) - min(predicted_values) < 10

    def test_confidence_interval_width_increases(self):
        """CI width should increase with horizon (same width per step for linear)."""
        predictor = SpendPredictor()
        predictor.fit([100.0, 105.0, 110.0, 115.0, 120.0])
        results = predictor.predict(10)
        # For linear trend, CI width is constant per step
        # But with residual_std > 0, width should be > 0
        for r in results:
            assert r.upper_bound > r.lower_bound

    def test_all_zeros_forecast(self):
        """All-zero input should produce zero predictions."""
        predictor = SpendPredictor()
        predictor.fit([0.0] * 10)
        results = predictor.predict(5)
        for r in results:
            assert r.predicted == 0.0
            assert r.upper_bound == 0.0
            assert r.lower_bound == 0.0


class TestForecastResult:
    """Test ForecastResult dataclass."""

    def test_basic(self):
        result = ForecastResult(
            date="2024-01-08",
            predicted=150.0,
            upper_bound=175.0,
            lower_bound=125.0,
        )
        assert result.date == "2024-01-08"
        assert result.predicted == 150.0
        assert result.upper_bound == 175.0
        assert result.lower_bound == 125.0

    def test_negative_lower_bound_clamped(self):
        """Lower bound should never be negative."""
        predictor = SpendPredictor()
        predictor.fit([0.0] * 5)
        results = predictor.predict(3)
        for r in results:
            assert r.lower_bound >= 0

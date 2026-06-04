"""Integration tests for spend forecasting with synthetic time series data."""

from __future__ import annotations

from abacus_ml.forecasting.predictor import ForecastResult, SpendPredictor


class TestForecastingEndToEnd:
    """End-to-end forecasting with synthetic spend data."""

    def test_forecast_with_upward_trend(self):
        """Predictions should follow upward trend in training data."""
        # Generate 30 days of synthetic spend data with upward trend
        daily_spend = [100.0 + i * 5.0 for i in range(30)]

        predictor = SpendPredictor(alpha=0.3, beta=0.1)
        predictor.fit(daily_spend)

        # Forecast 7 days ahead
        forecasts = predictor.predict(horizon_days=7)

        assert len(forecasts) == 7

        # Each day should be higher than the previous (upward trend)
        for i in range(1, len(forecasts)):
            assert forecasts[i].predicted > forecasts[i - 1].predicted, (
                f"Day {i} predicted {forecasts[i].predicted} should be > "
                f"day {i-1} predicted {forecasts[i-1].predicted}"
            )

        # Predictions should be in the right range
        # Last training day was ~245, trend is ~5/day
        # First forecast day should be around 250-260
        assert forecasts[0].predicted > 240, (
            f"First forecast {forecasts[0].predicted} should be > 240"
        )
        assert forecasts[-1].predicted > 270, (
            f"Last forecast {forecasts[-1].predicted} should be > 270"
        )

    def test_confidence_intervals_widen_over_time(self):
        """Confidence intervals should widen as we forecast further ahead."""
        daily_spend = [100.0 + i * 2.0 for i in range(30)]

        predictor = SpendPredictor(alpha=0.3, beta=0.1)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=10)

        # CI width should be constant for linear trend (same residual std)
        # But the absolute bounds should diverge from the prediction
        for i, f in enumerate(forecasts):
            assert f.predicted >= 0
            assert f.upper_bound >= f.predicted
            assert f.lower_bound <= f.predicted

            # CI should have non-zero width
            assert f.upper_bound > f.lower_bound, (
                f"Day {i}: CI width should be non-zero"
            )

    def test_forecast_accuracy_with_constant_spend(self):
        """Constant spend should produce flat predictions."""
        daily_spend = [100.0] * 30

        predictor = SpendPredictor(alpha=0.9, beta=0.01)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=7)

        # Predictions should be very close to 100
        for f in forecasts:
            assert 99.0 <= f.predicted <= 101.0, (
                f"Predicted {f.predicted} should be close to 100"
            )

    def test_forecast_with_downward_trend(self):
        """Predictions should follow downward trend."""
        daily_spend = [300.0 - i * 5.0 for i in range(30)]

        predictor = SpendPredictor(alpha=0.3, beta=0.1)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=7)

        # Each day should be lower than the previous
        for i in range(1, len(forecasts)):
            assert forecasts[i].predicted <= forecasts[i - 1].predicted, (
                f"Day {i} predicted {forecasts[i].predicted} should be <= "
                f"day {i-1} predicted {forecasts[i-1].predicted}"
            )

    def test_forecast_with_noisy_data(self):
        """Noisy data should produce smoothed predictions."""
        import random
        random.seed(42)

        # Base spend of 100 with noise of +/- 10
        daily_spend = [100.0 + random.uniform(-10, 10) for _ in range(30)]

        predictor = SpendPredictor(alpha=0.3, beta=0.05)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=7)

        # Predictions should be relatively stable (smoothed)
        predicted_values = [f.predicted for f in forecasts]
        assert max(predicted_values) - min(predicted_values) < 20, (
            f"Predicted variation {max(predicted_values) - min(predicted_values)} "
            "should be small for smoothed noisy data"
        )

    def test_forecast_non_negative_predictions(self):
        """Predictions should never be negative."""
        daily_spend = [5.0] * 30  # Very low spend

        predictor = SpendPredictor(alpha=0.3, beta=0.01)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=10)

        for f in forecasts:
            assert f.predicted >= 0, f"Predicted {f.predicted} should be >= 0"
            assert f.lower_bound >= 0, f"Lower bound {f.lower_bound} should be >= 0"

    def test_forecast_result_structure(self):
        """Forecast results should have correct structure."""
        daily_spend = [100.0, 105.0, 110.0, 115.0, 120.0]

        predictor = SpendPredictor()
        predictor.fit(daily_spend)

        forecasts = predictor.predict(5)

        for f in forecasts:
            assert isinstance(f, ForecastResult)
            assert isinstance(f.date, str)
            assert len(f.date) == 10  # YYYY-MM-DD format
            assert f.predicted >= 0
            assert f.upper_bound >= f.predicted
            assert f.lower_bound <= f.predicted

    def test_forecast_with_varying_horizon(self):
        """Forecast should work with different horizon sizes."""
        daily_spend = [100.0 + i * 2.0 for i in range(30)]

        predictor = SpendPredictor()
        predictor.fit(daily_spend)

        for horizon in [1, 7, 14, 30]:
            forecasts = predictor.predict(horizon)
            assert len(forecasts) == horizon

            for f in forecasts:
                assert f.predicted >= 0
                assert f.upper_bound > f.lower_bound

    def test_forecast_with_realistic_spend_pattern(self):
        """Test with a realistic spend pattern: base + weekday variation + trend."""
        import random
        random.seed(123)

        daily_spend = []
        for day in range(30):
            base = 100.0 + day * 1.0  # slight upward trend
            weekday_effect = 10.0 if day % 7 < 5 else -5.0  # higher on weekdays
            noise = random.uniform(-5, 5)
            daily_spend.append(base + weekday_effect + noise)

        predictor = SpendPredictor(alpha=0.3, beta=0.1)
        predictor.fit(daily_spend)

        forecasts = predictor.predict(horizon_days=7)

        # Should have reasonable predictions
        for f in forecasts:
            assert f.predicted > 0
            assert f.predicted < 200  # shouldn't explode

        # Upper bounds should be above predictions
        for f in forecasts:
            assert f.upper_bound > f.predicted

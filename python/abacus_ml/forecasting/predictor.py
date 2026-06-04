"""Exponential smoothing predictor for daily AI spend forecasting.

Uses Holt's linear trend method (double exponential smoothing) with
95% confidence intervals derived from residual standard deviation.
"""

from __future__ import annotations

import logging
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from typing import List, Optional

import numpy as np

logger = logging.getLogger(__name__)

# Default smoothing parameters for Holt's method
_DEFAULT_ALPHA = 0.3  # level smoothing
_DEFAULT_BETA = 0.1   # trend smoothing


@dataclass
class ForecastResult:
    """A single forecast point with confidence interval."""

    date: str  # ISO 8601 date string (YYYY-MM-DD)
    predicted: float  # predicted spend in USD
    upper_bound: float  # 95% CI upper bound
    lower_bound: float  # 95% CI lower bound


class SpendPredictor:
    """Time-series predictor for daily AI spend.

    Uses Holt's double exponential smoothing which captures both
    level and trend components. Confidence intervals are computed
    from the residual standard deviation multiplied by 1.96.

    Example:
        >>> predictor = SpendPredictor()
        >>> predictor.fit([100.0, 105.0, 110.0, 108.0, 115.0])
        >>> forecasts = predictor.predict(horizon_days=7)
        >>> for f in forecasts:
        ...     print(f"{f.date}: ${f.predicted:.2f} [{f.lower_bound:.2f}, {f.upper_bound:.2f}]")
    """

    def __init__(
        self,
        alpha: float = _DEFAULT_ALPHA,
        beta: float = _DEFAULT_BETA,
        confidence_level: float = 0.95,
    ) -> None:
        """Initialize the spend predictor.

        Args:
            alpha: Level smoothing factor (0 < alpha <= 1). Higher = more weight
                on recent observations.
            beta: Trend smoothing factor (0 < beta <= 1). Higher = trend adapts
                faster.
            confidence_level: Confidence level for prediction intervals
                (default 0.95 → 95% CI).
        """
        if not 0 < alpha <= 1:
            raise ValueError(f"alpha must be in (0, 1], got {alpha}")
        if not 0 < beta <= 1:
            raise ValueError(f"beta must be in (0, 1], got {beta}")
        if not 0 < confidence_level < 1:
            raise ValueError(
                f"confidence_level must be in (0, 1), got {confidence_level}"
            )

        self.alpha = alpha
        self.beta = beta
        self.confidence_level = confidence_level
        self._z_score: float = 1.96  # default for 95% CI
        self._level: float = 0.0
        self._trend: float = 0.0
        self._residual_std: float = 0.0
        self._last_date: Optional[datetime] = None
        self._fitted = False

    def fit(self, daily_spend: List[float]) -> None:
        """Fit the exponential smoothing model on historical daily spend.

        Uses Holt's double exponential smoothing:
            level_t = alpha * x_t + (1 - alpha) * (level_{t-1} + trend_{t-1})
            trend_t = beta * (level_t - level_{t-1}) + (1 - beta) * trend_{t-1}

        Args:
            daily_spend: List of daily spend values in USD, ordered chronologically.

        Raises:
            ValueError: If daily_spend is empty.
        """
        if not daily_spend:
            raise ValueError("daily_spend must not be empty")

        values = np.array(daily_spend, dtype=np.float64)
        n = len(values)

        # Initialize level and trend
        self._level = values[0]
        if n >= 2:
            self._trend = (values[-1] - values[0]) / (n - 1)
        else:
            self._trend = 0.0

        # Run Holt's smoothing and compute residuals
        residuals: List[float] = []
        prev_level = self._level
        prev_trend = self._trend

        for t, x in enumerate(values):
            forecast = prev_level + prev_trend
            residuals.append(float(x - forecast))

            new_level = self.alpha * x + (1 - self.alpha) * (prev_level + prev_trend)
            new_trend = self.beta * (new_level - prev_level) + (1 - self.beta) * prev_trend
            prev_level = new_level
            prev_trend = new_trend

        self._level = prev_level
        self._trend = prev_trend

        # Compute residual standard deviation
        if len(residuals) >= 2:
            self._residual_std = float(np.std(residuals, ddof=1))
        else:
            self._residual_std = 0.0

        # Set z-score for confidence interval
        if self.confidence_level == 0.95:
            self._z_score = 1.96
        elif self.confidence_level == 0.90:
            self._z_score = 1.645
        elif self.confidence_level == 0.99:
            self._z_score = 2.576
        else:
            # Approximate z-score for arbitrary confidence level
            self._z_score = 1.96  # fallback to 95%

        self._last_date = datetime.now(timezone.utc).replace(
            hour=0, minute=0, second=0, microsecond=0
        )
        self._fitted = True
        logger.info(
            "SpendPredictor fitted on %d points, level=%.2f, trend=%.2f, residual_std=%.2f",
            n,
            self._level,
            self._trend,
            self._residual_std,
        )

    def predict(self, horizon_days: int) -> List[ForecastResult]:
        """Predict future daily spend for the given horizon.

        Args:
            horizon_days: Number of days to forecast ahead.

        Returns:
            List of ForecastResult objects ordered by date.

        Raises:
            ValueError: If predictor has not been fitted.
        """
        if not self._fitted or self._last_date is None:
            raise ValueError("SpendPredictor must be fitted before predicting")
        if horizon_days <= 0:
            raise ValueError(f"horizon_days must be positive, got {horizon_days}")

        results: List[ForecastResult] = []
        ci_width = self._z_score * self._residual_std

        for h in range(1, horizon_days + 1):
            forecast_date = self._last_date + timedelta(days=h)
            predicted = self._level + h * self._trend
            predicted = max(0.0, predicted)  # spend can't be negative

            results.append(
                ForecastResult(
                    date=forecast_date.strftime("%Y-%m-%d"),
                    predicted=round(predicted, 2),
                    upper_bound=round(predicted + ci_width, 2),
                    lower_bound=round(max(0.0, predicted - ci_width), 2),
                )
            )

        return results

    @property
    def is_fitted(self) -> bool:
        """Check if the predictor has been fitted."""
        return self._fitted

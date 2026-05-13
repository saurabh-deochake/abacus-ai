"""Isolation Forest-based anomaly detector for spend patterns."""

from __future__ import annotations

import hashlib
import logging
from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
from typing import List, Optional

import numpy as np

logger = logging.getLogger(__name__)


@dataclass
class AnomalyEvent:
    """A single spend event for anomaly detection."""

    event_id: str
    team_id: str
    model: Optional[str]
    cost_usd: float
    tokens: int
    compute_time: float
    occurred_at: str  # ISO 8601


@dataclass
class AnomalyResult:
    """Result of anomaly detection on a single event."""

    event_id: str
    team_id: str
    score: float  # anomaly score (0.0 = normal, 1.0 = highly anomalous)
    is_anomaly: bool
    reason: str  # human-readable explanation
    threshold: float


class AnomalyDetector:
    """Isolation Forest-based anomaly detector for spend patterns.

    Features used:
      - cost_usd (raw)
      - tokens_per_minute (derived: tokens / compute_time)
      - cost_per_token (derived: cost_usd / tokens)
      - compute_time (raw)
    """

    def __init__(
        self,
        contamination: float = 0.05,
        threshold: float = 0.5,
        n_estimators: int = 100,
        max_samples: int = 256,
    ) -> None:
        """Initialize the anomaly detector.

        Args:
            contamination: Expected proportion of anomalies in training data.
            threshold: Score threshold above which an event is flagged.
            n_estimators: Number of isolation trees.
            max_samples: Max samples per tree.
        """
        self.contamination = contamination
        self.threshold = threshold
        self.n_estimators = n_estimators
        self.max_samples = max_samples
        self._model: Optional[Any] = None
        self._fitted = False

    def _extract_features(self, events: List[AnomalyEvent]) -> np.ndarray:
        """Extract numerical features from events.

        Returns:
            Array of shape (n_events, 4) with columns:
            [cost_usd, tokens_per_minute, cost_per_token, compute_time]
        """
        features = []
        for event in events:
            # tokens_per_minute: tokens per unit of compute time
            tokens_per_minute = event.tokens / event.compute_time if event.compute_time > 0 else 0.0
            # cost_per_token: cost per token
            cost_per_token = event.cost_usd / event.tokens if event.tokens > 0 else 0.0
            features.append([
                event.cost_usd,
                tokens_per_minute,
                cost_per_token,
                event.compute_time,
            ])
        return np.array(features, dtype=np.float64)

    def _normalize(self, features: np.ndarray) -> np.ndarray:
        """Normalize features to [0, 1] range using min-max scaling."""
        mins = features.min(axis=0)
        maxs = features.max(axis=0)
        ranges = maxs - mins
        # Avoid division by zero
        ranges[ranges == 0] = 1.0
        return (features - mins) / ranges

    def fit(self, events: List[AnomalyEvent]) -> None:
        """Train the Isolation Forest on historical spend events.

        Args:
            events: List of historical AnomalyEvent objects to train on.

        Raises:
            ValueError: If fewer than 2 events provided.
        """
        if len(events) < 2:
            raise ValueError(f"Need at least 2 events for training, got {len(events)}")

        features = self._extract_features(events)
        features = self._normalize(features)

        try:
            from sklearn.ensemble import IsolationForest

            self._model = IsolationForest(
                n_estimators=self.n_estimators,
                contamination=self.contamination,
                max_samples=min(self.max_samples, len(events)),
                random_state=42,
            )
            self._model.fit(features)
            self._fitted = True
            logger.info(
                "Anomaly detector fitted on %d events, contamination=%.2f",
                len(events),
                self.contamination,
            )
        except ImportError:
            raise ImportError(
                "sklearn is required for anomaly detection. "
                "Install with: pip install scikit-learn"
            )

    def _compute_score(self, features: np.ndarray) -> np.ndarray:
        """Convert IsolationForest scores to [0, 1] anomaly scores.

        IsolationForest returns negative scores for anomalies.
        We invert and normalize to get [0, 1] where higher = more anomalous.
        """
        raw_scores = self._model.score_samples(features)
        # Invert: more negative = more anomalous
        # Normalize using sigmoid-like transformation
        inverted = -raw_scores
        # Normalize to [0, 1] using min-max
        min_s, max_s = inverted.min(), inverted.max()
        if max_s == min_s:
            return np.zeros_like(inverted)
        normalized = (inverted - min_s) / (max_s - min_s)
        return normalized

    def predict(self, events: List[AnomalyEvent]) -> List[AnomalyResult]:
        """Score events and return anomaly results.

        Args:
            events: List of AnomalyEvent objects to score.

        Returns:
            List of AnomalyResult objects with scores and flags.

        Raises:
            ValueError: If detector has not been fitted.
        """
        if not self._fitted or self._model is None:
            raise ValueError("AnomalyDetector must be fitted before predicting")

        features = self._extract_features(events)
        features = self._normalize(features)
        scores = self._compute_score(features)

        results = []
        for event, score in zip(events, scores):
            is_anomaly = bool(score > self.threshold)
            reason = self._explain_anomaly(event, score)
            results.append(
                AnomalyResult(
                    event_id=event.event_id,
                    team_id=event.team_id,
                    score=round(float(score), 4),
                    is_anomaly=is_anomaly,
                    reason=reason,
                    threshold=self.threshold,
                )
            )

        return results

    def fit_predict(self, events: List[AnomalyEvent]) -> List[AnomalyResult]:
        """Convenience method: train and score in one call.

        Args:
            events: List of AnomalyEvent objects to train on and score.

        Returns:
            List of AnomalyResult objects with scores and flags.
        """
        self.fit(events)
        return self.predict(events)

    def _explain_anomaly(self, event: AnomalyEvent, score: float) -> str:
        """Generate human-readable explanation for an anomaly score.

        Args:
            event: The event being scored.
            score: The anomaly score (0.0 to 1.0).

        Returns:
            Human-readable explanation string.
        """
        if not event.is_anomaly if hasattr(event, 'is_anomaly') else score <= self.threshold:
            return "Spend pattern within normal range"

        reasons = []
        tokens_per_minute = event.tokens / event.compute_time if event.compute_time > 0 else 0.0
        cost_per_token = event.cost_usd / event.tokens if event.tokens > 0 else 0.0

        if event.cost_usd > 100:
            reasons.append(f"high cost (${event.cost_usd:.2f})")
        if cost_per_token > 0.001:
            reasons.append(f"high cost-per-token (${cost_per_token:.6f})")
        if tokens_per_minute > 10000:
            reasons.append(f"unusual throughput ({tokens_per_minute:.0f} tokens/min)")
        if event.compute_time > 60:
            reasons.append(f"long compute time ({event.compute_time:.1f} min)")

        if reasons:
            return f"Anomalous: {', '.join(reasons)}"
        return f"Anomalous pattern detected (score={score:.3f})"

    @property
    def is_fitted(self) -> bool:
        """Check if the detector has been fitted."""
        return self._fitted

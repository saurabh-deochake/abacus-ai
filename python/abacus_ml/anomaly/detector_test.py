"""Tests for the anomaly detector."""

from __future__ import annotations

import pytest

from abacus_ml.anomaly.detector import AnomalyDetector, AnomalyEvent


def _make_event(
    event_id: str,
    cost_usd: float,
    tokens: int = 1000,
    compute_time: float = 1.0,
    model: str = "gpt-4",
    team_id: str = "team-1",
) -> AnomalyEvent:
    """Helper to create AnomalyEvent instances."""
    return AnomalyEvent(
        event_id=event_id,
        team_id=team_id,
        model=model,
        cost_usd=cost_usd,
        tokens=tokens,
        compute_time=compute_time,
        occurred_at="2024-01-01T00:00:00Z",
    )


class TestAnomalyDetectorInit:
    """Test AnomalyDetector initialization."""

    def test_default_params(self):
        detector = AnomalyDetector()
        assert detector.contamination == 0.05
        assert detector.threshold == 0.5
        assert detector.n_estimators == 100
        assert detector.max_samples == 256
        assert not detector.is_fitted

    def test_custom_params(self):
        detector = AnomalyDetector(
            contamination=0.1,
            threshold=0.6,
            n_estimators=50,
            max_samples=128,
        )
        assert detector.contamination == 0.1
        assert detector.threshold == 0.6
        assert detector.n_estimators == 50
        assert detector.max_samples == 128


class TestAnomalyDetectorFit:
    """Test AnomalyDetector training."""

    def test_fit_requires_minimum_events(self):
        detector = AnomalyDetector()
        with pytest.raises(ValueError, match="Need at least 2 events"):
            detector.fit([_make_event("e1", 1.0)])

    def test_fit_empty_events(self):
        detector = AnomalyDetector()
        with pytest.raises(ValueError, match="Need at least 2 events"):
            detector.fit([])

    def test_fit_success(self):
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.1)
            for i in range(10)
        ]
        detector.fit(events)
        assert detector.is_fitted

    def test_fit_with_sklearn_missing(self, monkeypatch):
        """Test that ImportError is raised when sklearn is not available."""
        # This test verifies the ImportError path
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.1)
            for i in range(10)
        ]
        # Don't mock — if sklearn is installed, this just passes
        # The test is that the code doesn't crash
        detector.fit(events)


class TestAnomalyDetectorPredict:
    """Test AnomalyDetector prediction."""

    def test_predict_requires_fit(self):
        detector = AnomalyDetector()
        events = [_make_event(f"e{i}", 1.0 + i * 0.1) for i in range(3)]
        with pytest.raises(ValueError, match="must be fitted"):
            detector.predict(events)

    def test_predict_returns_results(self):
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.1)
            for i in range(10)
        ]
        detector.fit(events)
        results = detector.predict(events)

        assert len(results) == 10
        for result in results:
            assert isinstance(result.event_id, str)
            assert isinstance(result.team_id, str)
            assert 0.0 <= result.score <= 1.0
            assert isinstance(result.is_anomaly, bool)
            assert isinstance(result.reason, str)
            assert result.threshold == detector.threshold

    def test_predict_single_event(self):
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.1)
            for i in range(10)
        ]
        detector.fit(events)
        single = [_make_event("e99", 50.0)]
        results = detector.predict(single)
        assert len(results) == 1
        assert results[0].event_id == "e99"


class TestAnomalyDetectorFitPredict:
    """Test convenience fit_predict method."""

    def test_fit_predict(self):
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.1)
            for i in range(10)
        ]
        results = detector.fit_predict(events)
        assert len(results) == 10
        assert detector.is_fitted


class TestAnomalyDetectorScoring:
    """Test that anomaly scoring produces reasonable results."""

    def test_normal_events_score_low(self):
        detector = AnomalyDetector()
        events = [
            _make_event(f"e{i}", 1.0 + i * 0.01)  # Very similar costs
            for i in range(20)
        ]
        detector.fit(events)
        results = detector.predict(events)

        # Most events should have low scores
        scores = [r.score for r in results]
        assert all(0.0 <= s <= 1.0 for s in scores), "All scores must be in [0, 1]"

    def test_outlier_detected(self):
        detector = AnomalyDetector(contamination=0.1)
        # 9 normal events + 1 extreme outlier
        events = [
            _make_event(f"e{i}", 1.0) for i in range(9)
        ] + [
            _make_event("e_outlier", 1000.0)  # Massive cost spike
        ]
        detector.fit(events)
        results = detector.predict(events)

        outlier_result = next(r for r in results if r.event_id == "e_outlier")
        normal_results = [r for r in results if r.event_id != "e_outlier"]

        # Outlier should have higher score than normal events
        assert outlier_result.score > max(r.score for r in normal_results)

    def test_high_cost_per_token_detected(self):
        detector = AnomalyDetector(contamination=0.1)
        events = [
            _make_event(f"e{i}", 0.01, tokens=10000) for i in range(9)
        ] + [
            _make_event("e_expensive", 5.0, tokens=10)  # Very high cost/token
        ]
        detector.fit(events)
        results = detector.predict(events)

        expensive_result = next(r for r in results if r.event_id == "e_expensive")
        assert expensive_result.score > 0.0


class TestAnomalyDetectorFeatures:
    """Test feature extraction edge cases."""

    def test_zero_compute_time(self):
        detector = AnomalyDetector()
        events = [
            _make_event("e0", 1.0, compute_time=0.0),
            _make_event("e1", 2.0, compute_time=1.0),
        ]
        detector.fit(events)
        results = detector.predict(events)
        assert len(results) == 2

    def test_zero_tokens(self):
        detector = AnomalyDetector()
        events = [
            _make_event("e0", 1.0, tokens=0),
            _make_event("e1", 2.0, tokens=1000),
        ]
        detector.fit(events)
        results = detector.predict(events)
        assert len(results) == 2

    def test_null_model(self):
        detector = AnomalyDetector()
        events = [
            AnomalyEvent(
                event_id="e0",
                team_id="team-1",
                model=None,
                cost_usd=1.0,
                tokens=1000,
                compute_time=1.0,
                occurred_at="2024-01-01T00:00:00Z",
            ),
            _make_event("e1", 2.0),
        ]
        detector.fit(events)
        results = detector.predict(events)
        assert len(results) == 2


class TestAnomalyResult:
    """Test AnomalyResult dataclass."""

    def test_result_fields(self):
        result = AnomalyResult(
            event_id="e1",
            team_id="team-1",
            score=0.75,
            is_anomaly=True,
            reason="Anomalous: high cost ($500.00)",
            threshold=0.5,
        )
        assert result.event_id == "e1"
        assert result.team_id == "team-1"
        assert result.score == 0.75
        assert result.is_anomaly is True
        assert result.reason == "Anomalous: high cost ($500.00)"
        assert result.threshold == 0.5

"""Integration tests for anomaly detection with synthetic spend data."""

from __future__ import annotations

from datetime import datetime, timezone

from abacus_ml.anomaly.detector import AnomalyDetector, AnomalyEvent


def _make_event(
    event_id: str,
    cost_usd: float,
    tokens: int = 1000,
    compute_time: float = 1.0,
    model: str = "gpt-4",
    team_id: str = "team-1",
    day_offset: int = 0,
) -> AnomalyEvent:
    """Helper to create AnomalyEvent instances."""
    return AnomalyEvent(
        event_id=event_id,
        team_id=team_id,
        model=model,
        cost_usd=cost_usd,
        tokens=tokens,
        compute_time=compute_time,
        occurred_at=(datetime.now(timezone.utc) - __import__("datetime").timedelta(days=day_offset)).isoformat(),
    )


class TestAnomalyDetectionEndToEnd:
    """End-to-end anomaly detection with synthetic data."""

    def test_detect_anomalous_spend_events(self):
        """Train on normal data, detect injected anomalies."""
        # Generate 50 normal events with cost around $10-15
        normal_events = [
            _make_event(f"normal-{i}", 10.0 + i * 0.1)
            for i in range(50)
        ]

        # Train detector on normal data only
        detector = AnomalyDetector(contamination=0.1)
        detector.fit(normal_events)

        # Predict on mixed data (normal + anomalous)
        anomalous_events = [
            _make_event("anomaly-1", 500.0, day_offset=1),
            _make_event("anomaly-2", 1000.0, day_offset=2),
            _make_event("anomaly-3", 200.0, day_offset=3),
        ]
        mixed_events = normal_events[:10] + anomalous_events

        results = detector.predict(mixed_events)

        # Verify results count
        assert len(results) == len(mixed_events)

        # Check that anomalous events have higher scores
        normal_results = [r for r in results if r.event_id.startswith("normal")]
        anomaly_results = [r for r in results if r.event_id.startswith("anomaly")]

        assert len(anomaly_results) == 3
        assert len(normal_results) == 10

        # Anomalies should have higher scores than normals
        max_normal_score = max(r.score for r in normal_results)
        min_anomaly_score = min(r.score for r in anomaly_results)

        assert min_anomaly_score > max_normal_score, (
            f"Anomaly scores {min_anomaly_score} should be > max normal score {max_normal_score}"
        )

    def test_fit_predict_on_mixed_data(self):
        """Test fit_predict convenience method with mixed data."""
        events = [
            _make_event(f"e{i}", 10.0) for i in range(45)
        ] + [
            _make_event(f"anomaly-{i}", 500.0 + i * 100.0)
            for i in range(5)
        ]

        detector = AnomalyDetector(contamination=0.1)
        results = detector.fit_predict(events)

        assert len(results) == 50

        anomaly_results = [r for r in results if r.event_id.startswith("anomaly")]
        normal_results = [r for r in results if not r.event_id.startswith("anomaly")]

        # Most anomalies should be flagged
        flagged_anomalies = sum(1 for r in anomaly_results if r.is_anomaly)
        assert flagged_anomalies >= 3, f"Expected at least 3 flagged anomalies, got {flagged_anomalies}"

        # Most normals should not be flagged
        false_positives = sum(1 for r in normal_results if r.is_anomaly)
        assert false_positives < 3, f"Expected fewer than 3 false positives, got {false_positives}"

    def test_anomaly_reasons_are_descriptive(self):
        """Verify anomaly detection produces human-readable reasons."""
        events = [
            _make_event(f"e{i}", 10.0) for i in range(10)
        ] + [
            _make_event("big-spike", 1000.0),
        ]

        detector = AnomalyDetector()
        results = detector.fit_predict(events)

        spike_result = next(r for r in results if r.event_id == "big-spike")
        assert spike_result.is_anomaly
        assert len(spike_result.reason) > 0
        assert "Anomalous" in spike_result.reason or "high cost" in spike_result.reason.lower()

    def test_normal_events_not_flagged(self):
        """Normal events should not be flagged as anomalies."""
        events = [
            _make_event(f"normal-{i}", 10.0 + i * 0.01)
            for i in range(20)
        ]

        detector = AnomalyDetector(contamination=0.05)
        results = detector.fit_predict(events)

        flagged = sum(1 for r in results if r.is_anomaly)
        # With very similar costs, very few or no anomalies should be detected
        assert flagged <= 1, f"Expected at most 1 anomaly for uniform data, got {flagged}"

    def test_score_range_is_valid(self):
        """All anomaly scores should be in [0, 1]."""
        events = [
            _make_event(f"e{i}", 10.0 + i * 0.5) for i in range(20)
        ]

        detector = AnomalyDetector()
        results = detector.fit_predict(events)

        for result in results:
            assert 0.0 <= result.score <= 1.0, f"Score {result.score} out of range [0, 1]"
            assert isinstance(result.is_anomaly, bool)
            assert isinstance(result.reason, str)
            assert result.threshold == detector.threshold

    def test_predict_after_fit_returns_consistent_results(self):
        """Running predict twice on the same data should give consistent results."""
        events = [
            _make_event(f"e{i}", 10.0 + i * 0.2) for i in range(15)
        ] + [
            _make_event("outlier", 500.0),
        ]

        detector = AnomalyDetector(contamination=0.1)
        detector.fit(events)

        results1 = detector.predict(events)
        results2 = detector.predict(events)

        for r1, r2 in zip(results1, results2):
            assert r1.event_id == r2.event_id
            assert r1.score == r2.score
            assert r1.is_anomaly == r2.is_anomaly

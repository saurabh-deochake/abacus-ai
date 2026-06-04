"""FastAPI HTTP server exposing ML services.

Endpoints:
    - POST /anomaly/detect — Anomaly detection on spend events
    - POST /forecast/predict — Spend forecasting
    - POST /cache/store — Store a prompt-response pair in cache
    - POST /cache/retrieve — Retrieve cached response by prompt similarity
    - GET /health — Health check

Run:  uvicorn abacus_ml.server:app --host 0.0.0.0 --port 9000
"""

from __future__ import annotations

import logging
from typing import Any, Dict, List, Optional

from fastapi import FastAPI
from pydantic import BaseModel

logger = logging.getLogger(__name__)

app = FastAPI(title="ABACUS-AI ML Service")

# Lazy initialization
_anomaly_detector: Any = None
_cache: Any = None
_predictor: Any = None


# ── Request / Response Models ──────────────────────────────────────────


class DetectRequest(BaseModel):
    """Request for anomaly detection."""

    events: List[Dict[str, Any]]


class DetectResponse(BaseModel):
    """Response from anomaly detection."""

    results: List[Dict[str, Any]]


class ForecastRequest(BaseModel):
    """Request for spend forecasting."""

    daily_spend: List[float]
    horizon_days: int


class ForecastResponse(BaseModel):
    """Response from spend forecasting."""

    points: List[Dict[str, Any]]


class CacheStoreRequest(BaseModel):
    """Request to store a prompt-response pair."""

    prompt: str
    response: str
    model: str
    cost_usd: float


class CacheRetrieveRequest(BaseModel):
    """Request to retrieve a cached response."""

    prompt: str
    threshold: float = 0.92


# ── Helpers ─────────────────────────────────────────────────────────────


def _init_anomaly_detector():
    """Lazy-initialize the anomaly detector."""
    global _anomaly_detector
    if _anomaly_detector is None:
        from abacus_ml.anomaly.detector import AnomalyDetector

        _anomaly_detector = AnomalyDetector()
        logger.info("Anomaly detector initialized")
    return _anomaly_detector


def _init_cache():
    """Lazy-initialize the semantic cache."""
    global _cache
    if _cache is None:
        from abacus_ml.cache.semantic_cache import SemanticCache

        _cache = SemanticCache()
        logger.info("Semantic cache initialized")
    return _cache


def _init_predictor():
    """Lazy-initialize the spend predictor."""
    global _predictor
    if _predictor is None:
        from abacus_ml.forecasting.predictor import SpendPredictor

        _predictor = SpendPredictor()
        logger.info("Spend predictor initialized")
    return _predictor


# ── Endpoints ───────────────────────────────────────────────────────────


@app.post("/anomaly/detect")
async def detect_anomalies(req: DetectRequest) -> DetectResponse:
    """Detect anomalies in spend events.

    Args:
        req: List of event dicts with keys matching AnomalyEvent fields.

    Returns:
        List of anomaly result dicts.
    """
    from abacus_ml.anomaly.detector import AnomalyEvent

    detector = _init_anomaly_detector()

    events = [
        AnomalyEvent(
            event_id=e.get("event_id", f"auto-{i}"),
            team_id=e.get("team_id", "unknown"),
            model=e.get("model"),
            cost_usd=float(e.get("cost_usd", 0)),
            tokens=int(e.get("tokens", 0)),
            compute_time=float(e.get("compute_time", 1.0)),
            occurred_at=e.get("occurred_at", ""),
        )
        for i, e in enumerate(req.events)
    ]

    detector.fit_predict(events)
    results = detector.predict(events)

    return DetectResponse(
        results=[
            {
                "event_id": r.event_id,
                "team_id": r.team_id,
                "score": r.score,
                "is_anomaly": r.is_anomaly,
                "reason": r.reason,
                "threshold": r.threshold,
            }
            for r in results
        ]
    )


@app.post("/forecast/predict")
async def predict_spend(req: ForecastRequest) -> ForecastResponse:
    """Forecast future AI spend.

    Args:
        req: Historical daily spend and forecast horizon.

    Returns:
        List of forecast points with confidence intervals.
    """
    predictor = _init_predictor()
    predictor.fit(req.daily_spend)
    forecasts = predictor.predict(req.horizon_days)

    return ForecastResponse(
        points=[
            {
                "date": f.date,
                "predicted": f.predicted,
                "upper_bound": f.upper_bound,
                "lower_bound": f.lower_bound,
            }
            for f in forecasts
        ]
    )


@app.post("/cache/store")
async def cache_store(req: CacheStoreRequest) -> Dict[str, str]:
    """Store a prompt-response pair in the cache.

    Args:
        req: Prompt, response, model, and cost.

    Returns:
        Status dict.
    """
    cache = _init_cache()
    cache.store(
        prompt=req.prompt,
        response=req.response,
        model=req.model,
        cost_usd=req.cost_usd,
    )
    return {"status": "stored"}


@app.post("/cache/retrieve")
async def cache_retrieve(req: CacheRetrieveRequest) -> Dict[str, Any]:
    """Retrieve a cached response by prompt similarity.

    Falls back to exact hash match if embeddings are not available.

    Args:
        req: Prompt text and similarity threshold.

    Returns:
        Cached entry dict or empty dict on miss.
    """
    cache = _init_cache()
    entry = cache.retrieve(req.prompt, threshold=req.threshold)

    if entry is None:
        return {}

    return {
        "prompt_hash": entry.prompt_hash,
        "response": entry.response,
        "model": entry.model,
        "cost_usd": entry.cost_usd,
        "hit_count": entry.hit_count,
        "created_at": entry.created_at.isoformat(),
    }


@app.get("/health")
async def health() -> Dict[str, str]:
    """Health check endpoint."""
    return {"status": "healthy"}

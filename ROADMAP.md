# ABACUS-AI: Technical Blueprint

## System Overview

ABACUS-AI extends the ABACUS architecture ([arXiv:2501.14753](https://arxiv.org/abs/2501.14753)) to unify **cloud infrastructure cost optimization** and **AI/LLM cost governance** under a single budget enforcement engine.

The key insight: companies running AI workloads on public clouds see two entirely separate billings — infrastructure (AWS/GCP/Azure) and LLM API calls (OpenAI/Anthropic/Gemini) — with no unified budget enforcement or cross-domain visibility.

### Capability Matrix

| Capability | Traditional FinOps | LLM Observability Tools | ABACUS-AI |
|---|---|---|---|
| Cloud cost tracking | Yes | No | Yes |
| LLM API cost tracking | No | Yes | Yes |
| Unified budget enforcement | No | No | Yes |
| Adaptive model routing | No | No | Yes |
| AI spend forecasting | No | No | Yes |
| Team-level chargeback (cloud + AI) | Partial | No | Yes |

---

## Architecture

```
┌─────────────────────────────────────────────────┐
│              ABACUS-AI Platform                  │
├─────────────────────────────────────────────────┤
│                                                  │
│  ┌─────────────┐  ┌──────────────────────────┐  │
│  │  Unified     │  │  Budget Allocation       │  │
│  │  Cost        │  │  Engine                  │  │
│  │  Dashboard   │  │  (ABACUS CRB Algorithm)  │  │
│  └──────┬───────┘  └──────────┬───────────────┘  │
│         │                     │                   │
│  ┌──────▼─────────────────────▼───────────────┐  │
│  │         FinOps Lifecycle                    │  │
│  │   Inform → Optimize → Operate               │  │
│  └──────────────────┬─────────────────────────┘  │
│                     │                             │
│  ┌──────────────────▼─────────────────────────┐  │
│  │       ABACUS Core + AI Extensions           │  │
│  │  ┌─────────┐ ┌──────────┐ ┌─────────────┐ │  │
│  │  │Historical│ │Cost Eval.│ │Budget       │ │  │
│  │  │Spend     │ │Engine +  │ │Enforcer     │ │  │
│  │  │Monitor   │ │ML Layer  │ │+ Adaptive   │ │  │
│  │  └─────────┘ └──────────┘ │Routing       │ │  │
│  │                           └─────────────┘ │  │
│  │  ┌─────────┐ ┌──────────┐ ┌─────────────┐ │  │
│  │  │Alerting │ │IaC Cost  │ │Multi-Agent  │ │  │
│  │  │Engine   │ │Estimator │ │Orchestrator │ │  │
│  │  └─────────┘ └──────────┘ └─────────────┘ │  │
│  └───────────────────────────────────────────┘  │
│                     │                             │
│  ┌──────────────────▼─────────────────────────┐  │
│  │         Data Ingestion Layer                │
│  │  ┌────────┐ ┌──────┐ ┌────────┐ ┌───────┐ │  │
│  │  │AWS     │ │GCP   │ │Azure   │ │LLM    │ │  │
│  │  │Billing │ │Billing│ │Billing │ │APIs   │ │  │
│  │  └────────┘ └──────┘ └────────┘ └───────┘ │  │
│  │  ┌────────┐ ┌──────┐ ┌────────┐ ┌───────┐ │  │
│  │  │OpenAI │ │Anthropic│ │Gemini │ │GPU/   │ │  │
│  │  │        │ │        │ │       │ │Inference│ │ │  │
│  │  └────────┘ └──────┘ └────────┘ └───────┘ │  │
│  └───────────────────────────────────────────┘  │
└─────────────────────────────────────────────────┘
```

---

## Core Components

### 1. Budget Allocation Engine

The core ABACUS algorithm:

```
CRB = min(Σ HC_i × (1+G) × (1-C) × (1+V), AB)

Where:
  CRB  = Cloud Resource Budget
  HC_i = Historical Cloud Spend for service i
  G    = Projected Growth Factor
  C    = Cost Control Factor
  V    = Variability Factor (coefficient of variation of historical spend)
  AB   = Available Budget
```

Extended to unified budgets:

```
UCRB = min(Σ (HC_cloud_i + HC_llm_j) × (1+G) × (1-C) × (1+V), UAB)
```

### 2. Adaptive Model Routing

Integrated with LiteLLM as the policy/optimization layer on top of its proxy.

LiteLLM handles the *how* (making API calls, parsing responses, retries). ABACUS-AI handles the *which* and *when* (which model, when to switch, when to block).

| Feature | LiteLLM Built-in | ABACUS-AI Routing |
|---|---|---|
| Fallback on failure | Yes | Yes |
| Weighted load balancing | Yes | Yes |
| Cost-per-request optimization | No | Yes (bandit algorithm) |
| Budget-aware routing | No | Yes (stops routing when budget exhausted) |
| Cost-performance scoring | No | Yes (routes simple prompts to cheap models) |
| Multi-agent negotiation | No | Yes (cross-team/cloud negotiation) |

**Algorithm:**
1. Scores each available model on cost, latency, and capability match
2. Uses a multi-armed bandit algorithm to learn optimal routing over time
3. Enforces budget gates — stops routing when team/model budget is exhausted
4. Falls back to cheaper models when SLA permits

### 3. Anomaly Detection

Isolation Forest model features:
- Tokens per minute (per team/model)
- Cost per session
- Prompt length distribution
- Request frequency patterns
- Cross-model cost variance

### 4. Smart Caching

Semantic cache using embeddings + TTL-based eviction for repeated prompts. Reduces redundant LLM API calls.

---

## Data Model

```
Budget {
  id, team_id, type (cloud|llm|unified), amount, period
}

SpendEvent {
  id, timestamp, team_id, source (aws|gcp|azure|openai|anthropic|gemini)
  resource_type, cost, tags {model, feature, environment}
}

Breach {
  id, budget_id, threshold, spend, action_taken, timestamp
}

RoutingDecision {
  id, request_id, prompt_complexity, selected_model, cost, latency, reason
}
```

---

## Technology Stack

| Layer | Technology |
|---|---|
| Backend | Go (core engine), Python (ML components) |
| Frontend | React + D3.js |
| Storage | PostgreSQL (metadata), TimescaleDB (time-series spend data) |
| Message Queue | NATS / Redis Streams |
| Ingestion | OpenTelemetry for distributed tracing |
| Policy Engine | Open Policy Agent (OPA) |
| LLM Proxy | LiteLLM (integration point) |
| Containerization | Docker + Kubernetes |

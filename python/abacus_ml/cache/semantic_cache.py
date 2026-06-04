"""Semantic caching for LLM responses.

Uses SHA-256 hash-based exact matching as fallback, with optional
embedding-based semantic similarity using sentence-transformers.
"""

from __future__ import annotations

import hashlib
import logging
from collections import OrderedDict
from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
from typing import List, Optional

import numpy as np

logger = logging.getLogger(__name__)


@dataclass
class CacheEntry:
    """A single cached response."""

    key: str  # SHA-256 hash of the prompt text
    prompt_hash: str  # SHA-256 hash of the raw prompt text
    embedding_hash: str  # SHA-256 hash of the embedding vector
    response: str  # cached LLM response
    model: str  # model that produced the response
    cost_usd: float  # cost of the original request
    created_at: datetime
    ttl: timedelta  # time-to-live for this entry
    hit_count: int = 0  # number of cache hits
    embedding: Optional[List[float]] = None  # embedding vector (optional)


class SemanticCache:
    """Cache with exact hash matching and optional embedding-based semantic search.

    Exact hash matching is always available. When sentence-transformers is
    installed and an embedding model is configured, semantic similarity
    retrieval is also supported.

    Embedding vectors are lazily loaded on first use to avoid startup delays.
    """

    DEFAULT_EMBEDDING_MODEL = "all-MiniLM-L6-v2"
    DEFAULT_SIMILARITY_THRESHOLD = 0.85
    EMBEDDING_DIM = 384  # all-MiniLM-L6-v2 output dimension

    def __init__(
        self,
        default_ttl: timedelta = timedelta(hours=24),
        max_entries: int = 10000,
        similarity_threshold: float = 0.85,
        embedding_model: Optional[str] = "all-MiniLM-L6-v2",
    ) -> None:
        """Initialize the semantic cache.

        Args:
            default_ttl: Default time-to-live for cache entries.
            max_entries: Maximum number of entries in the cache.
            similarity_threshold: Minimum cosine similarity for a semantic
                match. Only used when embeddings are available.
            embedding_model: HuggingFace model name for sentence-transformers
                (e.g. "all-MiniLM-L6-v2"). Set to None to disable embeddings.
        """
        self.default_ttl = default_ttl
        self.max_entries = max_entries
        self.similarity_threshold = similarity_threshold
        self.embedding_model_name = embedding_model
        self._cache: OrderedDict[str, CacheEntry] = OrderedDict()
        self._total_hits = 0
        self._total_misses = 0
        self._embedding_model: Any = None
        self._embedding_available = False

    @staticmethod
    def _hash(text: str) -> str:
        """Compute SHA-256 hash of text."""
        return hashlib.sha256(text.encode("utf-8")).hexdigest()

    def _embed(self, text: str) -> Optional[List[float]]:
        """Generate an embedding vector for the given text.

        Uses sentence-transformers with lazy loading. If the model is not
        installed or fails to load, returns None (graceful degradation).

        Args:
            text: The text to embed.

        Returns:
            Embedding vector as a list of floats, or None if unavailable.
        """
        if self._embedding_model is not None:
            # Already loaded
            try:
                import torch

                with torch.no_grad():
                    embedding = self._embedding_model.encode(
                        text, convert_to_numpy=True
                    )
                return embedding.tolist()
            except Exception as exc:  # noqa: BLE001
                logger.warning("Embedding generation failed: %s", exc)
                self._embedding_available = False
                return None

        if not self.embedding_model_name:
            return None

        try:
            from sentence_transformers import SentenceTransformer

            logger.info(
                "Loading embedding model: %s (may take a moment on first use)",
                self.embedding_model_name,
            )
            self._embedding_model = SentenceTransformer(self.embedding_model_name)
            self._embedding_available = True

            import torch

            with torch.no_grad():
                embedding = self._embedding_model.encode(
                    text, convert_to_numpy=True
                )
            return embedding.tolist()
        except ImportError:
            logger.warning(
                "sentence-transformers not available. "
                "Semantic cache will fall back to hash-based matching."
            )
            self._embedding_available = False
            return None
        except Exception as exc:  # noqa: BLE001
            logger.warning("Failed to load embedding model: %s", exc)
            self._embedding_available = False
            return None

    @staticmethod
    def _cosine_similarity(a: List[float], b: List[float]) -> float:
        """Compute cosine similarity between two vectors.

        Args:
            a: First vector.
            b: Second vector.

        Returns:
            Cosine similarity in [0, 1].
        """
        if not a or not b:
            return 0.0

        a_arr = np.array(a, dtype=np.float64)
        b_arr = np.array(b, dtype=np.float64)

        norm_a = np.linalg.norm(a_arr)
        norm_b = np.linalg.norm(b_arr)

        if norm_a == 0 or norm_b == 0:
            return 0.0

        return float(np.dot(a_arr, b_arr) / (norm_a * norm_b))

    def store(
        self,
        prompt: str,
        response: str,
        model: str,
        cost_usd: float,
        embedding: Optional[List[float]] = None,
        ttl: Optional[timedelta] = None,
    ) -> None:
        """Store a response in the cache.

        Args:
            prompt: The raw prompt text.
            response: The LLM response to cache.
            model: The model that generated the response.
            cost_usd: The cost of the original request.
            embedding: Optional embedding vector. If not provided and the cache
                has an embedding model configured, one will be generated.
            ttl: Optional TTL override (defaults to self.default_ttl).
        """
        key = self._hash(prompt)
        prompt_hash = self._hash(prompt)
        embedding_hash = (
            self._hash(str(embedding)) if embedding else self._hash("uncomputed")
        )

        # Generate embedding if not provided and model is available
        stored_embedding = embedding
        if stored_embedding is None and self.embedding_model_name:
            stored_embedding = self._embed(prompt)
            if stored_embedding:
                embedding_hash = self._hash(str(stored_embedding))

        entry = CacheEntry(
            key=key,
            prompt_hash=prompt_hash,
            embedding_hash=embedding_hash,
            response=response,
            model=model,
            cost_usd=cost_usd,
            created_at=datetime.now(timezone.utc),
            ttl=ttl or self.default_ttl,
            embedding=stored_embedding,
        )

        # If key already exists, update it and move to end (MRU)
        if key in self._cache:
            self._cache.move_to_end(key)

        self._cache[key] = entry

        # Evict oldest entries if over max
        while len(self._cache) > self.max_entries:
            self._cache.popitem(last=False)
            logger.debug("Evicted oldest cache entry (max_entries=%d)", self.max_entries)

        logger.debug("Cached response for prompt hash %s (model=%s)", key[:8], model)

    def retrieve(
        self,
        prompt: str,
        embedding: Optional[List[float]] = None,
        threshold: Optional[float] = None,
    ) -> Optional[CacheEntry]:
        """Look up a cached response.

        Tries semantic similarity first (if embeddings available), then
        falls back to exact hash match.

        Args:
            prompt: The raw prompt text to look up.
            embedding: Optional pre-computed embedding vector. If not provided
                and the cache has an embedding model, one will be generated.
            threshold: Minimum cosine similarity for a semantic match.
                Defaults to self.similarity_threshold.

        Returns:
            CacheEntry if found and not expired, None otherwise.
        """
        if threshold is None:
            threshold = self.similarity_threshold

        # Try semantic similarity first if embeddings available
        if self._embedding_available:
            query_embedding = embedding if embedding else self._embed(prompt)
            if query_embedding is not None:
                best_entry: Optional[CacheEntry] = None
                best_score = 0.0

                for entry in self._cache.values():
                    if entry.embedding is None:
                        continue
                    if datetime.now(timezone.utc) - entry.created_at > entry.ttl:
                        continue

                    score = self._cosine_similarity(query_embedding, entry.embedding)
                    if score >= threshold and score > best_score:
                        best_score = score
                        best_entry = entry

                if best_entry is not None:
                    best_entry.hit_count += 1
                    self._cache.move_to_end(best_entry.key)
                    self._total_hits += 1
                    logger.debug(
                        "Semantic cache hit (score=%.4f, threshold=%.4f)",
                        best_score,
                        threshold,
                    )
                    return best_entry

        # Fall back to exact hash match
        key = self._hash(prompt)
        entry = self._cache.get(key)

        if entry is None:
            self._total_misses += 1
            return None

        # Check TTL
        if datetime.now(timezone.utc) - entry.created_at > entry.ttl:
            del self._cache[key]
            self._total_misses += 1
            logger.debug("Cache entry %s expired", key[:8])
            return None

        # Cache hit
        entry.hit_count += 1
        self._cache.move_to_end(key)
        self._total_hits += 1
        return entry

    def store_with_embedding(
        self,
        prompt: str,
        embedding: List[float],
        response: str,
        model: str,
        cost_usd: float,
        ttl: Optional[timedelta] = None,
    ) -> None:
        """Store a response with a pre-computed embedding.

        Useful when embeddings are computed externally.

        Args:
            prompt: The raw prompt text.
            embedding: Pre-computed embedding vector.
            response: The LLM response to cache.
            model: The model that generated the response.
            cost_usd: The cost of the original request.
            ttl: Optional TTL override (defaults to self.default_ttl).
        """
        self.store(
            prompt=prompt,
            response=response,
            model=model,
            cost_usd=cost_usd,
            embedding=embedding,
            ttl=ttl,
        )

    def retrieve_with_embedding(
        self,
        prompt: str,
        embedding: List[float],
        threshold: Optional[float] = None,
    ) -> Optional[CacheEntry]:
        """Retrieve a cached response using a pre-computed embedding.

        Uses cosine similarity between the query embedding and stored
        embeddings. Falls back to exact hash match if no semantic match
        is found.

        Args:
            prompt: The raw prompt text (used for hash fallback).
            embedding: Pre-computed query embedding vector.
            threshold: Minimum cosine similarity. Defaults to
                self.similarity_threshold.

        Returns:
            CacheEntry if found and not expired, None otherwise.
        """
        if threshold is None:
            threshold = self.similarity_threshold

        best_entry: Optional[CacheEntry] = None
        best_score = 0.0

        for entry in self._cache.values():
            if entry.embedding is None:
                continue
            if datetime.now(timezone.utc) - entry.created_at > entry.ttl:
                continue

            score = self._cosine_similarity(embedding, entry.embedding)
            if score >= threshold and score > best_score:
                best_score = score
                best_entry = entry

        if best_entry is not None:
            best_entry.hit_count += 1
            self._cache.move_to_end(best_entry.key)
            self._total_hits += 1
            return best_entry

        # Fall back to exact hash match
        return self.retrieve(prompt, threshold=threshold)

    def evict_expired(self) -> int:
        """Remove all expired entries. Returns count removed."""
        now = datetime.now(timezone.utc)
        expired_keys = [
            key
            for key, entry in self._cache.items()
            if now - entry.created_at > entry.ttl
        ]
        for key in expired_keys:
            del self._cache[key]
        if expired_keys:
            logger.info("Evicted %d expired cache entries", len(expired_keys))
        return len(expired_keys)

    def stats(self) -> dict:
        """Return cache statistics.

        Returns:
            Dict with cache_size, total_entries, total_hits, total_misses,
            hit_rate, and memory_usage_estimate.
        """
        total_lookups = self._total_hits + self._total_misses
        hit_rate = (
            self._total_hits / total_lookups if total_lookups > 0 else 0.0
        )
        total_cost_saved = sum(
            entry.cost_usd * entry.hit_count for entry in self._cache.values()
        )

        return {
            "cache_size": len(self._cache),
            "max_entries": self.max_entries,
            "total_entries": len(self._cache),
            "total_hits": self._total_hits,
            "total_misses": self._total_misses,
            "hit_rate": round(hit_rate, 4),
            "total_cost_saved_usd": round(total_cost_saved, 4),
            "avg_hit_count": round(
                sum(e.hit_count for e in self._cache.values()) / max(len(self._cache), 1),
                2,
            ),
        }

    def clear(self) -> None:
        """Clear all cache entries."""
        self._cache.clear()
        logger.info("Cache cleared")

    def __len__(self) -> int:
        """Return the number of entries in the cache."""
        return len(self._cache)

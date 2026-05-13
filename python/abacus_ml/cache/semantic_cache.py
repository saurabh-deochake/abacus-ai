"""Semantic caching for LLM responses.

Sprint 1 uses in-memory dict with SHA-256 hash-based similarity lookup.
Real embedding computation deferred to Sprint 2 (sentence-transformers).
"""

from __future__ import annotations

import hashlib
import logging
from collections import OrderedDict
from dataclasses import dataclass, field
from datetime import datetime, timedelta, timezone
from typing import List, Optional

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


class SemanticCache:
    """Cache that matches on SHA-256 hash of prompt text with TTL eviction.

    Sprint 1 limitation: uses exact SHA-256 hash matching, not true
    semantic similarity. Real embedding-based similarity search is
    deferred to Sprint 2.
    """

    def __init__(
        self,
        default_ttl: timedelta = timedelta(hours=24),
        max_entries: int = 10000,
        similarity_threshold: float = 0.92,
        embedding_model: str = "all-MiniLM-L6-v2",
    ) -> None:
        """Initialize the semantic cache.

        Args:
            default_ttl: Default time-to-live for cache entries.
            max_entries: Maximum number of entries in the cache.
            similarity_threshold: Not used in Sprint 1 (exact hash match only).
            embedding_model: Not used in Sprint 1 (hash-based only).
        """
        self.default_ttl = default_ttl
        self.max_entries = max_entries
        self.similarity_threshold = similarity_threshold
        self._cache: OrderedDict[str, CacheEntry] = OrderedDict()
        self._total_hits = 0
        self._total_misses = 0

    @staticmethod
    def _hash(text: str) -> str:
        """Compute SHA-256 hash of text."""
        return hashlib.sha256(text.encode("utf-8")).hexdigest()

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
            embedding: Optional embedding vector (Sprint 2 feature).
            ttl: Optional TTL override (defaults to self.default_ttl).
        """
        key = self._hash(prompt)
        prompt_hash = self._hash(prompt)
        embedding_hash = (
            self._hash(str(embedding)) if embedding else self._hash("uncomputed")
        )

        entry = CacheEntry(
            key=key,
            prompt_hash=prompt_hash,
            embedding_hash=embedding_hash,
            response=response,
            model=model,
            cost_usd=cost_usd,
            created_at=datetime.now(timezone.utc),
            ttl=ttl or self.default_ttl,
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
        """Look up a cached response by exact prompt hash match.

        Sprint 1: Only exact hash matching is supported. True semantic
        similarity search is deferred to Sprint 2.

        Args:
            prompt: The raw prompt text to look up.
            embedding: Optional embedding vector (Sprint 2 feature).
            threshold: Not used in Sprint 1.

        Returns:
            CacheEntry if found and not expired, None otherwise.
        """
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
        self._cache.move_to_end(key)  # MRU
        self._total_hits += 1
        return entry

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

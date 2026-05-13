"""Tests for the semantic cache."""

from __future__ import annotations

import time
from datetime import datetime, timedelta, timezone

import pytest

from abacus_ml.cache.semantic_cache import CacheEntry, SemanticCache


class TestSemanticCacheInit:
    """Test SemanticCache initialization."""

    def test_default_params(self):
        cache = SemanticCache()
        assert cache.default_ttl == timedelta(hours=24)
        assert cache.max_entries == 10000
        assert cache.similarity_threshold == 0.92

    def test_custom_params(self):
        cache = SemanticCache(
            default_ttl=timedelta(hours=1),
            max_entries=5000,
            similarity_threshold=0.95,
        )
        assert cache.default_ttl == timedelta(hours=1)
        assert cache.max_entries == 5000
        assert cache.similarity_threshold == 0.95


class TestSemanticCacheStore:
    """Test cache store operations."""

    def test_store_basic(self):
        cache = SemanticCache()
        cache.store(
            prompt="What is AI?",
            response="AI is artificial intelligence.",
            model="gpt-4",
            cost_usd=0.05,
        )
        assert len(cache) == 1

    def test_store_with_embedding(self):
        cache = SemanticCache()
        embedding = [0.1, 0.2, 0.3]
        cache.store(
            prompt="What is AI?",
            response="AI is artificial intelligence.",
            model="gpt-4",
            cost_usd=0.05,
            embedding=embedding,
        )
        assert len(cache) == 1

    def test_store_with_custom_ttl(self):
        cache = SemanticCache(default_ttl=timedelta(hours=24))
        cache.store(
            prompt="test",
            response="response",
            model="gpt-4",
            cost_usd=0.01,
            ttl=timedelta(minutes=30),
        )
        entry = cache._cache[cache._hash("test")]
        assert entry.ttl == timedelta(minutes=30)

    def test_store_overwrites_existing(self):
        cache = SemanticCache()
        cache.store(
            prompt="What is AI?",
            response="AI is artificial intelligence.",
            model="gpt-4",
            cost_usd=0.05,
        )
        cache.store(
            prompt="What is AI?",
            response="AI stands for artificial intelligence.",
            model="gpt-4-turbo",
            cost_usd=0.03,
        )
        assert len(cache) == 1
        entry = cache._cache[cache._hash("What is AI?")]
        assert entry.model == "gpt-4-turbo"
        assert entry.cost_usd == 0.03

    def test_store_enforces_max_entries(self):
        cache = SemanticCache(max_entries=3)
        for i in range(5):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01,
            )
        assert len(cache) == 3
        # Oldest entries should be evicted
        assert "prompt 0" not in cache._cache
        assert "prompt 1" not in cache._cache
        assert "prompt 2" in cache._cache
        assert "prompt 3" in cache._cache
        assert "prompt 4" in cache._cache


class TestSemanticCacheRetrieve:
    """Test cache retrieve operations."""

    def test_retrieve_hit(self):
        cache = SemanticCache()
        cache.store(
            prompt="What is AI?",
            response="AI is artificial intelligence.",
            model="gpt-4",
            cost_usd=0.05,
        )
        entry = cache.retrieve("What is AI?")
        assert entry is not None
        assert entry.response == "AI is artificial intelligence."
        assert entry.model == "gpt-4"
        assert entry.hit_count == 1

    def test_retrieve_miss(self):
        cache = SemanticCache()
        entry = cache.retrieve("unknown prompt")
        assert entry is None

    def test_retrieve_expired(self):
        cache = SemanticCache(default_ttl=timedelta(seconds=1))
        cache.store(
            prompt="test",
            response="response",
            model="gpt-4",
            cost_usd=0.01,
        )
        time.sleep(1.1)
        entry = cache.retrieve("test")
        assert entry is None

    def test_retrieve_with_embedding(self):
        cache = SemanticCache()
        embedding = [0.1, 0.2, 0.3]
        cache.store(
            prompt="What is AI?",
            response="AI is artificial intelligence.",
            model="gpt-4",
            cost_usd=0.05,
            embedding=embedding,
        )
        entry = cache.retrieve("What is AI?", embedding=embedding)
        assert entry is not None


class TestSemanticCacheEviction:
    """Test cache eviction operations."""

    def test_evict_expired(self):
        cache = SemanticCache(default_ttl=timedelta(seconds=1))
        cache.store(prompt="a", response="1", model="m", cost_usd=0.01)
        cache.store(prompt="b", response="2", model="m", cost_usd=0.01)
        cache.store(prompt="c", response="3", model="m", cost_usd=0.01)

        time.sleep(1.1)
        removed = cache.evict_expired()
        assert removed == 3
        assert len(cache) == 0

    def test_evict_expired_partial(self):
        cache = SemanticCache()
        # Fresh entry
        cache.store(prompt="a", response="1", model="m", cost_usd=0.01)
        # Expired entry (custom TTL)
        cache.store(
            prompt="b",
            response="2",
            model="m",
            cost_usd=0.01,
            ttl=timedelta(seconds=1),
        )

        time.sleep(1.1)
        removed = cache.evict_expired()
        assert removed == 1
        assert len(cache) == 1

    def test_evict_expired_noop(self):
        cache = SemanticCache()
        cache.store(prompt="a", response="1", model="m", cost_usd=0.01)
        removed = cache.evict_expired()
        assert removed == 0


class TestSemanticCacheStats:
    """Test cache statistics."""

    def test_empty_stats(self):
        cache = SemanticCache()
        stats = cache.stats()
        assert stats["cache_size"] == 0
        assert stats["total_hits"] == 0
        assert stats["total_misses"] == 0
        assert stats["hit_rate"] == 0.0

    def test_stats_with_hits_and_misses(self):
        cache = SemanticCache()
        cache.store(prompt="a", response="1", model="m", cost_usd=0.05)
        cache.store(prompt="b", response="2", model="m", cost_usd=0.10)

        # 2 hits, 3 misses
        cache.retrieve("a")
        cache.retrieve("b")
        cache.retrieve("a")
        cache.retrieve("unknown1")
        cache.retrieve("unknown2")

        stats = cache.stats()
        assert stats["total_hits"] == 3
        assert stats["total_misses"] == 2
        assert stats["hit_rate"] == 0.6
        assert stats["cache_size"] == 2
        assert stats["total_cost_saved_usd"] == 0.15  # 0.05 * 2 hits

    def test_stats_with_hit_counts(self):
        cache = SemanticCache()
        cache.store(prompt="a", response="1", model="m", cost_usd=0.10)
        cache.retrieve("a")
        cache.retrieve("a")
        cache.retrieve("a")

        stats = cache.stats()
        entry = cache._cache[cache._hash("a")]
        assert entry.hit_count == 3
        assert stats["avg_hit_count"] == 3.0


class TestSemanticCacheClear:
    """Test cache clear operation."""

    def test_clear(self):
        cache = SemanticCache()
        cache.store(prompt="a", response="1", model="m", cost_usd=0.01)
        cache.store(prompt="b", response="2", model="m", cost_usd=0.01)
        cache.clear()
        assert len(cache) == 0


class TestCacheEntry:
    """Test CacheEntry dataclass."""

    def test_defaults(self):
        entry = CacheEntry(
            key="abc123",
            prompt_hash="def456",
            embedding_hash="ghi789",
            response="Hello",
            model="gpt-4",
            cost_usd=0.05,
            created_at=datetime.now(timezone.utc),
            ttl=timedelta(hours=24),
        )
        assert entry.hit_count == 0

    def test_with_hit_count(self):
        entry = CacheEntry(
            key="abc123",
            prompt_hash="def456",
            embedding_hash="ghi789",
            response="Hello",
            model="gpt-4",
            cost_usd=0.05,
            created_at=datetime.now(timezone.utc),
            ttl=timedelta(hours=24),
            hit_count=5,
        )
        assert entry.hit_count == 5

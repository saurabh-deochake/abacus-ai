"""Integration tests for semantic cache with real prompt/response data."""

from __future__ import annotations

import time
from datetime import timedelta

from abacus_ml.cache.semantic_cache import SemanticCache


class TestSemanticCacheIntegration:
    """Integration tests for semantic cache operations."""

    def test_store_and_retrieve_exact_match(self):
        """Store a response and retrieve it with exact prompt match."""
        cache = SemanticCache()

        prompts_responses = [
            ("What is machine learning?", "Machine learning is a subset of AI..."),
            ("How does backpropagation work?", "Backpropagation computes gradients..."),
            ("What is a neural network?", "A neural network is a computing system..."),
        ]

        # Store all responses
        for prompt, response in prompts_responses:
            cache.store(
                prompt=prompt,
                response=response,
                model="gpt-4",
                cost_usd=0.05,
            )

        assert len(cache) == 3

        # Retrieve each one
        for prompt, expected_response in prompts_responses:
            entry = cache.retrieve(prompt)
            assert entry is not None, f"Cache miss for prompt: {prompt}"
            assert entry.response == expected_response
            assert entry.model == "gpt-4"
            assert entry.hit_count == 1

    def test_cache_miss_for_unknown_prompt(self):
        """Unknown prompts should return None."""
        cache = SemanticCache()

        cache.store(
            prompt="known prompt",
            response="known response",
            model="gpt-4",
            cost_usd=0.01,
        )

        entry = cache.retrieve("completely unknown prompt")
        assert entry is None

    def test_ttl_eviction(self):
        """Entries should expire after their TTL."""
        cache = SemanticCache(default_ttl=timedelta(seconds=2))

        cache.store(
            prompt="expiring prompt",
            response="expiring response",
            model="gpt-4",
            cost_usd=0.01,
        )

        # Should be found immediately
        entry = cache.retrieve("expiring prompt")
        assert entry is not None

        # Wait for TTL to expire
        time.sleep(2.5)

        # Should be expired
        entry = cache.retrieve("expiring prompt")
        assert entry is None

    def test_ttl_eviction_with_custom_ttl(self):
        """Custom TTL should override default TTL."""
        cache = SemanticCache(default_ttl=timedelta(hours=1))

        cache.store(
            prompt="short-lived",
            response="short response",
            model="gpt-4",
            cost_usd=0.01,
            ttl=timedelta(seconds=1),
        )

        time.sleep(1.5)

        entry = cache.retrieve("short-lived")
        assert entry is None

    def test_max_entries_eviction(self):
        """Oldest entries should be evicted when max_entries is reached."""
        cache = SemanticCache(max_entries=5)

        # Store more entries than max
        for i in range(10):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01,
            )

        assert len(cache) == 5

        # Oldest entries should be evicted
        assert cache.retrieve("prompt 0") is None
        assert cache.retrieve("prompt 1") is None
        assert cache.retrieve("prompt 2") is None

        # Newest entries should still be there
        assert cache.retrieve("prompt 7") is not None
        assert cache.retrieve("prompt 8") is not None
        assert cache.retrieve("prompt 9") is not None

    def test_hit_count_increments(self):
        """Hit count should increment on each cache hit."""
        cache = SemanticCache()

        cache.store(
            prompt="frequently accessed",
            response="frequent response",
            model="gpt-4",
            cost_usd=0.05,
        )

        for _ in range(5):
            cache.retrieve("frequently accessed")

        entry = cache.retrieve("frequently accessed")
        assert entry is not None
        assert entry.hit_count == 6  # 5 retrievals + 1 in the last call

    def test_stats_accuracy(self):
        """Cache statistics should accurately reflect operations."""
        cache = SemanticCache()

        # Store entries
        for i in range(3):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01 * (i + 1),
            )

        # 4 hits, 3 misses
        for _ in range(4):
            cache.retrieve("prompt 0")
        for _ in range(3):
            cache.retrieve("unknown")

        stats = cache.stats()

        assert stats["cache_size"] == 3
        assert stats["total_hits"] == 4
        assert stats["total_misses"] == 3
        assert stats["hit_rate"] == 4 / 7
        assert stats["total_cost_saved_usd"] == 0.04  # 0.01 * 4 hits

    def test_retrieve_after_eviction_of_expired(self):
        """After evicting expired entries, they should not be retrievable."""
        cache = SemanticCache(default_ttl=timedelta(seconds=1))

        for i in range(3):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01,
            )

        time.sleep(1.5)

        # Evict expired
        removed = cache.evict_expired()
        assert removed == 3
        assert len(cache) == 0

        # All should be gone
        for i in range(3):
            entry = cache.retrieve(f"prompt {i}")
            assert entry is None

    def test_multiple_models_same_prompt(self):
        """Storing with same prompt but different model should overwrite."""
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
            model="gpt-3.5-turbo",
            cost_usd=0.02,
        )

        assert len(cache) == 1

        entry = cache.retrieve("What is AI?")
        assert entry is not None
        assert entry.model == "gpt-3.5-turbo"
        assert entry.cost_usd == 0.02

    def test_cache_clear(self):
        """Clear should remove all entries."""
        cache = SemanticCache()

        for i in range(5):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01,
            )

        assert len(cache) == 5

        cache.clear()

        assert len(cache) == 0

        # All should be misses
        for i in range(5):
            entry = cache.retrieve(f"prompt {i}")
            assert entry is None

    def test_retrieve_order_preserved_mru(self):
        """Most recently used entries should be at the end of the cache."""
        cache = SemanticCache()

        for i in range(5):
            cache.store(
                prompt=f"prompt {i}",
                response=f"response {i}",
                model="gpt-4",
                cost_usd=0.01,
            )

        # Access prompt 0 to make it MRU
        cache.retrieve("prompt 0")
        cache.retrieve("prompt 0")

        # prompt 0 should be last in the cache order
        last_key = list(cache._cache.keys())[-1]
        assert "prompt 0" in last_key

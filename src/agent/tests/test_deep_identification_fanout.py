"""Provider fan-out tests (T074) — contracts/agent-internal-contract.md §6.

Verifies bounded concurrency (`max_concurrency`), per-provider timeout ->
`timed_out`, and that one failing provider does not prevent the others
(or the overall pipeline) from reaching a result (partial success).
"""

import asyncio

import pytest

from app.models.requests import DeepIdentifyBounds, DeepProviderCatalogEntry
from app.models.responses import ProviderEvidence
from app.teams.deep_identification.graph import provider_fanout_node


def _bounds(max_concurrency=2, provider_timeout_s=1, max_providers=5) -> DeepIdentifyBounds:
    return DeepIdentifyBounds(
        max_providers=max_providers,
        max_concurrency=max_concurrency,
        provider_timeout_s=provider_timeout_s,
        total_timeout_s=60,
        recursion_limit=10,
    )


# Only Numista is automated today. Where a test needs two automated providers
# running side by side, the router's selection names Numista twice: the
# fan-out runs one task per selected name, so the second task stands in for a
# second provider and the results come back in the selection's order.


@pytest.mark.asyncio
async def test_fanout_includes_non_automatable_providers_even_if_not_selected(monkeypatch):
    catalog = [
        DeepProviderCatalogEntry(provider="ngc", automatable=False, link_out="https://www.ngccoin.com/verify/"),
    ]
    state = {
        "catalog": catalog,
        "bounds": _bounds(),
        "quick_evidence": None,
        "notes": "",
        "selected": [],  # router selected nothing automatable
        "skipped": [],
    }

    result = await provider_fanout_node(state, tools=None)

    providers_seen = {row.provider for row in result["evidence"]}
    assert providers_seen == {"ngc"}


@pytest.mark.asyncio
async def test_fanout_respects_max_concurrency(monkeypatch):
    concurrent = 0
    max_seen = 0
    lock = asyncio.Lock()

    async def fake_run(entry, tools, quick_evidence, notes, hypothesis=None):
        nonlocal concurrent, max_seen
        async with lock:
            concurrent += 1
            max_seen = max(max_seen, concurrent)
        await asyncio.sleep(0.05)
        async with lock:
            concurrent -= 1
        return ProviderEvidence(provider=entry.provider, status="no_match", automatable=True, call_count=1)

    import app.teams.deep_identification.graph as graph_module

    monkeypatch.setitem(graph_module._AUTOMATED_PROVIDER_NODES, "numista", fake_run)

    catalog = [DeepProviderCatalogEntry(provider="numista", automatable=True)]
    state = {
        "catalog": catalog,
        "bounds": _bounds(max_concurrency=1),
        "quick_evidence": None,
        "notes": "",
        "selected": ["numista", "numista"],
        "skipped": [],
    }

    result = await provider_fanout_node(state, tools=object())

    assert len(result["evidence"]) == 2
    assert max_seen == 1


@pytest.mark.asyncio
async def test_fanout_provider_timeout_yields_timed_out(monkeypatch):
    async def slow_run(entry, tools, quick_evidence, notes, hypothesis=None):
        await asyncio.sleep(10)
        return ProviderEvidence(provider=entry.provider, status="no_match", automatable=True)

    import app.teams.deep_identification.graph as graph_module

    monkeypatch.setitem(graph_module._AUTOMATED_PROVIDER_NODES, "numista", slow_run)

    catalog = [DeepProviderCatalogEntry(provider="numista", automatable=True)]
    state = {
        "catalog": catalog,
        "bounds": _bounds(provider_timeout_s=1),
        "quick_evidence": None,
        "notes": "",
        "selected": ["numista"],
        "skipped": [],
    }

    result = await provider_fanout_node(state, tools=object())

    assert result["evidence"][0].status == "timed_out"
    assert result["evidence"][0].error_kind == "timeout"


@pytest.mark.asyncio
async def test_fanout_one_failing_provider_does_not_block_others(monkeypatch):
    calls = 0

    async def first_fails_run(entry, tools, quick_evidence, notes, hypothesis=None):
        nonlocal calls
        calls += 1
        if calls == 1:
            raise RuntimeError("boom")
        return ProviderEvidence(provider=entry.provider, status="contributed", automatable=True, call_count=1)

    import app.teams.deep_identification.graph as graph_module

    monkeypatch.setitem(graph_module._AUTOMATED_PROVIDER_NODES, "numista", first_fails_run)

    catalog = [DeepProviderCatalogEntry(provider="numista", automatable=True)]
    state = {
        "catalog": catalog,
        "bounds": _bounds(),
        "quick_evidence": None,
        "notes": "",
        "selected": ["numista", "numista"],
        "skipped": [],
    }

    result = await provider_fanout_node(state, tools=object())

    assert [row.status for row in result["evidence"]] == ["failed", "contributed"]


@pytest.mark.asyncio
async def test_fanout_hung_provider_still_yields_already_completed_evidence(monkeypatch):
    """T036: a provider hung past its timeout must not strand the evidence
    other providers already produced — the timed-out row is typed and the
    completed provider's contribution survives (incremental on_result)."""
    calls = 0

    async def first_hangs_run(entry, tools, quick_evidence, notes, hypothesis=None):
        nonlocal calls
        calls += 1
        if calls == 1:
            await asyncio.sleep(10)
        return ProviderEvidence(provider="numista", status="contributed", automatable=True, call_count=1)

    import app.teams.deep_identification.graph as graph_module

    monkeypatch.setitem(graph_module._AUTOMATED_PROVIDER_NODES, "numista", first_hangs_run)

    accumulated: list = []
    catalog = [DeepProviderCatalogEntry(provider="numista", automatable=True)]
    state = {
        "catalog": catalog,
        "bounds": _bounds(provider_timeout_s=1, max_concurrency=2),
        "quick_evidence": None,
        "notes": "",
        "selected": ["numista", "numista"],
        "skipped": [],
    }

    result = await provider_fanout_node(state, tools=object(), on_result=lambda row: accumulated.append(row))

    assert [row.status for row in result["evidence"]] == ["timed_out", "contributed"]
    # The completed provider's evidence was accumulated incrementally, before
    # the hung task resolved.
    assert accumulated[0].status == "contributed"

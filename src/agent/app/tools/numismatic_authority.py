"""Helpers for normalizing catalog references."""

from __future__ import annotations


def normalize_candidate_references(raw_refs: list[dict] | None) -> list[dict]:
    """Normalize candidate references to the app's expected response schema."""
    refs = raw_refs or []
    normalized: list[dict] = []
    seen: set[tuple[str, str, str]] = set()

    for raw in refs:
        if not isinstance(raw, dict):
            continue

        catalog = str(raw.get("catalog", "")).strip().upper()
        volume = str(raw.get("volume", "")).strip()
        number = str(raw.get("number", "")).strip()
        uri = str(raw.get("uri", "")).strip()

        if not catalog or not number:
            continue

        key = (catalog, volume, number)
        if key in seen:
            continue
        seen.add(key)

        normalized.append(
            {
                "catalog": catalog,
                "volume": volume,
                "number": number,
                "uri": uri,
            }
        )

    return normalized

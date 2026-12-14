"""Deep-identification provider nodes (§6 of the internal contract).

Each module exposes a single `async def run(...) -> ProviderEvidence`
node. Automated nodes (numista) call `app/tools/provider_tools.py`
only, never the upstream directly. The non-automated node (ngc)
makes no network call at all — it always returns a typed
`not_automated` evidence row synchronously (FR-025).
"""

"""Shared source priority for interactive search."""
from .fallback_provider import FallbackSearchProvider
from .real_search import RealSearchProvider
from .scimaster_cli import SciMasterCLIProvider
from .scimaster_mcp import SciMasterMCPProvider


def create_search_provider(api_key=None, base_url=None):
    candidates = (
        SciMasterMCPProvider(api_key=api_key, base_url=base_url),
        RealSearchProvider(),
        SciMasterCLIProvider(),
    )
    available = [source for source in candidates if source.is_available()]
    return FallbackSearchProvider(available) if available else None

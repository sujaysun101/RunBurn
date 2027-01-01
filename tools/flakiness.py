"""GitHub Actions flakiness rate and wasted-retry cost calculator for RunBurn."""

from __future__ import annotations

from dataclasses import dataclass
from decimal import Decimal, ROUND_HALF_UP

RUNNER_RATE_USD = {
    "ubuntu-latest": Decimal("0.008"),
    "ubuntu-4-core": Decimal("0.016"),
    "windows-latest": Decimal("0.016"),
    "macos-latest": Decimal("0.080"),
}


@dataclass(frozen=True)
class FlakinessReport:
    flakiness_rate_pct: Decimal
    wasted_retry_minutes: Decimal
    wasted_retry_cost_usd: Decimal


def compute_flakiness_report(
    total_runs: int,
    retried_passes: int,
    avg_run_minutes: float | int | str,
    runner: str = "ubuntu-latest",
) -> FlakinessReport:
    """Compute exact flakiness % and estimated wasted runner cost from retry-to-pass runs."""
    if total_runs <= 0:
        raise ValueError("total_runs must be positive")
    if retried_passes < 0 or retried_passes > total_runs:
        raise ValueError("retried_passes must be between 0 and total_runs")
    if runner not in RUNNER_RATE_USD:
        raise ValueError(f"unsupported runner: {runner}")
    avg_min = Decimal(str(avg_run_minutes))
    if not avg_min.is_finite() or avg_min < 0:
        raise ValueError("avg_run_minutes must be finite and non-negative")

    rate_pct = (Decimal(retried_passes) / Decimal(total_runs) * Decimal("100")).quantize(
        Decimal("0.01"), rounding=ROUND_HALF_UP
    )
    wasted_min = (Decimal(retried_passes) * avg_min).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
    wasted_cost = (wasted_min * RUNNER_RATE_USD[runner]).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
    return FlakinessReport(
        flakiness_rate_pct=rate_pct,
        wasted_retry_minutes=wasted_min,
        wasted_retry_cost_usd=wasted_cost,
    )

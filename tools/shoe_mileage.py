"""Shoe mileage aggregation with strict distance validation for run logs."""

from __future__ import annotations

import math
from typing import Any, Mapping, Sequence


def validate_run_distance(distance_km: Any) -> float:
    """Validate that a logged run distance is a finite strictly positive number."""
    if isinstance(distance_km, bool) or not isinstance(distance_km, (int, float)):
        raise ValueError("distance_km must be a number")
    dist = float(distance_km)
    if not math.isfinite(dist) or dist <= 0:
        raise ValueError("distance_km must be greater than 0")
    return dist


def track_shoe_mileage(
    runs: Sequence[Mapping[str, Any]],
    retirement_km: float = 650.0,
) -> dict[str, Any]:
    """Total logged distance per shoe pair and flag pairs nearing retirement.

    Each run requires:
      - distance_km: finite float > 0
      - shoe: optional string (blank/None grouped under "unassigned")
    """
    if isinstance(retirement_km, bool) or not isinstance(retirement_km, (int, float)) or not math.isfinite(retirement_km) or retirement_km <= 0:
        raise ValueError("retirement_km must be a positive finite number")

    totals: dict[str, dict[str, Any]] = {}
    total_distance = 0.0

    for run in runs:
        dist = validate_run_distance(run.get("distance_km"))
        shoe = str(run.get("shoe") or "").strip() or "unassigned"
        if shoe not in totals:
            totals[shoe] = {"shoe": shoe, "distance_km": 0.0, "run_count": 0}
        totals[shoe]["distance_km"] += dist
        totals[shoe]["run_count"] += 1
        total_distance += dist

    shoes = []
    for entry in totals.values():
        km = round(entry["distance_km"], 3)
        pct = round((km / retirement_km) * 100.0, 1)
        is_unassigned = entry["shoe"] == "unassigned"
        status = (
            "unassigned"
            if is_unassigned
            else "retire"
            if km >= retirement_km
            else "warn"
            if km >= retirement_km * 0.8
            else "ok"
        )
        shoes.append(
            {
                "shoe": entry["shoe"],
                "distance_km": km,
                "run_count": entry["run_count"],
                "pct_of_retirement": None if is_unassigned else pct,
                "status": status,
            }
        )

    shoes.sort(key=lambda s: (-s["distance_km"], s["shoe"].lower()))
    return {
        "total_runs": len(runs),
        "total_distance_km": round(total_distance, 3),
        "retirement_km": float(retirement_km),
        "shoes": shoes,
        "alerts": [s["shoe"] for s in shoes if s["status"] in {"warn", "retire"}],
    }

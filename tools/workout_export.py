"""Formula-safe CSV export for workouts combining burn range, pace, and GPS drift."""
from __future__ import annotations

import csv
import io

from tools.burn import estimate_kcal, gps_sanity, pace_min_per_km


def csv_cell(value: object) -> str:
    """Prevent spreadsheet formula execution on untrusted labels."""
    text = "" if value is None else str(value)
    if text and text[0] in ("=", "+", "-", "@", "\t", "\r"):
        return "'" + text
    return text


def export_workouts_csv(workouts: list[dict]) -> str:
    """Export workout dicts to CSV with calorie uncertainty bands and GPS checks."""
    buf = io.StringIO()
    writer = csv.writer(buf, lineterminator="\n")
    writer.writerow([
        "date",
        "title",
        "distance_km",
        "duration_min",
        "pace_min_per_km",
        "kcal",
        "kcal_low",
        "kcal_high",
        "gps_status",
    ])
    for w in workouts:
        distance_km = float(w["distance_km"])
        seconds = float(w["duration_seconds"])
        weight_kg = float(w["weight_kg"])
        grade_pct = float(w.get("grade_pct", 0.0))
        kcal = estimate_kcal(weight_kg, distance_km, grade_pct)
        pace = pace_min_per_km(distance_km, seconds)
        gps_status = gps_sanity(distance_km, float(w.get("point_to_point_km", 0.0)))
        writer.writerow([
            csv_cell(w.get("date", "")),
            csv_cell(w.get("title", "")),
            f"{distance_km:.2f}",
            f"{seconds / 60.0:.2f}",
            f"{pace:.2f}",
            kcal["kcal"],
            kcal["low"],
            kcal["high"],
            gps_status,
        ])
    return buf.getvalue()

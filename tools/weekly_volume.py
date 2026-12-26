"""Aggregate weekly training volume with week-over-week delta."""
from dataclasses import dataclass
from datetime import date, timedelta

@dataclass(frozen=True)
class Session:
    day: date
    distance_km: float
    minutes: int

def week_start(day):
    return day - timedelta(days=day.weekday())  # Monday

def weekly_totals(sessions):
    out = {}
    for s in sessions:
        if s.distance_km < 0 or s.minutes < 0: raise ValueError("negative session value")
        k = week_start(s.day)
        cur = out.setdefault(k, {"distance_km": 0.0, "minutes": 0, "sessions": 0})
        cur["distance_km"] = round(cur["distance_km"] + s.distance_km, 2)
        cur["minutes"] += s.minutes; cur["sessions"] += 1
    return dict(sorted(out.items()))

def week_over_week(sessions):
    totals = weekly_totals(sessions)
    weeks = sorted(totals)
    rows = []
    for i, w in enumerate(weeks):
        cur = totals[w]["distance_km"]
        prev = totals[weeks[i-1]]["distance_km"] if i else None
        delta = round(cur - prev, 2) if prev is not None else None
        pct = round(100.0 * delta / prev, 2) if prev else None
        rows.append({"week": w.isoformat(), "distance_km": cur, "delta_km": delta, "delta_pct": pct})
    return rows

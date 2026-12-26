"""Pace zone calculator from minutes-per-mile pace."""

ZONES = [
    ("recovery", 0.0, 0.70),
    ("easy", 0.70, 0.82),
    ("tempo", 0.82, 0.92),
    ("threshold", 0.92, 1.02),
    ("interval", 1.02, 1.12),
    ("repetition", 1.12, float("inf")),
]

def pace_to_speed_mph(pace_min_per_mile):
    if pace_min_per_mile <= 0:
        raise ValueError("pace must be positive")
    return 60.0 / pace_min_per_mile

def zone_for_pace(pace_min_per_mile, threshold_pace):
    """Zone name for a pace relative to threshold pace (lower pace = faster)."""
    if pace_min_per_mile <= 0 or threshold_pace <= 0:
        raise ValueError("paces must be positive")
    ratio = pace_to_speed_mph(pace_min_per_mile) / pace_to_speed_mph(threshold_pace)
    for name, low, high in ZONES:
        if low <= ratio < high:
            return name
    return "repetition"

def zone_range(zone_name, threshold_pace):
    """(fastest, slowest) min/mile bounds for a zone at a threshold pace."""
    for name, low, high in ZONES:
        if name == zone_name:
            fastest = 60.0 / (pace_to_speed_mph(threshold_pace) * high) if high != float("inf") else 0.0
            slowest = 60.0 / (pace_to_speed_mph(threshold_pace) * low) if low > 0 else float("inf")
            return (round(fastest, 2), round(slowest, 2))
    raise ValueError("unknown zone: " + zone_name)

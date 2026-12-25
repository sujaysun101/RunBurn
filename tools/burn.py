"""Calorie burn estimate with an honest uncertainty range and unit guards."""
def estimate_kcal(weight_kg,distance_km,grade_pct=0.0):
    if weight_kg<=0 or distance_km<=0: raise ValueError("weight and distance must be positive")
    if weight_kg>300: raise ValueError("weight looks like pounds, convert to kg first")
    base=weight_kg*distance_km*1.036  # approx kcal per kg per km running
    base*=1+max(-0.1,min(0.3,grade_pct*0.03))
    return {"kcal":round(base),"low":round(base*0.85),"high":round(base*1.15)}
def pace_min_per_km(distance_km,seconds):
    if distance_km<=0: raise ValueError("distance must be positive")
    return round(seconds/60/distance_km,2)
def gps_sanity(reported_km,point_to_point_km):
    if point_to_point_km<=0: return "no reference"
    drift=abs(reported_km-point_to_point_km)/point_to_point_km
    return "suspect" if drift>0.05 else "ok"

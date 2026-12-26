
"""GPS track sanity checks for recorded runs."""
import math
def haversine_m(a, b):
    R=6371000.0
    p1,p2=math.radians(a[0]),math.radians(b[0])
    dp=math.radians(b[0]-a[0]); dl=math.radians(b[1]-a[1])
    h=math.sin(dp/2)**2+math.cos(p1)*math.cos(p2)*math.sin(dl/2)**2
    return 2*R*math.asin(math.sqrt(h))
def track_distance_m(points): return round(sum(haversine_m(points[i],points[i+1]) for i in range(len(points)-1)),1)
def is_plausible(points, elapsed_s, max_speed_mps=12.0):
    if elapsed_s<=0: raise ValueError("elapsed must be positive")
    if len(points)<2: return True
    return track_distance_m(points)/elapsed_s <= max_speed_mps

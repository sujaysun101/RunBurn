import unittest,sys; sys.path.insert(0,"tools")
from burn import estimate_kcal,pace_min_per_km,gps_sanity
class T(unittest.TestCase):
 def test_range_brackets(self):
  r=estimate_kcal(70,10); self.assertLess(r["low"],r["kcal"]); self.assertGreater(r["high"],r["kcal"])
 def test_pounds_guard(self):
  with self.assertRaises(ValueError): estimate_kcal(400,10)
 def test_gps_drift(self): self.assertEqual(gps_sanity(10.8,10),"suspect")
 def test_pace(self): self.assertEqual(pace_min_per_km(10,3000),5.0)
if __name__=="__main__": unittest.main()

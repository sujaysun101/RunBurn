
import unittest,sys; sys.path.insert(0,"tools")
from gps_check import track_distance_m, is_plausible
PTS=[(40.0,-73.0),(40.001,-73.0)]
class T(unittest.TestCase):
 def test_distance(self): self.assertTrue(100<track_distance_m(PTS)<125)
 def test_plausible(self):
  self.assertTrue(is_plausible(PTS,60)); self.assertFalse(is_plausible(PTS,1))
if __name__=="__main__": unittest.main()

import sys, unittest
sys.path.insert(0, "tools")
from pace_zones import pace_to_speed_mph, zone_for_pace, zone_range

class T(unittest.TestCase):
    def test_speed(self):
        self.assertAlmostEqual(pace_to_speed_mph(10.0), 6.0)
        self.assertAlmostEqual(pace_to_speed_mph(6.0), 10.0)
    def test_zones(self):
        # threshold pace 8:00/mile; 8:00 is threshold, 10:00 is easy, 7:00 is interval
        self.assertEqual(zone_for_pace(8.0, 8.0), "threshold")
        self.assertEqual(zone_for_pace(10.0, 8.0), "easy")
        self.assertEqual(zone_for_pace(7.5, 8.0), "interval")
        self.assertEqual(zone_for_pace(7.0, 8.0), "repetition")
        self.assertEqual(zone_for_pace(13.0, 8.0), "recovery")
    def test_range_and_errors(self):
        fast, slow = zone_range("easy", 8.0)
        self.assertLess(fast, slow)
        with self.assertRaises(ValueError):
            zone_for_pace(0, 8.0)
        with self.assertRaises(ValueError):
            zone_range("nope", 8.0)

if __name__ == "__main__":
    unittest.main()

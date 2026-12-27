import unittest

from tools.shoe_mileage import track_shoe_mileage, validate_run_distance


class TestShoeMileage(unittest.TestCase):
    def test_totals_and_retirement_alerts(self):
        runs = [
            {"shoe": "Pegasus 41", "distance_km": 10},
            {"shoe": "Pegasus 41", "distance_km": 15.5},
            {"shoe": "Vaporfly", "distance_km": 21.1},
            {"shoe": None, "distance_km": 5},
        ]
        res = track_shoe_mileage(runs, retirement_km=30.0)
        self.assertEqual(res["total_runs"], 4)
        self.assertEqual(res["total_distance_km"], 51.6)
        self.assertEqual(res["alerts"], ["Pegasus 41"])
        by_name = {s["shoe"]: s for s in res["shoes"]}
        self.assertEqual(by_name["Pegasus 41"]["status"], "warn")
        self.assertEqual(by_name["unassigned"]["status"], "unassigned")
        self.assertIsNone(by_name["unassigned"]["pct_of_retirement"])

    def test_rejects_zero_negative_and_non_finite_distances(self):
        for bad in (0, -3.2, float("nan"), float("inf"), True, "5"):
            with self.assertRaises(ValueError):
                validate_run_distance(bad)
        with self.assertRaises(ValueError):
            track_shoe_mileage([{"shoe": "Pegasus", "distance_km": 0}])


if __name__ == "__main__":
    unittest.main()

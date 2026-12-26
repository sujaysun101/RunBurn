import unittest, sys; sys.path.insert(0, "tools")
from datetime import date
from weekly_volume import Session, week_start, weekly_totals, week_over_week

S = [Session(date(2026, 12, 21), 10.0, 50), Session(date(2026, 12, 23), 5.0, 25),
     Session(date(2026, 12, 28), 20.0, 100)]

class T(unittest.TestCase):
    def test_week_start_monday(self):
        self.assertEqual(week_start(date(2026, 12, 25)), date(2026, 12, 21))
        self.assertEqual(week_start(date(2026, 12, 21)), date(2026, 12, 21))
    def test_totals(self):
        t = weekly_totals(S)
        self.assertEqual(t[date(2026, 12, 21)], {"distance_km": 15.0, "minutes": 75, "sessions": 2})
        self.assertEqual(t[date(2026, 12, 28)]["distance_km"], 20.0)
    def test_wow(self):
        r = week_over_week(S)
        self.assertIsNone(r[0]["delta_km"]); self.assertEqual(r[1]["delta_km"], 5.0); self.assertEqual(r[1]["delta_pct"], 33.33)
    def test_negative_rejected(self):
        with self.assertRaises(ValueError): weekly_totals([Session(date(2026, 1, 1), -1, 10)])
    def test_empty(self): self.assertEqual(week_over_week([]), [])

if __name__ == "__main__": unittest.main()

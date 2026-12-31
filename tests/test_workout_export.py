import sys
import unittest

sys.path.insert(0, "tools")
from workout_export import csv_cell, export_workouts_csv


class TestWorkoutExport(unittest.TestCase):
    def test_csv_cell_guards_formulas(self):
        self.assertEqual(csv_cell("=2+2"), "'=2+2")
        self.assertEqual(csv_cell("+run"), "'+run")
        self.assertEqual(csv_cell("Tempo"), "Tempo")

    def test_export_workouts_csv(self):
        out = export_workouts_csv([
            {
                "date": "2026-12-30",
                "title": "=Morning Run",
                "weight_kg": 70,
                "distance_km": 10,
                "duration_seconds": 3000,
                "point_to_point_km": 10.0,
            },
            {
                "date": "2026-12-31",
                "title": "Hill Intervals",
                "weight_kg": 70,
                "distance_km": 10.9,
                "duration_seconds": 3270,
                "point_to_point_km": 10.0,
                "grade_pct": 3.0,
            },
        ])
        lines = out.strip().splitlines()
        self.assertEqual(len(lines), 3)
        self.assertIn("'=Morning Run", lines[1])
        self.assertTrue(lines[1].endswith(",5.00,725,616,834,ok"))
        self.assertTrue(lines[2].endswith(",suspect"))

    def test_export_rejects_pounds_weight(self):
        with self.assertRaises(ValueError):
            export_workouts_csv([
                {"date": "2026-12-30", "title": "Bad", "weight_kg": 400, "distance_km": 5, "duration_seconds": 1500}
            ])


if __name__ == "__main__":
    unittest.main()

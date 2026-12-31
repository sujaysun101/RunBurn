# RunBurn

Running and training log web application (React 19 + TypeScript + Vite + Express + Recharts) paired with deterministic Python training-analytics utilities (`tools/`).

## Features

- **Training volume & analytics**: React 19 + Recharts interface for tracking runs, mileage, and effort trends.
- **Shoe rotation & mileage checks (`tools/shoe_mileage.py`)**: Distance validation and rotation threshold tracking.
- **GPS, pace & burn checks (`tools/`)**: Standalone Python utilities (`burn.py`, `gps_check.py`, `pace_zones.py`, `weekly_volume.py`, `training_overdue_scan_2.py`, `training_summary_digest_1.py`) covered by `unittest`.

## Tech Stack

- **Frontend**: React 19, TypeScript, Vite 6, Tailwind CSS 4, Recharts, Lucide icons, Motion.
- **Server / AI**: Express 4, `@google/genai` (configure `GEMINI_API_KEY` via `.env.local` — never commit keys).
- **Analytics tools**: Python 3 (`unittest`).

## Getting Started

```bash
npm install
npm run lint      # tsc --noEmit
npm run dev       # Vite dev server on port 3000
npm run build     # Production build
```

Run the Python utility tests (with `-B` to avoid writing `.pyc` files):

```bash
python3 -B -m unittest discover -s tests
```

Included helpers: `tools/burn.py`, `tools/gps_check.py`, `tools/pace_zones.py`, `tools/shoe_mileage.py`, `tools/weekly_volume.py`, and `tools/workout_export.py` (formula-safe CSV export with calorie uncertainty ranges and GPS drift flags).

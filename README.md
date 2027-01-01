# RunBurn — CI Waste Intelligence

AI-assisted GitHub Actions cost-leak scanner, flakiness calculator, and workflow audit platform.

## Architecture (Frontend-Only TypeScript)
- **Frontend (`src/`):** React 19, TypeScript, Vite 6, Tailwind CSS 4, Recharts, Motion (`Cost Scanner`, `Flakiness Calculator`, `Monitoring`).
- **Backend API (`api/`):** Non-TS **Go 1.23** CI Waste Intelligence service (`/health`, `/metrics` Prometheus, `POST /api/ci/audit` for runner billing, retry waste, and flakiness scoring).
- **CI Audit & Flakiness Tools (`tools/`):** Deterministic Python 3 utilities:
  - `tools/workflow_audit.py` — scans GitHub Actions workflow YAML for missing `timeout-minutes`, missing `concurrency` cancellation, missing dependency caching, expensive `macos-latest` runners, excessive matrices, and `pull_request_target` risk.
  - `tools/flakiness.py` — calculates flaky test/job rates, wasted retry minutes, and estimated GitHub Actions runner spend.
- **Database & Infra:** Standalone **TimescaleDB / PostgreSQL 17** hypertable schema (`migrations/001_timescale_runs.sql`), Redis 7, non-root `Dockerfile.api`, `docker-compose.yml`, Prometheus (`monitoring/prometheus.yml`), and k6 (`loadtest/k6_smoke.js`).

## Getting Started

```bash
npm install
npm run lint      # tsc --noEmit
npm run dev       # Vite dev server on port 3000
npm run build     # Production build
```

## Verification

```bash
cd api && go vet ./... && go test -v ./...
python3 -B -m unittest discover -s tests -v
```

import unittest

from tools.flakiness import compute_flakiness_report
from tools.workflow_audit import audit_workflow_yaml


class TestRunBurnCIIntelligence(unittest.TestCase):
    def test_audit_flags_missing_controls_and_macos(self) -> None:
        yaml_text = """
on: [pull_request_target]
jobs:
  build:
    runs-on: macos-latest
    steps:
      - uses: actions/checkout@v4
"""
        rules = {f.rule_id for f in audit_workflow_yaml(yaml_text)}
        self.assertEqual(rules, {
            "MISSING_TIMEOUT",
            "MISSING_CONCURRENCY",
            "MISSING_CACHE",
            "EXPENSIVE_MACOS_RUNNER",
            "PR_TARGET_RISK",
        })

    def test_audit_clean_workflow_returns_no_findings(self) -> None:
        yaml_text = """
on: [push]
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: true
jobs:
  test:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - uses: actions/setup-node@v4
        with:
          cache: 'npm'
"""
        self.assertEqual(audit_workflow_yaml(yaml_text), [])

    def test_flakiness_report_exact_decimal(self) -> None:
        rep = compute_flakiness_report(total_runs=200, retried_passes=25, avg_run_minutes="8.5", runner="macos-latest")
        self.assertEqual(str(rep.flakiness_rate_pct), "12.50")
        self.assertEqual(str(rep.wasted_retry_minutes), "212.50")
        self.assertEqual(str(rep.wasted_retry_cost_usd), "17.00")

    def test_flakiness_rejects_invalid_inputs(self) -> None:
        with self.assertRaises(ValueError):
            compute_flakiness_report(0, 0, 5)
        with self.assertRaises(ValueError):
            compute_flakiness_report(10, 11, 5)
        with self.assertRaises(ValueError):
            compute_flakiness_report(10, 2, 5, runner="bad-runner")


if __name__ == "__main__":
    unittest.main()

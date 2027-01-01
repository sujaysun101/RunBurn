"""Deterministic GitHub Actions workflow YAML waste & security scanner for RunBurn."""

from __future__ import annotations

import re
from dataclasses import dataclass


@dataclass(frozen=True)
class AuditFinding:
    severity: str
    rule_id: str
    message: str


def audit_workflow_yaml(yaml_text: str) -> list[AuditFinding]:
    """Scan a GitHub Actions workflow YAML for common CI waste and risk patterns."""
    if not yaml_text or not yaml_text.strip():
        raise ValueError("workflow YAML must be non-empty")

    findings: list[AuditFinding] = []
    if "timeout-minutes:" not in yaml_text:
        findings.append(AuditFinding(
            severity="medium",
            rule_id="MISSING_TIMEOUT",
            message="No timeout-minutes configured; stalled jobs can burn up to 360 minutes per run.",
        ))
    if "concurrency:" not in yaml_text:
        findings.append(AuditFinding(
            severity="medium",
            rule_id="MISSING_CONCURRENCY",
            message="No concurrency block; superseded pushes continue running and burning runner minutes.",
        ))
    if not re.search(r"(actions/cache|cache:\s*['\"]?(npm|pnpm|yarn|pip|go|cargo))", yaml_text):
        findings.append(AuditFinding(
            severity="medium",
            rule_id="MISSING_CACHE",
            message="No dependency caching detected; repeated installs inflate runner time and spend.",
        ))
    if "macos-latest" in yaml_text:
        findings.append(AuditFinding(
            severity="high",
            rule_id="EXPENSIVE_MACOS_RUNNER",
            message="Uses macos-latest (10x ubuntu-latest per-minute rate); verify macOS is strictly required.",
        ))
    if "pull_request_target" in yaml_text:
        findings.append(AuditFinding(
            severity="high",
            rule_id="PR_TARGET_RISK",
            message="Uses pull_request_target; verify untrusted PR code is never checked out with secrets.",
        ))
    return findings

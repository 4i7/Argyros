"""Run with python3 .github/scripts/test_verify_pages_artifact.py (offline)."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

SCRIPT = Path(__file__).with_name("verify-pages-artifact.sh").resolve()


def payload(*rows):
    return {"total_count": len(rows), "artifacts": rows}


def row(attempt=2, artifact_id=987, run=123, expired=False):
    return {"name": f"github-pages-{attempt}", "id": artifact_id, "size_in_bytes": 42,
            "workflow_run": {"id": run}, "expired": expired}


class ArtifactGate(unittest.TestCase):
    def run_gate(self, responses, attempt=2, uploaded=987):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "fixtures").write_text(json.dumps(responses), encoding="utf-8")
            gh = root / "gh"
            gh.write_text("""#!/usr/bin/env python3
import json, os, pathlib, sys
root = pathlib.Path(os.environ["TEST_ROOT"])
assert sys.argv[1:] == ["api", "--method", "GET",
    "repos/4i7/Argyros/actions/runs/123/artifacts", "-f",
    "name=github-pages-"+os.environ["GITHUB_RUN_ATTEMPT"], "-F", "per_page=100"]
calls = root / "calls"
i = int(calls.read_text()) if calls.exists() else 0
calls.write_text(str(i+1))
response = json.loads((root / "fixtures").read_text())[i]
if response is None:
    sys.exit(1)
print(json.dumps(response))
""", encoding="utf-8")
            gh.chmod(0o755)
            sleep = root / "sleep"
            sleep.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            sleep.chmod(0o755)
            env = dict(os.environ, PATH=f"{temp}:{os.environ['PATH']}", TEST_ROOT=temp,
                       GITHUB_REPOSITORY="4i7/Argyros", GITHUB_RUN_ID="123",
                       GITHUB_RUN_ATTEMPT=str(attempt), UPLOAD_ARTIFACT_ID=str(uploaded))
            result = subprocess.run(["bash", str(SCRIPT)], env=env, capture_output=True,
                                    text=True, timeout=8, check=False)
            return result, int((root / "calls").read_text())

    def test_delayed_visibility_is_retried(self):
        result, calls = self.run_gate([payload(), payload(), payload(row())])
        self.assertEqual((result.returncode, calls), (0, 3), result.stderr)

    def test_rerun_must_use_own_name_and_id(self):
        first, first_calls = self.run_gate([payload(row(attempt=1, artifact_id=111))], attempt=1, uploaded=111)
        rerun, rerun_calls = self.run_gate([payload(row())])
        self.assertEqual((first.returncode, first_calls, rerun.returncode, rerun_calls), (0, 1, 0, 1))
        invalid, calls = self.run_gate([payload(row(attempt=1, artifact_id=987))])
        self.assertEqual((invalid.returncode, calls), (1, 1))

    def test_bad_metadata_or_permission_is_not_retried(self):
        for fake in (payload(row(artifact_id=111)), payload(row(run=456)), payload(row(expired=True)),
                     payload(row(), row()), {"total_count": 2, "artifacts": [row()]},
                     None, {"artifacts": []}):
            with self.subTest(fake=fake):
                result, calls = self.run_gate([fake])
                self.assertEqual((result.returncode, calls), (1, 1), result.stderr)

    def test_permanent_absence_is_bounded(self):
        result, calls = self.run_gate([payload()] * 6)
        self.assertEqual((result.returncode, calls), (1, 6))
        self.assertIn("did not become visible", result.stderr)


if __name__ == "__main__":
    unittest.main()

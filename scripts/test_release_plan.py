import importlib.util
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("release_plan", Path(__file__).with_name("release_plan.py"))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class ReleasePlanTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.cwd = os.getcwd()
        os.chdir(self.tmp.name)
        self.git("init", "-q")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "user.name", "Test")
        self.commit()

    def tearDown(self):
        os.chdir(self.cwd)
        self.tmp.cleanup()

    def git(self, *args):
        return subprocess.check_output(["git", *args], text=True).strip()

    def commit(self):
        self.git("commit", "--allow-empty", "-qm", "change")
        return self.git("rev-parse", "HEAD")

    def test_initial_and_numeric_patch(self):
        self.assertEqual(module.plan(self.git("rev-parse", "HEAD"))[0], "v0.1.0")
        for tag in ("v0.1.9", "v0.1.10", "v0.1.11-rc.1", "other"):
            self.git("tag", tag)
        new = self.commit()
        self.assertEqual(module.plan(new), ("v0.1.11", "v0.1.10", False))

    def test_rerun_reuses_tag_without_mutating_refs(self):
        head = self.git("rev-parse", "HEAD")
        self.git("tag", "-a", "v0.1.1", "-m", "release")
        before = self.git("show-ref", "--tags")
        self.assertEqual(module.plan(head), ("v0.1.1", "v0.1.1", True))
        self.assertEqual(self.git("show-ref", "--tags"), before)

    def test_notes_are_brief_and_include_pr(self):
        text = module.notes({"pull_request": {"number": 7, "title": "Improve UI\n and results $(echo data)"}}, "v0.1.1", "v0.1.0", "wodsonluiz/pqc-check")
        self.assertIn("Improve UI and results $(echo data) (#7)", text)
        self.assertIn("compare/v0.1.0...v0.1.1", text)
        self.assertNotIn("\n and", text)

if __name__ == "__main__":
    unittest.main()

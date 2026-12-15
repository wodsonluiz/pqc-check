import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch
from auto_release_tag import create_tag

class AutoTagTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.cwd = os.getcwd()
        os.chdir(self.tmp.name)
        self.git("init", "-q")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "user.name", "Test")
        self.git("commit", "--allow-empty", "-qm", "initial")
        self.initial = self.git("rev-parse", "HEAD")
        self.git("init", "--bare", "-q", "remote.git")
        self.git("remote", "add", "origin", str(Path.cwd() / "remote.git"))
        self.git("push", "-q", "origin", "HEAD:refs/heads/main")
        self.git("commit", "--allow-empty", "-qm", "merged PR")
        self.head = self.git("rev-parse", "HEAD")
        self.event = {"pull_request": {"title": "Conexão mais clara — 更清晰", "number": 1}}

    def tearDown(self):
        os.chdir(self.cwd)
        self.tmp.cleanup()

    def git(self, *args):
        return subprocess.check_output(["git", *args], text=True).strip()

    def test_annotated_tag_and_idempotent_retry(self):
        tag, description = create_tag(self.head, self.event, "example/test")
        self.assertEqual(tag, "v0.1.0")
        self.assertEqual(self.git("cat-file", "-t", tag), "tag")
        self.assertEqual(self.git("rev-list", "-n", "1", tag), self.head)
        before = self.git("ls-remote", "--tags", "origin")
        retry, _ = create_tag(self.head, self.event, "example/test")
        self.assertEqual(retry, tag)
        self.assertEqual(before, self.git("ls-remote", "--tags", "origin"))
        self.assertIn("Conexão mais clara — 更清晰 (#1)", description)

    def test_competing_merge_gets_next_version_without_replacing_tag(self):
        original_run = subprocess.run
        collided = False
        def run(args, **kwargs):
            nonlocal collided
            if args[:3] == ["git", "push", "origin"] and not collided:
                collided = True
                # Simulate another merge claiming the candidate just before our push.
                self.git("tag", "-a", "v0.1.0", self.initial, "-m", "Another merge")
                self.git("push", "-q", "origin", "refs/tags/v0.1.0")
            return original_run(args, **kwargs)
        with patch("auto_release_tag.subprocess.run", side_effect=run):
            tag, _ = create_tag(self.head, self.event, "example/test")
        self.assertTrue(collided)
        self.assertEqual(tag, "v0.1.1")
        self.assertEqual(self.git("rev-list", "-n", "1", "v0.1.0"), self.initial)
        self.assertEqual(self.git("rev-list", "-n", "1", tag), self.head)

if __name__ == "__main__":
    unittest.main()

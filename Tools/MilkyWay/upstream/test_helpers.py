"""Exercise the helpers on isolated histories without a live GitHub account."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import preflight


class SyncTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.git("init", "-q")
        self.git("config", "user.name", "Test Maintainer")
        self.git("config", "user.email", "maintainer@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        self.git("remote", "add", "origin", "https://github.com/MilkyWaySS14/MilkyWay.git")
        self.git("remote", "add", "tp", "git@github.com:SpaceStationUA/Goob-Station.git")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root, text=True).strip()

    def commit(self, path, content, title="fixture"):
        target = self.root / "Resources" / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content, encoding="utf-8")
        self.git("add", "Resources")
        self.git("commit", "-qm", title)
        return self.git("rev-parse", "HEAD")

    def helper(self, script, *args, status=0):
        proc = subprocess.run([sys.executable, "-X", "utf8", Path(__file__).with_name(script), *args],
                              cwd=self.root, capture_output=True, encoding="utf-8")
        self.assertEqual(proc.returncode, status, proc.stderr + proc.stdout)
        return proc.stdout

    def test_identity(self):
        self.git("config", "mw.githubLogin", "test-login")
        self.commit("example", "sample")
        with patch.object(preflight, "read", side_effect=lambda cmd, *args:
                          "test-login" if cmd == "gh" else self.git(*args)):
            preflight.check(True)
            self.git("config", "mw.githubLogin", "other")
            with self.assertRaisesRegex(ValueError, "GitHub"):
                preflight.check(True)
            with patch.dict(os.environ, GIT_AUTHOR_NAME="Other"):
                with self.assertRaisesRegex(ValueError, "AUTHOR"):
                    preflight.check(False)
            self.git("remote", "set-url", "--push", "origin", "https://github.com/example/other")
            with self.assertRaisesRegex(ValueError, "origin"):
                preflight.check(False)

    def test_distinct_journals_and_missing_entry(self):
        pirate = "Changelog/changelogPirate.yml"
        entry = "Entries:\n- author: Test\n  id: 1\n  changes: [{type: Fix, message: local}]\n"
        base = self.commit(pirate, "Entries: []")
        mw = self.commit("Changelog/changelogMilkyWay.yml", entry)
        self.git("checkout", "-q", "--detach", base)
        tp = self.commit(pirate, entry.replace("local", "incoming"), "Automated changelog - (#32)")
        self.git("merge", "-qm", "merge", mw)
        report = self.helper("collect_changelog.py", mw, tp, "HEAD")
        self.assertIn("pull/32", report)
        self.assertEqual(report.count("incoming"), 1)
        self.assertNotIn("local", report)
        self.commit(pirate, "Entries: []")
        self.assertIn("ID 1", self.helper("collect_changelog.py", mw, tp, "HEAD", status=1))

    def test_nested_upstream_journals(self):
        entry = "Entries:\n- author: Test\n  id: 1\n  changes: [{type: Fix, message: local}]\n"
        vanilla = "Changelog/Changelog.yml"
        goob = "Changelog/GoobChangelog.yml"
        pirate = "Changelog/changelogPirate.yml"
        local = "Changelog/changelogMilkyWay.yml"
        base = self.commit(pirate, "Entries: []")
        mw = self.commit(local, entry)
        self.git("checkout", "-q", "--detach", base)
        url = "https://github.com/space-wizards/space-station-14/pull/42"
        self.commit(vanilla, entry.replace("local", "shared change") + f"  url: {url}\n")
        self.commit(goob, entry.replace("local", "shared change"), "Automated changelog - (#77)")
        tp = self.commit(pirate, entry.replace("local", "pirate fix"), "Automated changelog - (#12)")
        self.git("merge", "-qm", "merge", mw)
        report = self.helper("collect_changelog.py", mw, tp, "HEAD")
        self.assertIn(url, report)
        self.assertIn("Goob", report)
        self.assertNotIn("pull/77", report)
        self.assertEqual(report.count("shared change"), 1)
        self.assertIn("pull/12", report)
        self.assertNotIn("local", report)

        # Even when TP has no new entries, detect damaged history and MW contamination.
        merged = self.git("rev-parse", "HEAD")
        self.commit(goob, "Entries: []")
        self.commit(vanilla, "Entries: []")
        self.commit(local, entry.replace("local", "pirate fix"))
        report = self.helper("collect_changelog.py", merged, tp, "HEAD", status=1)
        self.assertIn(goob, report)
        self.assertIn(vanilla, report)
        self.assertIn("журнал MW", report)

    def test_lobby_swap_and_duplicate_translation(self):
        path = "Prototypes/Example/game.yml"
        data = "- {type: gamePreset, id: Vote, showInVote: true}\n- {type: species, id: Old, roundStart: true}\n"
        base = self.commit(path, data)
        self.helper("review.py", base, base, base)
        self.commit(path, data.replace("Old", "New"))
        self.assertIn("Old", self.helper("review.py", base, base, "HEAD", status=1))
        self.commit(path, data)
        self.commit("Locale/uk-UA/example.ftl", "key = one\nkey = two\n")
        self.assertIn("duplicate Fluent key", self.helper("review.py", base, base, "HEAD", status=1))

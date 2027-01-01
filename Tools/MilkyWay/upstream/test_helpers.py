"""Exercise the helpers on isolated histories without a live GitHub account."""
import contextlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import preflight
import sync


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
        self.git("remote", "add", "upstream", "git@github.com:SpaceStationUA/Goob-Station.git")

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

    def test_remote_names(self):
        with contextlib.chdir(self.root):
            self.assertEqual(preflight.remotes(), "upstream")
            self.git("remote", "rename", "upstream", preflight.LEGACY_REMOTE)
            self.assertEqual(preflight.remotes(), preflight.LEGACY_REMOTE)
            self.git("remote", "add", "upstream", "https://github.com/example/other")
            with self.assertRaisesRegex(ValueError, "upstream"):
                preflight.remotes()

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
        upstream = self.commit(pirate, entry.replace("local", "incoming"), "Automated changelog - (#32)")
        self.git("merge", "-qm", "merge", mw)
        report = self.helper("collect_changelog.py", mw, upstream, "HEAD")
        self.assertIn("pull/32", report)
        self.assertEqual(report.count("incoming"), 1)
        self.assertNotIn("local", report)
        self.commit(pirate, "Entries: []")
        self.assertIn("ID 1", self.helper("collect_changelog.py", mw, upstream, "HEAD", status=1))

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
        upstream = self.commit(pirate, entry.replace("local", "pirate fix"), "Automated changelog - (#12)")
        self.git("merge", "-qm", "merge", mw)
        report = self.helper("collect_changelog.py", mw, upstream, "HEAD")
        self.assertIn(url, report)
        self.assertIn("Goob", report)
        self.assertNotIn("pull/77", report)
        self.assertEqual(report.count("shared change"), 1)
        self.assertIn("pull/12", report)
        self.assertNotIn("local", report)

        # Check both histories when upstream has no new entries.
        merged = self.git("rev-parse", "HEAD")
        self.commit(goob, "Entries: []")
        self.commit(vanilla, "Entries: []")
        self.commit(local, entry.replace("local", "pirate fix"))
        report = self.helper("collect_changelog.py", merged, upstream, "HEAD", status=1)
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


    def sync_base(self):
        self.commit("Prototypes/game.yml",
                    "- {type: gamePreset, id: Vote, showInVote: true}\n- {type: species, id: Test, roundStart: true}")
        engine = self.git("rev-parse", "HEAD")
        (self.root / "RobustToolbox").mkdir()
        self.git("update-index", "--add", "--cacheinfo", f"160000,{engine},RobustToolbox")
        pin = self.root / sync.ENGINE[2]
        pin.parent.mkdir(parents=True)
        pin.write_text(engine)
        self.git("add", sync.ENGINE[2])
        base = self.commit("Changelog/changelogPirate.yml", "Entries: []")
        mw = self.commit("Changelog/changelogMilkyWay.yml", "Entries: []")
        self.git("switch", "--detach", base)
        upstream = self.commit("Changelog/changelogPirate.yml",
                         "Entries:\n- id: 1\n  author: Test\n  changes: [{type: Fix, message: 'fix: item'}]")
        self.git("switch", "--detach", mw)
        return mw, upstream

    def test_prepare_finish_report_and_publish(self):
        mw, upstream = self.sync_base()
        with contextlib.chdir(self.root):
            self.assertEqual(sync.prepare(mw, upstream), 0)
            self.assertEqual(sync.main("finish"), 0)
            head = self.git("rev-parse", "HEAD")
            self.assertEqual(self.git("show", "-s", "--format=%P", head), f"{mw} {upstream}")
            status, body = sync.render(mw, upstream, head, [])
            self.assertEqual(status, 0)
            self.assertIn("item", body)
            self.assertNotIn("- fix:", body)
            updated = sync.replace_block("Manual notes", body)
            self.assertEqual(sync.replace_block(updated, body), updated)
            self.assertTrue(updated.endswith("Manual notes"))
            with self.assertRaises(ValueError):
                sync.replace_block(sync.START, body)
            with patch.object(sync, "fetch", return_value=upstream), patch.object(preflight, "check"):
                with self.assertRaisesRegex(ValueError, "advanced"):
                    sync.publish(mw, head, body)

    def test_publication_creates_then_updates_one_pr(self):
        mw, upstream = self.sync_base()
        # Push only to a disposable local bare repository. Simulate the GitHub CLI.
        with tempfile.TemporaryDirectory() as repo:
            remote = Path(repo) / "origin.git"
            self.git("init", "--bare", str(remote))
            with contextlib.chdir(self.root):
                self.assertEqual(sync.prepare(mw, upstream), 0)
                sync.finish(mw, upstream)
                self.git("remote", "set-url", "origin", str(remote))
                self.git("push", "origin", f"{mw}:refs/heads/master")
                head = self.git("rev-parse", "HEAD")
                branch = self.git("branch", "--show-current")
                url = "https://github.com/MilkyWaySS14/MilkyWay/pull/42"
                body = f"{sync.START}\nOld digest\n{sync.END}\nManual notes"
                new = f"{sync.START}\nUpdated digest\n{sync.END}"
                calls = []
                real_run = subprocess.run

                def fake_run(args, **kwargs):
                    if args[0] != "gh":
                        return real_run(args, **kwargs)
                    text = Path(args[args.index("--body-file") + 1]).read_text(encoding="utf-8")
                    calls.append((args[:3], text))

                existing = [{"headRefName": branch, "url": url}]
                with (patch.object(preflight, "check"),
                      patch.object(preflight, "read", return_value=json.dumps({"body": body, "isCrossRepository": False})),
                      patch.object(sync, "pending", side_effect=[[], existing]),
                      patch.object(subprocess, "run", side_effect=fake_run)):
                    sync.publish(mw, head, new)
                    sync.publish(mw, head, new)
                self.assertEqual(calls, [(["gh", "pr", "create"], new),
                                         (["gh", "pr", "edit"], new + "\nManual notes")])
                self.assertEqual(self.git("rev-parse", "origin/master"), mw)
                self.assertEqual(self.git("rev-parse", "origin/" + branch), head)

    def test_previous_branch_and_saved_state(self):
        mw, upstream = self.sync_base()
        with contextlib.chdir(self.root):
            self.assertEqual(sync.prepare(mw, upstream), 0)
            branch = self.git("branch", "--show-current")
            self.assertTrue(branch.startswith("update/upstream-"))
            sync.finish(mw, upstream)
            state = json.loads(sync.state_path().read_text())
            state[preflight.LEGACY_REMOTE] = state.pop("upstream")
            self.git("branch", "-m", sync.PREFIXES[1] + branch[-8:])
            legacy = Path(".git") / f"mw-{preflight.LEGACY_REMOTE}-{branch[-8:]}.json"
            legacy.write_text(json.dumps(state), encoding="utf-8")
            self.assertEqual(sync.main("report"), 0)

    def test_conflict_requires_resolution(self):
        mw, upstream = self.sync_base()
        self.git("switch", "--detach", upstream)
        upstream = self.commit("shared", "upstream")
        self.git("switch", "--detach", mw)
        mw = self.commit("shared", "MW")
        with contextlib.chdir(self.root):
            self.assertEqual(sync.prepare(mw, upstream), 1)
            with self.assertRaisesRegex(ValueError, "Resolve conflicts"):
                sync.finish(mw, upstream)
            self.assertEqual(self.git("rev-parse", "HEAD"), mw)
            self.assertTrue(self.git("ls-files", "-u"))

    def test_unexpected_journal_edit_stops_before_merge(self):
        mw, upstream = self.sync_base()
        mw = self.commit("Changelog/changelogPirate.yml", "Entries: []\n# local edit")
        with contextlib.chdir(self.root):
            with self.assertRaisesRegex(ValueError, "Local edits"):
                sync.prepare(mw, upstream)
            self.assertEqual(self.git("rev-parse", "HEAD"), mw)
            self.assertEqual(self.git("status", "--porcelain"), "")

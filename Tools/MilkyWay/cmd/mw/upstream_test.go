// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) cli {
	t.Helper()
	t.Chdir(t.TempDir())
	git("init", "-q")
	git("config", "user.name", "Test Maintainer")
	git("config", "user.email", "maintainer@example.invalid")
	git("config", "commit.gpgsign", "false")
	git("config", "core.autocrlf", "false")
	git("remote", "add", "origin", "https://github.com/"+repo+".git")
	git("remote", "add", "upstream", "git@github.com:"+upstreamRepo+".git")
	return cli{new(bytes.Buffer), func(_ string, args ...string) string {
		t.Fatalf("Unexpected gh request: %v", args)
		return ""
	}}
}

func write(file, text string) {
	check(os.MkdirAll(filepath.Dir(file), 0755))
	check(os.WriteFile(file, []byte(text), 0644))
}

func snapshot(file, text, title string) string {
	write(file, text)
	git("add", file)
	git("commit", "-qm", title)
	return commit("HEAD")
}

func run(t *testing.T, c cli, want int, args ...string) string {
	t.Helper()
	buf := c.out.(*bytes.Buffer)
	buf.Reset()
	code := c.run(append([]string{"upstream"}, args...))
	if code != want {
		t.Fatalf("%v returned %d, want %d\n%s", args, code, want, buf.String())
	}
	return buf.String()
}

func contains(t *testing.T, s string, terms ...string) {
	t.Helper()
	for _, term := range terms {
		if !strings.Contains(s, term) {
			t.Fatalf("Missing %q in %s", term, s)
		}
	}
}

func TestIdentity(t *testing.T) {
	c := fixture(t)
	git("config", "mw.githubLogin", "test-login")
	snapshot("example", "sample", "Example")
	c.gh = func(_ string, args ...string) string { return "test-login" }
	run(t, c, 0, "preflight", "--publish")
	git("config", "mw.githubLogin", "other")
	contains(t, run(t, c, 2, "preflight", "--publish"), "GitHub")
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		t.Run(role, func(t *testing.T) {
			t.Setenv("GIT_"+role+"_NAME", "Other")
			contains(t, run(t, c, 2, "preflight"), role)
		})
	}
	git("remote", "set-url", "--push", "origin", "https://github.com/example/other")
	contains(t, run(t, c, 2, "preflight"), "origin")
}

func TestRemoteNames(t *testing.T) {
	c := fixture(t)
	run(t, c, 0, "preflight")
	git("remote", "rename", "upstream", legacy)
	run(t, c, 0, "preflight")
	git("remote", "add", "upstream", "https://github.com/example/other")
	contains(t, run(t, c, 2, "preflight"), "upstream")
}

const (
	entryText = "Entries:\n- author: Test\n  id: 1\n  changes: [{type: Fix, message: local}]\n"
	emptyLog  = "Entries: []\n"
	prototype = "Resources/Prototypes/Example/game.yml"
	lobby     = "- {type: gamePreset, id: Vote, showInVote: true}\n- {type: species, id: Old, roundStart: true}\n"
)

func entryFor(message string) string { return strings.Replace(entryText, "local", message, 1) }

func TestDistinctJournals(t *testing.T) {
	c := fixture(t)
	old := snapshot(primary, emptyLog, "base")
	mw := snapshot(localLog, entryText, "MW")
	git("switch", "--detach", old)
	up := snapshot(primary, entryFor("incoming"), "Automated changelog - (#32)")
	contains(t, run(t, c, 0, "digest", mw, up), "pull/32", "incoming", "Попередній")
	git("merge", "-qm", "merge", mw)
	report := run(t, c, 0, "digest", mw, up, "HEAD")
	contains(t, report, "pull/32")
	if strings.Contains(report, "local") || strings.Count(report, "incoming") != 1 {
		t.Fatal(report)
	}
	snapshot(primary, emptyLog, "missing")
	contains(t, run(t, c, 1, "digest", mw, up, "HEAD"), "ID 1")
}

func TestNestedJournals(t *testing.T) {
	c := fixture(t)
	old := snapshot(primary, emptyLog, "base")
	mw := snapshot(localLog, entryText, "MW")
	git("switch", "--detach", old)
	vanilla, goob := root+"Changelog.yml", root+"GoobChangelog.yml"
	url := "https://github.com/space-wizards/space-station-14/pull/42"
	snapshot(vanilla, entryFor("shared change")+"  url: "+url+"\n", "Vanilla")
	snapshot(goob, entryFor("shared change"), "Automated changelog - (#77)")
	up := snapshot(primary, entryFor("upstream fix"), "Automated changelog - (#12)")
	git("merge", "-qm", "merge", mw)
	report := run(t, c, 0, "digest", mw, up, "HEAD")
	contains(t, report, url, "Goob", "pull/12")
	if strings.Contains(report, "pull/77") || strings.Contains(report, "local") || strings.Count(report, "shared change") != 1 {
		t.Fatal(report)
	}
	merged := commit("HEAD")
	snapshot(goob, emptyLog, "Remove history")
	snapshot(vanilla, emptyLog, "Remove history")
	snapshot(localLog, entryFor("upstream fix"), "Copy upstream")
	contains(t, run(t, c, 1, "digest", merged, up, "HEAD"), goob, vanilla, "журнал MW")
}

func TestLobbyAndFluent(t *testing.T) {
	c := fixture(t)
	old := snapshot(prototype, lobby, "base")
	run(t, c, 0, "review", old, old, old)
	snapshot(prototype, strings.Replace(lobby, "Old", "New", 1), "swap")
	contains(t, run(t, c, 1, "review", old, old, "HEAD"), "Old", "New")
	snapshot(prototype, lobby, "restore")
	snapshot("Resources/Locale/uk-UA/example.ftl", "key = one\nkey = two\n", "duplicate")
	contains(t, run(t, c, 1, "review", old, old, "HEAD"), "duplicate Fluent key")
	snapshot(prototype, lobby+"  roundStart: false\n", "invalid")
	run(t, c, 2, "review", old, old, "HEAD")
}

func history(t *testing.T) (cli, state) {
	c := fixture(t)
	engine := snapshot(prototype, lobby, "Lobby")
	check(os.Mkdir("RobustToolbox", 0755))
	git("update-index", "--add", "--cacheinfo", "160000,"+engine+",RobustToolbox")
	write(pinWorkflow, engine+"\n")
	git("add", pinWorkflow)
	old := snapshot(primary, emptyLog, "base")
	mw := snapshot(localLog, emptyLog, "MW")
	git("switch", "--detach", old)
	up := snapshot(primary, entryFor("'fix: item'"), "Automated changelog - (#1)")
	git("switch", "--detach", mw)
	return c, state{MW: mw, Upstream: up}
}

func TestFinishReport(t *testing.T) {
	c, s := history(t)
	if c.prepare(s) != 0 {
		t.Fatal("unexpected conflict")
	}
	report := run(t, c, 0, "finish")
	body, findings := c.render(s, commit("HEAD"))
	if findings || !strings.HasSuffix(report, body+"\n") {
		t.Fatal("The command did not print the publication block.")
	}
	contains(t, body, "item", s.MW, s.Upstream, "RobustToolbox")
	if strings.Contains(body, "- fix:") {
		t.Fatal(body)
	}
	s.parents("HEAD")
	if report != run(t, c, 0, "report") {
		t.Fatal("report changed on the same commit")
	}
	updated := replaceBlock("Manual notes", body)
	if updated != replaceBlock(updated, body) || !strings.HasSuffix(updated, "Manual notes") {
		t.Fatal(updated)
	}
	expectFailure(t, "markers", func() { replaceBlock(startMarker, body) })
}

func expectFailure(t *testing.T, term string, f func()) {
	t.Helper()
	defer func() {
		v := recover()
		err, ok := v.(failure)
		if !ok || !strings.Contains(err.err.Error(), term) {
			t.Fatalf("Expected %q, got %v", term, v)
		}
	}()
	f()
}

func TestConflict(t *testing.T) {
	c, s := history(t)
	git("switch", "--detach", s.Upstream)
	s.Upstream = snapshot("shared", "upstream", "upstream")
	git("switch", "--detach", s.MW)
	s.MW = snapshot("shared", "MW", "MW")
	if c.prepare(s) != 1 {
		t.Fatal("expected a conflict")
	}
	contains(t, run(t, c, 2, "finish"), "Resolve conflicts")
	if commit("HEAD") != s.MW || git("ls-files", "-u") == "" {
		t.Fatal("Lost conflict state")
	}
	write("shared", "combined\n")
	git("add", "shared")
	contains(t, run(t, c, 0, "finish"), "shared")
}

func TestLocalJournalEdit(t *testing.T) {
	c, s := history(t)
	s.MW = snapshot(primary, emptyLog+"# local edit\n", "local")
	expectFailure(t, "local edits", func() { c.prepare(s) })
	if commit("HEAD") != s.MW || git("status", "--porcelain") != "" {
		t.Fatal("Changed worktree")
	}
}

func TestPreviousBranchAndState(t *testing.T) {
	c, s := history(t)
	c.prepare(s)
	run(t, c, 0, "finish")
	branch := git("branch", "--show-current")
	if !strings.HasPrefix(branch, prefix) {
		t.Fatal(branch)
	}
	date := strings.TrimPrefix(branch, prefix)
	git("branch", "-m", oldPrefix+date)
	write(".git/mw-"+legacy+"-"+date+".json", fmt.Sprintf(`{"mw":"%s","%s":"%s","conflicts":[]}`, s.MW, legacy, s.Upstream))
	run(t, c, 0, "report")
}

func asJSON(v any) string { b, err := json.Marshal(v); check(err); return string(b) }

func TestPublish(t *testing.T) {
	c, s := history(t)
	c.prepare(s)
	run(t, c, 0, "finish")
	head, branch := commit("HEAD"), git("branch", "--show-current")
	remote := t.TempDir()
	git("init", "--bare", remote)
	git("remote", "set-url", "origin", remote)
	git("push", "origin", s.MW+":refs/heads/master")
	pr := pullRequest{URL: "https://github.com/" + repo + "/pull/42", HeadRefName: branch, State: "OPEN", BaseRefName: "master"}
	block := startMarker + "\nUpdated digest\n" + endMarker
	var calls []string
	c.gh = func(input string, args ...string) string {
		switch args[1] {
		case "list":
			if len(calls) == 0 {
				return "[]"
			}
			return asJSON([]pullRequest{pr})
		case "view":
			return asJSON(pr)
		case "create", "edit":
			calls = append(calls, args[1])
			if args[1] == "edit" {
				if input != block+"\nManual notes" {
					t.Fatal(input)
				}
			} else if input != block {
				t.Fatal(input)
			}
		default:
			t.Fatal(args)
		}
		return pr.URL
	}
	c.pushPR(s.MW, head, block)
	pr.Body = startMarker + "\nOld digest\n" + endMarker + "\nManual notes"
	c.pushPR(s.MW, head, block)
	if strings.Join(calls, ",") != "create,edit" || commit("origin/master") != s.MW || commit("origin/"+branch) != head {
		t.Fatal(calls)
	}
	git("push", "origin", head+":refs/heads/master")
	expectFailure(t, "advanced", func() { c.pushPR(s.MW, head, block) })
}

func TestWatchRejectsNewHead(t *testing.T) {
	c := fixture(t)
	head := snapshot("example", "value", "sample")
	git("switch", "-c", prefix+"20261231")
	pr := pullRequest{Number: 1, State: "OPEN", MergeStateStatus: "CLEAN", HeadRefOid: head, BaseRefName: "master"}
	changeHead := false
	c.gh = func(_ string, args ...string) string {
		if args[1] == "checks" && changeHead {
			pr.HeadRefOid = "different"
		}
		return asJSON(pr)
	}
	run(t, c, 0, "watch")
	changeHead = true
	contains(t, run(t, c, 2, "watch"), "changed")
}

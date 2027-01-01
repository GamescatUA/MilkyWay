// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const (
	prefix      = "update/upstream-"
	oldPrefix   = "update/" + legacy + "-"
	pinWorkflow = ".github/workflows/no-submodule-update.yml"
)

type state struct {
	MW        string   `json:"mw"`
	Upstream  string   `json:"upstream"`
	Conflicts []string `json:"conflicts"`
}

func fetch(remote string) string {
	ref := "refs/remotes/" + remote + "/master"
	old := git("for-each-ref", "--format=%(objectname)", ref)
	git("fetch", "--no-tags", "--no-recurse-submodules", remote, "refs/heads/master:"+ref)
	tip := commit(ref)
	require(old == "" || ancestor(old, tip), "Check the rewritten history of "+remote+"/master.")
	return tip
}

func syncBranch(branch string) bool {
	return strings.HasPrefix(branch, prefix) || strings.HasPrefix(branch, oldPrefix)
}

func statePath() string {
	branch := git("branch", "--show-current")
	require(syncBranch(branch) && regexp.MustCompile(`^[0-9]{8}$`).MatchString(strings.TrimPrefix(strings.TrimPrefix(branch, prefix), oldPrefix)),
		"Use the branch that prepare created.")
	return git("rev-parse", "--git-path", "mw-"+strings.TrimPrefix(branch, "update/")+".json")
}

func loadState() state {
	data, err := os.ReadFile(statePath())
	check(err)
	var s state
	check(json.Unmarshal(data, &s))
	if s.Upstream == "" {
		var fields map[string]json.RawMessage
		check(json.Unmarshal(data, &fields))
		check(json.Unmarshal(fields[legacy], &s.Upstream))
	}
	require(commit(s.MW) == s.MW && commit(s.Upstream) == s.Upstream, "Check the saved revisions.")
	return s
}

func clean() {
	require(git("status", "--porcelain", "--ignore-submodules=all") == "", "Use a clean worktree. Preserve your current changes.")
	for _, marker := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply", "sequencer"} {
		_, err := os.Stat(git("rev-parse", "--git-path", marker))
		require(os.IsNotExist(err), "Check the active Git operation. Found "+marker+".")
	}
}

func (c cli) start(action string) int {
	source := remotes()
	mw, upstream := fetch("origin"), fetch(source)
	fmt.Fprintln(c.out, "MW", mw, "upstream", upstream, "MW-only / upstream-only", git("rev-list", "--left-right", "--count", mw+"..."+upstream))
	if ancestor(upstream, mw) {
		fmt.Fprintln(c.out, "MW already contains the upstream revision.")
		return 0
	}
	if action == "check" {
		preview, conflicts := output(exec.Command("git", "merge-tree", "--write-tree", "--name-only", mw, upstream), true)
		fmt.Fprint(c.out, preview)
		d := collect(mw, upstream, "")
		c.showDigest(d)
		return status(conflicts || len(d.warnings) > 0)
	}
	c.preflight(false)
	prs := c.pending()
	require(len(prs) == 0, fmt.Sprintf("Check the existing PRs.\n%v", prs))
	remote := git("ls-remote", "--heads", "origin", "refs/heads/"+prefix+"*", "refs/heads/"+oldPrefix+"*")
	local := git("branch", "--list", "--no-merged", mw, prefix+"*", oldPrefix+"*")
	require(local == "" && remote == "", "Check the existing update branches.\n"+remote+"\n"+local)
	return c.prepare(state{MW: mw, Upstream: upstream})
}

func (c cli) prepare(s state) int {
	clean()
	require(git("status", "--porcelain") == "", "Check local changes to the submodules.")
	old := base(s.MW, s.Upstream)
	edited := changes(old, s.MW, upstreamFiles()...)
	require(len(edited) == 0, "Check the local edits to upstream journals.\n"+strings.Join(edited, "\n"))
	require(git("ls-tree", s.MW, "--", localLog) != "", "The MW journal is missing.")
	require(len(changes(old, s.Upstream, localLog)) == 0, "Upstream changed the MW journal. Check its history.")
	git("switch", "--no-track", "-c", prefix+time.Now().Format("20060102"), s.MW)
	merge := exec.Command("git", "-c", "rerere.enabled=true", "-c", "rerere.autoupdate=false", "merge", "--no-ff", "--no-commit", s.Upstream)
	merge.Stdout, merge.Stderr = c.out, c.out
	err := merge.Run()
	require(commit("MERGE_HEAD") == s.Upstream, "Git did not start the expected merge.")
	s.Conflicts = paths(raw("diff", "-z", "--name-only", "--diff-filter=U"))
	if s.Conflicts == nil {
		s.Conflicts = []string{}
	}
	data, jsonErr := json.Marshal(s)
	check(jsonErr)
	check(os.WriteFile(statePath(), data, 0600))
	if len(s.Conflicts) > 0 {
		fmt.Fprintln(c.out, "Check each conflict and each resolution that Git reused. Stage each resolved file.")
		fmt.Fprintln(c.out, strings.Join(s.Conflicts, "\n"))
		return 1
	}
	check(err)
	fmt.Fprintln(c.out, "Check the changes with git diff --cached. Then run finish.")
	return 0
}

func (s state) verify(tree string) string {
	for owner, files := range map[string][]string{
		s.MW: {localLog}, s.Upstream: append(upstreamFiles(), "RobustToolbox", ".gitmodules", pinWorkflow),
	} {
		diff := changes(owner, tree, files...)
		require(len(diff) == 0, "The journal or engine files differ from "+owner+".\n"+strings.Join(diff, "\n"))
	}
	engine := git("rev-parse", tree+":RobustToolbox")
	require(strings.Contains(raw("show", tree+":"+pinWorkflow), engine), "The engine revision differs from the workflow.")
	git("diff", "--check", s.MW, tree)
	return engine
}

func (s state) parents(ref string) {
	require(git("show", "-s", "--format=%P", ref) == s.MW+" "+s.Upstream, "The merge parents differ from the saved revisions.")
}

func (c cli) finish(s state) {
	c.preflight(false)
	require(commit("HEAD") == s.MW && commit("MERGE_HEAD") == s.Upstream, "Check the merge parents.")
	require(git("ls-files", "-u") == "", "Resolve conflicts before you run finish.")
	require(git("diff", "--name-only", "--ignore-submodules=all") == "" && git("ls-files", "--others", "--exclude-standard") == "", "Check the unstaged and untracked files.")
	s.verify(git("write-tree"))
	git("-c", "rerere.enabled=true", "-c", "rerere.autoupdate=false", "rerere")
	git("commit", "-m", "Merge upstream master at "+s.Upstream+" into MilkyWay")
	s.parents("HEAD")
}

func (c cli) sync(action string) int {
	switch action {
	case "check", "prepare":
		return c.start(action)
	case "watch":
		return c.watch()
	case "finish", "report", "publish":
	default:
		check(fmt.Errorf("%s", usage))
	}
	s := loadState()
	if action == "finish" {
		c.finish(s)
	}
	clean()
	head := commit("HEAD")
	body, issues := c.render(s, head)
	fmt.Fprintln(c.out, body)
	if action == "publish" && !issues {
		c.publish(s.MW, head, body)
	}
	if issues {
		fmt.Fprintln(c.out, "Resolve the findings before publication.")
	}
	return status(issues)
}

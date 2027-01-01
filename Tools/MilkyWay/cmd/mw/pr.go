// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	startMarker = "<!-- mw-sync:start -->"
	endMarker   = "<!-- mw-sync:end -->"
)

var botLine = regexp.MustCompile(`(?im)^\s*(:cl:|🆑|[-*]?\s*(add|remove|fix|tweak):)`)

func (c cli) render(s state, head string) (string, bool) {
	engine := s.verify(head)
	require(ancestor(s.MW, head) && ancestor(s.Upstream, head), "HEAD must contain both revisions.")
	merges := strings.Fields(git("rev-list", "--first-parent", "--merges", "--reverse", s.MW+".."+head))
	require(len(merges) > 0, "The update has no merge commit.")
	s.parents(merges[0])
	findings := c.review(s.MW, s.Upstream, head)
	d := collect(s.MW, s.Upstream, head)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n## Оновлення з апстріму\n\n%s\n", startMarker, d.text())
	if len(d.extra) > 0 {
		fmt.Fprintf(&b, "<details><summary>Коміти для окремого огляду</summary>\n\n%s\n\n</details>\n\n", strings.Join(d.extra, "\n"))
	}
	var conflicts []string
	for _, p := range s.Conflicts {
		conflicts = append(conflicts, "\x60"+escape(p)+"\x60")
	}
	if len(conflicts) == 0 {
		conflicts = []string{"немає"}
	}
	fmt.Fprintf(&b, "### Технічні деталі\n\n- База MW — %s\n- Ревізія апстріму — %s\n- Злиття — %s\n- RobustToolbox — %s\n- Конфлікти — %s\n",
		s.MW, s.Upstream, merges[0], engine, strings.Join(conflicts, ", "))
	fmt.Fprintf(&b, "- [Перевірки GitHub Actions](https://github.com/%s/commit/%s/checks)\n\n%s", repo, head, endMarker)
	require(!botLine.MatchString(b.String()), "The digest contains a command for the MW journal.")
	return b.String(), findings || len(d.warnings) > 0
}

func replaceBlock(original, block string) string {
	if original == "" {
		return block
	}
	start, end := strings.Index(original, startMarker), strings.Index(original, endMarker)
	if start < 0 && end < 0 {
		return block + "\n\n" + original
	}
	require(start >= 0 && end > start && strings.Count(original, startMarker) == 1 && strings.Count(original, endMarker) == 1,
		"Check the start and end markers in the PR description.")
	return original[:start] + block + original[end+len(endMarker):]
}

type pullRequest struct {
	Number                                                                   int
	HeadRefName, HeadRefOid, BaseRefName, State, MergeStateStatus, URL, Body string
	IsCrossRepository                                                        bool
}

func (c cli) pending() []pullRequest {
	var prs, updates []pullRequest
	check(json.Unmarshal([]byte(c.gh("", "pr", "list", "--repo", repo, "--base", "master", "--state", "open", "--limit", "1000", "--json", "headRefName,url")), &prs))
	for _, pr := range prs {
		if syncBranch(pr.HeadRefName) {
			updates = append(updates, pr)
		}
	}
	return updates
}

func (c cli) view(ref string) pullRequest {
	var pr pullRequest
	check(json.Unmarshal([]byte(c.gh("", "pr", "view", ref, "--repo", repo, "--json", "number,headRefOid,baseRefName,isCrossRepository,state,mergeStateStatus,url,body")), &pr))
	require(!pr.IsCrossRepository && pr.BaseRefName == "master" && pr.State == "OPEN", "Check the PR repository, base and state.")
	return pr
}

func (c cli) publish(mw, head, block string) {
	c.preflight(true)
	c.pushPR(mw, head, block)
}

func (c cli) pushPR(mw, head, block string) {
	require(fetch("origin") == mw, "MW advanced. Check the new base before publication.")
	branch := git("branch", "--show-current")
	prs := c.pending()
	require(len(prs) == 0 || len(prs) == 1 && prs[0].HeadRefName == branch, "Check the other open PRs for this update.")
	body := block
	var args []string
	if len(prs) > 0 {
		pr := c.view(prs[0].URL)
		body = replaceBlock(pr.Body, block)
		args = []string{"pr", "edit", prs[0].URL}
	} else {
		date, err := time.Parse("20060102", branch[len(branch)-8:])
		check(err)
		args = []string{"pr", "create", "--base", "master", "--head", branch, "--title", "Оновлення Milky Way від " + date.Format("02.01.2006")}
	}
	require(utf8.RuneCountInString(body) <= 65536, "Shorten the PR description to 65536 characters or fewer.")
	git("push", "origin", head+":refs/heads/"+branch)
	fmt.Fprintln(c.out, c.gh(body, append(args, "--repo", repo, "--body-file", "-")...))
}

func (c cli) watch() int {
	branch := git("branch", "--show-current")
	require(syncBranch(branch), "Use the branch that prepare created.")
	head := commit("HEAD")
	pr := c.view(branch)
	require(pr.HeadRefOid == head, "The PR head differs from HEAD.")
	fmt.Fprintln(c.out, c.gh("", "pr", "checks", strconv.Itoa(pr.Number), "--repo", repo, "--watch", "--interval", "45", "--fail-fast"))
	result := c.view(branch)
	require(result.Number == pr.Number && result.HeadRefOid == head, "The PR changed during the checks.")
	fmt.Fprintln(c.out, result.URL, result.MergeStateStatus)
	return status(result.MergeStateStatus != "CLEAN")
}

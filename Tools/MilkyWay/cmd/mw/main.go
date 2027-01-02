// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

const (
	repo         = "MilkyWaySS14/MilkyWay"
	upstreamRepo = "SpaceStationUA/Goob-Station"
	legacy       = "tp"
	usage        = `Run mw upstream COMMAND from the repository root.
  check                         Preview the update.
  prepare                       Start a merge on a new branch.
  finish                        Commit the reviewed merge and generate a report.
  report                        Check the current update and print the PR description.
  publish                       Push the update branch and create or update its PR.
  watch                         Monitor the checks for this revision.
  preflight [--publish]         Check the remotes and identities.
  review MW UPSTREAM HEAD       Compare lobby settings and Fluent keys.
  digest MW UPSTREAM [HEAD]     Collect upstream journal entries.`
)

// Stop the command at the first failure. Only the CLI boundary handles these errors.
// This also lets deferred cleanup run before main returns the exit code.
type failure struct{ err error }

func check(err error) {
	if err != nil {
		panic(failure{err})
	}
}

func require(ok bool, message string) {
	if !ok {
		check(errors.New(message))
	}
}

type cli struct {
	out io.Writer
	gh  func(input string, args ...string) string
}

func main() {
	c := cli{os.Stdout, github}
	os.Exit(c.run(os.Args[1:]))
}

func (c cli) run(args []string) (code int) {
	defer func() {
		if v := recover(); v != nil {
			f, ok := v.(failure)
			if !ok {
				panic(v)
			}
			fmt.Fprintln(c.out, f.err)
			code = 2
		}
	}()
	if len(args) == 0 || slices.Contains(args, "--help") {
		fmt.Fprintln(c.out, usage)
		fmt.Fprintln(c.out, serverUsage)
		return 0
	}
	switch args[0] {
	case "publish":
		require(len(args) == 1, serverUsage)
		c.release()
		return 0
	case "server":
		c.server(args[1:])
		return 0
	}
	require(len(args) >= 2 && args[0] == "upstream", usage)
	action, params := args[1], args[2:]
	require(git("rev-parse", "--show-prefix") == "", "Run this command from the repository root.")
	switch action {
	case "preflight":
		require(len(params) == 0 || (len(params) == 1 && params[0] == "--publish"), usage)
		c.preflight(len(params) == 1)
		fmt.Fprintln(c.out, "The remotes and identities match.")
	case "review", "digest":
		require(len(params) == 3 || (action == "digest" && len(params) == 2), usage)
		var refs [3]string
		for i, ref := range params {
			refs[i] = commit(ref)
		}
		if action == "review" {
			return status(c.review(refs[0], refs[1], refs[2]))
		}
		d := collect(refs[0], refs[1], refs[2])
		c.showDigest(d)
		return status(len(d.warnings) > 0)
	default:
		require(len(params) == 0, usage)
		return c.sync(action)
	}
	return 0
}

func status(findings bool) int {
	if findings {
		return 1
	}
	return 0
}

func output(cmd *exec.Cmd, allowOne bool) (string, bool) {
	data, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if allowOne && exit.ExitCode() == 1 {
			return string(data), true
		}
		check(fmt.Errorf("%s: %w\n%s%s", cmd.Args[0], err, exit.Stderr, data))
	}
	check(err)
	return string(data), false
}

func raw(args ...string) string { s, _ := output(exec.Command("git", args...), false); return s }

func git(args ...string) string { return strings.TrimSpace(raw(args...)) }

func github(input string, args ...string) string {
	cmd := exec.Command("gh", args...)
	cmd.Stdin = strings.NewReader(input)
	if slices.Contains(args, "--watch") {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		check(cmd.Run())
		return ""
	}
	s, _ := output(cmd, false)
	return strings.TrimSpace(s)
}

func commit(ref string) string {
	return git("rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
}

func ancestor(a, b string) bool { return git("merge-base", a, b) == a }

func base(a, b string) string {
	bases := strings.Fields(git("merge-base", "--all", a, b))
	require(len(bases) == 1, "The branches must have one merge base.")
	return bases[0]
}

func paths(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\x00"), "\x00")
}

func changes(a, b string, files ...string) []string {
	return paths(raw(append([]string{"diff", "--name-only", "--no-renames", "-z", a, b, "--"}, files...)...))
}

func remotes() string {
	names := strings.Fields(git("remote"))
	source := "upstream"
	if !slices.Contains(names, source) {
		source = legacy
	}
	require(slices.Contains(names, source), "Add the upstream remote for "+upstreamRepo+".")
	for name, path := range map[string]string{"origin": repo, source: upstreamRepo} {
		pattern := regexp.MustCompile(`(?i)^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)` + regexp.QuoteMeta(path) + `(\.git)?/?$`)
		for _, flags := range [][]string{{}, {"--push"}} {
			args := append([]string{"remote", "get-url", "--all"}, flags...)
			require(pattern.MatchString(git(append(args, name)...)), "Check the fetch and push URLs for "+name+". Expected "+path+".")
		}
	}
	return source
}

var gitTimestamp = regexp.MustCompile(` [0-9]+ [+-][0-9]{4}$`)

func (c cli) preflight(publish bool) {
	remotes()
	name := git("config", "--local", "--get", "user.name")
	email := git("config", "--local", "--get", "user.email")
	require(name != "" && email != "", "Set user.name and user.email in the local Git configuration.")
	expected := name + " <" + email + ">"
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		actual := git("var", "GIT_"+role+"_IDENT")
		require(gitTimestamp.ReplaceAllString(actual, "") == expected, "The Git "+role+" identity differs from the local configuration.")
	}
	if !publish {
		return
	}
	login := git("config", "--local", "--default", name, "--get", "mw.githubLogin")
	actual := c.gh("", "api", "--hostname", "github.com", "user", "--jq", ".login")
	require(strings.EqualFold(login, actual), "Check the GitHub CLI account.")
	require(git("show", "-s", "--format=%an <%ae>%n%cn <%ce>", "HEAD") == expected+"\n"+expected, "Check the author and committer of HEAD.")
}

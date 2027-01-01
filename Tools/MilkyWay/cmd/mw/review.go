// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type set map[string]bool

func difference(a, b set) []string {
	var result []string
	for key := range a {
		if !b[key] {
			result = append(result, key)
		}
	}
	slices.Sort(result)
	return result
}

func grep(args ...string) string {
	data, _ := output(exec.Command("git", append([]string{"grep"}, args...)...), true)
	return data
}

// Read each committed blob by its byte count. File names include the revision.
func blobs(names []string, visit func(string, string)) {
	if len(names) == 0 {
		return
	}
	for _, name := range names {
		require(!strings.Contains(name, "\n"), "A prototype path contains a newline.")
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(names, "\n") + "\n")
	data, _ := output(cmd, false)
	r := bufio.NewReader(strings.NewReader(data))
	for _, name := range names {
		line, err := r.ReadString('\n')
		check(err)
		fields := strings.Fields(line)
		require(len(fields) == 3 && fields[1] == "blob", "Cannot read "+name)
		size, err := strconv.Atoi(fields[2])
		check(err)
		b := make([]byte, size+1)
		_, err = io.ReadFull(r, b)
		check(err)
		visit(name, string(b[:size]))
	}
}

var flags = map[string]string{"gamePreset": "showInVote", "species": "roundStart"}

func selected(ref string) map[string]set {
	result := map[string]set{"showInVote": {}, "roundStart": {}}
	seen := map[string]set{"gamePreset": {}, "species": {}}
	names := paths(grep("-l", "-z", "-E", "(^|[^[:alnum:]_])(gamePreset|species)([^[:alnum:]_]|$)", ref, "--", "Resources/Prototypes/*.yml", "Resources/Prototypes/*.yaml"))
	blobs(names, func(path, data string) {
		// Read only top-level fields. Other nodes can have custom SS14 tags.
		dec := yaml.NewDecoder(strings.NewReader(data))
		for {
			var doc yaml.Node
			err := dec.Decode(&doc)
			if err == io.EOF {
				break
			}
			if err != nil {
				check(fmt.Errorf("%s: %w", path, err))
			}
			root := doc.Content[0]
			if root.ShortTag() == "!!null" {
				continue
			}
			require(root.Kind == yaml.SequenceNode, "Expected a sequence in "+path)
			for _, item := range root.Content {
				require(item.Kind == yaml.MappingNode, "Expected a prototype in "+path)
				fields := map[string]string{}
				duplicate := false
				for i := 0; i < len(item.Content); i += 2 {
					key := item.Content[i].Value
					if _, exists := fields[key]; exists {
						duplicate = true
					}
					fields[key] = item.Content[i+1].Value
				}
				kind, id := fields["type"], fields["id"]
				flag, ok := flags[kind]
				if !ok {
					continue
				}
				_, parent := fields["parent"]
				_, merge := fields["<<"]
				value, present := fields[flag]
				if !present && kind == "gamePreset" {
					value = "false"
				}
				value = strings.ToLower(value)
				require(id != "" && !seen[kind][id] && !duplicate && !parent && !merge && (value == "true" || value == "false"),
					fmt.Sprintf("Check the fields for %s %s in %s.", kind, id, path))
				seen[kind][id] = true
				if value == "true" {
					result[flag][id] = true
				}
			}
		}
	})
	for kind, ids := range seen {
		require(len(ids) > 0, "Missing "+kind+" prototypes at "+ref)
	}
	return result
}

func duplicates(ref string) set {
	rows := grep("-E", "^-?[A-Za-z][A-Za-z0-9_-]*[[:blank:]]*=", ref, "--", "Resources/Locale/*.ftl")
	seen, issues := set{}, set{}
	for line := range strings.SplitSeq(rows, "\n") {
		path, text, ok := strings.Cut(strings.TrimPrefix(line, ref+":"), ":")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(text, "=")
		key := path + " " + strings.TrimSpace(name)
		if seen[key] {
			issues[key] = true
		}
		seen[key] = true
	}
	return issues
}

func (c cli) review(mw, upstream, head string) bool {
	// Only report overlap with the upstream side of the original merge.
	common := base(mw, upstream)
	incoming := set{}
	for _, p := range changes(common, upstream) {
		incoming[p] = true
	}
	fmt.Fprintln(c.out, "Both branches changed these files since", common[:12])
	for _, p := range changes(common, mw) {
		if incoming[p] {
			fmt.Fprintln(c.out, p)
		}
	}
	issues := difference(duplicates(head), duplicates(mw))
	for _, issue := range issues {
		fmt.Fprintln(c.out, "New duplicate Fluent key:", issue)
	}
	before, after := selected(mw), selected(head)
	findings := len(issues) > 0
	for _, flag := range []string{"showInVote", "roundStart"} {
		names := difference(after[flag], nil)
		added, removed := difference(after[flag], before[flag]), difference(before[flag], after[flag])
		fmt.Fprintf(c.out, "%s (%d): %s\n  added: %v removed: %v\n", flag, len(names), strings.Join(names, ", "), added, removed)
		findings = findings || len(added)+len(removed) > 0
	}
	return findings
}

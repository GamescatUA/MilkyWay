// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"html"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	root        = "Resources/Changelog/"
	localLog    = root + "changelogMilkyWay.yml"
	primary     = root + "changelogPirate.yml"
	upstreamURL = "https://github.com/" + upstreamRepo
)

type source struct{ label, url string }

var journals = map[string]source{
	primary:                    {"Апстрім", upstreamURL},
	root + "GoobChangelog.yml": {"Goob", "https://github.com/Goob-Station/Goob-Station"},
	root + "Changelog.yml":     {"Ваніла", "https://github.com/space-wizards/space-station-14"},
}

func upstreamFiles() []string {
	var files []string
	for file := range journals {
		files = append(files, file)
	}
	slices.Sort(files)
	return files
}

var (
	bot       = regexp.MustCompile(`^Automated changelog - \(#([0-9]+)\)$`)
	addedID   = regexp.MustCompile(`^\+\s*(-\s+)?id:\s*([0-9]+)\s*$`)
	prNumber  = regexp.MustCompile(`^Merge pull request #([0-9]+) | \(#([0-9]+)\)$`)
	markdown  = regexp.MustCompile(`[\\\[\]!*_~\x60]`)
	directive = regexp.MustCompile(`(?i)^(add|remove|fix|tweak):`)
)

func escape(text string) string {
	text = html.EscapeString(strings.Join(strings.Fields(text), " "))
	text = markdown.ReplaceAllString(text, `\$0`)
	return strings.NewReplacer("@", "@\u200b", ":cl:", "📝", "🆑", "📝").Replace(text)
}

type change struct{ Type, Message string }

type entry struct {
	ID          *int
	Author, URL string
	Changes     []change
	Extra       map[string]any `yaml:",inline"`
}

type journal struct {
	ids     []int
	entries map[int]entry
}

func readLog(ref, file string) journal {
	j := journal{entries: map[int]entry{}}
	if git("ls-tree", ref, "--", file) == "" {
		return j
	}
	var doc struct {
		Entries []entry `yaml:"Entries"`
	}
	if err := yaml.Unmarshal([]byte(raw("show", ref+":"+file)), &doc); err != nil {
		check(fmt.Errorf("%s: %w", file, err))
	}
	require(doc.Entries != nil, "Check Entries in "+file)
	for _, e := range doc.Entries {
		require(e.ID != nil, "Missing entry ID in "+file)
		id := *e.ID
		_, exists := j.entries[id]
		require(!exists, fmt.Sprintf("%s @ %.10s: повтор ID %d", file, ref, id))
		j.ids = append(j.ids, id)
		j.entries[id] = e
	}
	return j
}

type attribution struct{ sha, number string }

func sources(span, file string) map[int]attribution {
	patch := raw("log", "--first-parent", "--reverse", "--diff-merges=first-parent", "--format=@@commit %H %s", "-U0", span, "--", file)
	result := map[int]attribution{}
	var origin attribution
	for line := range strings.SplitSeq(patch, "\n") {
		if rest, ok := strings.CutPrefix(line, "@@commit "); ok {
			sha, subject, _ := strings.Cut(rest, " ")
			origin = attribution{sha: sha}
			if m := bot.FindStringSubmatch(subject); file == primary && m != nil {
				origin.number = m[1]
			}
		} else if m := addedID.FindStringSubmatch(line); m != nil {
			id, err := strconv.Atoi(m[2])
			check(err)
			result[id] = origin
		}
	}
	return result
}

func (a attribution) link() string {
	if a.number != "" {
		return fmt.Sprintf("[Апстрім #%s](%s/pull/%s)", a.number, upstreamURL, a.number)
	}
	return fmt.Sprintf("[%.10s](%s/commit/%s)", a.sha, upstreamURL, a.sha)
}

func (a attribution) reference(file, ref string, e entry) string {
	src, ok := journals[file]
	if !ok {
		src = source{file, upstreamURL}
	}
	prefix := src.url + "/pull/"
	if strings.HasPrefix(strings.ToLower(e.URL), strings.ToLower(prefix)) {
		number := e.URL[len(prefix):]
		if regexp.MustCompile(`^[0-9]+$`).MatchString(number) {
			return fmt.Sprintf("[%s #%s](%s)", src.label, number, e.URL)
		}
	}
	link := a.link()
	if a.sha == "" {
		link = fmt.Sprintf("[%s #%d](%s/blob/%s/%s)", file, *e.ID, upstreamURL, ref, file)
	}
	if file != primary {
		return src.label + " · " + link
	}
	return link
}

type group struct {
	heading  string
	messages []string
	credits  map[string][]string
}

type digest struct {
	summary         string
	groups          []group
	warnings, extra []string
	covered         set
}

func (d *digest) add(ch change, credit string) {
	index := map[string]int{"Add": 0, "Tweak": 1, "Fix": 2, "Remove": 3}
	i, ok := index[ch.Type]
	if !ok {
		i = 1
	}
	g := &d.groups[i]
	message := escape(ch.Message)
	if directive.MatchString(message) {
		message = strings.Replace(message, ":", "&#58;", 1)
	}
	if g.credits == nil {
		g.credits = map[string][]string{}
	}
	if _, exists := g.credits[message]; !exists {
		g.messages = append(g.messages, message)
	}
	if !slices.Contains(g.credits[message], credit) {
		g.credits[message] = append(g.credits[message], credit)
	}
}

func (d digest) text() string {
	var out strings.Builder
	fmt.Fprintln(&out, d.summary)
	empty := true
	for _, g := range d.groups {
		if len(g.messages) == 0 {
			continue
		}
		empty = false
		fmt.Fprintf(&out, "\n### %s\n\n", g.heading)
		for _, message := range g.messages {
			fmt.Fprintf(&out, "- %s (%s)\n", message, strings.Join(g.credits[message], " · "))
		}
	}
	if empty {
		fmt.Fprintln(&out, "\nНових підтверджених записів журналу немає.")
	}
	if len(d.warnings) > 0 {
		fmt.Fprintln(&out, "\n### Потребує перевірки\n\n- "+strings.Join(d.warnings, "\n- "))
	}
	return out.String()
}

func (d *digest) compare(file, old, mw, upstream, head string) {
	before, after := readLog(old, file), readLog(upstream, file)
	current := readLog(mw, file)
	merged := after
	if head != "" {
		merged = readLog(head, file)
	}
	origins := sources(old+".."+upstream, file)
	for _, id := range before.ids {
		if !reflect.DeepEqual(before.entries[id], after.entries[id]) {
			d.warnings = append(d.warnings, fmt.Sprintf("%s ID %d змінився або зник в апстрімі.", file, id))
		}
	}
	for _, id := range after.ids {
		e := after.entries[id]
		if _, ok := before.entries[id]; ok || reflect.DeepEqual(current.entries[id], e) {
			continue
		}
		if _, ok := current.entries[id]; ok {
			d.warnings = append(d.warnings, fmt.Sprintf("%s ID %d уже зайнятий у MW.", file, id))
		}
		if !reflect.DeepEqual(merged.entries[id], e) {
			d.warnings = append(d.warnings, fmt.Sprintf("%s ID %d відсутній або змінений після злиття.", file, id))
			continue
		}
		a := origins[id]
		if a.number != "" {
			d.covered[a.number] = true
		}
		credit := escape(e.Author) + ", " + a.reference(file, upstream, e)
		for _, ch := range e.Changes {
			d.add(ch, credit)
		}
	}
}

func (d *digest) remaining(span string) {
	log := raw("log", "--first-parent", "--reverse", "--format=%H%x00%s%x00%b%x00", span)
	fields := strings.Split(log, "\x00")
	for len(fields) >= 3 {
		sha, subject, body := strings.TrimSpace(fields[0]), fields[1], strings.TrimSpace(fields[2])
		fields = fields[3:]
		number := ""
		if m := prNumber.FindStringSubmatch(subject); m != nil {
			number = m[1] + m[2]
		}
		if bot.MatchString(subject) || d.covered[number] {
			continue
		}
		title := subject
		if strings.HasPrefix(subject, "Merge pull request") && body != "" {
			title, _, _ = strings.Cut(body, "\n")
		}
		d.extra = append(d.extra, "- "+(attribution{sha, number}).link()+" "+escape(title))
	}
}

func collect(mw, upstream, head string) digest {
	old := base(mw, upstream)
	span := old + ".." + upstream
	n, err := strconv.Atoi(git("rev-list", "--count", span))
	check(err)
	noun := "комітів"
	if n%100 < 11 || n%100 > 14 {
		switch n % 10 {
		case 1:
			noun = "коміт"
		case 2, 3, 4:
			noun = "коміти"
		}
	}
	d := digest{covered: set{}, summary: fmt.Sprintf("**%d %s з апстріму** · [Порівняння](%s/compare/%s...%s)", n, noun, upstreamURL, old, upstream)}
	for _, title := range []string{"🆕 Нововведення", "🔄 Зміни", "🐛 Виправлення", "🗑️ Видалення"} {
		d.groups = append(d.groups, group{heading: title})
	}
	if head == "" {
		d.summary += "\nПопередній огляд без перевірки результату злиття."
	} else {
		require(ancestor(mw, head) && ancestor(upstream, head), "HEAD must contain both revisions.")
		if git("ls-tree", mw, "--", localLog) == "" {
			d.warnings = append(d.warnings, "У базі MW немає окремого журналу.")
		}
		if len(changes(mw, head, localLog)) > 0 {
			d.warnings = append(d.warnings, "Змінено власний журнал MW. Звірте з базою MW.")
		}
		for _, file := range changes(upstream, head, upstreamFiles()...) {
			d.warnings = append(d.warnings, file+" відрізняється від версії в апстрімі.")
		}
	}
	for _, file := range changes(old, upstream, root) {
		if file == localLog {
			d.warnings = append(d.warnings, "Апстрім змінює журнал MW.")
			continue
		}
		if path.Dir(file)+"/" == root && path.Ext(file) == ".yml" {
			d.compare(file, old, mw, upstream, head)
		}
	}
	d.remaining(span)
	return d
}

func (c cli) showDigest(d digest) {
	fmt.Fprint(c.out, d.text())
	if len(d.extra) > 0 {
		fmt.Fprintln(c.out, "\n### Для рев’ю перед публікацією\n\n"+strings.Join(d.extra, "\n"))
	}
}

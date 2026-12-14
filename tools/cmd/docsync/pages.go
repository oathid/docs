package main

import (
	"bufio"
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// specPages gives the folder of the pages of each OpenAPI document.
var specPages = map[string]string{
	"flow":   "reference/flow-api",
	"admin":  "reference/admin-api",
	"events": "reference/events",
	"hooks":  "reference/hooks",
}

// pagePath gives the page of a copied file, relative to the content root.
func pagePath(key, p string) (string, bool) {
	switch key {
	case "oathid":
		switch {
		case p == "docs/how-to/quickstart.md":
			return "get-started/quickstart.md", true
		case strings.HasPrefix(p, "docs/how-to/") && strings.HasSuffix(p, ".md"):
			return "guides/" + path.Base(p), true
		case p == "docs/errors/README.md":
			return "errors/_index.md", true
		case strings.HasPrefix(p, "docs/errors/") && strings.HasSuffix(p, ".md"):
			return "errors/" + path.Base(p), true
		case p == "api/openapi" || p == "api/openapi/":
			return "reference/_index.md", true
		case strings.HasPrefix(p, "api/openapi/") && strings.HasSuffix(p, ".yaml"):
			dir, ok := specPages[strings.TrimSuffix(path.Base(p), ".yaml")]
			return dir + "/_index.md", ok
		case p == "CHANGELOG.md":
			return "release-notes/server.md", true
		}
	case "sdk-node":
		switch {
		case p == "CHANGELOG.md":
			return "release-notes/sdk-node.md", true
		case strings.HasPrefix(p, "packages/") && path.Base(p) == "README.md" && strings.Count(p, "/") == 2:
			return "sdk/node/" + path.Base(path.Dir(p)) + ".md", true
		}
	}
	return "", false
}

// The weights of copied pages in their sections. The written pages in
// content/en use the gaps between them.
var fixedWeights = map[string]int{
	"docs/how-to/quickstart.md":    1,
	"docs/errors/README.md":        4,
	"docs/how-to/observability.md": 20,
	"packages/flow/README.md":      1,
	"packages/elements/README.md":  2,
	"packages/theme/README.md":     3,
	"oathid/CHANGELOG.md":          1,
	"sdk-node/CHANGELOG.md":        2,
}

func docWeight(p string, errorOrder map[string]int) int {
	if w, ok := fixedWeights[p]; ok {
		return w
	}
	if strings.HasPrefix(p, "docs/errors/") {
		code := strings.TrimSuffix(path.Base(p), ".md")
		if i, ok := errorOrder[code]; ok {
			return i + 1
		}
		return 1000
	}
	return 100
}

var errorRow = regexp.MustCompile("^\\| \\[`([a-z_]+)`\\]")

// errorTableOrder gives the position of each code in the table of the error
// index. The error pages in the sidebar use the same order.
func errorTableOrder(readme []byte) map[string]int {
	order := map[string]int{}
	for _, line := range strings.Split(string(readme), "\n") {
		if m := errorRow.FindStringSubmatch(line); m != nil {
			order[m[1]] = len(order)
		}
	}
	return order
}

// linkTitles gives a short title for the sidebar.
var linkTitles = map[string]string{
	"docs/how-to/observability.md": "Observability",
}

var titleOverrides = map[string]string{
	"docs/errors/README.md": "Error codes",
	"oathid/CHANGELOG.md":   "Server",
	"sdk-node/CHANGELOG.md": "SDK for Node.js",
}

// renderDoc makes a page from a copied Markdown file. The first heading
// becomes the title. Relative links go to the page of their target, else
// to the file in the code repository.
func renderDoc(data []byte, s source, p string, f upstreamFolder, weight int) ([]byte, error) {
	title, body, err := splitTitle(data)
	if err != nil {
		return nil, err
	}
	if t, ok := titleOverrides[p]; ok {
		title = t
	}
	description := firstParagraph(body)
	if strings.HasPrefix(p, "docs/errors/") {
		if t := tableValue(body, "Title"); t != "" {
			description = t
		}
	}
	body = rewriteLinks(body, s, p, f)
	return page(frontMatter{title: title, linkTitle: linkTitles[p], description: description, weight: weight, source: s, path: p}, body), nil
}

// renderChangelog makes a release notes page. It removes an empty section
// "Unreleased" and its link reference.
func renderChangelog(data []byte, s source, p string, f upstreamFolder, weight int) ([]byte, error) {
	_, body, err := splitTitle(data)
	if err != nil {
		return nil, err
	}
	body = dropEmptyUnreleased(body)
	description := firstParagraph(body)
	body = rewriteLinks(body, s, p, f)
	return page(frontMatter{title: titleOverrides[s.Key+"/"+p], description: description, weight: weight, source: s, path: p}, body), nil
}

func splitTitle(data []byte) (string, string, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "# ") {
			return "", "", fmt.Errorf("the first line is not a level 1 heading: %q", line)
		}
		rest := lines[i+1:]
		for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
			rest = rest[1:]
		}
		return strings.TrimSpace(strings.TrimPrefix(line, "# ")), strings.Join(rest, "\n"), nil
	}
	return "", "", fmt.Errorf("the file is empty")
}

func dropEmptyUnreleased(body string) string {
	lines := strings.Split(body, "\n")
	var out []string
	removed := false
	for i := 0; i < len(lines); i++ {
		if lines[i] == "## [Unreleased]" {
			j := i + 1
			empty := true
			for ; j < len(lines) && !strings.HasPrefix(lines[j], "## ") && !linkDef.MatchString(lines[j]); j++ {
				if strings.TrimSpace(lines[j]) != "" {
					empty = false
				}
			}
			if empty {
				removed = true
				i = j - 1
				continue
			}
		}
		out = append(out, lines[i])
	}
	if !removed {
		return body
	}
	kept := out[:0]
	for _, l := range out {
		if !strings.HasPrefix(l, "[Unreleased]: ") {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}

var linkDef = regexp.MustCompile(`^\[[^\]]+\]: `)

// A Markdown inline link. Images use the same form after "!".
var linkPattern = regexp.MustCompile(`\]\(([^)\s]+)\)`)

func rewriteLinks(body string, s source, p string, f upstreamFolder) string {
	var b strings.Builder
	sc := bufio.NewScanner(strings.NewReader(body))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	fence := ""
	for sc.Scan() {
		line := sc.Text()
		trimmed := strings.TrimSpace(line)
		switch {
		case fence != "":
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case strings.HasPrefix(trimmed, "```"):
			fence = "```"
		case strings.HasPrefix(trimmed, "~~~"):
			fence = "~~~"
		default:
			line = rewriteLine(line, s, p)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// rewriteLine changes the links of one line outside code spans.
func rewriteLine(line string, s source, p string) string {
	parts := strings.Split(line, "`")
	for i := 0; i < len(parts); i += 2 {
		parts[i] = linkPattern.ReplaceAllStringFunc(parts[i], func(m string) string {
			dest := m[2 : len(m)-1]
			return "](" + rewriteDest(dest, s, p) + ")"
		})
	}
	return strings.Join(parts, "`")
}

var schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

func rewriteDest(dest string, s source, p string) string {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.HasPrefix(dest, "/") || schemePattern.MatchString(dest) {
		return dest
	}
	target, fragment, _ := strings.Cut(dest, "#")
	resolved := path.Clean(path.Join(path.Dir(p), target))
	if strings.HasPrefix(resolved, "../") || resolved == ".." {
		return dest
	}
	suffix := ""
	if fragment != "" {
		suffix = "#" + fragment
	}
	if page, ok := pagePath(s.Key, resolved); ok {
		return "/" + page + suffix
	}
	return "https://github.com/" + s.Repository + "/blob/" + s.Ref + "/" + resolved + suffix
}

type frontMatter struct {
	title       string
	linkTitle   string
	description string
	weight    int
	source    source
	path      string
}

// page writes the front matter and the body of a generated page.
func page(fm frontMatter, body string) []byte {
	var b bytes.Buffer
	b.WriteString("---\n")
	fmt.Fprintf(&b, "# Generated by docsync from %s %s at %s (%s).\n", fm.source.Repository, fm.path, fm.source.Ref, short(fm.source.Commit))
	b.WriteString("# Do not change this file. Change the source, then run scripts/sync.sh.\n")
	fmt.Fprintf(&b, "title: %s\n", strconv.Quote(fm.title))
	linkTitle := fm.linkTitle
	if linkTitle == "" {
		if before, _, ok := strings.Cut(fm.title, ": "); ok {
			linkTitle = before
		}
	}
	if linkTitle != "" {
		fmt.Fprintf(&b, "linkTitle: %s\n", strconv.Quote(linkTitle))
	}
	if d := oneLine(fm.description); d != "" {
		fmt.Fprintf(&b, "description: %s\n", strconv.Quote(d))
	}
	fmt.Fprintf(&b, "weight: %d\n", fm.weight)
	fmt.Fprintf(&b, "editURL: %s\n", strconv.Quote("https://github.com/"+fm.source.Repository+"/edit/main/"+fm.path))
	b.WriteString("params:\n  source:\n")
	fmt.Fprintf(&b, "    repository: %s\n", strconv.Quote(fm.source.Repository))
	fmt.Fprintf(&b, "    path: %s\n", strconv.Quote(fm.path))
	fmt.Fprintf(&b, "    ref: %s\n", strconv.Quote(fm.source.Ref))
	fmt.Fprintf(&b, "    commit: %s\n", strconv.Quote(fm.source.Commit))
	fmt.Fprintf(&b, "    license: %s\n", strconv.Quote(fm.source.License))
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimLeft(body, "\n"))
	if !strings.HasSuffix(body, "\n") {
		b.WriteString("\n")
	}
	return b.Bytes()
}

// firstParagraph gives the first paragraph of a body if it is plain text, for
// the description of the page. It is empty for a table, a list, a heading or
// code.
func firstParagraph(body string) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimLeft(body, "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			break
		}
		lines = append(lines, strings.TrimSpace(line))
	}
	if len(lines) == 0 {
		return ""
	}
	switch lines[0][0] {
	case '|', '-', '*', '#', '`', '<', '>', '!', '[':
		return ""
	}
	if lines[0][0] >= '0' && lines[0][0] <= '9' && strings.Contains(lines[0], ". ") {
		return ""
	}
	return oneLine(strings.Join(lines, " "))
}

// tableValue gives the value of a row "| key | value |" of a Markdown table.
func tableValue(body, key string) string {
	prefix := "| " + key + " |"
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, prefix), "|"))
		}
	}
	return ""
}

// oneLine joins the lines of a text, and removes the Markdown links and code marks.
func oneLine(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "**", "")
	return strings.Join(strings.Fields(s), " ")
}

var mdLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

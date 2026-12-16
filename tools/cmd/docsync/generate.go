package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

const (
	moduleFile    = "config/_default/module.toml"
	versionsFile  = "config/_default/versions.toml"
	versionsData  = "data/versions.toml"
	beginVersions = "# BEGIN versions (docsync generate writes this block. Do not change it by hand.)"
	endVersions   = "# END versions"
)

// output is the set of files that generate makes, by path from the root.
type output map[string][]byte

// writeGenerated writes the output of generate to the repository.
func writeGenerated(root string) error {
	out, err := generate(root)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(root, "generated")); err != nil {
		return err
	}
	for _, p := range out.paths() {
		target := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, out[p], 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("docsync: generated %d files\n", len(out))
	return nil
}

// check fails if a committed file is different from the output of generate.
func check(root string) error {
	out, err := generate(root)
	if err != nil {
		return err
	}
	var problems []string
	for _, p := range out.paths() {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			problems = append(problems, "missing: "+p)
		case err != nil:
			return err
		case !bytes.Equal(data, out[p]):
			problems = append(problems, "changed: "+p)
		}
	}
	err = filepath.WalkDir(filepath.Join(root, "generated"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if _, ok := out[filepath.ToSlash(rel)]; !ok {
			problems = append(problems, "not generated: "+filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("the generated files are not current:\n  %s\nRun scripts/sync.sh generate, or change the source in the code repository and run scripts/sync.sh again", strings.Join(problems, "\n  "))
	}
	fmt.Printf("docsync: the %d generated files are current\n", len(out))
	return nil
}

func (o output) paths() []string {
	ps := make([]string, 0, len(o))
	for p := range o {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// upstreamFolder is one folder of upstream/: a version or "shared".
type upstreamFolder struct {
	name    string
	dir     string
	sources map[string]source
}

func (f upstreamFolder) read(key, p string) ([]byte, error) {
	return os.ReadFile(filepath.Join(f.dir, key, filepath.FromSlash(p)))
}

func readFolder(root, name string) (upstreamFolder, error) {
	f := upstreamFolder{name: name, dir: filepath.Join(root, "upstream", name), sources: map[string]source{}}
	data, err := os.ReadFile(filepath.Join(f.dir, "SOURCE"))
	if err != nil {
		return f, fmt.Errorf("upstream/%s: %w (run scripts/sync.sh)", name, err)
	}
	var sf sourceFile
	if err := yaml.Unmarshal(data, &sf); err != nil {
		return f, fmt.Errorf("upstream/%s/SOURCE: %w", name, err)
	}
	for _, s := range sf.Sources {
		f.sources[s.Key] = s
	}
	return f, nil
}

// versions gives the version folders in upstream/: latest first, then the
// folders vX.Y, the newest first.
func versions(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "upstream"))
	if err != nil {
		return nil, fmt.Errorf("upstream/: %w (run scripts/sync.sh)", err)
	}
	var vs []string
	latest := false
	for _, e := range entries {
		switch {
		case !e.IsDir():
		case e.Name() == latestVersion:
			latest = true
		case versionLine.MatchString(e.Name()):
			vs = append(vs, e.Name())
		}
	}
	sort.Slice(vs, func(i, j int) bool { return versionLess(vs[j], vs[i]) })
	if latest {
		vs = append([]string{latestVersion}, vs...)
	}
	if len(vs) == 0 {
		return nil, errors.New("upstream/ has no version folder: run scripts/sync.sh -version latest")
	}
	return vs, nil
}

func versionLess(a, b string) bool {
	ma, mb := versionLine.FindStringSubmatch(a), versionLine.FindStringSubmatch(b)
	for i := 1; i <= 2; i++ {
		x, _ := strconv.Atoi(ma[i])
		y, _ := strconv.Atoi(mb[i])
		if x != y {
			return x < y
		}
	}
	return false
}

func generate(root string) (output, error) {
	vs, err := versions(root)
	if err != nil {
		return nil, err
	}
	out := output{}
	releases := map[string]string{}
	for _, v := range vs {
		f, err := readFolder(root, v)
		if err != nil {
			return nil, err
		}
		if err := generateVersion(out, f); err != nil {
			return nil, fmt.Errorf("upstream/%s: %w", v, err)
		}
		releases[v] = f.sources["oathid"].Ref
	}
	shared, err := readFolder(root, "shared")
	if err != nil {
		return nil, err
	}
	if err := generateShared(out, shared); err != nil {
		return nil, fmt.Errorf("upstream/shared: %w", err)
	}
	out[versionsFile] = versionsConfig(vs)
	out[versionsData] = versionLabels(vs, releases)
	module, err := os.ReadFile(filepath.Join(root, moduleFile))
	if err != nil {
		return nil, err
	}
	module, err = replaceBlock(module, moduleMounts(vs))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", moduleFile, err)
	}
	out[moduleFile] = module
	return out, nil
}

// versionsConfig gives the Hugo versions: the first is the default version.
func versionsConfig(vs []string) []byte {
	var b strings.Builder
	b.WriteString("# Generated by docsync from the folders upstream/latest and upstream/vX.Y. Do not\n")
	b.WriteString("# change this file: add or remove a version folder with scripts/sync.sh. The first\n")
	b.WriteString("# version is the default version. Hugo publishes it at the root, and each other\n")
	b.WriteString("# version at /<version>/.\n\n")
	for i, v := range vs {
		fmt.Fprintf(&b, "[%q]\nweight = %d\n", v, i+1)
		if i < len(vs)-1 {
			b.WriteString("\n")
		}
	}
	return []byte(b.String())
}

// versionLabels gives the data of the version menu
// (layouts/_partials/version-menu.html): the release of the version latest,
// and the archive versions. A 0.x line is an archive (owner ruling of
// 2026-12-16).
func versionLabels(vs []string, releases map[string]string) []byte {
	var b strings.Builder
	b.WriteString("# Generated by docsync from upstream/*/SOURCE. Do not change this file. The\n")
	b.WriteString("# version menu (layouts/_partials/version-menu.html) shows these values.\n")
	for _, v := range vs {
		switch {
		case v == latestVersion:
			fmt.Fprintf(&b, "\n[%q]\nrelease = %q\n", v, releases[v])
		case strings.HasPrefix(v, "v0."):
			fmt.Fprintf(&b, "\n[%q]\narchive = true\n", v)
		}
	}
	return []byte(b.String())
}

func moduleMounts(vs []string) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "\n[[mounts]]\nsource = %q\ntarget = \"content\"\n[mounts.sites.matrix]\nlanguages = [\"en\"]\nversions = [%q]\n", "generated/"+v, v)
	}
	return b.String()
}

func replaceBlock(file []byte, block string) ([]byte, error) {
	s := string(file)
	i := strings.Index(s, beginVersions)
	j := strings.Index(s, endVersions)
	if i < 0 || j < i {
		return nil, fmt.Errorf("the markers %q and %q are missing", beginVersions, endVersions)
	}
	return []byte(s[:i+len(beginVersions)] + "\n" + block + "\n" + s[j:]), nil
}

// generateVersion makes the pages of one version in generated/<version>/.
func generateVersion(out output, f upstreamFolder) error {
	base := "generated/" + f.name + "/"
	oathid, ok := f.sources["oathid"]
	if !ok {
		return errors.New("SOURCE has no oathid source")
	}
	errorOrder := map[string]int{}
	if data, err := f.read("oathid", "docs/errors/README.md"); err == nil {
		errorOrder = errorTableOrder(data)
	}
	for _, p := range oathid.Files {
		data, err := f.read("oathid", p)
		if err != nil {
			return err
		}
		switch {
		case strings.HasPrefix(p, "api/openapi/") && strings.HasSuffix(p, ".yaml"):
			spec := strings.TrimSuffix(path.Base(p), ".yaml")
			dir, ok := specPages[spec]
			if !ok {
				return fmt.Errorf("%s: no page for this OpenAPI document: add it to specPages", p)
			}
			pages, err := renderSpec(spec, dir, data, oathid, p)
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			for name, content := range pages {
				out[base+dir+"/"+name] = content
			}
			out[base+dir+"/"+path.Base(p)] = data
		default:
			target, ok := pagePath("oathid", p)
			if !ok {
				return fmt.Errorf("%s: no page for this file: add it to pagePath", p)
			}
			weight := docWeight(p, errorOrder)
			page, err := renderDoc(data, oathid, p, f, weight)
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			out[base+target] = page
		}
	}
	sdk, ok := f.sources["sdk-node"]
	if !ok {
		return errors.New("SOURCE has no sdk-node source")
	}
	for _, p := range sdk.Files {
		data, err := f.read("sdk-node", p)
		if err != nil {
			return err
		}
		target, ok := pagePath("sdk-node", p)
		if !ok {
			return fmt.Errorf("%s: no page for this file: add it to pagePath", p)
		}
		page, err := renderDoc(data, sdk, p, f, docWeight(p, nil))
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		out[base+target] = page
	}
	return nil
}

// generateShared makes the pages that all versions show: the release notes.
func generateShared(out output, f upstreamFolder) error {
	for _, key := range repoKeys {
		s, ok := f.sources[key]
		if !ok {
			return fmt.Errorf("SOURCE has no %s source", key)
		}
		for _, p := range s.Files {
			data, err := f.read(key, p)
			if err != nil {
				return err
			}
			target, ok := pagePath(key, p)
			if !ok {
				return fmt.Errorf("%s: no page for this file: add it to pagePath", p)
			}
			page, err := renderChangelog(data, s, p, f, docWeight(key+"/"+p, nil))
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			out["generated/shared/"+target] = page
		}
	}
	return nil
}

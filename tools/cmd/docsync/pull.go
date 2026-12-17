package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

type pullOptions struct {
	version      string
	oathidDir    string
	sdkNodeDir   string
	oathidRef    string
	sdkNodeRef   string
	changelogRef string
}

// sourceFile is the SOURCE file of one folder in upstream/.
type sourceFile struct {
	Sources []source `yaml:"sources"`
}

// source is one code repository in a SOURCE file.
type source struct {
	Key        string   `yaml:"key"`
	Repository string   `yaml:"repository"`
	Ref        string   `yaml:"ref"`
	Commit     string   `yaml:"commit"`
	License    string   `yaml:"license"`
	Files      []string `yaml:"files"`
}

// latestVersion is the version of the site for the newest 0.x release.
const latestVersion = "latest"

// The files that pull copies. The patterns use path.Match.
var (
	versionFiles = map[string][]string{
		"oathid":   {"docs/how-to/*.md", "docs/errors/*.md", "api/openapi/*.yaml"},
		"sdk-node": {"packages/*/README.md"},
	}
	sharedFiles = map[string][]string{
		"oathid":   {"CHANGELOG.md"},
		"sdk-node": {"CHANGELOG.md"},
	}
	repoKeys     = []string{"oathid", "sdk-node"}
	versionLine  = regexp.MustCompile(`^v(\d+)\.(\d+)$`)
	sourceHeader = "# The source of the copies in this folder. Do not change it by hand: run scripts/sync.sh.\n"
)

func pull(root string, o pullOptions) error {
	if !isVersion(o.version) {
		return fmt.Errorf("give -version as latest or vMAJOR.MINOR, for example v1.0 (got %q)", o.version)
	}
	if isZeroLine(o.version) {
		return fmt.Errorf("%s is a 0.x line: the site has no 0.x lines. During 0.x, copy the newest release with -version latest", o.version)
	}
	dirs := map[string]string{
		"oathid":   or(o.oathidDir, filepath.Join(root, "..", "oathid")),
		"sdk-node": or(o.sdkNodeDir, filepath.Join(root, "..", "sdk-node")),
	}
	server, err := serverRef(dirs["oathid"], o.version)
	if err != nil {
		return err
	}
	sdk, err := newestTag(dirs["sdk-node"], "v*")
	if err != nil {
		return err
	}
	if err := requireNewest("-oathid-ref", o.oathidRef, server); err != nil {
		return err
	}
	if err := requireNewest("-sdk-node-ref", o.sdkNodeRef, sdk); err != nil {
		return err
	}
	refs := map[string]string{"oathid": server, "sdk-node": sdk}
	if err := copyFolder(root, o.version, dirs, refs, versionFiles, true); err != nil {
		return err
	}
	changelogRefs := map[string]string{}
	for _, key := range repoKeys {
		ref := o.changelogRef
		if ref == "" {
			ref = "origin/main"
			if _, err := revParse(dirs[key], ref); err != nil {
				ref = "main"
			}
		}
		changelogRefs[key] = ref
	}
	return copyFolder(root, "shared", dirs, changelogRefs, sharedFiles, false)
}

// copyFolder writes upstream/<name>/ again from the given refs. If tags is
// true, each ref is a release tag, and git resolves it only as
// refs/tags/<ref>: a branch or a different ref with the same name cannot take
// the place of the tag.
func copyFolder(root, name string, dirs, refs map[string]string, patterns map[string][]string, tags bool) error {
	out := filepath.Join(root, "upstream", name)
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	var sf sourceFile
	for _, key := range repoKeys {
		dir := dirs[key]
		ref := refs[key]
		if tags {
			ref = "refs/tags/" + ref
		}
		commit, err := revParse(dir, ref)
		if err != nil {
			return fmt.Errorf("%s: cannot find ref %q: %w", dir, refs[key], err)
		}
		files, err := listFiles(dir, commit, patterns[key])
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("%s at %s has no files that match %v", dir, refs[key], patterns[key])
		}
		for _, f := range files {
			data, err := gitOutput(dir, "show", commit+":"+f)
			if err != nil {
				return err
			}
			target := filepath.Join(out, key, filepath.FromSlash(f))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(target, data, 0o644); err != nil {
				return err
			}
		}
		sf.Sources = append(sf.Sources, source{
			Key:        key,
			Repository: repoName(dir, key),
			Ref:        refs[key],
			Commit:     commit,
			License:    "Apache-2.0",
			Files:      files,
		})
	}
	data, err := yaml.Marshal(sf)
	if err != nil {
		return err
	}
	fmt.Printf("docsync: wrote upstream/%s from %s\n", name, describeSources(sf))
	return os.WriteFile(filepath.Join(out, "SOURCE"), append([]byte(sourceHeader), data...), 0o644)
}

func describeSources(sf sourceFile) string {
	var parts []string
	for _, s := range sf.Sources {
		parts = append(parts, fmt.Sprintf("%s %s (%s)", s.Repository, s.Ref, short(s.Commit)))
	}
	return strings.Join(parts, ", ")
}

// isVersion tells if a name is a version of the site: latest or vX.Y.
func isVersion(name string) bool {
	return name == latestVersion || versionLine.MatchString(name)
}

// isZeroLine tells if a name is a 0.x line, for example v0.1. During 0.x, the
// site has only the version latest, thus the site has no 0.x lines.
func isZeroLine(name string) bool {
	return strings.HasPrefix(name, "v0.")
}

// serverRef gives the release tag of the server docs for a version of the
// site (owner ruling of 2026-12-16). The docs never come from main, because
// main can hold changes that have no release.
//   - During 0.x, the site has only the version latest. It comes from the
//     newest release tag.
//   - From 1.0, each minor line vX.Y is a version, from the newest tag of
//     that line. Then the sync refuses latest, and the maintainers change the
//     site to one version for each minor line (README).
func serverRef(dir, version string) (string, error) {
	newest, err := newestTag(dir, "v*")
	if err != nil {
		return "", err
	}
	if version == latestVersion {
		if !strings.HasPrefix(newest, "v0.") {
			return "", fmt.Errorf("the newest release is %s: from 1.0, the site has one version for each minor line. Read \"Versions of the docs\" in the README", newest)
		}
		return newest, nil
	}
	return newestTag(dir, version+".*")
}

// requireNewest accepts the ref of a flag only if it is empty or the newest
// release tag of the version. The docs of a version never come from main or
// from an earlier tag, because then the site gives text that has no release,
// or text that a release replaced.
func requireNewest(flag, given, newest string) error {
	if given == "" || given == newest {
		return nil
	}
	return fmt.Errorf("%s %s is not the newest release tag %s: the docs of a version come only from its newest release tag. Remove the flag, or give %s", flag, given, newest, newest)
}

var releaseTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// newestTag gives the newest release tag vX.Y.Z that matches a git pattern,
// for example "v*" or "v1.0.*".
func newestTag(dir, pattern string) (string, error) {
	out, err := gitOutput(dir, "tag", "--list", pattern, "--sort=-v:refname")
	if err != nil {
		return "", err
	}
	for _, tag := range strings.Fields(string(out)) {
		if releaseTag.MatchString(tag) {
			return tag, nil
		}
	}
	return "", fmt.Errorf("%s has no release tag that matches %s: fetch the tags of the checkout (git fetch --tags), or make sure that the version has a release", dir, pattern)
}

func listFiles(dir, commit string, patterns []string) ([]string, error) {
	out, err := gitOutput(dir, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		for _, p := range patterns {
			if ok, _ := path.Match(p, f); ok {
				files = append(files, f)
				break
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

func revParse(dir, ref string) (string, error) {
	out, err := gitOutput(dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

var remotePattern = regexp.MustCompile(`github\.com[:/]([^/]+/[^/]+?)(\.git)?$`)

// repoName gives owner/name from the remote origin, else oathid/<key>.
func repoName(dir, key string) string {
	out, err := gitOutput(dir, "remote", "get-url", "origin")
	if err == nil {
		if m := remotePattern.FindStringSubmatch(strings.TrimSpace(string(out))); m != nil {
			return m[1]
		}
	}
	return "oathid/" + key
}

func gitOutput(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git -C %s %s: %v %s", dir, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

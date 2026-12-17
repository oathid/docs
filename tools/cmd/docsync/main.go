// Command docsync copies the user docs of the OathID code repositories into
// the site and makes the pages of the site from them.
//
//	docsync pull -version latest|vX.Y [-oathid DIR] [-sdk-node DIR] [-oathid-ref REF] [-sdk-node-ref REF] [-changelog-ref REF]
//	docsync generate
//	docsync check
//
// pull reads the files from git objects of the sibling checkouts, not from
// their working trees. During 0.x, the site has only the version latest, and
// its server docs come from the newest release tag. From 1.0, a line vX.Y
// comes from its newest tag. The docs never come from main. The SDK
// docs come from the newest release tag of sdk-node, because the SDK has its
// own version line (record 0018). The flags -oathid-ref and -sdk-node-ref
// accept only these tags: each other ref stops the command before it copies
// a file. It writes the copies without changes into
// upstream/<version>/ and upstream/shared/, with a SOURCE file in each folder.
// Then it runs generate.
//
// generate makes the pages in generated/ from upstream/, and the version
// configuration in config/_default/. Each folder upstream/latest or
// upstream/vX.Y is one version of the docs. latest, else the newest line, is
// the default version.
//
// check runs generate in memory and fails if the committed files are
// different. The pre-commit hook and CI run it. Thus a hand edit of a
// generated file fails.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "docsync:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: docsync pull|generate|check [flags]")
	}
	command, args := args[0], args[1:]
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	root := fs.String("root", "", "the root of the docs repository (default: the git top level of the current folder)")
	var p pullOptions
	if command == "pull" {
		fs.StringVar(&p.version, "version", "", "the version of the docs: latest (the newest 0.x release), or a line vX.Y from 1.0")
		fs.StringVar(&p.oathidDir, "oathid", "", "the checkout of oathid/oathid (default: ../oathid next to the root)")
		fs.StringVar(&p.sdkNodeDir, "sdk-node", "", "the checkout of oathid/sdk-node (default: ../sdk-node next to the root)")
		fs.StringVar(&p.oathidRef, "oathid-ref", "", "the git ref in oathid: only the newest release tag of the version (the default), else the command stops")
		fs.StringVar(&p.sdkNodeRef, "sdk-node-ref", "", "the git ref in sdk-node: only the newest release tag (the default), else the command stops")
		fs.StringVar(&p.changelogRef, "changelog-ref", "", "the git ref of the changelogs (default: origin/main, else main)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	dir, err := repoRoot(*root)
	if err != nil {
		return err
	}
	switch command {
	case "pull":
		if err := pull(dir, p); err != nil {
			return err
		}
		return writeGenerated(dir)
	case "generate":
		return writeGenerated(dir)
	case "check":
		return check(dir)
	default:
		return fmt.Errorf("unknown command %q: use pull, generate or check", command)
	}
}

func repoRoot(root string) (string, error) {
	if root != "" {
		return filepath.Abs(root)
	}
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("cannot find the repository root: give -root")
	}
	return strings.TrimSpace(string(out)), nil
}

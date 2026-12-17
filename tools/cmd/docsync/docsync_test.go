package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnchorAndHumanize(t *testing.T) {
	for in, want := range map[string]string{
		"startFlow":               "start-flow",
		"StartFlowRequest":        "start-flow-request",
		"APIKeyCreate":            "api-key-create",
		"oathid.identity.created": "oathid-identity-created",
		"before_registration":     "before-registration",
	} {
		if got := anchor(in); got != want {
			t.Errorf("anchor(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"flows":            "Flows",
		"flow-definitions": "Flow definitions",
		"api-keys":         "API keys",
	} {
		if got := humanize(in); got != want {
			t.Errorf("humanize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRewriteDest(t *testing.T) {
	s := source{Key: "oathid", Repository: "oathid/oathid", Ref: "v0.1.0"}
	tests := []struct{ from, dest, want string }{
		{"docs/how-to/observability.md", "quickstart.md", "/get-started/quickstart.md"},
		{"docs/how-to/observability.md", "quickstart.md#2-start-the-stack", "/get-started/quickstart.md#2-start-the-stack"},
		{"docs/errors/README.md", "rate_limited.md", "/errors/rate_limited.md"},
		{"docs/how-to/quickstart.md", "../../api/openapi", "/reference/_index.md"},
		{"docs/how-to/quickstart.md", "../../deploy/compose.yaml", "https://github.com/oathid/oathid/blob/v0.1.0/deploy/compose.yaml"},
		{"docs/how-to/quickstart.md", "https://example.com/a.md", "https://example.com/a.md"},
		{"docs/how-to/quickstart.md", "#troubleshooting", "#troubleshooting"},
	}
	for _, tt := range tests {
		if got := rewriteDest(tt.dest, s, tt.from); got != tt.want {
			t.Errorf("rewriteDest(%q from %s) = %q, want %q", tt.dest, tt.from, got, tt.want)
		}
	}
}

func TestRewriteLinksKeepsCode(t *testing.T) {
	s := source{Key: "oathid", Repository: "oathid/oathid", Ref: "main"}
	body := "See [the guide](quickstart.md) and `[x](quickstart.md)`.\n\n```md\n[y](quickstart.md)\n```\n"
	got := rewriteLinks(body, s, "docs/how-to/observability.md", upstreamFolder{})
	want := "See [the guide](/get-started/quickstart.md) and `[x](quickstart.md)`.\n\n```md\n[y](quickstart.md)\n```\n"
	if got != want {
		t.Errorf("rewriteLinks:\n got %q\nwant %q", got, want)
	}
}

func TestSplitTitle(t *testing.T) {
	title, body, err := splitTitle([]byte("\n# Quickstart: the first sign-in\n\nText.\n"))
	if err != nil || title != "Quickstart: the first sign-in" || body != "Text.\n" {
		t.Errorf("splitTitle = %q, %q, %v", title, body, err)
	}
	if _, _, err := splitTitle([]byte("Text without a heading\n")); err == nil {
		t.Error("splitTitle accepted a file without a level 1 heading")
	}
}

func TestDropEmptyUnreleased(t *testing.T) {
	in := "Intro.\n\n## [Unreleased]\n\n## [0.1.0] - 2026-12-13\n\n- Item\n\n[Unreleased]: https://x/compare/v0.1.0...HEAD\n[0.1.0]: https://x/releases/tag/v0.1.0\n"
	got := dropEmptyUnreleased(in)
	if strings.Contains(got, "Unreleased") {
		t.Errorf("the empty section stays:\n%s", got)
	}
	kept := "## [Unreleased]\n\n### Added\n\n- New\n\n## [0.1.0] - 2026-12-13\n\n[Unreleased]: https://x\n"
	if got := dropEmptyUnreleased(kept); got != kept {
		t.Errorf("a section with entries changed:\n%s", got)
	}
}

func TestErrorTableOrder(t *testing.T) {
	order := errorTableOrder([]byte("| Code |\n|---|\n| [`invalid_request`](invalid_request.md) | 400 |\n| [`rate_limited`](rate_limited.md) | 429 |\n"))
	if order["invalid_request"] != 0 || order["rate_limited"] != 1 {
		t.Errorf("errorTableOrder = %v", order)
	}
}

const testSpec = `openapi: 3.1.0
info:
  title: OathID Flow API
  version: 0.1.0
  summary: The test API.
tags:
  - name: flows
    description: Start flows.
paths:
  /v1/flows:
    post:
      tags: [flows]
      operationId: startFlow
      summary: Start a flow
      security: []
      parameters:
        - $ref: '#/components/parameters/Key'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/StartFlowRequest'
      responses:
        '201':
          description: The flow started.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Flow'
components:
  parameters:
    Key:
      name: Idempotency-Key
      in: header
      schema:
        type: string
  schemas:
    StartFlowRequest:
      type: object
      required: [type]
      properties:
        type:
          type: string
          enum: [sign_in, registration]
        mode:
          allOf:
            - $ref: '#/components/schemas/Mode'
          default: browser
    Mode:
      type: string
      enum: [browser, native]
    Flow:
      type: object
      properties:
        id:
          type: string
        return_to:
          type: [string, 'null']
          format: uri
`

func TestRenderSpec(t *testing.T) {
	pages, err := renderSpec("flow", "reference/flow-api", []byte(testSpec), source{Repository: "oathid/oathid", Ref: "main", Commit: "abc1234def"}, "api/openapi/flow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"_index.md", "flows.md", "types.md"} {
		if _, ok := pages[name]; !ok {
			t.Fatalf("no page %s", name)
		}
	}
	flows := string(pages["flows.md"])
	for _, want := range []string{
		`title: "Flows"`,
		"## Start a flow {#start-flow}",
		"`POST /v1/flows`",
		"Authentication: none.",
		"| `Idempotency-Key` | header | string | No |",
		"Schema: [StartFlowRequest](types.md#type-start-flow-request).",
		"| `type` | string | Yes | Values: `sign_in`, `registration`. |",
		"| `mode` | [Mode](types.md#type-mode) | No | Default: `browser`. |",
		"| `201` | The flow started. | [Flow](types.md#type-flow) (`application/json`) |",
	} {
		if !strings.Contains(flows, want) {
			t.Errorf("flows.md has no %q:\n%s", want, flows)
		}
	}
	types := string(pages["types.md"])
	if !strings.Contains(types, "| `return_to` | string (uri) or null | No |") {
		t.Errorf("types.md has no nullable type:\n%s", types)
	}
	index := string(pages["_index.md"])
	if !strings.Contains(index, `{{< openapi-download file="flow.yaml" >}}`) || !strings.Contains(index, "[Start a flow](flows.md#start-flow)") {
		t.Errorf("_index.md:\n%s", index)
	}
}

func TestRenderSpecRefusesTypesTag(t *testing.T) {
	spec := strings.Replace(testSpec, "tags: [flows]", "tags: [types]", 1)
	if _, err := renderSpec("flow", "reference/flow-api", []byte(spec), source{}, "api/openapi/flow.yaml"); err == nil {
		t.Error("a tag named types gave no error")
	}
}

func TestVersionOrderAndConfig(t *testing.T) {
	if !versionLess("v1.9", "v1.10") || versionLess("v2.0", "v1.10") {
		t.Error("versionLess does not compare numbers")
	}
	cfg := string(versionsConfig([]string{"v1.10", "v1.9"}))
	if !strings.Contains(cfg, "[\"v1.10\"]\nweight = 1") || !strings.Contains(cfg, "[\"v1.9\"]\nweight = 2") {
		t.Errorf("versionsConfig:\n%s", cfg)
	}
	root := t.TempDir()
	for _, d := range []string{"v1.1", "v1.10", "latest", "shared", "v1.9"} {
		if err := os.MkdirAll(filepath.Join(root, "upstream", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if vs, err := versions(root); err != nil || strings.Join(vs, " ") != "latest v1.10 v1.9 v1.1" {
		t.Errorf("versions = %v, %v", vs, err)
	}
	zero := t.TempDir()
	for _, d := range []string{"latest", "v0.1"} {
		if err := os.MkdirAll(filepath.Join(zero, "upstream", d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if vs, err := versions(zero); err == nil || !strings.Contains(err.Error(), "upstream/v0.1 is a 0.x line") {
		t.Errorf("versions accepted a 0.x folder: %v, %v", vs, err)
	}
	out, err := replaceBlock([]byte("a\n"+beginVersions+"\nold\n"+endVersions+"\nb\n"), "new")
	if err != nil || string(out) != "a\n"+beginVersions+"\nnew\n"+endVersions+"\nb\n" {
		t.Errorf("replaceBlock = %q, %v", out, err)
	}
}

// TestGenerateAndCheck makes a small repository, generates it and finds a hand edit.
func TestGenerateAndCheck(t *testing.T) {
	root := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(moduleFile, "x = 1\n"+beginVersions+"\n"+endVersions+"\n")
	write("upstream/latest/SOURCE", "sources:\n  - key: oathid\n    repository: oathid/oathid\n    ref: main\n    commit: abc\n    license: Apache-2.0\n    files: [docs/how-to/quickstart.md, api/openapi/flow.yaml]\n  - key: sdk-node\n    repository: oathid/sdk-node\n    ref: v0.2.0\n    commit: def\n    license: Apache-2.0\n    files: [packages/flow/README.md]\n")
	write("upstream/latest/oathid/docs/how-to/quickstart.md", "# Quickstart\n\nText.\n")
	write("upstream/latest/oathid/api/openapi/flow.yaml", testSpec)
	write("upstream/latest/sdk-node/packages/flow/README.md", "# @oathid/flow\n\nText.\n")
	write("upstream/shared/SOURCE", "sources:\n  - key: oathid\n    repository: oathid/oathid\n    ref: main\n    commit: abc\n    license: Apache-2.0\n    files: [CHANGELOG.md]\n  - key: sdk-node\n    repository: oathid/sdk-node\n    ref: main\n    commit: def\n    license: Apache-2.0\n    files: [CHANGELOG.md]\n")
	write("upstream/shared/oathid/CHANGELOG.md", "# Changelog\n\n## [0.1.0] - 2026-12-13\n\n- Item\n")
	write("upstream/shared/sdk-node/CHANGELOG.md", "# Changelog\n\n## [0.1.0] - 2026-12-13\n\n- Item\n")

	if err := writeGenerated(root); err != nil {
		t.Fatal(err)
	}
	if err := check(root); err != nil {
		t.Fatalf("check after generate: %v", err)
	}
	for _, p := range []string{
		"generated/latest/get-started/quickstart.md",
		"generated/latest/reference/flow-api/types.md",
		"generated/latest/reference/flow-api/flow.yaml",
		"generated/latest/sdk/node/flow.md",
		"generated/shared/release-notes/server.md",
		versionsFile,
	} {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	write("generated/latest/get-started/quickstart.md", "changed by hand\n")
	if err := check(root); err == nil || !strings.Contains(err.Error(), "changed: generated/latest/get-started/quickstart.md") {
		t.Errorf("check did not find the hand edit: %v", err)
	}
	write("generated/latest/extra.md", "not generated\n")
	if err := check(root); err == nil || !strings.Contains(err.Error(), "not generated: generated/latest/extra.md") {
		t.Errorf("check did not find the extra file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "data")); err == nil {
		t.Error("generate wrote the folder data/")
	}
}

// isolateGit removes the variables that point git to a repository. A git hook
// sets GIT_DIR, for example in a worktree. Without this, "git -C <temp dir>"
// operates on the repository of the hook.
func isolateGit(t *testing.T) {
	t.Helper()
	for _, v := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_PREFIX"} {
		t.Setenv(v, "")
		if err := os.Unsetenv(v); err != nil {
			t.Fatal(err)
		}
	}
}

// TestServerRef makes a repository with release tags and gives the ref of
// each version of the site.
func TestServerRef(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if _, err := gitOutput(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	if top, err := gitOutput(dir, "rev-parse", "--show-toplevel"); err != nil || !strings.HasSuffix(strings.TrimSpace(string(top)), filepath.Base(dir)) {
		t.Fatalf("git does not operate in the temporary folder: %q, %v", top, err)
	}
	git("-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x")
	for _, tag := range []string{"v0.1.0", "v0.2.0", "v0.10.0", "v0.10.1-rc.1"} {
		git("-c", "tag.gpgSign=false", "tag", tag)
	}
	if ref, err := serverRef(dir, "latest"); err != nil || ref != "v0.10.0" {
		t.Errorf("serverRef(latest) = %q, %v, want v0.10.0", ref, err)
	}
	for _, tag := range []string{"v1.0.0", "v1.1.0", "v1.1.2"} {
		git("-c", "tag.gpgSign=false", "tag", tag)
	}
	if _, err := serverRef(dir, "latest"); err == nil || !strings.Contains(err.Error(), "one version for each minor line") {
		t.Errorf("serverRef(latest) after 1.0 gave no error: %v", err)
	}
	if ref, err := serverRef(dir, "v1.1"); err != nil || ref != "v1.1.2" {
		t.Errorf("serverRef(v1.1) = %q, %v, want v1.1.2", ref, err)
	}
	if isVersion("v1") || isVersion("main") || !isVersion("latest") || !isVersion("v1.0") {
		t.Error("isVersion accepts an incorrect name")
	}
}

// tagRepo makes a git repository in a temporary folder, with one commit of
// the given files on the branch main, and the given tags on that commit.
func tagRepo(t *testing.T, files map[string]string, tags ...string) string {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if _, err := gitOutput(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	if top, err := gitOutput(dir, "rev-parse", "--show-toplevel"); err != nil || !strings.HasSuffix(strings.TrimSpace(string(top)), filepath.Base(dir)) {
		t.Fatalf("git does not operate in the temporary folder: %q, %v", top, err)
	}
	for name, text := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x")
	for _, tag := range tags {
		git("-c", "tag.gpgSign=false", "tag", tag)
	}
	return dir
}

// TestPullAcceptsOnlyNewestTags shows that pull refuses a ref flag that is not
// the newest release tag of the version, and copies nothing then.
func TestPullAcceptsOnlyNewestTags(t *testing.T) {
	isolateGit(t)
	server := tagRepo(t, map[string]string{"docs/how-to/a.md": "# A\n", "CHANGELOG.md": "# Changelog\n"},
		"v0.1.0", "v0.2.0", "v0.3.0-rc.1")
	sdk := tagRepo(t, map[string]string{"packages/flow/README.md": "# Flow\n", "CHANGELOG.md": "# Changelog\n"},
		"v0.4.0", "v0.5.0")
	for _, tc := range []struct {
		name      string
		version   string
		server    string
		serverRef string
		sdkRef    string
		want      string
	}{
		{"server main", "latest", server, "main", "", "-oathid-ref main is not the newest release tag v0.2.0"},
		{"server earlier tag", "latest", server, "v0.1.0", "", "-oathid-ref v0.1.0 is not the newest release tag v0.2.0"},
		{"server prerelease", "latest", server, "v0.3.0-rc.1", "", "-oathid-ref v0.3.0-rc.1 is not the newest release tag v0.2.0"},
		{"sdk main", "latest", server, "", "main", "-sdk-node-ref main is not the newest release tag v0.5.0"},
		{"sdk earlier tag", "latest", server, "v0.2.0", "v0.4.0", "-sdk-node-ref v0.4.0 is not the newest release tag v0.5.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			err := pull(root, pullOptions{version: tc.version, oathidDir: tc.server, sdkNodeDir: sdk, oathidRef: tc.serverRef, sdkNodeRef: tc.sdkRef})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("pull = %v, want an error with %q", err, tc.want)
			}
			if _, err := os.Stat(filepath.Join(root, "upstream")); err == nil {
				t.Error("pull wrote upstream/ after the error")
			}
		})
	}

	// From 1.0, the same rule applies to the newest tag of the line.
	line := tagRepo(t, map[string]string{"docs/how-to/a.md": "# A\n", "CHANGELOG.md": "# Changelog\n"},
		"v1.0.0", "v1.0.1", "v1.1.0")
	root := t.TempDir()
	if err := pull(root, pullOptions{version: "v1.0", oathidDir: line, sdkNodeDir: sdk, oathidRef: "v1.0.0"}); err == nil ||
		!strings.Contains(err.Error(), "-oathid-ref v1.0.0 is not the newest release tag v1.0.1") {
		t.Errorf("pull(v1.0, v1.0.0) = %v, want the error of the newest tag v1.0.1", err)
	}
	if _, err := os.Stat(filepath.Join(root, "upstream")); err == nil {
		t.Error("pull(v1.0, v1.0.0) wrote upstream/ after the error")
	}
	if err := pull(root, pullOptions{version: "v1.0", oathidDir: line, sdkNodeDir: sdk, oathidRef: "v1.0.1"}); err != nil {
		t.Errorf("pull(v1.0, v1.0.1) = %v, want no error", err)
	}

	// The newest tags, given or not, copy the docs from these tags.
	for _, refs := range [][2]string{{"", ""}, {"v0.2.0", "v0.5.0"}} {
		root := t.TempDir()
		if err := pull(root, pullOptions{version: "latest", oathidDir: server, sdkNodeDir: sdk, oathidRef: refs[0], sdkNodeRef: refs[1]}); err != nil {
			t.Fatalf("pull(latest, %q, %q) = %v", refs[0], refs[1], err)
		}
		data, err := os.ReadFile(filepath.Join(root, "upstream", "latest", "SOURCE"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "ref: v0.2.0") || !strings.Contains(string(data), "ref: v0.5.0") {
			t.Errorf("upstream/latest/SOURCE does not give the newest tags:\n%s", data)
		}
	}

	// A ref outside refs/tags with the name of the tag does not take the place
	// of the tag. Git resolves refs/v0.2.0 before refs/tags/v0.2.0.
	tagCommit, err := revParse(server, "refs/tags/v0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "y"},
		{"update-ref", "refs/v0.2.0", "HEAD"},
	} {
		if _, err := gitOutput(server, args...); err != nil {
			t.Fatal(err)
		}
	}
	root = t.TempDir()
	if err := pull(root, pullOptions{version: "latest", oathidDir: server, sdkNodeDir: sdk}); err != nil {
		t.Fatalf("pull(latest) with refs/v0.2.0 = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "upstream", "latest", "SOURCE"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "commit: "+tagCommit) {
		t.Errorf("upstream/latest/SOURCE does not give the commit %s of the tag v0.2.0:\n%s", tagCommit, data)
	}
}

// TestPullRefusesZeroLines: during 0.x, the site has only the version latest.
// pull refuses a 0.x line before it reads a repository.
func TestPullRefusesZeroLines(t *testing.T) {
	isolateGit(t)
	root := t.TempDir()
	err := pull(root, pullOptions{version: "v0.1", oathidRef: "v0.1.0", sdkNodeRef: "v0.1.0"})
	if err == nil || !strings.Contains(err.Error(), "no 0.x lines") {
		t.Errorf("pull(v0.1) = %v, want the 0.x error", err)
	}
	if _, err := os.Stat(filepath.Join(root, "upstream")); err == nil {
		t.Error("pull(v0.1) wrote upstream/")
	}
}

func TestDescriptions(t *testing.T) {
	if got := firstParagraph("This guide starts OathID.\nIt takes 10 minutes.\n\n## Next\n"); got != "This guide starts OathID. It takes 10 minutes." {
		t.Errorf("firstParagraph = %q", got)
	}
	for _, body := range []string{"| Item | Value |\n", "- A list\n", "## A heading\n", "1. A step\n"} {
		if got := firstParagraph(body); got != "" {
			t.Errorf("firstParagraph(%q) = %q, want empty", body, got)
		}
	}
	if got := firstParagraph("See [the guide](a.md) and `code`.\n"); got != "See the guide and code." {
		t.Errorf("firstParagraph removes no Markdown: %q", got)
	}
	if got := tableValue("| Item | Value |\n| Title | Too many requests. |\n", "Title"); got != "Too many requests." {
		t.Errorf("tableValue = %q", got)
	}
}

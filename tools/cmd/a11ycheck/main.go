// Command a11ycheck does an accessibility check of each HTML page of the built
// site, with the rule set WCAG_2_2 (levels A and AA) of the IBM Equal Access
// engine (Apache-2.0). It checks each page in the light mode and in the dark
// mode of the system.
//
//	a11ycheck -dir public [-engine FILE] [-schemes light,dark] [-parallel 4] [-no-sandbox]
//
// The command serves the folder on 127.0.0.1, opens each page in headless
// Chrome (chromedp), injects the unchanged engine file ace.js and runs it. It
// fails if the engine finds a violation. Without -engine, the command
// downloads the pinned engine release and examines its SHA-256 checksum. Git
// never tracks the engine file.
//
// Set CHROME_PATH to select the browser. Else chromedp finds Chrome or
// Chromium on the computer.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// The pinned engine release. Change the three values together.
const (
	engineVersion = "4.0.36"
	engineURL     = "https://cdn.jsdelivr.net/npm/accessibility-checker-engine@" + engineVersion + "/ace.js"
	engineSHA256  = "1fdeffc9579a41d2e919222e52a4f5057e54b60f8ea002a6a8004737ffd7a249"
	policy        = "WCAG_2_2"
)

// violation is one failed rule on one element.
type violation struct {
	RuleID   string `json:"ruleId"`
	ReasonID string `json:"reasonId"`
	Message  string `json:"message"`
	Path     string `json:"path"`
	Snippet  string `json:"snippet"`
}

const checkScript = `(async () => {
  if (typeof ace === "undefined") { throw new Error("the engine did not load"); }
  const checker = new ace.Checker();
  const report = await checker.check(document, [%q]);
  return report.results
    .filter((r) => r.value[0] === "VIOLATION" && r.value[1] === "FAIL")
    .map((r) => ({
      ruleId: r.ruleId,
      reasonId: String(r.reasonId),
      message: r.message,
      path: (r.path && r.path.dom) || "",
      snippet: r.snippet || "",
    }));
})()`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "a11ycheck:", err)
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", "public", "the folder of the built site")
	engineFile := flag.String("engine", "", "a local copy of ace.js (default: download the pinned release)")
	schemes := flag.String("schemes", "light,dark", "the color schemes to check")
	parallel := flag.Int("parallel", 4, "the number of pages to check at the same time")
	timeout := flag.Duration("timeout", 60*time.Second, "the maximum time for one page")
	noSandbox := flag.Bool("no-sandbox", false, "start Chrome without its sandbox, for CI runners that do not permit it")
	flag.Parse()

	engine, err := loadEngine(*engineFile)
	if err != nil {
		return err
	}
	pages, err := listPages(*dir)
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("%s has no HTML pages: build the site first", *dir)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: http.FileServer(http.Dir(*dir)), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.Serve(ln) }()
	defer server.Close()
	base := "http://" + ln.Addr().String()

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.WindowSize(1280, 900))
	if p := os.Getenv("CHROME_PATH"); p != "" {
		opts = append(opts, chromedp.ExecPath(p))
	}
	if *noSandbox {
		opts = append(opts, chromedp.NoSandbox)
	}
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()
	browser, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()
	if err := chromedp.Do(browser); err != nil {
		return fmt.Errorf("cannot start Chrome: %w (set CHROME_PATH)", err)
	}

	type job struct{ page, scheme string }
	type result struct {
		job
		violations []violation
		err        error
	}
	var jobs []job
	for _, p := range pages {
		for _, s := range strings.Split(*schemes, ",") {
			jobs = append(jobs, job{p, strings.TrimSpace(s)})
		}
	}
	results := make([]result, len(jobs))
	start := time.Now()
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(1, *parallel))
	for i, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			v, err := checkPage(browser, base+j.page, j.scheme, engine, *timeout)
			results[i] = result{j, v, err}
		}()
	}
	wg.Wait()

	failed := 0
	for _, r := range results {
		switch {
		case r.err != nil:
			failed++
			fmt.Printf("ERROR %s (%s): %v\n", r.page, r.scheme, r.err)
		case len(r.violations) > 0:
			failed++
			fmt.Printf("FAIL  %s (%s): %d violations\n", r.page, r.scheme, len(r.violations))
			for _, v := range r.violations {
				fmt.Printf("      %s (%s): %s\n        at %s\n        %s\n", v.RuleID, v.ReasonID, v.Message, v.Path, truncate(v.Snippet, 200))
			}
		}
	}
	fmt.Printf("a11ycheck: %d pages, %d checks with the rule set %s of the IBM Equal Access engine %s, %d failed, %d in parallel, %s\n",
		len(pages), len(jobs), policy, engineVersion, failed, max(1, *parallel), time.Since(start).Round(time.Second))
	if failed > 0 {
		return errors.New("the site has accessibility violations")
	}
	return nil
}

// checkPage opens one page in a new tab with a color scheme, and runs the engine.
func checkPage(browser context.Context, url, scheme, engine string, timeout time.Duration) ([]violation, error) {
	tab, cancelTab := chromedp.NewContext(browser)
	defer cancelTab()
	ctx, cancel := context.WithTimeout(tab, timeout)
	defer cancel()
	emulate := chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{
				{Name: "prefers-color-scheme", Value: scheme},
				{Name: "prefers-reduced-motion", Value: "reduce"},
			},
		})
		return err
	})
	if err := chromedp.Do(ctx,
		emulate,
		chromedp.Navigate(url),
		chromedp.WaitReady(chromedp.CSS("body")),
		chromedp.Sleep(200*time.Millisecond),
	); err != nil {
		return nil, err
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](engine+"\n;true")); err != nil {
		return nil, fmt.Errorf("inject the engine: %w", err)
	}
	return chromedp.Run(ctx, chromedp.Evaluate[[]violation](fmt.Sprintf(checkScript, policy), chromedp.EvalAwaitPromise))
}

// listPages gives the URL path of each HTML file in the folder.
func listPages(dir string) ([]string, error) {
	var pages []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".html") {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "index.html" {
			pages = append(pages, "/")
		} else if strings.HasSuffix(rel, "/index.html") {
			pages = append(pages, "/"+strings.TrimSuffix(rel, "index.html"))
		} else {
			pages = append(pages, "/"+rel)
		}
		return nil
	})
	sort.Strings(pages)
	return pages, err
}

// loadEngine reads ace.js from a file, from the cache, or from the pinned URL.
func loadEngine(file string) (string, error) {
	if file != "" {
		data, err := os.ReadFile(file)
		return string(data), err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	cached := filepath.Join(cacheDir, "oathid-docs", "ace-"+engineVersion+".js")
	if data, err := os.ReadFile(cached); err == nil && checksum(data) == engineSHA256 {
		return string(data), nil
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(engineURL)
	if err != nil {
		return "", fmt.Errorf("download the engine: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download the engine: %s: HTTP %d", engineURL, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return "", err
	}
	if sum := checksum(data); sum != engineSHA256 {
		return "", fmt.Errorf("the engine %s has the SHA-256 %s, not the pinned %s", engineURL, sum, engineSHA256)
	}
	if err := os.MkdirAll(filepath.Dir(cached), 0o755); err == nil {
		_ = os.WriteFile(cached, data, 0o644)
	}
	return string(data), nil
}

func checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

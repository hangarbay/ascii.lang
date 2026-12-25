package site

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func findHTML(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".html") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk site: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("no html files found in site")
	}
	return files
}

var (
	hrefPattern = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	linkPattern = regexp.MustCompile(`<link rel="stylesheet" href="([^"]+)">`)
	codePattern = regexp.MustCompile(`<div class="code" data-lang="[^"]+"><span class="lang">[^<]+</span><button class="copy">copy</button><pre>`)
)

func TestInternalLinksResolve(t *testing.T) {
	for _, file := range findHTML(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		html := string(data)
		base := filepath.Dir(file)
		for _, match := range hrefPattern.FindAllStringSubmatch(html, -1) {
			target := match[1]
			if strings.HasPrefix(target, "http") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			clean := strings.Split(target, "#")[0]
			if clean == "" {
				continue
			}
			candidate := filepath.Join(base, filepath.FromSlash(clean))
			if strings.HasSuffix(clean, "/") {
				candidate = filepath.Join(candidate, "index.html")
			}
			if _, err := os.Stat(candidate); err != nil {
				t.Errorf("%s: unresolved link %q: %v", file, target, err)
			}
		}
	}
}

func TestStylesheetLink(t *testing.T) {
	for _, file := range findHTML(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		matches := linkPattern.FindStringSubmatch(string(data))
		if matches == nil {
			t.Errorf("%s: no stylesheet link found", file)
			continue
		}
		base := filepath.Dir(file)
		candidate := filepath.Join(base, filepath.FromSlash(matches[1]))
		if _, err := os.Stat(candidate); err != nil {
			t.Errorf("%s: stylesheet not found at %q: %v", file, matches[1], err)
		}
	}
}

func TestCodeBlocksHaveCopyButtons(t *testing.T) {
	for _, file := range findHTML(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		html := string(data)
		if !strings.Contains(html, `class="code"`) {
			continue
		}
		if codePattern.MatchString(html) {
			continue
		}
		t.Errorf("%s: code block is missing a copy button or pre body", file)
	}
}

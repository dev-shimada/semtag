package bump

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"VERSION": "1.2.3\n",
		"package.json": `{
  "name": "app",
  "version": "1.2.3"
}
`,
		"Cargo.toml": `[package]
name = "app"
version = "1.2.3"
`,
		"pyproject.toml": `[project]
name = "app"
version = "1.2.3"
`,
		// version field is absent: should not be detected
		"web/package.json": `{
  "name": "web",
  "private": true
}
`,
		// no rule for this name: should be ignored
		"notes.txt": "version 1.2.3\n",
	}
	var paths []string
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, name)
	}

	specs, err := Detect(dir, paths)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]string{}
	for _, s := range specs {
		got[s.Path] = s.Pattern
	}
	want := map[string]string{
		"VERSION":        "",
		"package.json":   `"version": "{version}"`,
		"Cargo.toml":     `version = "{version}"`,
		"pyproject.toml": `version = "{version}"`,
	}
	if len(got) != len(want) {
		t.Fatalf("detected = %v, want %v", got, want)
	}
	for path, pattern := range want {
		p, ok := got[path]
		if !ok {
			t.Errorf("%s not detected", path)
			continue
		}
		if p != pattern {
			t.Errorf("%s pattern = %q, want %q", path, p, pattern)
		}
	}
}

func TestWriteConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".semtag.yaml")

	cfg := Config{Files: []FileSpec{
		{Path: "VERSION"},
		{Path: "package.json", Pattern: `"version": "{version}"`},
	}}
	if err := WriteConfig(path, cfg); err != nil {
		t.Fatal(err)
	}

	loaded, ok, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if len(loaded.Files) != 2 {
		t.Fatalf("len(loaded.Files) = %d, want 2", len(loaded.Files))
	}
	if loaded.Files[0] != cfg.Files[0] || loaded.Files[1] != cfg.Files[1] {
		t.Fatalf("loaded = %+v, want %+v", loaded.Files, cfg.Files)
	}
}

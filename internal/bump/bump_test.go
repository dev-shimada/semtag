package bump

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestUpdateFilesDefaultPattern(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "VERSION", "1.2.3\n")

	changed, err := UpdateFiles([]FileSpec{{Path: path}}, "1.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 || changed[0] != path {
		t.Fatalf("changed = %v, want [%s]", changed, path)
	}
	if got := readFile(t, path); got != "1.3.0\n" {
		t.Fatalf("content = %q, want %q", got, "1.3.0\n")
	}
}

func TestUpdateFilesCustomPattern(t *testing.T) {
	dir := t.TempDir()
	content := `{
  "name": "app",
  "version": "1.2.3",
  "dependencies": { "foo": "9.9.9" }
}
`
	path := writeFile(t, dir, "package.json", content)

	changed, err := UpdateFiles([]FileSpec{{Path: path, Pattern: `"version": "{version}"`}}, "2.0.0-rc.1")
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 {
		t.Fatalf("changed = %v, want 1 file", changed)
	}
	got := readFile(t, path)
	want := `{
  "name": "app",
  "version": "2.0.0-rc.1",
  "dependencies": { "foo": "9.9.9" }
}
`
	if got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func TestUpdateFilesNoMatch(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "VERSION", "not a version\n")

	if _, err := UpdateFiles([]FileSpec{{Path: path}}, "1.0.0"); err == nil {
		t.Fatal("expected error for file without a version, got nil")
	}
}

func TestUpdateFilesAlreadyUpToDate(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "VERSION", "1.3.0\n")

	changed, err := UpdateFiles([]FileSpec{{Path: path}}, "1.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("changed = %v, want no files", changed)
	}
}

func TestUpdateFilesPatternWithoutPlaceholder(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "VERSION", "1.2.3\n")

	if _, err := UpdateFiles([]FileSpec{{Path: path, Pattern: "version"}}, "1.3.0"); err == nil {
		t.Fatal("expected error for pattern without {version}, got nil")
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".semtag.yaml", `files:
  - path: VERSION
  - path: package.json
    pattern: '"version": "{version}"'
`)

	cfg, ok, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if len(cfg.Files) != 2 {
		t.Fatalf("len(cfg.Files) = %d, want 2", len(cfg.Files))
	}
	if cfg.Files[0].Path != "VERSION" || cfg.Files[0].Pattern != "" {
		t.Fatalf("cfg.Files[0] = %+v", cfg.Files[0])
	}
	if cfg.Files[1].Pattern != `"version": "{version}"` {
		t.Fatalf("cfg.Files[1] = %+v", cfg.Files[1])
	}
}

func TestLoadConfigMissing(t *testing.T) {
	_, ok, err := LoadConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("ok = true, want false")
	}
}

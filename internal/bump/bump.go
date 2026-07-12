package bump

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const versionPlaceholder = "{version}"

const semverPattern = `\d+\.\d+\.\d+(?:-(?:alpha|beta|rc)\.\d+)?`

var configNames = []string{".semtag.yaml", ".semtag.yml"}

type FileSpec struct {
	Path    string `yaml:"path"`
	Pattern string `yaml:"pattern,omitempty"`
}

type Config struct {
	Files []FileSpec `yaml:"files"`
}

// LoadConfig reads .semtag.yaml (or .semtag.yml) from dir.
// The second return value is false when no config file exists.
func LoadConfig(dir string) (Config, bool, error) {
	for _, name := range configNames {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return Config{}, false, fmt.Errorf("failed to read %s: %w", name, err)
		}
		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, false, fmt.Errorf("failed to parse %s: %w", name, err)
		}
		return cfg, true, nil
	}
	return Config{}, false, nil
}

// UpdateFiles rewrites the version in each configured file to version
// (a semver string without the "v" prefix) and returns the paths of
// files whose content changed.
func UpdateFiles(files []FileSpec, version string) ([]string, error) {
	var changed []string
	for _, f := range files {
		if f.Path == "" {
			return nil, fmt.Errorf("file entry is missing path")
		}
		pattern := f.Pattern
		if pattern == "" {
			pattern = versionPlaceholder
		}
		if !strings.Contains(pattern, versionPlaceholder) {
			return nil, fmt.Errorf("%s: pattern must contain %s", f.Path, versionPlaceholder)
		}

		re, err := patternRegexp(pattern)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid pattern: %w", f.Path, err)
		}

		data, err := os.ReadFile(f.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", f.Path, err)
		}
		if !re.Match(data) {
			return nil, fmt.Errorf("%s: no version matching pattern %q", f.Path, pattern)
		}

		replacement := strings.ReplaceAll(pattern, versionPlaceholder, version)
		updated := re.ReplaceAllLiteralString(string(data), replacement)
		if updated == string(data) {
			continue
		}

		info, err := os.Stat(f.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to stat %s: %w", f.Path, err)
		}
		if err := os.WriteFile(f.Path, []byte(updated), info.Mode()); err != nil {
			return nil, fmt.Errorf("failed to write %s: %w", f.Path, err)
		}
		changed = append(changed, f.Path)
	}
	return changed, nil
}

// patternRegexp turns a pattern like `"version": "{version}"` into a
// regexp that matches the pattern with any semver in place of {version}.
func patternRegexp(pattern string) (*regexp.Regexp, error) {
	parts := strings.Split(pattern, versionPlaceholder)
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = regexp.QuoteMeta(p)
	}
	return regexp.Compile(strings.Join(quoted, semverPattern))
}

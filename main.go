package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/dev-shimada/semtag/internal/bump"
	"github.com/dev-shimada/semtag/internal/ui"
	"github.com/spf13/cobra"
)

type preReleaseType int

const (
	preNone  preReleaseType = iota
	preAlpha
	preBeta
	preRC
)

func (p preReleaseType) String() string {
	switch p {
	case preAlpha:
		return "alpha"
	case preBeta:
		return "beta"
	case preRC:
		return "rc"
	default:
		return ""
	}
}

func parsePreReleaseType(s string) (preReleaseType, bool) {
	switch s {
	case "alpha":
		return preAlpha, true
	case "beta":
		return preBeta, true
	case "rc":
		return preRC, true
	default:
		return preNone, false
	}
}

type semver struct {
	Major     int
	Minor     int
	Patch     int
	PreType   preReleaseType
	PreNumber int
}

func (v semver) String() string {
	base := fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.PreType != preNone {
		return fmt.Sprintf("%s-%s.%d", base, v.PreType.String(), v.PreNumber)
	}
	return base
}

func (v semver) IsPreRelease() bool {
	return v.PreType != preNone
}

func parseSemver(tag string) (semver, bool) {
	tag = strings.TrimPrefix(tag, "v")

	var preType preReleaseType
	var preNum int

	if idx := strings.Index(tag, "-"); idx != -1 {
		prePart := tag[idx+1:]
		tag = tag[:idx]

		parts := strings.Split(prePart, ".")
		if len(parts) != 2 {
			return semver{}, false
		}
		pt, ok := parsePreReleaseType(parts[0])
		if !ok {
			return semver{}, false
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			return semver{}, false
		}
		preType = pt
		preNum = n
	}

	parts := strings.Split(tag, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return semver{}, false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return semver{}, false
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return semver{}, false
	}
	return semver{Major: major, Minor: minor, Patch: patch, PreType: preType, PreNumber: preNum}, true
}

func compareSemver(a, b semver) int {
	if a.Major != b.Major {
		return a.Major - b.Major
	}
	if a.Minor != b.Minor {
		return a.Minor - b.Minor
	}
	if a.Patch != b.Patch {
		return a.Patch - b.Patch
	}
	if a.PreType == preNone && b.PreType == preNone {
		return 0
	}
	if a.PreType == preNone {
		return 1
	}
	if b.PreType == preNone {
		return -1
	}
	if a.PreType != b.PreType {
		return int(a.PreType) - int(b.PreType)
	}
	return a.PreNumber - b.PreNumber
}

func getLatestTag() (semver, bool, error) {
	out, err := exec.Command("git", "tag", "-l", "v*").Output()
	if err != nil {
		return semver{}, false, fmt.Errorf("failed to list git tags: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var versions []semver
	for _, line := range lines {
		if line == "" {
			continue
		}
		if v, ok := parseSemver(line); ok {
			versions = append(versions, v)
		}
	}

	if len(versions) == 0 {
		return semver{}, false, nil
	}

	sort.Slice(versions, func(i, j int) bool {
		return compareSemver(versions[i], versions[j]) < 0
	})

	return versions[len(versions)-1], true, nil
}

type candidate struct {
	label   string
	version semver
}

func nextCandidates(current semver, exists bool) []candidate {
	if !exists {
		current = semver{}
	}

	var candidates []candidate

	if current.IsPreRelease() {
		candidates = append(candidates, candidate{
			label:   current.PreType.String(),
			version: semver{Major: current.Major, Minor: current.Minor, Patch: current.Patch, PreType: current.PreType, PreNumber: current.PreNumber + 1},
		})

		if current.PreType < preBeta {
			candidates = append(candidates, candidate{
				label:   "beta",
				version: semver{Major: current.Major, Minor: current.Minor, Patch: current.Patch, PreType: preBeta, PreNumber: 1},
			})
		}
		if current.PreType < preRC {
			candidates = append(candidates, candidate{
				label:   "rc",
				version: semver{Major: current.Major, Minor: current.Minor, Patch: current.Patch, PreType: preRC, PreNumber: 1},
			})
		}

		candidates = append(candidates, candidate{
			label:   "release",
			version: semver{Major: current.Major, Minor: current.Minor, Patch: current.Patch},
		})
	} else {
		nextPatch := semver{Major: current.Major, Minor: current.Minor, Patch: current.Patch + 1}
		nextMinor := semver{Major: current.Major, Minor: current.Minor + 1, Patch: 0}
		nextMajor := semver{Major: current.Major + 1, Minor: 0, Patch: 0}

		candidates = append(candidates,
			candidate{label: "patch", version: nextPatch},
			candidate{label: "minor", version: nextMinor},
			candidate{label: "major", version: nextMajor},
			candidate{label: "prepatch", version: semver{Major: nextPatch.Major, Minor: nextPatch.Minor, Patch: nextPatch.Patch, PreType: preAlpha, PreNumber: 1}},
			candidate{label: "preminor", version: semver{Major: nextMinor.Major, Minor: nextMinor.Minor, Patch: nextMinor.Patch, PreType: preAlpha, PreNumber: 1}},
			candidate{label: "premajor", version: semver{Major: nextMajor.Major, Minor: nextMajor.Minor, Patch: nextMajor.Patch, PreType: preAlpha, PreNumber: 1}},
		)
	}

	return candidates
}

// updateVersionFiles rewrites the version in files listed in .semtag.yaml
// and commits the changes so the new tag points at the bumped files.
// It is a no-op when no config file exists.
func updateVersionFiles(tag string) error {
	cfg, exists, err := bump.LoadConfig(".")
	if err != nil {
		return err
	}
	if !exists || len(cfg.Files) == 0 {
		return nil
	}

	version := strings.TrimPrefix(tag, "v")
	var changed []string
	err = ui.RunWithSpinner("Updating version files", func() error {
		var err error
		changed, err = bump.UpdateFiles(cfg.Files, version)
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update version files: %w", err)
	}
	if len(changed) == 0 {
		return nil
	}

	err = ui.RunWithSpinner(fmt.Sprintf("Committing version bump to %s", tag), func() error {
		args := append([]string{"commit", "-m", bumpCommitMessage(tag), "--"}, changed...)
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to commit version files: %w", err)
	}
	return nil
}

func createTag(tag string) error {
	cmd := exec.Command("git", "tag", tag)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func bumpCommitMessage(tag string) string {
	return fmt.Sprintf("chore: bump version to %s", tag)
}

// isBumpCommitHead reports whether tag points at HEAD and HEAD is the
// version bump commit semtag created for that tag.
func isBumpCommitHead(tag string) (bool, error) {
	tagHash, err := exec.Command("git", "rev-parse", tag+"^{commit}").Output()
	if err != nil {
		return false, fmt.Errorf("failed to resolve tag %s: %w", tag, err)
	}
	headHash, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return false, fmt.Errorf("failed to resolve HEAD: %w", err)
	}
	if strings.TrimSpace(string(tagHash)) != strings.TrimSpace(string(headHash)) {
		return false, nil
	}

	msg, err := exec.Command("git", "log", "-1", "--format=%s", "HEAD").Output()
	if err != nil {
		return false, fmt.Errorf("failed to read HEAD commit message: %w", err)
	}
	return strings.TrimSpace(string(msg)) == bumpCommitMessage(tag), nil
}

func deleteLatestTag() error {
	latest, exists, err := getLatestTag()
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("no tags found")
	}

	tag := latest.String()
	revertBump, err := isBumpCommitHead(tag)
	if err != nil {
		return err
	}

	err = ui.RunWithSpinner(fmt.Sprintf("Deleting tag %s", tag), func() error {
		return exec.Command("git", "tag", "-d", tag).Run()
	})
	if err != nil {
		return fmt.Errorf("failed to delete tag %s: %w", tag, err)
	}

	if revertBump {
		err = ui.RunWithSpinner(fmt.Sprintf("Reverting version bump commit for %s", tag), func() error {
			if out, err := exec.Command("git", "reset", "--keep", "HEAD~1").CombinedOutput(); err != nil {
				return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to revert version bump commit: %w", err)
		}
	}
	return nil
}

func main() {
	var deleteFlag bool

	rootCmd := &cobra.Command{
		Use:   "semtag",
		Short: "Suggest and create the next semver tag",
		RunE: func(cmd *cobra.Command, args []string) error {
			if deleteFlag {
				return deleteLatestTag()
			}

			current, exists, err := getLatestTag()
			if err != nil {
				return err
			}

			candidates := nextCandidates(current, exists)

			items := make([]ui.VersionItem, len(candidates))
			for i, c := range candidates {
				items[i] = ui.VersionItem{
					Label:   c.label,
					Version: c.version.String(),
				}
			}

			currentLabel := "none"
			if exists {
				currentLabel = current.String()
			}

			idx, err := ui.SelectVersion(
				fmt.Sprintf("Current: %s", currentLabel),
				items,
			)
			if err != nil {
				if err == ui.ErrCancelled {
					return nil
				}
				return err
			}

			selected := candidates[idx].version
			tag := selected.String()

			if err := updateVersionFiles(tag); err != nil {
				return err
			}

			err = ui.RunWithSpinner(fmt.Sprintf("Creating tag %s", tag), func() error {
				return createTag(tag)
			})
			if err != nil {
				return fmt.Errorf("failed to create tag %s: %w", tag, err)
			}
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&deleteFlag, "delete", "d", false, "Delete the latest semver tag")

	pushCmd := &cobra.Command{
		Use:   "push",
		Short: "Push the latest semver tag to remote",
		RunE: func(cmd *cobra.Command, args []string) error {
			latest, exists, err := getLatestTag()
			if err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("no tags found")
			}

			tag := latest.String()
			err = ui.RunWithSpinner(fmt.Sprintf("Pushing tag %s to origin", tag), func() error {
				return exec.Command("git", "push", "origin", tag).Run()
			})
			if err != nil {
				return fmt.Errorf("failed to push tag %s: %w", tag, err)
			}
			return nil
		},
	}

	var forceFlag bool

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Scan the repository and generate .semtag.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			const configPath = ".semtag.yaml"
			if !forceFlag {
				for _, name := range []string{".semtag.yaml", ".semtag.yml"} {
					if _, err := os.Stat(name); err == nil {
						return fmt.Errorf("%s already exists (use --force to overwrite)", name)
					}
				}
			}

			specs, err := bump.Scan(".")
			if err != nil {
				return err
			}
			if len(specs) == 0 {
				fmt.Println("No version files detected. Nothing to do.")
				return nil
			}

			if err := bump.WriteConfig(configPath, bump.Config{Files: specs}); err != nil {
				return err
			}

			fmt.Printf("Created %s with %d file(s):\n", configPath, len(specs))
			for _, s := range specs {
				if s.Pattern == "" {
					fmt.Printf("  %s\n", s.Path)
				} else {
					fmt.Printf("  %s (pattern: %s)\n", s.Path, s.Pattern)
				}
			}
			fmt.Println("Review the file and remove entries you don't want to bump.")
			return nil
		},
	}
	initCmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Overwrite an existing .semtag.yaml")

	rootCmd.AddCommand(pushCmd)
	rootCmd.AddCommand(initCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

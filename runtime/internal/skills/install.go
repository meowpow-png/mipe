package skills

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/meowpow-png/mipe/runtime/internal/bootstrap/files"
)

// InstallResult reports outcome of validating and installing
// package's declared skills into agent skills directory.
type InstallResult struct {
	// Installed lists the skill names successfully copied.
	Installed []string
	// Warnings lists human-readable issues encountered: skills
	// missing SKILL.md (skipped) and name collisions (last package wins).
	Warnings []string
}

// Install validates the bundle structure of the skill package extracted
// at cacheDir and copies each well-formed skill into target directory.
func Install(cacheDir, agentSkillsDir string) (InstallResult, error) {
	var result InstallResult

	entries, err := os.ReadDir(filepath.Join(cacheDir, "skills"))
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		return result, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		source := filepath.Join(cacheDir, "skills", name)

		if _, err := os.Stat(filepath.Join(source, "SKILL.md")); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("skill %q: missing SKILL.md, skipped", name))
			continue
		}
		target := filepath.Join(agentSkillsDir, name)
		if _, err := os.Stat(target); err == nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("skill %q: already installed by an earlier package, overwriting", name))
			if err := os.RemoveAll(target); err != nil {
				return result, err
			}
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			return result, err
		}
		if err := files.CopyContents(source, target); err != nil {
			return result, err
		}
		result.Installed = append(result.Installed, name)
	}
	return result, nil
}

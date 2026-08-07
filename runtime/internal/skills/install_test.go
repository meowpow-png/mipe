package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSkillFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func TestInstall_CopiesWellFormedPackage(t *testing.T) {
	t.Parallel()

	cacheDir := t.TempDir()
	writeSkillFile(t, filepath.Join(cacheDir, "skills", "foo", "SKILL.md"), "# Foo")
	writeSkillFile(t, filepath.Join(cacheDir, "skills", "foo", "helper.py"), "print('hi')")

	agentSkillsDir := t.TempDir()
	result, err := Install(cacheDir, agentSkillsDir)
	if err != nil {
		t.Fatalf("Install() error = %v, want nil", err)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("Warnings = %v, want none", result.Warnings)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "foo" {
		t.Fatalf("Installed = %v, want [foo]", result.Installed)
	}
	data, err := os.ReadFile(filepath.Join(agentSkillsDir, "foo", "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "# Foo" {
		t.Fatalf("content = %q, want %q", data, "# Foo")
	}
	if _, err := os.Stat(filepath.Join(agentSkillsDir, "foo", "helper.py")); err != nil {
		t.Fatalf("helper.py not copied: %v", err)
	}
}

func TestInstall_SkipsSkillMissingSkillMd(t *testing.T) {
	t.Parallel()

	cacheDir := t.TempDir()
	writeSkillFile(t, filepath.Join(cacheDir, "skills", "foo", "SKILL.md"), "# Foo")
	writeSkillFile(t, filepath.Join(cacheDir, "skills", "bar", "other.txt"), "no skill file here")

	agentSkillsDir := t.TempDir()
	result, err := Install(cacheDir, agentSkillsDir)
	if err != nil {
		t.Fatalf("Install() error = %v, want nil", err)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "foo" {
		t.Fatalf("Installed = %v, want [foo]", result.Installed)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("Warnings = %v, want one entry", result.Warnings)
	}
	if _, err := os.Stat(filepath.Join(agentSkillsDir, "bar")); !os.IsNotExist(err) {
		t.Fatalf("bar should not have been copied")
	}
}

func TestInstall_LastPackageWinsOnNameCollision(t *testing.T) {
	t.Parallel()

	firstCache := t.TempDir()
	writeSkillFile(t, filepath.Join(firstCache, "skills", "foo", "SKILL.md"), "# Foo v1")

	secondCache := t.TempDir()
	writeSkillFile(t, filepath.Join(secondCache, "skills", "foo", "SKILL.md"), "# Foo v2")

	agentSkillsDir := t.TempDir()

	if _, err := Install(firstCache, agentSkillsDir); err != nil {
		t.Fatalf("Install() first error = %v, want nil", err)
	}
	result, err := Install(secondCache, agentSkillsDir)
	if err != nil {
		t.Fatalf("Install() second error = %v, want nil", err)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "foo" {
		t.Fatalf("Installed = %v, want [foo]", result.Installed)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("Warnings = %v, want one collision warning", result.Warnings)
	}
	data, err := os.ReadFile(filepath.Join(agentSkillsDir, "foo", "SKILL.md"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "# Foo v2" {
		t.Fatalf("content = %q, want %q (last package should win)", data, "# Foo v2")
	}
}

func TestInstall_ReturnsEmptyResultWhenNoSkillsDirectory(t *testing.T) {
	t.Parallel()

	cacheDir := t.TempDir()
	agentSkillsDir := t.TempDir()

	result, err := Install(cacheDir, agentSkillsDir)
	if err != nil {
		t.Fatalf("Install() error = %v, want nil", err)
	}
	if len(result.Installed) != 0 || len(result.Warnings) != 0 {
		t.Fatalf("result = %+v, want empty", result)
	}
}

package skills

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/meowpow-png/mipe/runtime/internal/config"
)

func writeConfigFile(t *testing.T, workspace, contents string) {
	t.Helper()

	dir := filepath.Join(workspace, ".mipe")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func TestLoad_ReturnsEmptyListWhenFileMissing(t *testing.T) {
	t.Parallel()

	cfg := config.Config{Workspace: t.TempDir()}

	refs, err := Load(cfg)
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if len(refs) != 0 {
		t.Fatalf("Load() = %v, want empty", refs)
	}
}

func TestLoad_ParsesDeclaredSkills(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeConfigFile(t, workspace, "skills:\n  - ghcr.io/org/first:v1\n  - ghcr.io/org/second:v2\n")
	cfg := config.Config{Workspace: workspace}

	refs, err := Load(cfg)
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	want := []string{"ghcr.io/org/first:v1", "ghcr.io/org/second:v2"}
	if len(refs) != len(want) {
		t.Fatalf("Load() = %v, want %v", refs, want)
	}
	for i := range want {
		if refs[i] != want[i] {
			t.Fatalf("Load()[%d] = %q, want %q", i, refs[i], want[i])
		}
	}
}

func TestLoad_ReturnsEmptyListForFileWithNoSkillsKey(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeConfigFile(t, workspace, "")
	cfg := config.Config{Workspace: workspace}

	refs, err := Load(cfg)
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if len(refs) != 0 {
		t.Fatalf("Load() = %v, want empty", refs)
	}
}

func TestLoad_ReturnsFileErrorForMalformedYAML(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeConfigFile(t, workspace, "skills: [unterminated")
	cfg := config.Config{Workspace: workspace}

	_, err := Load(cfg)
	var fileErr *config.FileError
	if !errors.As(err, &fileErr) {
		t.Fatalf("Load() error = %T, want *config.FileError", err)
	}
	if fileErr.Operation != "parse" {
		t.Fatalf("Operation = %q, want parse", fileErr.Operation)
	}
}

func TestLoad_ReturnsFileErrorForNonListSkills(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeConfigFile(t, workspace, "skills: ghcr.io/org/skill:v1\n")
	cfg := config.Config{Workspace: workspace}

	_, err := Load(cfg)
	var fileErr *config.FileError
	if !errors.As(err, &fileErr) {
		t.Fatalf("Load() error = %T, want *config.FileError", err)
	}
	if fileErr.Operation != "parse" {
		t.Fatalf("Operation = %q, want parse", fileErr.Operation)
	}
}

func TestPath_JoinsWorkspaceMipeDirectory(t *testing.T) {
	t.Parallel()

	cfg := config.Config{Workspace: "/workspace"}
	want := filepath.Join("/workspace", ".mipe", "mipe.yml")
	if got := Path(cfg); got != want {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
}

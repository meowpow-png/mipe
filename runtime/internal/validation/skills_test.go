package validation

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/meowpow-png/mipe/runtime/internal/config"
)

func writeSkillsFile(t *testing.T, workspace, contents string) {
	t.Helper()

	dir := filepath.Join(workspace, ".mipe")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mipe.yml"), []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func TestSkills_AcceptsMissingFile(t *testing.T) {
	t.Parallel()

	cfg := config.Config{Workspace: t.TempDir()}
	if err := Skills(cfg); err != nil {
		t.Fatalf("Skills() error = %v, want nil", err)
	}
}

func TestSkills_AcceptsValidReferences(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeSkillsFile(t, workspace, "skills:\n  - ghcr.io/org/first:v1\n  - ghcr.io/org/second@sha256:"+digest64+"\n")
	cfg := config.Config{Workspace: workspace}

	if err := Skills(cfg); err != nil {
		t.Fatalf("Skills() error = %v, want nil", err)
	}
}

func TestSkills_ReturnsFileErrorForMalformedYAML(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeSkillsFile(t, workspace, "skills: [unterminated")
	cfg := config.Config{Workspace: workspace}

	err := Skills(cfg)
	var fileErr *config.FileError
	if !errors.As(err, &fileErr) {
		t.Fatalf("Skills() error = %T, want *config.FileError", err)
	}
}

func TestSkills_ReturnsInvalidValueErrorForBlankEntry(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeSkillsFile(t, workspace, "skills:\n  - \"  \"\n")
	cfg := config.Config{Workspace: workspace}

	err := Skills(cfg)
	var invalid *config.InvalidValueError
	if !errors.As(err, &invalid) {
		t.Fatalf("Skills() error = %T, want *config.InvalidValueError", err)
	}
	if invalid.Field != "skills[0]" {
		t.Fatalf("Field = %q, want skills[0]", invalid.Field)
	}
}

func TestSkills_ReturnsInvalidValueErrorForMalformedReference(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeSkillsFile(t, workspace, "skills:\n  - not a reference\n")
	cfg := config.Config{Workspace: workspace}

	err := Skills(cfg)
	var invalid *config.InvalidValueError
	if !errors.As(err, &invalid) {
		t.Fatalf("Skills() error = %T, want *config.InvalidValueError", err)
	}
	if invalid.Field != "skills[0]" {
		t.Fatalf("Field = %q, want skills[0]", invalid.Field)
	}
}

func TestSkills_ReturnsInvalidValueErrorForReferenceWithoutTagOrDigest(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	writeSkillsFile(t, workspace, "skills:\n  - ghcr.io/org/skill\n")
	cfg := config.Config{Workspace: workspace}

	err := Skills(cfg)
	var invalid *config.InvalidValueError
	if !errors.As(err, &invalid) {
		t.Fatalf("Skills() error = %T, want *config.InvalidValueError", err)
	}
	if invalid.Field != "skills[0]" {
		t.Fatalf("Field = %q, want skills[0]", invalid.Field)
	}
	if invalid.Reason != "must include a tag or digest" {
		t.Fatalf("Reason = %q, want must include a tag or digest", invalid.Reason)
	}
}

const digest64 = "0000000000000000000000000000000000000000000000000000000000000000"

package phase

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/meowpow-png/mipe/runtime/internal/config"
	"github.com/meowpow-png/mipe/runtime/internal/skills"
	"go.uber.org/zap"
)

func testConfig() config.Config {
	return config.Config{
		AgentName:   "test-agent",
		UserHome:    "/home/user",
		AgentHome:   "/agent/home",
		RuntimeHome: "/runtime",
		Workspace:   "/workspace",
		LocalUID:    "1000",
		LocalGID:    "1001",
		Command:     []string{"bash"},
	}
}

func TestParseOwnership_ParsesNumericUidAndGid(t *testing.T) {
	t.Parallel()

	uid, gid, err := parseOwnership(testConfig())
	if err != nil {
		t.Fatalf("parseOwnership() error = %v", err)
	}
	if uid != 1000 || gid != 1001 {
		t.Fatalf("uid/gid = %d/%d, want 1000/1001", uid, gid)
	}
}

func TestParseOwnership_ReturnsErrorForInvalidUidOrGid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		edit func(*config.Config)
		want string
	}{
		{name: "uid", edit: func(cfg *config.Config) { cfg.LocalUID = "abc" }, want: "local_uid must be a numeric user id"},
		{name: "gid", edit: func(cfg *config.Config) { cfg.LocalGID = "abc" }, want: "local_gid must be a numeric group id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := testConfig()
			tt.edit(&cfg)

			_, _, err := parseOwnership(cfg)
			if err == nil {
				t.Fatal("parseOwnership() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want to contain %q", err, tt.want)
			}
		})
	}
}

func TestPrepare_CreatesCopiesAndChownsInOrder(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	var calls []string
	createDirectory = func(path string) error {
		calls = append(calls, "create:"+path)
		return nil
	}
	copyContents = func(source string, destination string) error {
		calls = append(calls, "copy:"+source+"->"+destination)
		return nil
	}
	chownRecursive = func(path string, uid int, gid int) error {
		calls = append(calls, "chown:"+path)
		if uid != 1000 || gid != 1001 {
			t.Fatalf("uid/gid = %d/%d, want 1000/1001", uid, gid)
		}
		return nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	want := []string{
		"create:/agent/home",
		"copy:/runtime/config/agent->/agent/home",
		"chown:/home/user",
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %#v, want %#v", calls, want)
	}
}

func TestPrepare_SkipsChownWhenOwnershipMatches(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	cfg := testConfig()
	cfg.AgentHome = ""
	ownershipMatches = func(path string, uid int, gid int) (bool, error) {
		return true, nil
	}
	chownRecursive = func(path string, uid int, gid int) error {
		t.Fatal("chownRecursive() called for matching ownership")
		return nil
	}

	if err := Prepare(cfg, zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
}

func TestPrepare_SkipsAgentHomeWhenUnset(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	cfg := testConfig()
	cfg.AgentHome = ""

	var calls []string
	createDirectory = func(path string) error {
		calls = append(calls, "create:"+path)
		return nil
	}
	copyContents = func(source string, destination string) error {
		calls = append(calls, "copy:"+source+"->"+destination)
		return nil
	}
	chownRecursive = func(path string, uid int, gid int) error {
		calls = append(calls, "chown:"+path)
		return nil
	}
	if err := Prepare(cfg, zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	want := []string{"chown:/home/user"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %#v, want %#v", calls, want)
	}
}

func TestPrepare_StopsOnFirstFileOperationError(t *testing.T) {
	tests := []struct {
		name      string
		failCall  string
		wantCalls []string
	}{
		{name: "create", failCall: "create", wantCalls: []string{"create"}},
		{name: "copy", failCall: "copy", wantCalls: []string{"create", "copy"}},
		{name: "chown", failCall: "chown", wantCalls: []string{"create", "copy", "chown"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore := replacePrepareSeams(t)
			defer restore()

			sentinel := errors.New("boom")
			var calls []string
			createDirectory = func(path string) error {
				calls = append(calls, "create")
				if tt.failCall == "create" {
					return sentinel
				}
				return nil
			}
			copyContents = func(source string, destination string) error {
				calls = append(calls, "copy")
				if tt.failCall == "copy" {
					return sentinel
				}
				return nil
			}
			chownRecursive = func(path string, uid int, gid int) error {
				calls = append(calls, "chown")
				if tt.failCall == "chown" {
					return sentinel
				}
				return nil
			}
			err := Prepare(testConfig(), zap.NewNop())
			if !errors.Is(err, sentinel) {
				t.Fatalf("Prepare() error = %v, want sentinel", err)
			}
			if !reflect.DeepEqual(calls, tt.wantCalls) {
				t.Fatalf("calls = %#v, want %#v", calls, tt.wantCalls)
			}
		})
	}
}

func replacePrepareSeams(t *testing.T) func() {
	t.Helper()

	originalCreate := createDirectory
	originalCopy := copyContents
	originalOwnershipMatches := ownershipMatches
	originalChown := chownRecursive
	originalLoadSkills := loadSkills
	originalNewSkillsClient := newSkillsClient
	originalPullSkill := pullSkill
	originalInstallSkill := installSkill
	ownershipMatches = func(path string, uid int, gid int) (bool, error) {
		return false, nil
	}
	loadSkills = func(config.Config) ([]string, error) { return nil, nil }

	return func() {
		createDirectory = originalCreate
		copyContents = originalCopy
		ownershipMatches = originalOwnershipMatches
		chownRecursive = originalChown
		loadSkills = originalLoadSkills
		newSkillsClient = originalNewSkillsClient
		pullSkill = originalPullSkill
		installSkill = originalInstallSkill
	}
}

func TestPrepare_InstallsDeclaredSkills(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) {
		return []string{"ghcr.io/org/first:v1", "ghcr.io/org/second:v2"}, nil
	}
	newSkillsClient = func() (skills.Client, error) { return nil, nil }

	var pulledRefs []string
	pullSkill = func(_ context.Context, _ skills.Client, cacheRoot, ref string) (string, error) {
		pulledRefs = append(pulledRefs, ref)
		if cacheRoot != skills.CacheRoot {
			t.Fatalf("cacheRoot = %q, want %q", cacheRoot, skills.CacheRoot)
		}
		return "/cache/" + ref, nil
	}
	var installedDirs []string
	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		installedDirs = append(installedDirs, cacheDir)
		if agentSkillsDir != "/agent/home/skills" {
			t.Fatalf("agentSkillsDir = %q, want /agent/home/skills", agentSkillsDir)
		}
		return skills.InstallResult{Installed: []string{"foo"}}, nil
	}

	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	wantRefs := []string{"ghcr.io/org/first:v1", "ghcr.io/org/second:v2"}
	if !reflect.DeepEqual(pulledRefs, wantRefs) {
		t.Fatalf("pulledRefs = %#v, want %#v", pulledRefs, wantRefs)
	}
	wantDirs := []string{"/cache/ghcr.io/org/first:v1", "/cache/ghcr.io/org/second:v2", "/workspace/.mipe"}
	if !reflect.DeepEqual(installedDirs, wantDirs) {
		t.Fatalf("installedDirs = %#v, want %#v", installedDirs, wantDirs)
	}
}

func TestPrepare_ContinuesAfterPerPackageSkillFailure(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) {
		return []string{"ghcr.io/org/broken:v1", "ghcr.io/org/good:v1"}, nil
	}
	newSkillsClient = func() (skills.Client, error) { return nil, nil }

	pullSkill = func(_ context.Context, _ skills.Client, _ string, ref string) (string, error) {
		if ref == "ghcr.io/org/broken:v1" {
			return "", errors.New("pull failed")
		}
		return "/cache/good", nil
	}
	var installedDirs []string
	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		installedDirs = append(installedDirs, cacheDir)
		return skills.InstallResult{Installed: []string{"foo"}}, nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v, want nil (per-package failures are non-fatal)", err)
	}
	if !reflect.DeepEqual(installedDirs, []string{"/cache/good", "/workspace/.mipe"}) {
		t.Fatalf("installedDirs = %#v, want the successful package plus local skills", installedDirs)
	}
}

func TestPrepare_SkipsSkillClientCreationWhenNoSkillsDeclared(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) { return nil, nil }
	newSkillsClient = func() (skills.Client, error) {
		t.Fatal("newSkillsClient was called with no declared skills")
		return nil, nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
}

func TestPrepare_SkipsSkillInstallationWhenClientCreationFails(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) { return []string{"ghcr.io/org/pkg:v1"}, nil }
	newSkillsClient = func() (skills.Client, error) { return nil, errors.New("auth config unreadable") }
	pullSkill = func(context.Context, skills.Client, string, string) (string, error) {
		t.Fatal("pullSkill was called after client creation failed")
		return "", nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v, want nil", err)
	}
}

func TestPrepare_InstallsLocalSkillsAfterPackagedSkills(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) { return []string{"ghcr.io/org/pkg:v1"}, nil }
	newSkillsClient = func() (skills.Client, error) { return nil, nil }
	pullSkill = func(context.Context, skills.Client, string, string) (string, error) {
		return "/cache/pkg", nil
	}
	var installedDirs []string
	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		installedDirs = append(installedDirs, cacheDir)
		if agentSkillsDir != "/agent/home/skills" {
			t.Fatalf("agentSkillsDir = %q, want /agent/home/skills", agentSkillsDir)
		}
		return skills.InstallResult{Installed: []string{"foo"}}, nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	want := []string{"/cache/pkg", "/workspace/.mipe"}
	if !reflect.DeepEqual(installedDirs, want) {
		t.Fatalf("installedDirs = %#v, want %#v (local skills installed last so they win on collision)", installedDirs, want)
	}
}

func TestPrepare_SkipsLocalSkillsWhenWorkspaceUnset(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	cfg := testConfig()
	cfg.Workspace = ""

	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		t.Fatalf("installSkill was called with cacheDir %q, want no call for local skills", cacheDir)
		return skills.InstallResult{}, nil
	}
	if err := Prepare(cfg, zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
}

func TestPrepare_ContinuesAfterLocalSkillInstallFailure(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		return skills.InstallResult{}, errors.New("permission denied")
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v, want nil (local skill failures are non-fatal)", err)
	}
}

func TestPrepare_LocalSkillsInstalledEvenWithNoPackagedSkills(t *testing.T) {
	restore := replacePrepareSeams(t)
	defer restore()

	createDirectory = func(string) error { return nil }
	copyContents = func(string, string) error { return nil }
	chownRecursive = func(string, int, int) error { return nil }

	loadSkills = func(config.Config) ([]string, error) { return nil, nil }

	var installedDirs []string
	installSkill = func(cacheDir, agentSkillsDir string) (skills.InstallResult, error) {
		installedDirs = append(installedDirs, cacheDir)
		return skills.InstallResult{}, nil
	}
	if err := Prepare(testConfig(), zap.NewNop()); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if !reflect.DeepEqual(installedDirs, []string{"/workspace/.mipe"}) {
		t.Fatalf("installedDirs = %#v, want local skills installed despite no packaged skills", installedDirs)
	}
}

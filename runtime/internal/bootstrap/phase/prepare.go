package phase

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/meowpow-png/mipe/runtime/internal/bootstrap/files"
	"github.com/meowpow-png/mipe/runtime/internal/config"
	"github.com/meowpow-png/mipe/runtime/internal/skills"
	"go.uber.org/zap"
)

var (
	createDirectory  = files.CreateDirectory
	copyContents     = files.CopyContents
	ownershipMatches = files.OwnershipMatches
	chownRecursive   = files.ChownRecursive
	loadSkills       = skills.Load
	newSkillsClient  = skills.NewClient
	pullSkill        = skills.Pull
	installSkill     = skills.Install
)

// Prepare prepares the runtime
func Prepare(cfg config.Config, logger *zap.Logger) error {
	uid, gid, err := parseOwnership(cfg)
	if err != nil {
		return err
	}
	if cfg.AgentHome != "" {
		logger.Debug("creating agent home",
			zap.String("path", cfg.AgentHome),
		)
		if err := createDirectory(cfg.AgentHome); err != nil {
			return fmt.Errorf("create agent home %q: %w", cfg.AgentHome, err)
		}
		logger.Debug("agent home created",
			zap.String("path", cfg.AgentHome),
		)
		source := filepath.Join(cfg.RuntimeHome, "config", "agent")
		logger.Debug("copying shared agent configuration",
			zap.String("source", source),
			zap.String("destination", cfg.AgentHome),
		)
		if err := copyContents(source, cfg.AgentHome); err != nil {
			return fmt.Errorf("copy shared agent configuration from %q to %q: %w", source, cfg.AgentHome, err)
		}
		logger.Debug("shared agent configuration copied",
			zap.String("source", source),
			zap.String("destination", cfg.AgentHome),
		)
		installSkills(cfg, logger)
	} else {
		logger.Debug("agent home not configured; shared agent configuration skipped")
	}
	matches, err := ownershipMatches(cfg.UserHome, uid, gid)
	if err != nil {
		return fmt.Errorf("check ownership for %q: %w", cfg.UserHome, err)
	}
	if !matches {
		logger.Debug("updating home ownership",
			zap.String("path", cfg.UserHome),
			zap.Int("uid", uid),
			zap.Int("gid", gid),
		)
		if err := chownRecursive(cfg.UserHome, uid, gid); err != nil {
			return fmt.Errorf("update ownership for %q: %w", cfg.UserHome, err)
		}
		logger.Debug("home ownership updated",
			zap.String("path", cfg.UserHome),
			zap.Int("uid", uid),
			zap.Int("gid", gid),
		)
	} else {
		logger.Debug("home ownership already matches",
			zap.String("path", cfg.UserHome),
			zap.Int("uid", uid),
			zap.Int("gid", gid),
		)
	}
	return nil
}

// installSkills installs skill packages declared in
// mipe.yml, then skills authored locally, so local skills
// take precedence over packaged skills with the same name.
func installSkills(cfg config.Config, logger *zap.Logger) {
	agentSkillsDir := filepath.Join(cfg.AgentHome, "skills")
	installPackagedSkills(cfg, logger, agentSkillsDir)
	installLocalSkills(cfg, logger, agentSkillsDir)
}

// installPackagedSkills pulls and installs each declared skill package.
// Per-package failures are logged as warnings and never fail Prepare.
func installPackagedSkills(cfg config.Config, logger *zap.Logger, agentSkillsDir string) {
	refs, err := loadSkills(cfg)
	if err != nil {
		logger.Warn("failed to load skills configuration; skipping skill package installation", zap.Error(err))
		return
	}
	if len(refs) == 0 {
		return
	}
	client, err := newSkillsClient()
	if err != nil {
		logger.Warn("failed to create skills client; skipping skill package installation", zap.Error(err))
		return
	}
	ctx := context.Background()
	for _, ref := range refs {
		logger.Debug("pulling skill package", zap.String("reference", ref))
		dir, err := pullSkill(ctx, client, skills.CacheRoot, ref)
		if err != nil {
			logger.Warn("failed to pull skill package; skipping", zap.String("reference", ref), zap.Error(err))
			continue
		}
		result, err := installSkill(dir, agentSkillsDir)
		if err != nil {
			logger.Warn("failed to install skill package; skipping", zap.String("reference", ref), zap.Error(err))
			continue
		}
		for _, warning := range result.Warnings {
			logger.Warn(warning, zap.String("reference", ref))
		}
		logger.Debug("installed skill package",
			zap.String("reference", ref),
			zap.Strings("skills", result.Installed),
		)
	}
}

// installLocalSkills installs skills locally authored skills.
// Failures are logged as warnings and never fail Prepare.
func installLocalSkills(cfg config.Config, logger *zap.Logger, agentSkillsDir string) {
	if cfg.Workspace == "" {
		return
	}
	localDir := filepath.Join(cfg.Workspace, ".mipe")
	result, err := installSkill(localDir, agentSkillsDir)
	if err != nil {
		logger.Warn("failed to install local skills; skipping", zap.Error(err))
		return
	}
	for _, warning := range result.Warnings {
		logger.Warn(warning, zap.String("source", "local"))
	}
	if len(result.Installed) > 0 {
		logger.Debug("installed local skills", zap.Strings("skills", result.Installed))
	}
}

func parseOwnership(cfg config.Config) (int, int, error) {
	uid, err := strconv.Atoi(cfg.LocalUID)
	if err != nil {
		return 0, 0, fmt.Errorf("local_uid must be a numeric user id: %w", err)
	}
	gid, err := strconv.Atoi(cfg.LocalGID)
	if err != nil {
		return 0, 0, fmt.Errorf("local_gid must be a numeric group id: %w", err)
	}
	return uid, gid, nil
}

package skills

import (
	"os"
	"path/filepath"

	"github.com/meowpow-png/mipe/runtime/internal/config"
	"gopkg.in/yaml.v3"
)

const configFileName = "mipe.yml"

type file struct {
	Skills []string `yaml:"skills"`
}

// Path returns the path to the workspace skills configuration file.
func Path(cfg config.Config) string {
	return filepath.Join(cfg.Workspace, ".mipe", configFileName)
}

// Load loads declared skill package references from .mipe/mipe.yml.
// A missing file is not an error and yields an empty list.
func Load(cfg config.Config) ([]string, error) {
	path := Path(cfg)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, &config.FileError{Path: path, Operation: "open", Err: err}
	}
	var parsed file
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return nil, &config.FileError{Path: path, Operation: "parse", Err: err}
	}
	return parsed.Skills, nil
}

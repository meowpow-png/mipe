package validation

import (
	"fmt"
	"strings"

	"github.com/meowpow-png/mipe/runtime/internal/config"
	"github.com/meowpow-png/mipe/runtime/internal/skills"
	"oras.land/oras-go/v2/registry"
)

// Skills validates the workspace skills configuration file.
// A missing file is valid and declares no skills.
func Skills(cfg config.Config) error {
	refs, err := skills.Load(cfg)
	if err != nil {
		return err
	}
	for i, ref := range refs {
		field := fmt.Sprintf("skills[%d]", i)
		if strings.TrimSpace(ref) == "" {
			return &config.InvalidValueError{Field: field, Reason: "must not be blank"}
		}
		parsed, err := registry.ParseReference(ref)
		if err != nil {
			return &config.InvalidValueError{Field: field, Reason: "must be a valid OCI reference", Err: err}
		}
		if parsed.Reference == "" {
			return &config.InvalidValueError{Field: field, Reason: "must include a tag or digest"}
		}
	}
	return nil
}

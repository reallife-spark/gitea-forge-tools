// Package forge contains the testable orchestration for the Gitea-first dual-forge tools.
package forge

import (
	"encoding/json"
	"fmt"
	"os"
)

// Repo is one entry in the migration manifest.
type Repo struct {
	Owner       string `json:"owner"`
	Name        string `json:"name"`
	CloneAddr   string `json:"clone_addr"`
	Private     bool   `json:"private"`
	Description string `json:"description"`
	LocalPath   string `json:"local_path"`
	Canonical   bool   `json:"canonical"`

	// ArchiveOnly skips forge metadata import for external archive copies.
	// Canonical reallife-spark repos keep issues, labels, PRs and releases.
	ArchiveOnly bool `json:"archive_only,omitempty"`

	// TargetOwner is recorded when the GitHub owner string cannot be used in Gitea.
	TargetOwner string `json:"target_owner,omitempty"`

	// Skip marks repos that cannot be read with current credentials.
	Skip       bool   `json:"skip,omitempty"`
	SkipReason string `json:"skip_reason,omitempty"`
}

// Manifest is the full list of repositories to migrate.
type Manifest struct {
	Repos []Repo `json:"repos"`
}

// LoadManifest reads and decodes a migration manifest.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest %s: %w", path, err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("decode manifest %s: %w", path, err)
	}
	return &m, nil
}

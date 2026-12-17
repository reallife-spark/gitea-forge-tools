package forge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadManifestReadsMigrationFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "repos.json")
	body := `{"repos":[{"owner":"reallife-spark","name":"whisper","clone_addr":"https://github.com/reallife-spark/whisper.git","private":true,"description":"voice","local_path":"/mnt/knowledge/whisper","canonical":true}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	m, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if len(m.Repos) != 1 {
		t.Fatalf("got %d repos, want 1", len(m.Repos))
	}
	r := m.Repos[0]
	if r.Owner != "reallife-spark" || r.Name != "whisper" || r.CloneAddr != "https://github.com/reallife-spark/whisper.git" {
		t.Fatalf("unexpected repo fields: %+v", r)
	}
	if !r.Private || !r.Canonical || r.Description != "voice" || r.LocalPath != "/mnt/knowledge/whisper" {
		t.Fatalf("unexpected flags: %+v", r)
	}
}

func TestLoadManifestReportsMissingFile(t *testing.T) {
	if _, err := LoadManifest(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("expected error for missing manifest")
	}
}

package forge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type fakeMigrator struct {
	ensureCalls  []string
	migrateCalls []string
	failFirst    bool
	failNames    map[string]error
	onMigrate    func()
}

func (f *fakeMigrator) EnsureOwner(_ context.Context, owner string) error {
	f.ensureCalls = append(f.ensureCalls, owner)
	return nil
}

func (f *fakeMigrator) Migrate(_ context.Context, r Repo) error {
	f.migrateCalls = append(f.migrateCalls, r.Name)
	if err := f.failNames[r.Name]; err != nil {
		return err
	}
	if f.failFirst && len(f.migrateCalls) == 1 {
		return TransientError{err: errors.New("temporary API failure")}
	}
	if f.onMigrate != nil {
		f.onMigrate()
	}
	return nil
}

func fixedHeads(_ context.Context, _ string) (map[string]string, error) {
	return map[string]string{"refs/heads/main": "abc123"}, nil
}

func TestSameHeadsTreatsTwoEmptyReposAsParity(t *testing.T) {
	if !sameHeads(map[string]string{}, map[string]string{}) {
		t.Fatal("two empty head sets should be equal")
	}
	if sameHeads(map[string]string{}, map[string]string{"refs/heads/main": "abc123"}) {
		t.Fatal("empty source must not match a non-empty destination")
	}
	if sameHeads(map[string]string{"refs/heads/main": "abc123"}, map[string]string{}) {
		t.Fatal("non-empty source must not match an empty destination")
	}
}

func TestMigrateAllReportsSuccessAfterHeadParity(t *testing.T) {
	m := &fakeMigrator{}
	reportPath := filepath.Join(t.TempDir(), "report.json")
	manifest := &Manifest{Repos: []Repo{{Owner: "reallife-spark", Name: "whisper", CloneAddr: "https://github.com/reallife-spark/whisper.git"}}}

	report, err := MigrateAll(context.Background(), m, manifest, fixedHeads, "http://10.66.0.3:10009/", reportPath, GiteaHeads(fixedHeads))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Status != "migrated" {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.Entries[0].GiteaURL != "http://10.66.0.3:10009/reallife-spark/whisper" {
		t.Fatalf("unexpected Gitea URL: %q", report.Entries[0].GiteaURL)
	}
	if len(m.ensureCalls) != 1 || m.ensureCalls[0] != "reallife-spark" {
		t.Fatalf("owner was not ensured: %+v", m.ensureCalls)
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("report not written: %v", err)
	}
	var onDisk Report
	if err := json.Unmarshal(data, &onDisk); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(onDisk.Entries) != 1 || onDisk.Entries[0].Status != "migrated" {
		t.Fatalf("on-disk report: %+v", onDisk)
	}
}

func TestMigrateAllRetriesTransientFailure(t *testing.T) {
	m := &fakeMigrator{failFirst: true}
	reportPath := filepath.Join(t.TempDir(), "report.json")
	manifest := &Manifest{Repos: []Repo{{Owner: "reallife-spark", Name: "whisper", CloneAddr: "https://github.com/reallife-spark/whisper.git"}}}

	report, err := MigrateAll(context.Background(), m, manifest, fixedHeads, "http://10.66.0.3:10009/", reportPath, GiteaHeads(fixedHeads))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if len(m.migrateCalls) != 2 {
		t.Fatalf("got %d attempts, want 2", len(m.migrateCalls))
	}
	if report.Entries[0].Status != "migrated" || len(report.Entries[0].Retries) != 1 {
		t.Fatalf("unexpected report: %+v", report.Entries[0])
	}
}

func TestMigrateAllContinuesAfterHardFailure(t *testing.T) {
	m := &fakeMigrator{failNames: map[string]error{"broken": errors.New("permanent API rejection")}}
	reportPath := filepath.Join(t.TempDir(), "report.json")
	manifest := &Manifest{Repos: []Repo{
		{Owner: "o", Name: "broken", CloneAddr: "https://github.com/o/broken.git"},
		{Owner: "o", Name: "good", CloneAddr: "https://github.com/o/good.git"},
	}}

	report, err := MigrateAll(context.Background(), m, manifest, fixedHeads, "http://10.66.0.3:10009/", reportPath, GiteaHeads(fixedHeads))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if len(report.Entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(report.Entries))
	}
	if report.Entries[0].Status != "failed" || report.Entries[1].Status != "migrated" {
		t.Fatalf("unexpected statuses: %+v", report.Entries)
	}
	if len(m.migrateCalls) != 2 {
		t.Fatalf("second repo was not attempted: %+v", m.migrateCalls)
	}
}

func TestMigrateAllMarksSkippedWithoutMigration(t *testing.T) {
	m := &fakeMigrator{}
	reportPath := filepath.Join(t.TempDir(), "report.json")
	manifest := &Manifest{Repos: []Repo{{Owner: "other", Name: "private-repo", CloneAddr: "https://github.com/other/private-repo.git", Skip: true, SkipReason: "private repo not readable with current credentials"}}}

	report, err := MigrateAll(context.Background(), m, manifest, fixedHeads, "http://10.66.0.3:10009/", reportPath, GiteaHeads(fixedHeads))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if len(m.migrateCalls) != 0 {
		t.Fatalf("skipped repo was migrated: %+v", m.migrateCalls)
	}
	if report.Entries[0].Status != "skipped" || len(report.Entries[0].SkippedMetadata) == 0 {
		t.Fatalf("unexpected report: %+v", report.Entries[0])
	}
}

func TestGitHeadsComparesRealBareRepositories(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.git")
	dst := filepath.Join(dir, "dst.git")
	// The parity check compares commit hashes, and a commit hash covers the
	// committer timestamp. Seed both repositories with one pinned date so the
	// two seeds are byte-identical however long the test takes to run.
	seedDate := []string{"GIT_AUTHOR_DATE=2026-01-01T00:00:00+0000", "GIT_COMMITTER_DATE=2026-01-01T00:00:00+0000"}
	for _, path := range []string{src, dst} {
		runGit(t, dir, "init", "-q", path)
		runGitEnv(t, path, seedDate, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "--allow-empty", "-m", "seed")
	}
	headFn := func(ctx context.Context, url string) (map[string]string, error) { return GitHeads(ctx, url) }
	reportPath := filepath.Join(dir, "report.json")

	report, err := MigrateAll(context.Background(), &fakeMigrator{}, &Manifest{Repos: []Repo{{Owner: "o", Name: "n", CloneAddr: src}}}, headFn, "http://example.invalid/", reportPath, GiteaHead(dst))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if report.Entries[0].Status != "migrated" {
		t.Fatalf("matching heads should pass: %+v", report.Entries[0])
	}

	other := filepath.Join(dir, "other")
	runGit(t, dir, "init", "-q", other)
	runGitEnv(t, other, seedDate, "-c", "user.email=other@example.invalid", "-c", "user.name=other", "commit", "-q", "--allow-empty", "-m", "different")
	report, err = MigrateAll(context.Background(), &fakeMigrator{}, &Manifest{Repos: []Repo{{Owner: "o", Name: "n", CloneAddr: src}}}, headFn, "http://example.invalid/", reportPath, GiteaHead(other))
	if err != nil {
		t.Fatalf("MigrateAll: %v", err)
	}
	if report.Entries[0].Status != "failed" || report.Entries[0].Error == "" {
		t.Fatalf("mismatched heads should fail: %+v", report.Entries[0])
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// runGitEnv is runGit with extra environment variables, for fixtures that must
// be reproducible (commit hashes cover the author and committer timestamps).
func runGitEnv(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

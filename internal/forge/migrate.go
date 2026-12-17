package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Migrator is the small API surface needed by MigrateAll. The real implementation
// uses the Gitea SDK; tests use a fake.
type Migrator interface {
	EnsureOwner(ctx context.Context, owner string) error
	Migrate(ctx context.Context, repo Repo) error
}

// HeadFunc reads the branch heads of a git URL.
type HeadFunc func(ctx context.Context, url string) (map[string]string, error)

// TransientError marks an API failure that may succeed on retry.
type TransientError struct{ err error }

func (e TransientError) Error() string { return e.err.Error() }
func (e TransientError) Unwrap() error { return e.err }

// NewTransientError wraps a transient failure.
func NewTransientError(err error) error { return TransientError{err: err} }

// ReportEntry is the recorded outcome for one repository.
type ReportEntry struct {
	Repo            string   `json:"repo"`
	Status          string   `json:"status"`
	GiteaURL        string   `json:"gitea_url"`
	Error           string   `json:"error,omitempty"`
	Retries         []string `json:"retries,omitempty"`
	SkippedMetadata []string `json:"skipped_metadata,omitempty"`
}

// Report is the full migration report, written after each repository.
type Report struct {
	Entries []ReportEntry `json:"entries"`
}

type migrateOptions struct {
	headURL  string
	headFunc HeadFunc
}

// MigrateOption customises MigrateAll.
type MigrateOption func(*migrateOptions)

// GiteaHead overrides the destination URL used for head comparison.
func GiteaHead(url string) MigrateOption {
	return func(o *migrateOptions) { o.headURL = url }
}

// GiteaHeads overrides the destination head reader.
func GiteaHeads(fn HeadFunc) MigrateOption {
	return func(o *migrateOptions) { o.headFunc = fn }
}

const maxMigrateAttempts = 3

// MigrateAll migrates every manifest repo and writes the report after each entry.
// Missing heads or skipped metadata are recorded as failures/skips, not success.
func MigrateAll(ctx context.Context, m Migrator, manifest *Manifest, srcHeads HeadFunc, baseURL, reportPath string, opts ...MigrateOption) (Report, error) {
	o := &migrateOptions{}
	for _, opt := range opts {
		opt(o)
	}
	var report Report
	for _, r := range manifest.Repos {
		target := r.TargetOwner
		if target == "" {
			target = r.Owner
		}
		entry := ReportEntry{
			Repo:     r.Owner + "/" + r.Name,
			GiteaURL: strings.TrimRight(baseURL, "/") + "/" + target + "/" + r.Name,
		}
		if r.Skip {
			entry.Status = "skipped"
			entry.SkippedMetadata = append(entry.SkippedMetadata, r.SkipReason)
			report.Entries = append(report.Entries, entry)
			if err := WriteReport(reportPath, report); err != nil {
				return report, err
			}
			continue
		}
		if err := m.EnsureOwner(ctx, target); err != nil {
			return report, fmt.Errorf("ensure owner %s: %w", target, err)
		}
		var lastErr error
		failed := false
		for attempt := 1; attempt <= maxMigrateAttempts; attempt++ {
			lastErr = m.Migrate(ctx, r)
			if lastErr == nil {
				break
			}
			var transient TransientError
			if !errors.As(lastErr, &transient) || attempt == maxMigrateAttempts {
				report.Entries = append(report.Entries, entry.withFailure(lastErr.Error()))
				if err := WriteReport(reportPath, report); err != nil {
					return report, err
				}
				// A single bad repository must not abort a large manifest run.
				failed = true
				break
			}
			entry.Retries = append(entry.Retries, fmt.Sprintf("attempt %d: %v", attempt, lastErr))
			time.Sleep(time.Duration(attempt) * 10 * time.Millisecond)
		}
		if failed {
			continue
		}
		src, err := srcHeads(ctx, r.CloneAddr)
		if err != nil {
			return report, fmt.Errorf("source heads %s: %w", entry.Repo, err)
		}
		dstURL := o.headURL
		if dstURL == "" {
			dstURL = entry.GiteaURL + ".git"
		}
		dstHeads := o.headFunc
		if dstHeads == nil {
			dstHeads = GitHeads
		}
		dst, err := dstHeads(ctx, dstURL)
		if err != nil {
			report.Entries = append(report.Entries, entry.withFailure("destination heads: "+err.Error()))
			if err := WriteReport(reportPath, report); err != nil {
				return report, err
			}
			continue
		}
		if !sameHeads(src, dst) {
			report.Entries = append(report.Entries, entry.withFailure("head parity check failed"))
		} else {
			entry.Status = "migrated"
			report.Entries = append(report.Entries, entry)
		}
		if err := WriteReport(reportPath, report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func (e ReportEntry) withFailure(message string) ReportEntry {
	e.Status = "failed"
	e.Error = message
	return e
}

func sameHeads(a, b map[string]string) bool {
	// Two empty repositories have identical head sets; a one-sided empty
	// set still means the migration did not copy anything.
	if len(a) != len(b) {
		return false
	}
	for ref, sha := range a {
		if b[ref] != sha {
			return false
		}
	}
	return true
}

// GitHeads runs git ls-remote --heads and returns a ref->object map.
func GitHeads(ctx context.Context, url string) (map[string]string, error) {
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", url)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-remote %s: %w", url, err)
	}
	heads := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("unexpected ls-remote line: %q", line)
		}
		heads[fields[1]] = fields[0]
	}
	return heads, nil
}

// WriteReport writes the JSON migration report atomically enough for reruns.
func WriteReport(path string, report Report) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

package main

import "testing"

func TestParseArgs(t *testing.T) {
	got, err := parseArgs([]string{"--owner", "reallife-spark", "--name", "demo", "--private", "--path", "/tmp/demo", "--spine", "minimal"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if got.Owner != "reallife-spark" || got.Name != "demo" || got.Path != "/tmp/demo" || got.Spine != "minimal" || !got.Private || got.WithGitHub {
		t.Fatalf("unexpected spec: %+v", got)
	}
}

func TestParseArgsDefaultsPrivate(t *testing.T) {
	got, err := parseArgs([]string{"--owner", "reallife-spark", "--name", "demo", "--path", "/tmp/demo"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if !got.Private {
		t.Fatalf("expected private by default: %+v", got)
	}
}

func TestParseArgsGithubOptIn(t *testing.T) {
	got, err := parseArgs([]string{"--owner", "reallife-spark", "--name", "demo", "--path", "/tmp/demo", "--github"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if !got.WithGitHub || !got.Private {
		t.Fatalf("expected private GitHub opt-in: %+v", got)
	}
}

func TestParseArgsRefusesPublicGitHubMirror(t *testing.T) {
	if _, err := parseArgs([]string{"--owner", "reallife-spark", "--name", "demo", "--path", "/tmp/demo", "--github", "--public"}); err == nil {
		t.Fatal("expected error for public GitHub mirror")
	}
}

func TestParseArgsRequiresOwnerAndName(t *testing.T) {
	if _, err := parseArgs([]string{"--name", "demo"}); err == nil {
		t.Fatal("expected error for missing owner")
	}
	if _, err := parseArgs([]string{"--owner", "o"}); err == nil {
		t.Fatal("expected error for missing name")
	}
}

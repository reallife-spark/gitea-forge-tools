package main

import (
	"os"
	"testing"
)

func TestEnvOrDefault(t *testing.T) {
	t.Setenv("FORGE_TEST_VALUE", "set")
	if got := envOrDefault("FORGE_TEST_VALUE", "fallback"); got != "set" {
		t.Fatalf("got %q, want set", got)
	}
	if got := envOrDefault("FORGE_TEST_ABSENT", "fallback"); got != "fallback" {
		t.Fatalf("got %q, want fallback", got)
	}
	os.Unsetenv("FORGE_TEST_VALUE")
}

func TestManifestPathFromArgs(t *testing.T) {
	if got := manifestPath([]string{"config/other.json"}); got != "config/other.json" {
		t.Fatalf("got %q", got)
	}
	if got := manifestPath(nil); got != "config/repos.json" {
		t.Fatalf("got %q", got)
	}
}

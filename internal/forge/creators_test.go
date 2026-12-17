package forge

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSDKCreateRepoOption(t *testing.T) {
	opt := sdkCreateOption(true)
	if !opt.Private || opt.AutoInit || opt.Name != "" {
		t.Fatalf("unexpected create option: %+v", opt)
	}
	if sdkCreateOption(false).Private {
		t.Fatal("public repo was marked private")
	}
}

func TestGHCreatorBuildsRepoCreateCommand(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "args.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + logPath + "\"\nprintf '%s\\n' https://github.com/reallife-spark/demo.git\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	url, err := (&GHCreator{}).Create(context.Background(), "reallife-spark", "demo", true)
	if err != nil {
		t.Fatalf("GHCreator.Create: %v", err)
	}
	if url != "https://github.com/reallife-spark/demo.git" {
		t.Fatalf("unexpected URL: %q", url)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	args := string(data)
	for _, want := range []string{"repo", "create", "reallife-spark/demo", "--private"} {
		if !strings.Contains(args, want+"\n") {
			t.Fatalf("missing %q in args:\n%s", want, args)
		}
	}
	if strings.Contains(args, "--push\n") {
		t.Fatalf("gh repo create must not push: %s", args)
	}
}

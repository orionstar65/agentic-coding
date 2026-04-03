package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// minimalTestFS returns a MapFS with stub templates sufficient to run init.
func minimalTestFS() fstest.MapFS {
	stubs := map[string]string{
		"templates/base/CLAUDE.md.tmpl":              "# CLAUDE.md for {{.ProjectName}}\n",
		"templates/base/AI_GUIDELINES.md.tmpl":       "# AI Guidelines — {{.ProjectName}}\n",
		"templates/base/onboard.md.tmpl":             "# Onboard\n",
		"templates/base/sync-docs.md.tmpl":           "# Sync docs\n",
		"templates/base/first-run-briefing.md.tmpl":  "# First run briefing\n",
		"templates/base/install-hooks.sh.tmpl":       "#!/bin/bash\n# install hooks v{{.Version}}\n",
		"templates/base/first-run.sh.tmpl":           "#!/bin/bash\n# first run\n",
		"templates/base/gitignore-append.tmpl":       "\n# agentic-coding\n.claude/.initialized\n",
	}
	mfs := make(fstest.MapFS)
	for path, content := range stubs {
		mfs[path] = &fstest.MapFile{Data: []byte(content)}
	}
	return mfs
}

func TestCapitalize(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"typescript", "TypeScript"},
		{"python", "Python"},
		{"go", "Go"},
		{"terraform", "Terraform"},
		{"ml", "ML"},
		{"", ""},
		{"other", "Other"},
	}
	for _, c := range cases {
		got := capitalize(c.input)
		if got != c.want {
			t.Errorf("capitalize(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestWriteManifest(t *testing.T) {
	dir := t.TempDir()

	err := writeManifest(dir, []string{"go", "typescript"}, nil)
	if err != nil {
		t.Fatalf("writeManifest failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, ".agentic-coding.json"))
	if err != nil {
		t.Fatalf("manifest not written: %v", err)
	}

	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("manifest is not valid JSON: %v", err)
	}

	for _, field := range []string{"version", "initialized", "stacks", "files_created", "cli_version"} {
		if _, ok := manifest[field]; !ok {
			t.Errorf("manifest missing field %q", field)
		}
	}

	stacks, ok := manifest["stacks"].([]any)
	if !ok || len(stacks) != 2 {
		t.Errorf("manifest stacks field wrong: %v", manifest["stacks"])
	}
}

func TestInitExistingManifestCausesEarlyExit(t *testing.T) {
	dir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir) //nolint:errcheck

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	SetTemplateFS(minimalTestFS())

	// Write a manifest file — init should detect it and return early.
	if err := os.WriteFile(".agentic-coding.json", []byte(`{"version":"test"}`), 0644); err != nil {
		t.Fatal(err)
	}

	// Reset flags
	flagDryRun = false
	flagForce = false

	// Redirect stdin so promptStarterPack doesn't block.
	devNull, _ := os.Open(os.DevNull)
	defer devNull.Close()
	oldStdin := os.Stdin
	os.Stdin = devNull
	defer func() { os.Stdin = oldStdin }()

	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("runInit returned error on early exit: %v", err)
	}

	// CLAUDE.md must NOT have been created (early exit before operations ran).
	if _, err := os.Stat("CLAUDE.md"); !os.IsNotExist(err) {
		t.Error("CLAUDE.md should not be created when .agentic-coding.json exists")
	}
}

func TestInitDryRunWritesNoFiles(t *testing.T) {
	dir := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir) //nolint:errcheck

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	SetTemplateFS(minimalTestFS())

	flagDryRun = true
	flagForce = false
	flagStack = "go"
	defer func() {
		flagDryRun = false
		flagStack = ""
	}()

	// Redirect stdin so promptStarterPack doesn't block.
	devNull, _ := os.Open(os.DevNull)
	defer devNull.Close()
	oldStdin := os.Stdin
	os.Stdin = devNull
	defer func() { os.Stdin = oldStdin }()

	if err := runInit(initCmd, nil); err != nil {
		t.Fatalf("dry-run init failed: %v", err)
	}

	// No files should be written.
	if _, err := os.Stat("CLAUDE.md"); !os.IsNotExist(err) {
		t.Error("dry-run created CLAUDE.md — should not have written files")
	}
	if _, err := os.Stat(".agentic-coding.json"); !os.IsNotExist(err) {
		t.Error("dry-run created .agentic-coding.json — should not have written manifest")
	}
}

func TestInitStackFlagOverride(t *testing.T) {
	origFlagStack := flagStack
	defer func() { flagStack = origFlagStack }()

	flagStack = "go,typescript"
	stacks, err := resolveStacks(t.TempDir())
	if err != nil {
		t.Fatalf("resolveStacks failed: %v", err)
	}
	if len(stacks) != 2 {
		t.Fatalf("expected 2 stacks from flag override, got %d", len(stacks))
	}
	if string(stacks[0]) != "go" || string(stacks[1]) != "typescript" {
		t.Errorf("unexpected stacks: %v", stacks)
	}
}


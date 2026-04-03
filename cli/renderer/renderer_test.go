package renderer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func newTestRenderer(t *testing.T, targetDir string) *Renderer {
	t.Helper()
	var buf bytes.Buffer
	r := New(fstest.MapFS{}, targetDir, &buf)
	return r
}

func TestOpCreate_NewFile(t *testing.T) {
	dir := t.TempDir()
	r := newTestRenderer(t, dir)

	result := r.ExecuteOperation(FileOperation{
		Type:    OpCreate,
		Path:    "CLAUDE.md",
		Content: "# Project\n",
	})

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.Action != "created" {
		t.Errorf("expected action 'created', got %q", result.Action)
	}

	data, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if string(data) != "# Project\n" {
		t.Errorf("unexpected content: %q", string(data))
	}
}

func TestOpCreate_ExistingFileSkipped(t *testing.T) {
	dir := t.TempDir()
	existingPath := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(existingPath, []byte("existing content"), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpCreate,
		Path:    "CLAUDE.md",
		Content: "new content",
	})

	if result.Action != "skipped" {
		t.Errorf("expected action 'skipped', got %q", result.Action)
	}

	data, _ := os.ReadFile(existingPath)
	if string(data) != "existing content" {
		t.Error("existing file was modified despite no Force flag")
	}
}

func TestOpCreate_ExistingFileWithForce(t *testing.T) {
	dir := t.TempDir()
	existingPath := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(existingPath, []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	r.Force = true
	result := r.ExecuteOperation(FileOperation{
		Type:    OpCreate,
		Path:    "CLAUDE.md",
		Content: "overwritten",
	})

	if result.Action != "updated" {
		t.Errorf("expected action 'updated', got %q", result.Action)
	}

	data, _ := os.ReadFile(existingPath)
	if string(data) != "overwritten" {
		t.Error("file was not overwritten with Force=true")
	}
}

func TestOpInject_SkipIfAbsent(t *testing.T) {
	dir := t.TempDir()
	gitignorePath := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte("*.log\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpInject,
		Path:    ".gitignore",
		Content: ".claude/.initialized\n",
		SkipIf:  ".claude/.initialized",
	})

	if result.Action != "injected" {
		t.Errorf("expected 'injected', got %q", result.Action)
	}

	data, _ := os.ReadFile(gitignorePath)
	if !strings.Contains(string(data), ".claude/.initialized") {
		t.Error("injected content not present")
	}
}

func TestOpInject_SkipIfPresent(t *testing.T) {
	dir := t.TempDir()
	gitignorePath := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte("*.log\n.claude/.initialized\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpInject,
		Path:    ".gitignore",
		Content: ".claude/.initialized\n",
		SkipIf:  ".claude/.initialized",
	})

	if result.Action != "skipped" {
		t.Errorf("expected 'skipped', got %q", result.Action)
	}
}

func TestOpManaged_WithExistingMarkers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "install-hooks.sh")
	original := "#!/bin/bash\n# BEGIN AGENTIC-CODING MANAGED\nold content\n# END AGENTIC-CODING MANAGED\n# user content\n"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpManaged,
		Path:    "install-hooks.sh",
		Content: "new managed content",
	})

	if result.Action != "updated" {
		t.Errorf("expected 'updated', got %q", result.Action)
	}

	data, _ := os.ReadFile(path)
	text := string(data)
	if strings.Contains(text, "old content") {
		t.Error("old managed content should be replaced")
	}
	if !strings.Contains(text, "new managed content") {
		t.Error("new managed content not present")
	}
	if !strings.Contains(text, "# user content") {
		t.Error("user content outside managed block should be preserved")
	}
}

func TestOpManaged_WithoutMarkers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "install-hooks.sh")
	if err := os.WriteFile(path, []byte("#!/bin/bash\necho hello\n"), 0644); err != nil {
		t.Fatal(err)
	}

	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpManaged,
		Path:    "install-hooks.sh",
		Content: "managed content",
	})

	if result.Action != "appended" {
		t.Errorf("expected 'appended', got %q", result.Action)
	}

	data, _ := os.ReadFile(path)
	text := string(data)
	if !strings.Contains(text, "managed content") {
		t.Error("managed content not appended")
	}
	if !strings.Contains(text, "echo hello") {
		t.Error("original content should be preserved")
	}
}

func TestDryRunNeverWritesFiles(t *testing.T) {
	dir := t.TempDir()
	r := newTestRenderer(t, dir)
	r.DryRun = true

	r.ExecuteOperation(FileOperation{
		Type:    OpCreate,
		Path:    "CLAUDE.md",
		Content: "content",
	})

	if _, err := os.Stat(filepath.Join(dir, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Error("DryRun should not create any files")
	}
}

func TestOpManaged_NewFile(t *testing.T) {
	dir := t.TempDir()
	// File does not exist — OpManaged should create it with managed markers.
	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpManaged,
		Path:    "install-hooks.sh",
		Content: "managed content",
	})

	if result.Action != "created" {
		t.Errorf("expected 'created' for new managed file, got %q", result.Action)
	}

	data, err := os.ReadFile(filepath.Join(dir, "install-hooks.sh"))
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "BEGIN AGENTIC-CODING MANAGED") {
		t.Error("managed markers not present in new file")
	}
	if !strings.Contains(text, "managed content") {
		t.Error("managed content not present in new file")
	}
}

func TestOpInject_NonExistentFile(t *testing.T) {
	dir := t.TempDir()
	// Target file does not exist — OpInject should create it.
	r := newTestRenderer(t, dir)
	result := r.ExecuteOperation(FileOperation{
		Type:    OpInject,
		Path:    ".gitignore",
		Content: ".claude/.initialized\n",
	})

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.Action != "injected" {
		t.Errorf("expected 'injected', got %q", result.Action)
	}

	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if !strings.Contains(string(data), ".claude/.initialized") {
		t.Error("injected content not present in newly created file")
	}
}

func TestRenderTemplate(t *testing.T) {
	dir := t.TempDir()
	r := newTestRenderer(t, dir)

	ctx := RenderContext{
		ProjectName: "my-service",
		Stacks:      []string{"typescript", "python"},
		Date:        "2026-04-02",
		MonoRepo:    false,
		Version:     "1.0.0",
		CLIVersion:  "1.0.0",
	}

	tmpl := "# {{.ProjectName}}\nInitialized: {{.Date}}\nStacks: {{range .Stacks}}{{.}} {{end}}"
	output, err := r.RenderTemplate(tmpl, ctx)
	if err != nil {
		t.Fatalf("RenderTemplate error: %v", err)
	}

	if !strings.Contains(output, "my-service") {
		t.Error("ProjectName not rendered")
	}
	if !strings.Contains(output, "2026-04-02") {
		t.Error("Date not rendered")
	}
	if !strings.Contains(output, "typescript") {
		t.Error("Stack not rendered")
	}
}

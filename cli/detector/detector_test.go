package detector

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectTypeScriptWithTsconfig(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "tsconfig.json"), `{"compilerOptions":{}}`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	result := findStack(results, StackTypeScript)
	if result == nil {
		t.Fatal("expected TypeScript to be detected")
	}
	if result.Confidence < 0.9 {
		t.Errorf("expected confidence >= 0.9, got %f", result.Confidence)
	}
}

func TestDetectTypeScriptWithPackageJSONAndTypescriptDep(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "package.json"), `{
		"devDependencies": {
			"typescript": "^5.0.0"
		}
	}`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	result := findStack(results, StackTypeScript)
	if result == nil {
		t.Fatal("expected TypeScript to be detected")
	}
	if result.Confidence < 0.7 {
		t.Errorf("expected confidence >= 0.7, got %f", result.Confidence)
	}
}

func TestDetectJSNotTSWithPackageJSONNoTypescriptDep(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "package.json"), `{
		"devDependencies": {
			"jest": "^29.0.0"
		}
	}`)

	d := New(dir)
	opts := DefaultDetectOptions()
	opts.MinConfidence = 0.7
	results, err := d.DetectWithOptions(opts)
	if err != nil {
		t.Fatalf("DetectWithOptions() error: %v", err)
	}

	result := findStack(results, StackTypeScript)
	if result != nil {
		t.Errorf("TypeScript should not be detected without typescript dep, got confidence %f", result.Confidence)
	}
}

func TestDetectPython(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "pyproject.toml"), `[tool.poetry]\nname = "myproject"`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	result := findStack(results, StackPython)
	if result == nil {
		t.Fatal("expected Python to be detected")
	}
	if result.Confidence < 0.9 {
		t.Errorf("expected confidence >= 0.9, got %f", result.Confidence)
	}
}

func TestDetectGo(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "go.mod"), `module example.com/myapp\n\ngo 1.21`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	result := findStack(results, StackGo)
	if result == nil {
		t.Fatal("expected Go to be detected")
	}
	if result.Confidence < 0.9 {
		t.Errorf("expected confidence >= 0.9, got %f", result.Confidence)
	}
}

func TestDetectTerraform(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "main.tf"), `terraform {\n  required_version = ">= 1.0"\n}`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	result := findStack(results, StackTerraform)
	if result == nil {
		t.Fatal("expected Terraform to be detected")
	}
}

func TestDetectPolyglotRepo(t *testing.T) {
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "tsconfig.json"), `{}`)
	mustWriteFile(t, filepath.Join(dir, "requirements.txt"), `flask==3.0.0\nrequests==2.31.0`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	tsResult := findStack(results, StackTypeScript)
	pyResult := findStack(results, StackPython)

	if tsResult == nil {
		t.Error("expected TypeScript to be detected in polyglot repo")
	}
	if pyResult == nil {
		t.Error("expected Python to be detected in polyglot repo")
	}
}

func TestDetectEmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected no stacks detected in empty directory, got %d", len(results))
	}
}

func TestDetectResultsSortedByConfidence(t *testing.T) {
	dir := t.TempDir()
	// Go has strong signals; requirements.txt alone is weaker for Python
	mustWriteFile(t, filepath.Join(dir, "go.mod"), `module example.com/app\n\ngo 1.21`)
	mustWriteFile(t, filepath.Join(dir, "go.sum"), ``)
	mustWriteFile(t, filepath.Join(dir, "requirements.txt"), `requests==2.31.0`)

	d := New(dir)
	results, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}

	if len(results) < 2 {
		t.Skip("need at least 2 detected stacks for ordering test")
	}

	for i := 1; i < len(results); i++ {
		if results[i].Confidence > results[i-1].Confidence {
			t.Errorf("results not sorted by confidence: results[%d].Confidence (%f) > results[%d].Confidence (%f)",
				i, results[i].Confidence, i-1, results[i-1].Confidence)
		}
	}
}

// helpers

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestDetectMaxDepthRespected(t *testing.T) {
	dir := t.TempDir()
	// Create a .tf file at depth 4 (subdir/a/b/c/main.tf)
	nested := filepath.Join(dir, "subdir", "a", "b", "c")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "main.tf"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	d := New(dir)
	opts := DefaultDetectOptions() // MaxDepth: 3
	results, err := d.DetectWithOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Stack == StackTerraform {
			t.Errorf("Terraform should not be detected at depth 4 with MaxDepth 3, got confidence %.2f", r.Confidence)
		}
	}
}

func TestDetectMonoRepoBypassesMaxDepth(t *testing.T) {
	dir := t.TempDir()
	// Same deep nesting
	nested := filepath.Join(dir, "subdir", "a", "b", "c")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "main.tf"), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	d := New(dir)
	opts := DefaultDetectOptions()
	opts.MonoRepo = true // should bypass MaxDepth
	results, err := d.DetectWithOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range results {
		if r.Stack == StackTerraform {
			found = true
		}
	}
	if !found {
		t.Error("Terraform should be detected at depth 4 when MonoRepo is true")
	}
}

func findStack(results []DetectionResult, stack Stack) *DetectionResult {
	for i := range results {
		if results[i].Stack == stack {
			return &results[i]
		}
	}
	return nil
}

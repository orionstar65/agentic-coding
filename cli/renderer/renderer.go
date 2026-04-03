package renderer

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

// RenderContext holds the variables available to all templates.
type RenderContext struct {
	ProjectName string
	Stacks      []string
	Date        string // YYYY-MM-DD
	MonoRepo    bool
	// Version is the CLI version (e.g. "1.0.0"). Use {{.Version}} in templates.
	Version string
	// CLIVersion is an alias for Version for backwards compatibility.
	CLIVersion string
}

// NewRenderContext creates a RenderContext from a project root directory.
func NewRenderContext(rootPath string, stacks []string, monoRepo bool, cliVersion string) RenderContext {
	return RenderContext{
		ProjectName: filepath.Base(rootPath),
		Stacks:      stacks,
		Date:        time.Now().Format("2006-01-02"),
		MonoRepo:    monoRepo,
		Version:     cliVersion,
		CLIVersion:  cliVersion,
	}
}

// Renderer executes file operations against a target directory.
type Renderer struct {
	TemplateFS fs.FS
	TargetDir  string
	DryRun     bool
	Force      bool
	Verbose    bool
	Out        io.Writer
}

// New creates a Renderer.
func New(templateFS fs.FS, targetDir string, out io.Writer) *Renderer {
	if out == nil {
		out = os.Stdout
	}
	return &Renderer{
		TemplateFS: templateFS,
		TargetDir:  targetDir,
		Out:        out,
	}
}

// RenderTemplate renders a template string against ctx.
func (r *Renderer) RenderTemplate(tmplContent string, ctx RenderContext) (string, error) {
	t, err := template.New("").Option("missingkey=error").Parse(tmplContent)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, ctx); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}

	return buf.String(), nil
}

// ExecuteOperation performs a single file operation.
func (r *Renderer) ExecuteOperation(op FileOperation) OperationResult {
	result := OperationResult{Operation: op}
	absPath := filepath.Join(r.TargetDir, op.Path)

	if r.DryRun {
		result.Action = "dry-run"
		fmt.Fprintf(r.Out, "  [dry-run] would %s: %s\n", op.Type, op.Path)
		return result
	}

	// Ensure parent directory exists.
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		result.Error = fmt.Errorf("mkdir %s: %w", filepath.Dir(absPath), err)
		return result
	}

	switch op.Type {
	case OpCreate:
		result = r.executeCreate(op, absPath)
	case OpInject:
		result = r.executeInject(op, absPath)
	case OpManaged:
		result = r.executeManaged(op, absPath)
	default:
		result.Error = fmt.Errorf("unknown operation type: %s", op.Type)
	}

	return result
}

func (r *Renderer) executeCreate(op FileOperation, absPath string) OperationResult {
	result := OperationResult{Operation: op}

	_, err := os.Stat(absPath)
	exists := err == nil

	if exists && !r.Force {
		result.Action = "skipped"
		fmt.Fprintf(r.Out, "  SKIPPED (exists): %s\n", op.Path)
		r.logf("skipping %s: already exists and --force not set", op.Path)
		return result
	}

	if err := os.WriteFile(absPath, []byte(op.Content), 0644); err != nil {
		result.Error = fmt.Errorf("write %s: %w", absPath, err)
		return result
	}

	if exists {
		result.Action = "updated"
		fmt.Fprintf(r.Out, "  ✓ %s (overwritten)\n", op.Path)
	} else {
		result.Action = "created"
		fmt.Fprintf(r.Out, "  ✓ %s\n", op.Path)
	}
	return result
}

func (r *Renderer) executeInject(op FileOperation, absPath string) OperationResult {
	result := OperationResult{Operation: op}

	existing, err := os.ReadFile(absPath)
	if err != nil && !os.IsNotExist(err) {
		result.Error = fmt.Errorf("read %s: %w", absPath, err)
		return result
	}

	if op.SkipIf != "" && strings.Contains(string(existing), op.SkipIf) {
		result.Action = "skipped"
		fmt.Fprintf(r.Out, "  SKIPPED (already present): %s\n", op.Path)
		return result
	}

	content := string(existing)
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += op.Content

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		result.Error = fmt.Errorf("write %s: %w", absPath, err)
		return result
	}

	result.Action = "injected"
	fmt.Fprintf(r.Out, "  ↳ %s — injected\n", op.Path)
	return result
}

func (r *Renderer) executeManaged(op FileOperation, absPath string) OperationResult {
	result := OperationResult{Operation: op}

	existing, err := os.ReadFile(absPath)
	if err != nil && !os.IsNotExist(err) {
		result.Error = fmt.Errorf("read %s: %w", absPath, err)
		return result
	}

	managedContent := managedBlockBegin + "\n" + op.Content + "\n" + managedBlockEnd + "\n"

	if os.IsNotExist(err) {
		// File doesn't exist: create with managed block.
		if err := os.WriteFile(absPath, []byte(managedContent), 0644); err != nil {
			result.Error = fmt.Errorf("write %s: %w", absPath, err)
			return result
		}
		result.Action = "created"
		fmt.Fprintf(r.Out, "  ✓ %s\n", op.Path)
		return result
	}

	text := string(existing)
	beginIdx := strings.Index(text, managedBlockBegin)
	endIdx := strings.Index(text, managedBlockEnd)

	if beginIdx == -1 || endIdx == -1 || endIdx < beginIdx {
		// Markers absent: append the managed block.
		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += "\n" + managedContent

		if err := os.WriteFile(absPath, []byte(text), 0644); err != nil {
			result.Error = fmt.Errorf("write %s: %w", absPath, err)
			return result
		}
		result.Action = "appended"
		fmt.Fprintf(r.Out, "  ↳ %s — appended managed block\n", op.Path)
		return result
	}

	// Replace content between markers.
	before := text[:beginIdx]
	after := text[endIdx+len(managedBlockEnd):]
	newText := before + managedContent + strings.TrimPrefix(after, "\n")

	if err := os.WriteFile(absPath, []byte(newText), 0644); err != nil {
		result.Error = fmt.Errorf("write %s: %w", absPath, err)
		return result
	}

	result.Action = "updated"
	fmt.Fprintf(r.Out, "  ↳ %s — updated managed block\n", op.Path)
	return result
}

// ExecuteAll runs all operations and returns results.
func (r *Renderer) ExecuteAll(ops []FileOperation) []OperationResult {
	results := make([]OperationResult, 0, len(ops))
	for _, op := range ops {
		results = append(results, r.ExecuteOperation(op))
	}
	return results
}

// PrintSummary prints a summary of all operation results.
func (r *Renderer) PrintSummary(results []OperationResult) {
	var created, modified, skipped, errored int
	for _, res := range results {
		switch res.Action {
		case "created":
			created++
		case "updated", "injected", "appended":
			modified++
		case "skipped":
			skipped++
		}
		if res.Error != nil {
			errored++
		}
	}

	fmt.Fprintf(r.Out, "\nSummary: %d created, %d modified, %d skipped", created, modified, skipped)
	if errored > 0 {
		fmt.Fprintf(r.Out, ", %d errors", errored)
	}
	fmt.Fprintln(r.Out)
}

// logf writes a verbose-only message to the output writer.
func (r *Renderer) logf(format string, args ...any) {
	if r.Verbose {
		fmt.Fprintf(r.Out, "  [verbose] "+format+"\n", args...)
	}
}

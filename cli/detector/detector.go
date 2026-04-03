// Package detector identifies the tech stacks present in a project directory.
package detector

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Stack represents a supported technology stack.
type Stack string

const (
	StackTypeScript Stack = "typescript"
	StackPython     Stack = "python"
	StackGo         Stack = "go"
	StackTerraform  Stack = "terraform"
	StackML         Stack = "ml"
)

// DetectionResult holds the detection outcome for a single stack.
type DetectionResult struct {
	Stack      Stack
	Confidence float64
	Signals    []string // which signal patterns fired
}

// DetectOptions controls detection behavior.
type DetectOptions struct {
	MonoRepo      bool
	MaxDepth      int
	MinConfidence float64
}

// DefaultDetectOptions returns sensible defaults.
func DefaultDetectOptions() DetectOptions {
	return DetectOptions{
		MonoRepo:      false,
		MaxDepth:      3,
		MinConfidence: 0.7,
	}
}

// Detector scans a directory for stack signals.
type Detector struct {
	RootPath string
}

// New creates a Detector rooted at rootPath.
func New(rootPath string) *Detector {
	return &Detector{RootPath: rootPath}
}

// Detect runs detection with default options.
func (d *Detector) Detect() ([]DetectionResult, error) {
	return d.DetectWithOptions(DefaultDetectOptions())
}

// DetectWithOptions runs detection with custom options.
func (d *Detector) DetectWithOptions(opts DetectOptions) ([]DetectionResult, error) {
	if opts.MinConfidence == 0 {
		opts.MinConfidence = 0.7
	}

	// Collect files, respecting skip dirs.
	files, err := collectFiles(d.RootPath, opts)
	if err != nil {
		return nil, err
	}

	results := make([]DetectionResult, 0)

	for stack, signals := range stackSignals {
		result := evaluateStack(stack, signals, files, d.RootPath)
		if result.Confidence >= opts.MinConfidence {
			results = append(results, result)
		}
	}

	// Sort by confidence descending.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Confidence > results[j].Confidence
	})

	return results, nil
}

// evaluateStack scores a single stack against the collected files.
func evaluateStack(stack Stack, signals []Signal, files map[string]bool, rootPath string) DetectionResult {
	result := DetectionResult{Stack: stack}

	var maxWeight float64
	var additionalSignals int

	for _, sig := range signals {
		matched, weight := evaluateSignal(sig, files, rootPath)
		if !matched || weight == 0 {
			continue
		}

		result.Signals = append(result.Signals, sig.Pattern)

		if weight > maxWeight {
			maxWeight = weight
		} else {
			additionalSignals++
		}
	}

	if maxWeight == 0 {
		return result
	}

	// Base confidence is the highest single signal weight.
	// Additional signals add a 0.1 bonus each, capped at 1.0.
	confidence := maxWeight + float64(additionalSignals)*0.1
	if confidence > 1.0 {
		confidence = 1.0
	}
	result.Confidence = confidence

	return result
}

// evaluateSignal checks whether a single signal matches.
// Returns (matched, adjustedWeight).
func evaluateSignal(sig Signal, files map[string]bool, rootPath string) (bool, float64) {
	// Check for glob patterns (contain * or ?).
	if containsGlob(sig.Pattern) {
		return evaluateGlobSignal(sig, files, rootPath)
	}

	// Exact match.
	if !files[sig.Pattern] {
		return false, 0
	}

	if sig.ContentCheck != nil {
		content := readFileIfExists(filepath.Join(rootPath, sig.Pattern))
		if content == nil {
			return false, 0
		}
		weight := sig.ContentCheck(content)
		return weight > 0, weight
	}

	return true, sig.Weight
}

// evaluateGlobSignal handles signals with glob patterns.
func evaluateGlobSignal(sig Signal, files map[string]bool, rootPath string) (bool, float64) {
	for file := range files {
		matched, err := filepath.Match(sig.Pattern, file)
		if err != nil || !matched {
			continue
		}
		if sig.ContentCheck != nil {
			content := readFileIfExists(filepath.Join(rootPath, file))
			if content == nil {
				continue
			}
			weight := sig.ContentCheck(content)
			if weight > 0 {
				return true, weight
			}
		} else {
			return true, sig.Weight
		}
	}
	return false, 0
}

// containsGlob reports whether pattern contains glob metacharacters.
func containsGlob(pattern string) bool {
	for _, c := range pattern {
		if c == '*' || c == '?' || c == '[' {
			return true
		}
	}
	return false
}

// skipDirs are directory names to exclude from file collection.
var skipDirs = map[string]bool{
	"node_modules":    true,
	".git":            true,
	"vendor":          true,
	"__pycache__":     true,
	".terraform":      true,
	".venv":           true,
	"venv":            true,
	"dist":            true,
	"build":           true,
	".cache":          true,
	"coverage":        true,
	".next":           true,
	".nuxt":           true,
}

// collectFiles walks rootPath and returns a set of relative filenames.
func collectFiles(rootPath string, opts DetectOptions) (map[string]bool, error) {
	files := make(map[string]bool)

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible paths
		}

		if d.IsDir() {
			name := d.Name()
			if skipDirs[name] {
				return filepath.SkipDir
			}
			// Respect MaxDepth.
			rel, relErr := filepath.Rel(rootPath, path)
			if relErr != nil {
				return nil
			}
			if rel != "." {
				depth := strings.Count(filepath.ToSlash(rel), "/") + 1
				if !opts.MonoRepo && depth > opts.MaxDepth {
					return filepath.SkipDir
				}
			}
			return nil
		}

		rel, relErr := filepath.Rel(rootPath, path)
		if relErr != nil {
			return nil
		}
		// Store only the base filename for non-glob matching, and the relative
		// path for content-based glob matching.
		files[filepath.Base(path)] = true
		files[rel] = true

		return nil
	})

	return files, err
}

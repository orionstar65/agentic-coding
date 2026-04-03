package detector

import (
	"encoding/json"
	"os"
	"strings"
)

// Signal defines how to detect a stack from filesystem contents.
type Signal struct {
	// Pattern is a glob pattern or exact filename relative to the scanned directory.
	Pattern string
	// Weight is the base confidence this signal contributes (0.0–1.0).
	Weight float64
	// ContentCheck optionally reads the file and returns an adjusted confidence.
	// If nil, Weight is used directly when the file exists.
	ContentCheck func(content []byte) float64
}

// stackSignals maps each Stack to the signals that identify it.
var stackSignals = map[Stack][]Signal{
	StackTypeScript: {
		{
			Pattern: "tsconfig.json",
			Weight:  1.0,
		},
		{
			Pattern: "package.json",
			Weight:  0.6, // baseline JS; 0.8 if typescript in devDeps (per spec)
			ContentCheck: func(content []byte) float64 {
				var pkg struct {
					DevDependencies map[string]string `json:"devDependencies"`
					Dependencies    map[string]string `json:"dependencies"`
				}
				if err := json.Unmarshal(content, &pkg); err != nil {
					return 0.6
				}
				_, inDev := pkg.DevDependencies["typescript"]
				_, inDep := pkg.Dependencies["typescript"]
				if inDev || inDep {
					return 0.8
				}
				return 0.6
			},
		},
		{
			Pattern: ".nvmrc",
			Weight:  0.3,
		},
	},
	StackPython: {
		{
			Pattern: "pyproject.toml",
			Weight:  1.0,
		},
		{
			Pattern: "setup.py",
			Weight:  1.0,
		},
		{
			Pattern: "requirements.txt",
			Weight:  0.8,
		},
		{
			Pattern: "Pipfile",
			Weight:  0.8,
		},
		{
			Pattern: "setup.cfg",
			Weight:  0.7,
		},
	},
	StackGo: {
		{
			Pattern: "go.mod",
			Weight:  1.0,
		},
		{
			Pattern: "go.sum",
			Weight:  0.8,
		},
	},
	StackTerraform: {
		{
			Pattern: "*.tf",
			Weight:  1.0,
		},
		{
			Pattern: ".terraform.lock.hcl",
			Weight:  0.8,
		},
		{
			Pattern: "terraform.tfvars",
			Weight:  0.5,
		},
	},
	StackML: {
		{
			Pattern: "requirements.txt",
			Weight:  0.5, // bumped if ML deps present
			ContentCheck: func(content []byte) float64 {
				text := strings.ToLower(string(content))
				mlDeps := []string{"torch", "tensorflow", "sklearn", "scikit-learn", "keras", "pandas", "numpy"}
				count := 0
				for _, dep := range mlDeps {
					if strings.Contains(text, dep) {
						count++
					}
				}
				if count >= 2 {
					return 0.8
				}
				if count == 1 {
					return 0.7
				}
				return 0.0
			},
		},
		{
			Pattern: "*.ipynb",
			Weight:  0.8,
		},
		{
			Pattern: "Pipfile",
			Weight:  0.3, // Weight is unused when ContentCheck is non-nil; ContentCheck returns scored value or 0.0
			ContentCheck: func(content []byte) float64 {
				text := strings.ToLower(string(content))
				mlDeps := []string{"torch", "tensorflow", "sklearn", "keras"}
				for _, dep := range mlDeps {
					if strings.Contains(text, dep) {
						return 0.8
					}
				}
				return 0.0
			},
		},
	},
}

// readFileIfExists reads a file, returning nil if it doesn't exist.
func readFileIfExists(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}

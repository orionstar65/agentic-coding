// Package renderer handles template rendering and file operations for agentic-coding init.
package renderer

// OperationType classifies how a file operation should be applied.
type OperationType string

const (
	// OpCreate writes the file only if it doesn't already exist.
	// If the file exists: report SKIPPED and leave it unchanged.
	// With Force=true: overwrite.
	OpCreate OperationType = "create"

	// OpInject appends content to an existing file, but only if the SkipIf
	// sentinel string is not already present anywhere in the file.
	// If the file doesn't exist, it is created.
	OpInject OperationType = "inject"

	// OpManaged replaces content between managed-block marker comments.
	// Markers: "# BEGIN AGENTIC-CODING MANAGED" ... "# END AGENTIC-CODING MANAGED"
	// If markers are absent in an existing file, the content is appended.
	// If the file doesn't exist, it is created with the markers included.
	OpManaged OperationType = "managed"
)

const (
	managedBlockBegin = "# BEGIN AGENTIC-CODING MANAGED"
	managedBlockEnd   = "# END AGENTIC-CODING MANAGED"
)

// FileOperation describes a single file operation to perform.
type FileOperation struct {
	Type    OperationType
	Path    string // relative to the target directory
	Content string
	SkipIf  string // for OpInject: skip if this string is already present in the file
}

// OperationResult records what happened when an operation was executed.
type OperationResult struct {
	Operation FileOperation
	// Action is one of: "created", "skipped", "injected", "updated", "appended", "dry-run"
	Action string
	Error  error
}

// Succeeded reports whether the operation completed without error.
func (r OperationResult) Succeeded() bool {
	return r.Error == nil
}

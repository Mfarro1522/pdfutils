// Package tools defines the contract every PDF tool implements and the
// registry the UI queries for available tools.
package tools

import "fmt"

// Request carries the input file paths and tool-specific options.
type Request struct {
	Inputs  []string
	Options map[string]any
}

// Result reports the files produced by a tool run.
type Result struct {
	Outputs []string
}

// Tool is the contract shared by every pdfutils tool.
type Tool interface {
	ID() string
	Available() bool
	Run(req Request) (Result, error)
}

// Registry keeps tools in registration order.
type Registry struct {
	order []Tool
	byID  map[string]Tool
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{byID: make(map[string]Tool)}
}

// Register adds t to the registry; IDs must be unique and non-empty.
func (r *Registry) Register(t Tool) error {
	id := t.ID()
	if id == "" {
		return fmt.Errorf("tools: register: empty ID")
	}
	if _, dup := r.byID[id]; dup {
		return fmt.Errorf("tools: register: duplicate ID %q", id)
	}
	r.byID[id] = t
	r.order = append(r.order, t)
	return nil
}

// Get returns the tool registered under id.
func (r *Registry) Get(id string) (Tool, bool) {
	t, ok := r.byID[id]
	return t, ok
}

// List returns the registered tools in registration order.
func (r *Registry) List() []Tool {
	return append([]Tool(nil), r.order...)
}

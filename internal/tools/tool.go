// Package tools defines the contract every PDF tool implements and the
// registry the UI queries for available tools.
package tools

import (
	"context"
	"fmt"
)

// Request carries the input file paths, the output suffix in the UI
// language (e.g. "unido"/"merged") and tool-specific options.
type Request struct {
	Inputs  []string
	Suffix  string
	Options map[string]any
}

// Result reports the files produced by a tool run plus optional info
// (e.g. sizes before/after) for the UI.
type Result struct {
	Outputs []string
	Info    map[string]any
}

// Tool is the contract shared by every pdfutils tool.
type Tool interface {
	ID() string
	Available() bool
	Run(ctx context.Context, req Request) (Result, error)
}

// Dependent is implemented by tools that need an external binary. It
// names the dependency so the UI can explain what to install when the
// tool is unavailable.
type Dependent interface {
	Dependency() string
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

// String returns the string option under key, or def when missing.
func (r Request) String(key, def string) string {
	if v, ok := r.Options[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

// Int returns the numeric option under key (JSON numbers decode as
// float64), or def when missing or invalid.
func (r Request) Int(key string, def int) int {
	if v, ok := r.Options[key]; ok {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return def
}

// Float returns the numeric option under key, or def when missing.
func (r Request) Float(key string, def float64) float64 {
	if v, ok := r.Options[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return def
}

// Bool returns the boolean option under key, or def when missing.
func (r Request) Bool(key string, def bool) bool {
	if v, ok := r.Options[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

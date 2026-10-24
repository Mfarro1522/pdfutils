// Package app exposes the bindings the frontend calls through Wails.
// It validates input and delegates to the tool registry.
package app

import (
	"context"
	"errors"
	"fmt"

	"pdfutils/internal/tools"
)

// App holds the state shared by all bound methods.
type App struct {
	ctx      context.Context
	registry *tools.Registry
}

// New builds the app with its tool registry.
func New() *App {
	return &App{registry: tools.NewRegistry()}
}

// Startup is called by Wails once the runtime is ready.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// ToolInfo describes a registered tool for the UI.
type ToolInfo struct {
	ID        string `json:"id"`
	Available bool   `json:"available"`
}

// Tools lists the registered tools in registration order.
func (a *App) Tools() []ToolInfo {
	list := a.registry.List()
	infos := make([]ToolInfo, 0, len(list))
	for _, t := range list {
		infos = append(infos, ToolInfo{ID: t.ID(), Available: t.Available()})
	}
	return infos
}

// Run executes the tool with the given ID. It is synchronous on the Go
// side; the Wails promise keeps the UI responsive with a spinner.
func (a *App) Run(toolID string, req tools.Request) (tools.Result, error) {
	if toolID == "" {
		return tools.Result{}, errors.New("no tool selected")
	}
	if len(req.Inputs) == 0 {
		return tools.Result{}, errors.New("no input files")
	}
	t, ok := a.registry.Get(toolID)
	if !ok {
		return tools.Result{}, fmt.Errorf("unknown tool %q", toolID)
	}
	if !t.Available() {
		return tools.Result{}, fmt.Errorf("tool %q is not available", toolID)
	}
	return t.Run(req)
}

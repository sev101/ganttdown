//go:build js && wasm

// Package main exposes ganttdown rendering to WebAssembly.
package main

import (
	"bytes"
	"strings"
	"syscall/js"

	"github.com/ganttdown/ganttdown/internal/parser"
	"github.com/ganttdown/ganttdown/internal/renderer"
	"github.com/ganttdown/ganttdown/internal/scheduler"
)

func main() {
	js.Global().Set("ganttdownRender", js.FuncOf(render))
	select {}
}

func render(_ js.Value, args []js.Value) any {
	result := map[string]any{
		"svg":      "",
		"warnings": []string{},
		"errors":   []string{},
	}

	if len(args) == 0 {
		result["errors"] = []string{"missing input"}
		return result
	}

	input := args[0].String()
	p := parser.New()
	project, err := p.Parse(strings.NewReader(input))
	if err != nil {
		result["errors"] = []string{err.Error()}
		result["warnings"] = p.Warnings
		return result
	}

	validation := scheduler.New(project).Validate()
	warnings := append(p.Warnings, validation.Warnings...)
	if len(validation.Errors) > 0 {
		errs := make([]string, 0, len(validation.Errors))
		for _, e := range validation.Errors {
			errs = append(errs, e.Error())
		}
		result["errors"] = errs
		result["warnings"] = warnings
		return result
	}

	var buf bytes.Buffer
	r := renderer.NewSVGRenderer()
	if err := r.Render(&buf, project); err != nil {
		result["errors"] = []string{err.Error()}
		result["warnings"] = warnings
		return result
	}

	result["svg"] = buf.String()
	result["warnings"] = warnings
	return result
}

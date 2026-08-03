package main

import (
	"context"
	"encoding/base64"
	"fmt"

	"billiards-diagram/internal/project"
	"billiards-diagram/internal/typst"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx      context.Context
	renderer *typst.Renderer
}

func NewApp() *App {
	r, err := typst.NewRenderer()
	if err != nil {
		// Renderer init is fatal — without it the app can't preview or export.
		panic(fmt.Errorf("init typst renderer: %w", err))
	}
	return &App{renderer: r}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(_ context.Context) {
	if a.renderer != nil {
		a.renderer.Close()
	}
}

// DefaultDiagram returns the starter diagram the frontend loads on launch.
func (a *App) DefaultDiagram() project.Diagram {
	return project.Default()
}

// RenderPreview compiles to PNG and returns a data URI the frontend can stick
// straight into <img src="...">.
func (a *App) RenderPreview(d project.Diagram, ppi int) (string, error) {
	if ppi <= 0 {
		ppi = 120
	}
	png, err := a.renderer.Render(d, typst.PNG, ppi)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}

// ExportPNG prompts the user for a save location and writes the rendered PNG.
// Returns the chosen path (empty string if the user canceled).
func (a *App) ExportPNG(d project.Diagram, ppi int) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export PNG",
		DefaultFilename: "diagram.png",
		Filters:         []runtime.FileFilter{{DisplayName: "PNG", Pattern: "*.png"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if ppi <= 0 {
		ppi = 150
	}
	return path, a.renderer.RenderTo(d, path, typst.PNG, ppi)
}

func (a *App) ExportPDF(d project.Diagram) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export PDF",
		DefaultFilename: "diagram.pdf",
		Filters:         []runtime.FileFilter{{DisplayName: "PDF", Pattern: "*.pdf"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, a.renderer.RenderTo(d, path, typst.PDF, 0)
}

func (a *App) ExportSVG(d project.Diagram) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export SVG",
		DefaultFilename: "diagram.svg",
		Filters:         []runtime.FileFilter{{DisplayName: "SVG", Pattern: "*.svg"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, a.renderer.RenderTo(d, path, typst.SVG, 0)
}

func (a *App) SaveProject(d project.Diagram) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save project",
		DefaultFilename: "diagram.json",
		Filters:         []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, project.Save(path, d)
}

func (a *App) LoadProject() (project.Diagram, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Open project",
		Filters: []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return project.Diagram{}, err
	}
	return project.Load(path)
}

# Billiards Diagram

A desktop tool for authoring billiards-table diagrams for a book. The GUI
(Wails + Svelte) lets you place balls visually or by typing coordinates; the
actual rendering for preview and export is done by **Typst** so the final
images match what would appear if the book itself were typeset in Typst.

## Requirements

- `go` (1.23+)
- `node` + `npm`
- [Typst CLI](https://github.com/typst/typst) on `PATH` (`typst --version` should work)
- [Wails CLI](https://wails.io) for development: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

## Dev

```
wails dev
```

Opens the app with hot reload on the frontend and live re-binding of Go methods.

## Build

```
wails build
```

Produces `build/bin/billiards-diagram.app` (macOS).

## Project layout

```
billiards-diagram/
├── main.go                      # Wails entry point
├── app.go                       # Methods bound to the frontend
├── internal/
│   ├── project/                 # Diagram data model + JSON save/load
│   └── typst/                   # Wraps the `typst` CLI; embeds templates
│       └── templates/           # *.typ files (table, balls, diagram)
├── typst/                       # Same templates checked in for hand-editing
│                                # (kept in sync; embed pulls from internal/)
└── frontend/                    # Svelte + TypeScript GUI
    └── src/
        ├── App.svelte
        └── lib/
            ├── diagram.ts       # Store, debounced auto-render
            ├── Toolbar.svelte   # Open/Save/Export
            ├── Sidebar.svelte   # Table props + ball list + selected ball form
            ├── EditCanvas.svelte# SVG with drag handles (instant)
            └── TypstPreview.svelte # PNG rendered by Typst (debounced)
```

## How it works

The split that makes this responsive:

- **EditCanvas (left)** is plain SVG. Dragging a ball updates the store
  immediately — no compile.
- **TypstPreview (right)** subscribes to the store and, after 180 ms of idle,
  calls `RenderPreview`. Go writes `data.json` to a temp dir next to the
  embedded templates, runs `typst compile diagram.typ out.png`, and returns the
  PNG as a base64 data URI.

Both views use the same coordinate system (cm, top-left origin), so a ball
dragged to (50, 30) lands at exactly (50, 30) in the Typst output.

## Customizing the look

All visual decisions for the rendered diagram live in `typst/*.typ`. Tweak
colors, diamond style, ball gloss, arrow heads, labels there. After editing,
copy them into `internal/typst/templates/` so they ship inside the binary
(or just `cp typst/*.typ internal/typst/templates/` before `wails build`).

// Package typst wraps the `typst` CLI: writes the diagram's data.json
// alongside the embedded templates and shells out to `typst compile`.
package typst

import (
	"bytes"
	"embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"billiards-diagram/internal/project"
)

//go:embed templates/*
var templates embed.FS

type Format string

const (
	PNG Format = "png"
	PDF Format = "pdf"
	SVG Format = "svg"
)

type Renderer struct {
	workDir string // persistent dir that holds extracted templates + data.json
	mu      sync.Mutex
}

func NewRenderer() (*Renderer, error) {
	dir, err := os.MkdirTemp("", "billiards-typst-*")
	if err != nil {
		return nil, err
	}
	if err := extractTemplates(dir); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return &Renderer{workDir: dir}, nil
}

func (r *Renderer) Close() error {
	if r.workDir == "" {
		return nil
	}
	return os.RemoveAll(r.workDir)
}

// Render writes data.json and runs `typst compile`, returning the bytes of the
// rendered output. ppi only applies to PNG.
func (r *Renderer) Render(d project.Diagram, format Format, ppi int) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.writeData(d); err != nil {
		return nil, err
	}

	out := filepath.Join(r.workDir, "out."+string(format))
	args := []string{"compile", "diagram.typ", out, "--format=" + string(format)}
	if format == PNG && ppi > 0 {
		args = append(args, fmt.Sprintf("--ppi=%d", ppi))
	}
	cmd := exec.Command("typst", args...)
	cmd.Dir = r.workDir
	hideWindow(cmd)
	stderr, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("typst compile failed: %w\n%s", err, stderr)
	}
	return os.ReadFile(out)
}

const maxExportPx = 2500

// RenderTo writes the rendered output directly to dst (any path the user picks
// via a save dialog). Used for export.
func (r *Renderer) RenderTo(d project.Diagram, dst string, format Format, ppi int) error {
	if format == PNG {
		ppi = capPPI(d, ppi)
	}
	data, err := r.Render(d, format, ppi)
	if err != nil {
		return err
	}
	// HWP also rejects PNGs with an alpha channel. Compose onto white so the
	// encoder emits a plain RGB PNG.
	if format == PNG {
		data, err = flattenPNG(data)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(dst, data, 0o644)
}

func capPPI(d project.Diagram, ppi int) int {
	longestCm := math.Max(d.Table.Width, d.Table.Height) + 2*d.Table.Cushion
	if longestCm <= 0 {
		return ppi
	}
	maxPpi := int(float64(maxExportPx) * 2.54 / longestCm)
	if ppi > maxPpi {
		return maxPpi
	}
	return ppi
}

func flattenPNG(data []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode png: %w", err)
	}
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	// Embed a high DPI so HWP imports the image at a smaller initial size
	// (HWP defaults to ~96 DPI when the chunk is absent).
	return addPhysChunk(buf.Bytes(), 900), nil
}

// addPhysChunk inserts a pHYs chunk right after IHDR so PNG consumers that
// honor DPI (HWP, Word) render the image at the intended physical size.
func addPhysChunk(data []byte, dpi int) []byte {
	ppu := uint32(math.Round(float64(dpi) / 0.0254)) // pixels per meter
	payload := make([]byte, 9)
	binary.BigEndian.PutUint32(payload[0:4], ppu)
	binary.BigEndian.PutUint32(payload[4:8], ppu)
	payload[8] = 1 // unit = meter

	chunk := make([]byte, 0, 21)
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(payload)))
	chunk = append(chunk, lenBuf[:]...)
	chunk = append(chunk, []byte("pHYs")...)
	chunk = append(chunk, payload...)
	crc := crc32.ChecksumIEEE(chunk[4:])
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc)
	chunk = append(chunk, crcBuf[:]...)

	// Signature (8) + IHDR (length 4 + type 4 + data 13 + crc 4) = 33.
	const ihdrEnd = 33
	out := make([]byte, 0, len(data)+len(chunk))
	out = append(out, data[:ihdrEnd]...)
	out = append(out, chunk...)
	out = append(out, data[ihdrEnd:]...)
	return out
}

func (r *Renderer) writeData(d project.Diagram) error {
	f, err := os.Create(filepath.Join(r.workDir, "data.json"))
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(d)
}

func extractTemplates(dst string) error {
	return fs.WalkDir(templates, "templates", func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		data, err := templates.ReadFile(path)
		if err != nil {
			return err
		}
		// strip "templates/" prefix so files land at workDir root
		rel, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

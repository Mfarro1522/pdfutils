// Command gen-icons draws the application icon (coral rounded square
// with two white pages) into build/assets/icon.png.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const size = 256

func roundedSquare(x, y int) bool {
	const r = 52.0
	inX := float64(x) - size/2
	inY := float64(y) - size/2
	const h = size/2 - 14
	if math.Abs(inX) > h || math.Abs(inY) > h {
		return false
	}
	dx := math.Max(0, math.Abs(inX)-(h-r))
	dy := math.Max(0, math.Abs(inY)-(h-r))
	return dx*dx+dy*dy <= r*r
}

// page draws an axis-aligned page rectangle.
func page(x, y, x0, y0, w, h int) bool {
	return x >= x0 && x < x0+w && y >= y0 && y < y0+h
}

func main() {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	coral := color.RGBA{R: 214, G: 69, B: 51, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	cover := color.RGBA{R: 230, G: 230, B: 232, A: 255}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			switch {
			case !roundedSquare(x, y):
				img.Set(x, y, color.RGBA{})
			case page(x, y, 62, 58, 92, 122):
				img.Set(x, y, cover)
			case page(x, y, 100, 76, 92, 122):
				img.Set(x, y, white)
			default:
				img.Set(x, y, coral)
			}
		}
	}

	out := filepath.Join("build", "assets", "icon.png")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen-icons:", err)
		os.Exit(1)
	}
	f, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen-icons:", err)
		os.Exit(1)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, "gen-icons:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}

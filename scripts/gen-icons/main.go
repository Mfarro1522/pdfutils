// Command gen-icons draws the application icon (coral rounded square
// with two white pages): build/assets/icon.png for the AppImage and
// build/windows/icon.ico for the Windows executable and its installer.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// size is the side of the grid the icon is designed on.
const size = 256

// icoSizes are the sizes Windows picks from (list views to large tiles).
var icoSizes = []int{256, 128, 64, 48, 32, 16}

var (
	coral = color.RGBA{R: 214, G: 69, B: 51, A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	cover = color.RGBA{R: 230, G: 230, B: 232, A: 255}
)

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

func draw() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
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
	return img
}

// shrink averages the pixels of img that fall in each pixel of an n×n
// copy. The values are premultiplied, so the edges blend correctly.
func shrink(img *image.RGBA, n int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var sum [4]int
			count := 0
			for sy := y * size / n; sy < (y+1)*size/n; sy++ {
				for sx := x * size / n; sx < (x+1)*size/n; sx++ {
					for c, v := range img.Pix[img.PixOffset(sx, sy):][:4] {
						sum[c] += int(v)
					}
					count++
				}
			}
			for c := range sum {
				out.Pix[out.PixOffset(x, y)+c] = uint8(sum[c] / count)
			}
		}
	}
	return out
}

// encodeICO packs img at every icoSizes size as PNG entries.
func encodeICO(img *image.RGBA) ([]byte, error) {
	var images [][]byte
	for _, n := range icoSizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, shrink(img, n)); err != nil {
			return nil, err
		}
		images = append(images, buf.Bytes())
	}

	const headerSize, entrySize = 6, 16
	le := binary.LittleEndian
	out := le.AppendUint16(nil, 0) // Reserved.
	out = le.AppendUint16(out, 1)  // Icon, not cursor.
	out = le.AppendUint16(out, uint16(len(images)))
	offset := headerSize + entrySize*len(images)
	for i, data := range images {
		side := byte(icoSizes[i] % 256)     // 0 means 256.
		out = append(out, side, side, 0, 0) // No palette.
		out = le.AppendUint16(out, 1)       // Color planes.
		out = le.AppendUint16(out, 32)      // Bits per pixel.
		out = le.AppendUint32(out, uint32(len(data)))
		out = le.AppendUint32(out, uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		out = append(out, data...)
	}
	return out, nil
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}

func run() error {
	img := draw()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	if err := write(filepath.Join("build", "assets", "icon.png"), buf.Bytes()); err != nil {
		return err
	}
	ico, err := encodeICO(img)
	if err != nil {
		return err
	}
	return write(filepath.Join("build", "windows", "icon.ico"), ico)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen-icons:", err)
		os.Exit(1)
	}
}

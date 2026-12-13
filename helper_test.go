// Copyright 2026 The oksvg Authors. All rights reserved.
//
// The rendering, saving and comparison helpers every other test file shares.
package oksvg_test

import (
	"bufio"
	"bytes"
	"image"
	"image/png"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	. "github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// The fonts under test live under testdata/testfonts and are named after their
// files. They are parsed once and shared, as no test changes them.
var (
	fontsOnce sync.Once
	fontList  []Ttx
)

// testFonts returns the three fonts the text tests measure against.
func testFonts(t *testing.T) []Ttx {
	t.Helper()
	fontsOnce.Do(func() {
		for _, name := range []string{"luxisr", "luximr", "luxirr"} {
			tx, err := loadTTx(name)
			if err != nil {
				t.Error(err)
				return
			}
			tx.Name = name
			fontList = append(fontList, tx)
		}
	})
	return fontList
}

// loadFont returns the named font of the test set.
func loadFont(t *testing.T, name string) Ttx {
	t.Helper()
	for _, f := range testFonts(t) {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("no test font named %q", name)
	return Ttx{}
}

// textFonts is the single font the text layout tests measure against.
func textFonts(t *testing.T) []Ttx {
	t.Helper()
	tx, err := loadTTx("luximr")
	if err != nil {
		t.Fatal(err)
	}
	return []Ttx{tx}
}

func loadTTx(name string) (Ttx, error) {
	f, err := os.Open("testdata/testfonts/" + name + ".ttx")
	if err != nil {
		return Ttx{}, err
	}
	defer f.Close()
	tx, err := ParseTTX(f)
	tx.Name = name
	return tx, err
}

// readSVG parses a document string, in the given error mode.
func readSVG(t *testing.T, doc string, mode ...ErrorMode) (*SvgIcon, error) {
	t.Helper()
	return ReadIconStream(strings.NewReader(doc), mode...)
}

// render parses the SVG in r, with the given fonts, and paints it into a raster
// the size of its viewBox.
func render(t *testing.T, r io.Reader, fonts ...Ttx) image.Image {
	t.Helper()
	cursor := NewIconCursor()
	cursor.SetFonts(fonts)
	icon, err := cursor.ReadIconStream(r, WarnErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	return drawIcon(t, icon)
}

// drawIcon paints an already parsed icon into a raster the size of its viewBox.
func drawIcon(t *testing.T, icon *SvgIcon) image.Image {
	t.Helper()
	return drawIconAt(t, icon, int(icon.ViewBox.W), int(icon.ViewBox.H))
}

// drawIconAt paints an icon into a w by h raster.
func drawIconAt(t *testing.T, icon *SvgIcon, w, h int) image.Image {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), 1.0)
	return img
}

// drawSVG paints the SVG document held in a string.
func drawSVG(t *testing.T, src string, fonts ...Ttx) image.Image {
	t.Helper()
	return render(t, strings.NewReader(src), fonts...)
}

// drawSVGFonts paints the SVG document held in a string, with the fonts loaded.
func drawSVGFonts(t *testing.T, src string) image.Image {
	t.Helper()
	return render(t, strings.NewReader(src), testFonts(t)...)
}

// drawSVGBytes paints the SVG held in a byte slice.
func drawSVGBytes(t *testing.T, data []byte, fonts ...Ttx) image.Image {
	t.Helper()
	return render(t, bytes.NewReader(data), fonts...)
}

// drawFile paints the SVG file at path.
func drawFile(t *testing.T, path string, fonts ...Ttx) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return render(t, f, fonts...)
}

// alphaAt returns the alpha of a pixel.
func alphaAt(img image.Image, x, y int) uint32 {
	_, _, _, a := img.At(x, y).RGBA()
	return a
}

// drawDoc paints a document body in a viewport of the given size.
func drawDoc(t *testing.T, vb, body string, fonts ...Ttx) image.Image {
	t.Helper()
	return drawSVG(t, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="`+vb+`">`+body+`</svg>`, fonts...)
}

// savePNG writes m to filePath.
func savePNG(filePath string, m image.Image) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	b := bufio.NewWriter(f)
	if err := png.Encode(b, m); err != nil {
		return err
	}
	return b.Flush()
}

// saveIcon paints the SVG file at path and writes the render beside the tests.
func saveIcon(t *testing.T, path string, fonts ...Ttx) {
	t.Helper()
	name := strings.TrimSuffix(strings.Split(path, "/")[len(strings.Split(path, "/"))-1], ".svg")
	if err := savePNG("testdata/"+name+".png", drawFile(t, path, fonts...)); err != nil {
		t.Error(err)
	}
}

// inkBox is the bounding box of an image's ink in pixels, and the number of
// pixels it covers at all.
type inkBox struct {
	minX, minY, maxX, maxY float64
	n                      int
}

// ink returns the bounding box of an image's ink in pixels, and the number of
// pixels it covers at all.
func ink(img image.Image) inkBox {
	var b inkBox
	b.minX, b.minY, b.maxX, b.maxY = 1<<30, 1<<30, -1, -1
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				b.n++
				b.minX, b.maxX = min(b.minX, float64(x)), max(b.maxX, float64(x))
				b.minY, b.maxY = min(b.minY, float64(y)), max(b.maxY, float64(y))
			}
		}
	}
	return b
}

// countPixels returns the number of pixels an image covers at all.
func countPixels(img image.Image) int { return ink(img).n }

// sameImage reports whether two images have the same bounds and pixels.
func sameImage(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

// absDiff returns the difference between two 16 bit channel values.
func absDiff(a, b uint32) uint32 {
	return max(a, b) - min(a, b)
}

// rgbAt returns the 8 bit red, green and blue of a pixel.
func rgbAt(img image.Image, x, y int) (r, g, b uint8) {
	r32, g32, b32, _ := img.At(x, y).RGBA()
	return uint8(r32 >> 8), uint8(g32 >> 8), uint8(b32 >> 8)
}

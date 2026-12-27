package oksvg

import (
	"image"
	"strings"
	"testing"

	"github.com/srwiley/rasterx"
)

// drawGradientIcon reads the svg and draws it at the given square size.
func drawGradientIcon(t *testing.T, svg string, size int) *image.RGBA {
	t.Helper()
	icon, err := ReadIconStream(strings.NewReader(svg), StrictErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	if len(icon.SVGPaths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(icon.SVGPaths))
	}
	if _, ok := icon.SVGPaths[0].fillerColor.(rasterx.Gradient); !ok {
		t.Fatalf("expected a gradient fill, got %T", icon.SVGPaths[0].fillerColor)
	}
	icon.SetTarget(0, 0, float64(size), float64(size))
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)
	return img
}

// TestGradientDefinedAfterUse checks that a gradient can be referenced
// before the element that defines it.
func TestGradientDefinedAfterUse(t *testing.T) {
	const svg = `<svg width="10" height="10" viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">
<path d="M0 0H10V10H0Z" fill="url(#later)"/>
<defs>
<linearGradient id="later" x1="0" y1="0" x2="10" y2="0" gradientUnits="userSpaceOnUse">
<stop offset="0" stop-color="#ff0000"/>
<stop offset="1" stop-color="#0000ff"/>
</linearGradient>
</defs>
</svg>`
	img := drawGradientIcon(t, svg, 10)
	left, right := img.RGBAAt(1, 5), img.RGBAAt(8, 5)
	if left.R <= left.B || right.B <= right.R {
		t.Fatalf("gradient not applied: left=%v right=%v", left, right)
	}
}

// TestUserSpaceGradientScaled checks that a userSpaceOnUse gradient follows
// the icon transform when the icon is drawn larger than its viewBox.
func TestUserSpaceGradientScaled(t *testing.T) {
	const svg = `<svg width="10" height="10" viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">
<defs>
<linearGradient id="g" x1="0" y1="0" x2="10" y2="0" gradientUnits="userSpaceOnUse">
<stop offset="0" stop-color="#ff0000"/>
<stop offset="1" stop-color="#0000ff"/>
</linearGradient>
</defs>
<path d="M0 0H10V10H0Z" fill="url(#g)"/>
</svg>`
	img := drawGradientIcon(t, svg, 100)
	mid := img.RGBAAt(50, 50)
	if mid.R < 100 || mid.B < 100 {
		t.Fatalf("expected a red/blue mix at the midpoint, got %v", mid)
	}
}

// TestUnsupportedPaintURL checks that a reference to a paint server that is
// not supported, such as a pattern, does not stop the icon from being read.
func TestUnsupportedPaintURL(t *testing.T) {
	const svg = `<svg width="10" height="10" viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">
<path d="M0 0H10V10H0Z" fill="url(#missing)" stroke="url(#missing)"/>
</svg>`
	icon, err := ReadIconStream(strings.NewReader(svg))
	if err != nil {
		t.Fatal(err)
	}
	if len(icon.SVGPaths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(icon.SVGPaths))
	}
}

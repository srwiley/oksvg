// Copyright 2026 The oksvg Authors. All rights reserved.
package oksvg_test

import (
	"image"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
	. "github.com/srwiley/rasterx"
)

// drawSVGString renders an SVG document held in a string at its viewBox size.
func drawSVGString(t *testing.T, doc string) image.Image {
	t.Helper()
	icon, err := ReadIconStream(strings.NewReader(doc), WarnErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(NewDasher(w, h, scanner), 1.0)
	return img
}

// rgbAt returns the 8-bit RGB components of a pixel.
func rgbAt(img image.Image, x, y int) (r, g, b uint8) {
	cr, cg, cb, _ := img.At(x, y).RGBA()
	return uint8(cr >> 8), uint8(cg >> 8), uint8(cb >> 8)
}

func assertColor(t *testing.T, img image.Image, x, y int, wantR, wantG, wantB uint8, what string) {
	t.Helper()
	r, g, b := rgbAt(img, x, y)
	// Generous tolerance: the gradient is interpolated across the shape.
	near := func(got, want uint8) bool {
		d := int(got) - int(want)
		return d > -70 && d < 70
	}
	if !near(r, wantR) || !near(g, wantG) || !near(b, wantB) {
		t.Errorf("%s at (%d,%d): got rgb(%d,%d,%d), want about rgb(%d,%d,%d)",
			what, x, y, r, g, b, wantR, wantG, wantB)
	}
}

// TestGradientStopStyle is the regression test for PR #42: stop-color and
// stop-opacity supplied only through the style attribute must be honoured.
func TestGradientStopStyle(t *testing.T) {
	img := DrawIcon(t, "testdata/testIcons/gradstopstyle.svg")
	if img == nil {
		t.Fatal("icon did not render")
	}
	assertColor(t, img, 3, 50, 255, 0, 0, "gradient start")
	assertColor(t, img, 96, 50, 0, 0, 255, "gradient end")
}

// TestGradientStopStyleWhitespace covers the common real-world formatting
// "stop-color: red; stop-opacity: 1" with spaces around the declarations.
func TestGradientStopStyleWhitespace(t *testing.T) {
	img := drawSVGString(t, `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0" style=" stop-color: #00ff00 ; stop-opacity: 1 "/>
      <stop offset="1" style=" stop-color: #00ff00 ; stop-opacity: 1 "/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="20" height="20" fill="url(#g)"/>
</svg>`)
	assertColor(t, img, 10, 10, 0, 255, 0, "whitespace style")
}

// TestGradientStopStyleMalformed makes sure a declaration without a colon is
// ignored instead of panicking on a missing value.
func TestGradientStopStyleMalformed(t *testing.T) {
	img := drawSVGString(t, `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0" style="stop-color"/>
      <stop offset="1" style="stop-opacity"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="20" height="20" fill="url(#g)"/>
</svg>`)
	if img == nil {
		t.Fatal("icon did not render")
	}
}

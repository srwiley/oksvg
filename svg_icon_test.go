// Copyright 2026 The oksvg Authors. All rights reserved.
package oksvg_test

import (
	"image"
	"math"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// readTarget reads the SVG document and returns the icon whose Transform has
// been set to draw within the x, y, w, h rectangle.
func readTarget(t *testing.T, doc string, target [4]float64) *SvgIcon {
	t.Helper()
	icon, err := ReadIconStream(strings.NewReader(doc), WarnErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	icon.SetTarget(target[0], target[1], target[2], target[3])
	return icon
}

// drawAt renders the icon into a w by h raster and returns the bounding box
// of its ink in pixel coordinates, along with the number of inked pixels.
func drawAt(icon *SvgIcon, w, h int) (minX, minY, maxX, maxY float64, ink int) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	raster := rasterx.NewDasher(w, h, rasterx.NewScannerGV(w, h, img, img.Bounds()))
	icon.Draw(raster, 1.0)
	minX, minY, maxX, maxY = 1<<30, 1<<30, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				ink++
				minX, maxX = min(minX, float64(x)), max(maxX, float64(x))
				minY, maxY = min(minY, float64(y)), max(maxY, float64(y))
			}
		}
	}
	return
}

// TestSetTargetTransform covers the matrix SetTarget builds. The viewBox is
// fitted to the target rectangle, so an icon whose viewBox origin is not 0 0
// lands on that rectangle too instead of drifting by the unscaled origin.
func TestSetTargetTransform(t *testing.T) {
	tests := []struct {
		name    string
		viewBox string
		target  [4]float64 // x, y, w, h of the target rectangle
		pts     [][2]float64
		want    [][2]float64
	}{
		{
			name:    "origin 0 0",
			viewBox: "0 0 50 50",
			target:  [4]float64{48, 48, 96, 96},
			pts:     [][2]float64{{0, 0}, {50, 50}, {50, 0}, {0, 50}},
			want:    [][2]float64{{48, 48}, {144, 144}, {144, 48}, {48, 144}},
		},
		{
			// The issue's icon: a viewBox offset from the origin must draw
			// where a 0 0 one draws.
			name:    "origin 100 100",
			viewBox: "100 100 50 50",
			target:  [4]float64{48, 48, 96, 96},
			pts:     [][2]float64{{100, 100}, {150, 150}, {150, 100}, {100, 150}},
			want:    [][2]float64{{48, 48}, {144, 144}, {144, 48}, {48, 144}},
		},
		{
			name:    "negative origin, downscaled",
			viewBox: "-400 -1600 2200 2200",
			target:  [4]float64{0, 0, 100, 100},
			pts:     [][2]float64{{-400, -1600}, {1800, 600}},
			want:    [][2]float64{{0, 0}, {100, 100}},
		},
		{
			name:    "anisotropic target",
			viewBox: "0 0 128 128",
			target:  [4]float64{10, 20, 64, 256},
			pts:     [][2]float64{{0, 0}, {128, 128}},
			want:    [][2]float64{{10, 20}, {74, 276}},
		},
		{
			// An icon with no viewBox and no root width or height has a
			// zero-size viewBox. It draws unit for unit at x, y rather than
			// dividing by zero into an infinite matrix.
			name:    "no viewBox at all",
			viewBox: "",
			target:  [4]float64{10, 20, 30, 40},
			pts:     [][2]float64{{0, 0}, {5, 5}},
			want:    [][2]float64{{10, 20}, {15, 25}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := `<svg xmlns="http://www.w3.org/2000/svg"`
			if tc.viewBox != "" {
				doc += ` viewBox="` + tc.viewBox + `"`
			}
			icon := readTarget(t, doc+`><rect/></svg>`, tc.target)
			for i, pt := range tc.pts {
				x, y := icon.Transform.Transform(pt[0], pt[1])
				if dx, dy := x-tc.want[i][0], y-tc.want[i][1]; math.Abs(dx) > 1e-9 || math.Abs(dy) > 1e-9 {
					t.Errorf("point (%g,%g) maps to (%g,%g), want (%g,%g)",
						pt[0], pt[1], x, y, tc.want[i][0], tc.want[i][1])
				}
			}
		})
	}
}

// TestSetTargetDrawsInViewBoxOriginBox is the issue's repro measured in
// pixels: an icon whose viewBox origin is not 0 0 must fill the target
// rectangle the way an origin 0 0 one does.
func TestSetTargetDrawsInViewBoxOriginBox(t *testing.T) {
	target := [4]float64{48, 48, 96, 96}
	tests := []struct {
		name    string
		viewBox string
		rect    string // a rect covering the whole viewBox
	}{
		{name: "origin 0 0", viewBox: "0 0 50 50", rect: `x="0" y="0" width="50" height="50"`},
		{name: "origin 100 100", viewBox: "100 100 50 50", rect: `x="100" y="100" width="50" height="50"`},
		{name: "negative origin", viewBox: "-400 -1600 2200 2200",
			rect: `x="-400" y="-1600" width="2200" height="2200"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			icon := readTarget(t,
				`<svg xmlns="http://www.w3.org/2000/svg" viewBox="`+tc.viewBox+`">`+
					`<rect `+tc.rect+`/></svg>`, target)
			minX, minY, maxX, maxY, ink := drawAt(icon, 192, 192)
			if ink == 0 {
				t.Fatal("the icon drew no ink")
			}
			// A pixel on the boundary of the target rectangle may be only
			// partly covered, so allow one pixel of slack on each edge.
			got := [4]float64{minX, minY, maxX + 1, maxY + 1}
			want := [4]float64{target[0], target[1], target[0] + target[2], target[1] + target[3]}
			for i := range got {
				if d := got[i] - want[i]; d < -1 || d > 1 {
					t.Errorf("ink bound %d = %g, want %g", i, got[i], want[i])
				}
			}
		})
	}
}

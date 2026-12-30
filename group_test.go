// Copyright 2026 The oksvg Authors. All rights reserved.
//
// Group compositing regression tests.
package oksvg_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	. "github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// wrappedGroupScanner deliberately hides the concrete ScannerGV type from
// SvgIcon.Draw while retaining all of its behavior.
type wrappedGroupScanner struct {
	*rasterx.ScannerGV
}

func drawGroupDocument(t *testing.T, doc string, opacity float64, wrapped bool, clip image.Rectangle) *image.RGBA {
	t.Helper()
	icon, err := readSVG(t, doc, StrictErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	gv := rasterx.NewScannerGV(w, h, img, img.Bounds())
	var scanner rasterx.Scanner = gv
	if wrapped {
		scanner = &wrappedGroupScanner{ScannerGV: gv}
	}
	if clip != (image.Rectangle{}) {
		scanner.SetClip(clip)
	}
	icon.Draw(rasterx.NewDasher(w, h, scanner), opacity)
	return img
}

func TestGroupOpacityWrappedScanner(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<rect width="20" height="20" fill="white"/>%s</svg>`
	tests := []struct {
		name string
		body string
		at   [2]int
		want color.RGBA
	}{
		{
			name: "overlap",
			body: `<g opacity="0.5"><rect x="2" y="2" width="10" height="10" fill="red"/>` +
				`<rect x="8" y="8" width="10" height="10" fill="blue"/></g>`,
			at:   [2]int{10, 10},
			want: color.RGBA{128, 128, 255, 255},
		},
		{
			name: "nested",
			body: `<g opacity="0.5"><g opacity="0.5"><rect width="20" height="20" fill="black"/></g></g>`,
			at:   [2]int{10, 10},
			want: color.RGBA{192, 192, 192, 255},
		},
		{
			name: "use",
			body: `<defs><g id="pair"><rect x="2" y="2" width="10" height="10" fill="red"/>` +
				`<rect x="8" y="8" width="10" height="10" fill="blue"/></g></defs>` +
				`<use href="#pair" opacity="0.5"/>`,
			at:   [2]int{10, 10},
			want: color.RGBA{128, 128, 255, 255},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img := drawGroupDocument(t, fmt.Sprintf(doc, tc.body), 1, true, image.Rectangle{})
			if got := img.At(tc.at[0], tc.at[1]); got != tc.want {
				t.Errorf("pixel %v = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

func TestGroupOpacityPreservesClip(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<rect width="20" height="20" fill="white"/>` +
		`<g opacity="0.5"><rect x="2" y="2" width="10" height="10" fill="red"/>` +
		`<rect x="8" y="8" width="10" height="10" fill="blue"/></g></svg>`
	for _, wrapped := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct", true: "wrapped"}[wrapped], func(t *testing.T) {
			img := drawGroupDocument(t, doc, 1, wrapped, image.Rect(0, 0, 5, 5))
			if got, want := img.At(2, 2), (color.RGBA{255, 128, 128, 255}); got != want {
				t.Errorf("inside clip = %v, want %v", got, want)
			}
			if got, want := img.At(10, 10), (color.RGBA{}); got != want {
				t.Errorf("outside clip = %v, want %v", got, want)
			}
		})
	}
}

func TestDrawOpacityRemainsPerPath(t *testing.T) {
	const groupDoc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<g opacity="0.5"><rect width="20" height="20" fill="red"/></g></svg>`
	const leafDoc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<g opacity="0.5"><rect width="20" height="20" fill="red" fill-opacity="0.5"/></g></svg>`
	for _, wrapped := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct", true: "wrapped"}[wrapped], func(t *testing.T) {
			got := drawGroupDocument(t, groupDoc, 0.5, wrapped, image.Rectangle{})
			want := drawGroupDocument(t, leafDoc, 1, wrapped, image.Rectangle{})
			for _, pt := range [][2]int{{5, 5}, {10, 10}} {
				if got.RGBAAt(pt[0], pt[1]) != want.RGBAAt(pt[0], pt[1]) {
					t.Errorf("pixel %v = %v, want per-path opacity result %v", pt,
						got.RGBAAt(pt[0], pt[1]), want.RGBAAt(pt[0], pt[1]))
				}
			}
		})
	}
}

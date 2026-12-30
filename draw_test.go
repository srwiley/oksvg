// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
//
// Rendering and style tests for the drawing pipeline: paths, transforms, fills,
// strokes and the icon sets under testdata.
package oksvg_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const testArco = `M150,350 l 50,-55
           a25,25 -30 0,1 50,-25 l 50,-25
           a25,50 -30 0,1 50,-25 l 50,-25
           a25,75 -30 0,1 50,-25 l 50,-25
           a25,100 -30 0,1 50,-25 l 50,15z`

const testArco2 = `M150,350 l 50,-55
           a35,25 -30 0,0 50,-25 l 50,-25
           a25,50 -30 0,1 50,-25 l 50,-25
           a25,75 -30 0,1 50,-25 l 50,-25
           a25,100 -30 0,1 50,-25, l 50,15z`

const testArcoS = `M150,350 l 50,-55
           a35,25 -30 0,0 50,-25,
           25,50 -30 0,1 50,-25
           a25,75 -30 0,1 50,-25 l 50,-25
           a25,100 -30 0,1 50,-25 l 50,15,0,25,-15,-15  z`

// Explicitly call each command in abs and rel mode and concatenated forms
const testSVG0 = `m20,20,0,400,400,0z`
const testSVG1 = `M20,20 L500,800 L800,200z`
const testSVG2 = `M20,20 Q200,800 800,800z`
const testSVG3 = `M20,50 C200,200 800,200 800,500z`
const testSVG4 = `M20,50 S200,1400 400,500 S700,800 800,400z`
const testSVG5 = `M50,20 Q 800,500 500,800z`
const testSVG6 = `M20,50 c200,200 800,200 400,300z`
const testSVG7 = `M20,20 c0,500 500,0 500,500z`
const testSVG8 = `M20,50 c200,200 800,200 400,300c200,200 800,200 400,300z`
const testSVG9 = `M20,50 c200,200 800,200 400,300,200,200 800,200 400,300z`
const testSVG10 = `M20,50 c200,200 800,200 400,300,200,200 800,200 400,300s500,300 200,200s600,300 200,200z`
const testSVG11 = `M20,50 c200,200 800,200 400,300,200,200 800,200 400,300s500,300 200,200,600,300 200,200z`
const testSVG12 = `M100,100 Q400,100 250,250 T400,400z`
const testSVG13 = `M100,100 Q400,100 250,250 t150,150,150,150z`

func TestTransform(t *testing.T) {
	icon, errSvg := ReadIcon("testdata/landscapeIcons/sea.svg", WarnErrorMode)
	if errSvg != nil {
		t.Error(errSvg)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w*3, h*3))

	scannerGV := rasterx.NewScannerGV(w*3, h*3, img, img.Bounds())

	raster := rasterx.NewDasher(w*3, h*3, scannerGV)
	icon.Draw(raster, 1.0)
	icon.Transform = rasterx.Identity.Translate(float64(w), float64(h))
	icon.Draw(raster, 1.0)

	icon.SetTarget(float64(w), float64(0), float64(w), float64(h)*.5)
	icon.Draw(raster, 1.0)

	err := savePNG("testdata/transform.png", img)
	if err != nil {
		t.Error(err)
	}
}
func TestSvgPathsStroke(t *testing.T) {
	for i, p := range []string{testArco, testArco2, testArcoS,
		testSVG0, testSVG1, testSVG2, testSVG3, testSVG4, testSVG5,
		testSVG6, testSVG7, testSVG8, testSVG9, testSVG10,
		testSVG11, testSVG12, testSVG13,
	} {
		w := 1600
		img := image.NewRGBA(image.Rect(0, 0, w, w))

		scannerGV := rasterx.NewScannerGV(w, w, img, img.Bounds())
		raster := rasterx.NewDasher(w, w, scannerGV)

		c := &PathCursor{}
		d := DefaultStyle
		icon := SvgIcon{}
		icon.ViewBox.X = 0
		icon.ViewBox.Y = 0
		icon.ViewBox.H = float64(w)
		icon.ViewBox.W = float64(w)

		err := c.CompilePath(p)
		if err != nil {
			t.Error(err)
		}
		icon.SVGPaths = append(icon.SVGPaths, SvgPath{PathStyle: d, Path: c.Path})
		icon.SetTarget(0, 0, icon.ViewBox.H, icon.ViewBox.W)
		icon.Draw(raster, 1)

		err = savePNG(fmt.Sprintf("testdata/fill_%d.png", i), img)
		if err != nil {
			t.Error(err)
		}
	}
}

func TestLandscapeIcons(t *testing.T) {
	for _, p := range []string{
		"beach", "cape", "iceberg", "island",
		"mountains", "sea", "trees", "village"} {
		saveIcon(t, "testdata/landscapeIcons/"+p+".svg")
	}
}

func TestTestIcons(t *testing.T) {
	for _, p := range []string{
		"fire", "astronaut", "jupiter", "lander", "school-bus", "telescope", "content-cut-light", "defs",
		"24px", "badelement", "original", "tagsremoved", "gear-solid-full", "donut", "sheild", "aniso", "singlescale",
		"restartAlt", "musicScore", "fourty4", "emblem2-defs.compiled", "emblem2-path.compiled",
	} {
		saveIcon(t, "testdata/testIcons/"+p+".svg")
	}
}

func TestTextPathIcons(t *testing.T) {
	f, err := os.Open("testdata/testfonts/luximr.ttx")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tx, err := ParseTTX(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"textPath", "emblem"} {
		cursor := NewIconCursor()
		cursor.SetFonts([]Ttx{tx})
		svg, err := os.Open("testdata/testIcons/" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		icon, err := cursor.ReadIconStream(svg, WarnErrorMode)
		svg.Close()
		if err != nil {
			t.Fatal(err)
		}
		w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		raster := rasterx.NewDasher(w, h, rasterx.NewScannerGV(w, h, img, img.Bounds()))
		icon.Draw(raster, 1.0)
		if err := savePNG("testdata/"+name+".png", img); err != nil {
			t.Error(err)
		}
	}
}

func TestStrokeIcons(t *testing.T) {
	for _, p := range []string{
		"OpacityStrokeDashTest.svg",
		"OpacityStrokeDashTest2.svg",
		"OpacityStrokeDashTest3.svg",
		"TestShapes.svg",
		"TestShapes2.svg",
		"TestShapes3.svg",
		"TestShapes4.svg",
		"TestShapes5.svg",
		"TestShapes6.svg",
		"DoublePathDef.svg",
		"TopLevelStyle.svg",
	} {
		saveIcon(t, "testdata/strokeIcons/"+p)
	}
}

func TestBadColor(t *testing.T) {
	// Test error handling in parseClasses and parseAttrs
	_, errSvg := ReadIcon("testdata/strokeIcons/BadColor.svg", WarnErrorMode)
	if errSvg == nil {
		t.Error("failed to catch class defs error")
	}
}

func TestTopLevelStyle(t *testing.T) {
	// Test that a top level style tag without enclosing defs is supported
	_, errSvg := ReadIcon("testdata/strokeIcons/TopLevelStyle.svg", StrictErrorMode)
	if errSvg != nil {
		t.Error("failed to support top level style tag")
	}
}

func TestClassesIcon(t *testing.T) {
	saveIcon(t, "testdata/strokeIcons/TestClasses.svg")

	// Test error handling in parseClasses and parseAttrs
	_, errSvg := ReadIcon("testdata/strokeIcons/TestClasses_bad1.svg", WarnErrorMode)
	if errSvg == nil {
		t.Error("failed to catch class defs error")
	}
	_, errSvg = ReadIcon("testdata/strokeIcons/TestClasses_bad2.svg", WarnErrorMode)
	if errSvg == nil {
		t.Error("failed to catch attribute format error")
	}

}
func TestCompactArcFlags(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 80"><path fill="none" stroke="black" d="%s"/></svg>`
	for _, tc := range []struct {
		name, compact, spaced string
	}{
		{"adjacent flags", "M12 44A28 18 0 01 68 44", "M12 44A28 18 0 0 1 68 44"},
		{"adjacent endpoint", "M12 44A28 18 0 1 068 44", "M12 44A28 18 0 1 0 68 44"},
		{"repeated relative arcs", "M12 44a14 18 0 0128-8 14 18 0 1030 8", "M12 44a14 18 0 0 1 28 -8 14 18 0 1 0 30 8"},
		{"fractional endpoint", "M12 44a28 18 0 01.5-12", "M12 44a28 18 0 0 1 .5 -12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			compact, err := readSVG(t, fmt.Sprintf(doc, tc.compact), StrictErrorMode)
			if err != nil {
				t.Fatal(err)
			}
			want := drawSVG(t, fmt.Sprintf(doc, tc.spaced))
			if countPixels(want) == 0 || !sameImage(drawIcon(t, compact), want) {
				t.Fatal("compact and separated arc flags must render the same path")
			}
		})
	}
}

func TestFillRule(t *testing.T) {
	// ScannerGV always fills nonzero, so the rule is checked on the parsed style. A scanner
	// that supports both rules, such as scanFT, reads it from there.
	for _, tc := range []struct {
		attr    string
		nonZero bool
	}{
		{"", true}, // nonzero is the SVG default
		{`fill-rule="nonzero"`, true},
		{`fill-rule="evenodd"`, false},
		{`style="fill-rule:evenodd"`, false},
	} {
		src := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path %s d="M0 0H10V10z"/></svg>`, tc.attr)
		icon, err := ReadIconStream(strings.NewReader(src), StrictErrorMode)
		if err != nil {
			t.Fatal(err)
		}
		if got := icon.SVGPaths[0].UseNonZeroWinding; got != tc.nonZero {
			t.Errorf("%q: nonzero winding = %v, want %v", tc.attr, got, tc.nonZero)
		}
	}
}

func TestMiterLimit(t *testing.T) {
	// The join at (50,100) is so sharp that its miter is 18 times the half width. That exceeds
	// the default limit of 4, so the join is bevelled and the miter tip stays empty.
	const wedge = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 300"><path %s fill="none" stroke="black" stroke-width="10" d="M40 280L50 100L60 280"/></svg>`
	for _, tc := range []struct {
		attr string
		tip  bool
	}{
		{"", false},
		{`stroke-miterlimit="20"`, true},
	} {
		img := drawSVG(t, fmt.Sprintf(wedge, tc.attr))
		_, _, _, a := img.At(50, 30).RGBA()
		if tip := a != 0; tip != tc.tip {
			t.Errorf("%q: miter tip drawn = %v, want %v", tc.attr, tip, tc.tip)
		}
	}
}

// TestDefaultStyleSpec checks DefaultStyle against the initial values the SVG 2.0
// specification defines, so a drift from the spec fails here instead of silently
// changing every render that omits the property.
func TestDefaultStyleSpec(t *testing.T) {
	d := DefaultStyle
	if d.FillOpacity != 1 || d.LineOpacity != 1 {
		t.Errorf("opacity = %v/%v, want 1/1", d.FillOpacity, d.LineOpacity)
	}
	if d.LineWidth != 1 {
		t.Errorf("stroke-width = %v, want 1", d.LineWidth)
	}
	if d.DashOffset != 0 {
		t.Errorf("stroke-dashoffset = %v, want 0", d.DashOffset)
	}
	if d.MiterLimit != 4 {
		t.Errorf("stroke-miterlimit = %v, want 4", d.MiterLimit)
	}
	if d.Dash != nil {
		t.Errorf("stroke-dasharray = %v, want none", d.Dash)
	}
	if !d.UseNonZeroWinding {
		t.Error("fill-rule = evenodd, want nonzero")
	}
	if d.LineCap == nil || reflect.ValueOf(d.LineCap).Pointer() != reflect.ValueOf(rasterx.ButtCap).Pointer() {
		t.Error("stroke-linecap is not butt")
	}
	if d.LineJoin != rasterx.Miter {
		t.Error("stroke-linejoin is not miter")
	}
	if c := (&SvgPath{PathStyle: d}).GetFillColor(); c != (color.NRGBA{0, 0, 0, 0xff}) {
		t.Errorf("fill = %v, want black", c)
	}

	// A stroked line with no stroke-width is drawn one pixel wide. The line sits on
	// the pixel boundary at y=50, so its coverage is split over two rows; the total
	// alpha over the column is one pixel's worth for a width of 1.
	img := drawSVG(t, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">`+
		`<path fill="none" stroke="black" d="M10 50H90"/></svg>`)
	var cover uint32
	for y := 0; y < 100; y++ {
		_, _, _, a := img.At(50, y).RGBA()
		cover += a
	}
	if cover < 0xFFFF*9/10 || cover > 0xFFFF*11/10 {
		t.Errorf("default stroke width covered %d of 65535, want one pixel", cover)
	}
}

const anisoSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 128 128">
  <g transform="scale(0.5, 2.0)">
    <rect x="32" y="8" width="64" height="48" style="fill:#3b82f6;stroke:#1e3a8a;stroke-width:12;stroke-linejoin:round;" />
  </g>
</svg>`

func anisoStroke(c interface{ RGBA() (r, g, b, a uint32) }) bool {
	r, g, b, a := c.RGBA()
	if a < 0x8000 {
		return false
	}
	return r>>8 < 45 && g>>8 < 75 && b>>8 < 160
}

// runs returns the lengths of the first two stroke runs along a scan line.
func runs(n int, at func(i int) interface{ RGBA() (r, g, b, a uint32) }) (first, second int) {
	count := 0
	seen := false
	for i := 0; i < n; i++ {
		if anisoStroke(at(i)) {
			count++
			seen = true
		} else if seen {
			if first == 0 {
				first = count
			} else {
				return first, count
			}
			count = 0
			seen = false
		}
	}
	return
}

func checkWidths(t *testing.T, got [4]int, want [4]int) {
	t.Helper()
	names := [4]string{"left vertical", "right vertical", "top horizontal", "bottom horizontal"}
	for i := range names {
		if got[i] != want[i] {
			t.Errorf("%s stroke thickness = %d, want %d", names[i], got[i], want[i])
		}
	}
}

func TestAnisotropicStrokeWidth(t *testing.T) {
	icon, err := ReadIconStream(strings.NewReader(anisoSVG), WarnErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.Draw(raster, 1.0)

	left, right := runs(w, func(x int) interface{ RGBA() (r, g, b, a uint32) } {
		return img.At(x, 64)
	})
	top, bottom := runs(h, func(y int) interface{ RGBA() (r, g, b, a uint32) } {
		return img.At(32, y)
	})

	// scale(0.5, 2.0) with stroke-width 12 gives 6px vertical and 24px horizontal strokes.
	checkWidths(t, [4]int{left, right, top, bottom}, [4]int{6, 6, 24, 24})
}

func TestAnisotropicStrokeWidthSetTarget(t *testing.T) {
	icon, err := ReadIconStream(strings.NewReader(anisoSVG), WarnErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	// Stretch the 128x128 viewBox to 64x256 (0.5/2.0), which composes with the
	// element's own scale(0.5,2.0) to give 0.25/4.0. Stroke-width 12 then
	// becomes 3px vertically and 48px horizontally.
	w, h := 64, 256
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.SetTarget(0, 0, float64(w), float64(h))
	icon.Draw(raster, 1.0)

	left, right := runs(w, func(x int) interface{ RGBA() (r, g, b, a uint32) } {
		return img.At(x, 128)
	})
	top, bottom := runs(h, func(y int) interface{ RGBA() (r, g, b, a uint32) } {
		return img.At(16, y)
	})
	checkWidths(t, [4]int{left, right, top, bottom}, [4]int{3, 3, 48, 48})
}

func TestAnisotropicStrokeWidthShear(t *testing.T) {
	const shearSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 128 128">
  <g transform="matrix(1,0,0.5,1,0,0)">
    <rect x="32" y="8" width="64" height="48" style="fill:#3b82f6;stroke:#1e3a8a;stroke-width:12;" />
  </g>
</svg>`
	icon, err := ReadIconStream(strings.NewReader(shearSVG), WarnErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.Draw(raster, 1.0)

	// A pure shear preserves stroke thickness at constant y, so both stay 12;
	// its signature is the slanted edge, which shifts by 0.5 per unit of y.
	firstStrokeX := func(y int) int {
		for x := 0; x < w; x++ {
			if anisoStroke(img.At(x, y)) {
				return x
			}
		}
		return -1
	}
	x16, x48 := firstStrokeX(16), firstStrokeX(48)
	if x16 < 0 || x48 < 0 {
		t.Fatalf("no stroke found on shear scan lines: y=16 -> %d, y=48 -> %d", x16, x48)
	}
	if shift := x48 - x16; shift != 16 {
		t.Errorf("left edge shifted %dpx between y=16 and y=48, want 16", shift)
	}
}

// TestUniformScaleStroke checks that the stroke width and the dashes scale with
// the path, whether the scale comes from SetTarget or from a transform.
func TestUniformScaleStroke(t *testing.T) {
	const line = `<path %s fill="none" stroke="black" stroke-width="4" stroke-dasharray="%s" stroke-dashoffset="%s" d="M0 10H20"/>`
	doc := func(size, transform, dash, offset string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + size + `">` +
			fmt.Sprintf(line, transform, dash, offset) + `</svg>`
	}
	const fixed = `vector-effect="non-scaling-stroke"`
	tests := []struct {
		name, doc  string
		size       float64
		wantHeight int
		wantInk    []int // the inked columns, as start and end pairs
	}{
		{"unscaled", doc("20 20", "", "none", "0"), 20, 4, []int{0, 20}},
		{"target twice the viewBox", doc("20 20", "", "none", "0"), 40, 8, []int{0, 40}},
		{"target half the viewBox", doc("20 20", "", "none", "0"), 10, 2, []int{0, 10}},
		{"transform", doc("60 60", `transform="scale(3)"`, "none", "0"), 60, 12, []int{0, 60}},
		{"transform and target", doc("60 60", `transform="scale(3)"`, "none", "0"), 120, 24, []int{0, 120}},
		{"dashes", doc("20 20", "", "8 4", "0"), 40, 8, []int{0, 16, 24, 40}},
		{"non-scaling", doc("20 20", fixed, "none", "0"), 40, 4, []int{0, 40}},
		{"non-scaling dashes", doc("20 20", fixed+` transform="scale(2 1)"`, "8 4", "0"), 20, 4, []int{0, 8, 12, 20}},
		{"non-scaling on the parent", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><g ` + fixed + `>` +
			fmt.Sprintf(line, "", "none", "0") + `</g></svg>`, 40, 8, []int{0, 40}},
		{"dash offset", doc("20 20", "", "8 4", "4"), 40, 8, []int{0, 8, 16, 32}},
		{"opacity group", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><g opacity="0.75">` +
			fmt.Sprintf(line, "", "none", "0") + `</g></svg>`, 40, 8, []int{0, 40}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := readTarget(t, tt.doc, [4]float64{0, 0, tt.size, tt.size})
			n := int(tt.size)
			img := image.NewRGBA(image.Rect(0, 0, n, n))
			icon.Draw(rasterx.NewDasher(n, n, rasterx.NewScannerGV(n, n, img, img.Bounds())), 1.0)

			inked := func(x, y int) bool { return img.RGBAAt(x, y).A > 0x80 }
			height := 0
			for y := 0; y < n; y++ {
				if inked(1, y) {
					height++
				}
			}
			if height != tt.wantHeight {
				t.Errorf("stroke is %d pixels high, want %d", height, tt.wantHeight)
			}
			var got []int
			for x := 0; x <= n; x++ {
				if (x > 0 && inked(x-1, n/2)) != (x < n && inked(x, n/2)) {
					got = append(got, x)
				}
			}
			if !slices.Equal(got, tt.wantInk) {
				t.Errorf("inked columns = %v, want %v", got, tt.wantInk)
			}
		})
	}
}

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
func drawAt(icon *SvgIcon, w, h int) inkBox {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), 1.0)
	return ink(img)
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
			b := drawAt(icon, 192, 192)
			if b.n == 0 {
				t.Fatal("the icon drew no ink")
			}
			// A pixel on the boundary of the target rectangle may be only
			// partly covered, so allow one pixel of slack on each edge.
			got := [4]float64{b.minX, b.minY, b.maxX + 1, b.maxY + 1}
			want := [4]float64{target[0], target[1], target[0] + target[2], target[1] + target[3]}
			for i := range got {
				if d := got[i] - want[i]; d < -1 || d > 1 {
					t.Errorf("ink bound %d = %g, want %g", i, got[i], want[i])
				}
			}
		})
	}
}

// TestGroupOpacity checks that opacity applies to a group as a whole, and to
// an element's fill and stroke together, rather than to each child or paint
// separately. See issue #68.
func TestGroupOpacity(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<rect width="20" height="20" fill="white"/>%s</svg>`
	for _, tc := range []struct {
		name string
		body string
		at   [2]int
		want color.RGBA
	}{
		{
			name: "group overlap",
			body: `<g opacity="0.5">` +
				`<rect x="2" y="2" width="10" height="10" fill="red"/>` +
				`<rect x="8" y="8" width="10" height="10" fill="blue"/></g>`,
			at:   [2]int{10, 10},
			want: color.RGBA{128, 128, 255, 255},
		},
		{
			name: "group red only",
			body: `<g opacity="0.5">` +
				`<rect x="2" y="2" width="10" height="10" fill="red"/>` +
				`<rect x="8" y="8" width="10" height="10" fill="blue"/></g>`,
			at:   [2]int{5, 5},
			want: color.RGBA{255, 128, 128, 255},
		},
		{
			name: "nested groups",
			body: `<g opacity="0.5"><g opacity="0.5">` +
				`<rect width="20" height="20" fill="black"/></g></g>`,
			at:   [2]int{10, 10},
			want: color.RGBA{192, 192, 192, 255},
		},
		{
			name: "element opacity is not inherited",
			body: `<g opacity="0.5">` +
				`<rect width="20" height="20" fill="black" opacity="0.5"/></g>`,
			at:   [2]int{10, 10},
			want: color.RGBA{192, 192, 192, 255},
		},
		{
			name: "fill and stroke composite together",
			body: `<rect width="20" height="20" fill="red" stroke="blue" ` +
				`stroke-width="10" opacity="0.5"/>`,
			at:   [2]int{10, 2},
			want: color.RGBA{128, 128, 255, 255},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := drawSVG(t, fmt.Sprintf(doc, tc.body))
			if got := img.At(tc.at[0], tc.at[1]); got != tc.want {
				t.Errorf("pixel %v = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

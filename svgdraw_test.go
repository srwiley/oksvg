// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
package oksvg_test

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"os"

	"image/png"
	"reflect"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
	. "github.com/srwiley/rasterx"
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

	scannerGV := NewScannerGV(w*3, h*3, img, img.Bounds())

	raster := NewDasher(w*3, h*3, scannerGV)
	icon.Draw(raster, 1.0)
	icon.Transform = Identity.Translate(float64(w), float64(h))
	icon.Draw(raster, 1.0)

	icon.SetTarget(float64(w), float64(0), float64(w), float64(h)*.5)
	icon.Draw(raster, 1.0)

	err := SaveToPngFile("testdata/transform.png", img)
	if err != nil {
		t.Error(err)
	}
}

func DrawIcon(t *testing.T, iconPath string) image.Image {
	icon, errSvg := ReadIcon(iconPath, WarnErrorMode)
	if errSvg != nil {
		t.Error(errSvg)
		return nil
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	scannerGV := NewScannerGV(w, h, img, img.Bounds())
	raster := NewDasher(w, h, scannerGV)
	icon.Draw(raster, 1.0)
	return img
}

func SaveIcon(t *testing.T, iconPath string) {
	img := DrawIcon(t, iconPath)
	if img != nil {
		p := strings.Split(iconPath, "/")
		err := SaveToPngFile(fmt.Sprintf("testdata/%s.png", p[len(p)-1]), img)
		if err != nil {
			t.Error(err)
		}
	}
}

func SaveToPngFile(filePath string, m image.Image) error {
	// Create the file
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	// Create Writer from file
	b := bufio.NewWriter(f)
	// Write the image into the buffer
	err = png.Encode(b, m)
	if err != nil {
		return err
	}
	err = b.Flush()
	if err != nil {
		return err
	}
	return nil
}

func TestSvgPathsStroke(t *testing.T) {
	for i, p := range []string{testArco, testArco2, testArcoS,
		testSVG0, testSVG1, testSVG2, testSVG3, testSVG4, testSVG5,
		testSVG6, testSVG7, testSVG8, testSVG9, testSVG10,
		testSVG11, testSVG12, testSVG13,
	} {
		w := 1600
		img := image.NewRGBA(image.Rect(0, 0, w, w))

		scannerGV := NewScannerGV(w, w, img, img.Bounds())
		raster := NewDasher(w, w, scannerGV)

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

		err = SaveToPngFile(fmt.Sprintf("testdata/fill_%d.png", i), img)
		if err != nil {
			t.Error(err)
		}
	}
}

func TestLandscapeIcons(t *testing.T) {
	for _, p := range []string{
		"beach", "cape", "iceberg", "island",
		"mountains", "sea", "trees", "village"} {
		SaveIcon(t, "testdata/landscapeIcons/"+p+".svg")
	}
}

func TestTestIcons(t *testing.T) {
	for _, p := range []string{
		"fire", "astronaut", "jupiter", "lander", "school-bus", "telescope", "content-cut-light", "defs",
		"24px", "badelement", "original", "tagsremoved", "gear-solid-full", "donut", "sheild", "aniso", "singlescale",
		"restartAlt", "musicScore", "fourty4", "emblem2-defs.compiled", "emblem2-path.compiled",
	} {
		SaveIcon(t, "testdata/testIcons/"+p+".svg")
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
		raster := NewDasher(w, h, NewScannerGV(w, h, img, img.Bounds()))
		icon.Draw(raster, 1.0)
		if err := SaveToPngFile("testdata/"+name+".png", img); err != nil {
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
		SaveIcon(t, "testdata/strokeIcons/"+p)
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
	SaveIcon(t, "testdata/strokeIcons/TestClasses.svg")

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

func TestRGBA(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want color.NRGBA
	}{
		{"rgb(255,255,255)", color.NRGBA{255, 255, 255, 255}},
		{"rgba(255,255,255,1.0)", color.NRGBA{255, 255, 255, 255}},
		{"rgba(255, 0, 0, 0.5)", color.NRGBA{255, 0, 0, 128}},
		{"rgba(0,0,0,0)", color.NRGBA{0, 0, 0, 0}},
		{"rgba(0,0,255,50%)", color.NRGBA{0, 0, 255, 128}},
	} {
		c, err := ParseSVGColor(tc.in)
		if err != nil {
			t.Errorf("%s: %v", tc.in, err)
			continue
		}
		if got := c.(color.NRGBA); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.in, got, tc.want)
		}
	}

	if _, err := ParseSVGColor("rgba(255,255,255)"); err == nil {
		t.Error("rgba with 3 values should error")
	}
	if _, err := ParseSVGColor("rgba(255,255,255,1.0,2)"); err == nil {
		t.Error("rgba with 5 values should error")
	}
}

func TestDonutHole(t *testing.T) {
	// donut.svg is two arcs: an outer circle and an inner circle wound the
	// opposite way, so the nonzero fill rule must leave a hole in the middle.
	img := DrawIcon(t, "testdata/testIcons/donut.svg")
	if img == nil {
		return
	}
	b := img.Bounds()
	cx, cy := b.Dx()/2, b.Dy()/2
	if _, _, _, a := img.At(cx, cy).RGBA(); a != 0 {
		t.Errorf("center pixel (%d,%d) should be transparent, got %v", cx, cy, img.At(cx, cy))
	}
	// A point on the ring, between the inner radius (96) and outer (256).
	if _, _, _, a := img.At(cx+176, cy).RGBA(); a != 0xFFFF {
		t.Errorf("ring pixel (%d,%d) should be opaque, got %v", cx+176, cy, img.At(cx+176, cy))
	}
}

func TestHSL(t *testing.T) {
	c, err := ParseSVGColor("hsl(198, 47%, 65%)")
	if err != nil {
		t.Error(err)
		return
	}

	rgb := c.(color.NRGBA)
	if rgb.R != 124 || rgb.G != 183 || rgb.B != 208 || rgb.A != 255 {
		t.Errorf("Invalid conversion: rgba(%d, %d, %d, %d)", rgb.R, rgb.G, rgb.B, rgb.A)
		return
	}
}

// drawSVG renders an SVG document given as a string at the size of its view box.
func drawSVG(t *testing.T, src string) image.Image {
	t.Helper()
	icon, err := ReadIconStream(strings.NewReader(src), StrictErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(NewDasher(w, h, scanner), 1.0)
	return img
}

// drawSVGFonts renders an SVG document as drawSVG does, with the test fonts
// loaded so that text elements produce glyph paths.
func drawSVGFonts(t *testing.T, src string) image.Image {
	t.Helper()
	cursor := NewIconCursor()
	cursor.SetFonts(GetFonts(t))
	icon, err := cursor.ReadIconStream(strings.NewReader(src), StrictErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(NewDasher(w, h, scanner), 1.0)
	return img
}

// sameImage reports whether two images have the same bounds and pixels.
func sameImage(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb, ba := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb || aa != ba {
				return false
			}
		}
	}
	return true
}

// countPixels returns the number of pixels with non-zero alpha.
func countPixels(img image.Image) uint32 {
	var n uint32
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				n++
			}
		}
	}
	return n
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
	if d.LineCap == nil || reflect.ValueOf(d.LineCap).Pointer() != reflect.ValueOf(ButtCap).Pointer() {
		t.Error("stroke-linecap is not butt")
	}
	if d.LineJoin != Miter {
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

func TestColorEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want color.NRGBA
	}{
		{"hsl(-120, 100%, 50%)", color.NRGBA{0, 0, 255, 255}}, // the same hue as 240
		{"hsl(480, 100%, 50%)", color.NRGBA{0, 255, 0, 255}},  // the same hue as 120
		{"rgb(-10, 300, 0)", color.NRGBA{0, 255, 0, 255}},
		{"rgb(150%, 0%, 0% )", color.NRGBA{255, 0, 0, 255}},
	} {
		c, err := ParseSVGColor(tc.in)
		if err != nil {
			t.Errorf("%s: %v", tc.in, err)
			continue
		}
		if got := c.(color.NRGBA); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.in, got, tc.want)
		}
	}
	// Malformed values are errors, not panics.
	for _, in := range []string{"rgb(,0,0)", "rgba(0,0,0,)", "hsl(0,,50%)", "hsl(0,100%,)"} {
		if _, err := ParseSVGColor(in); err == nil {
			t.Errorf("%s: want an error", in)
		}
	}
}

func TestPercentRootDimensions(t *testing.T) {
	// Issue 65: percentage root width/height are valid SVG and carry no
	// absolute size, so they must not fail parsing or crowd out the viewBox.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%" viewBox="0 0 40 40"><rect width="40" height="40"/></svg>`
	for _, mode := range []ErrorMode{StrictErrorMode, IgnoreErrorMode} {
		icon, err := ReadIconStream(strings.NewReader(src), mode)
		if err != nil {
			t.Fatalf("%v: %v", mode, err)
		}
		if icon.ViewBox.W != 40 || icon.ViewBox.H != 40 {
			t.Fatalf("%v: ViewBox = %v, want 0 0 40 40", mode, icon.ViewBox)
		}
		img := drawSVG(t, src)
		if _, _, _, a := img.At(20, 20).RGBA(); a != 0xFFFF {
			t.Errorf("%v: center pixel should be opaque, got %v", mode, img.At(20, 20))
		}
	}
}

func TestPercentRectGeometry(t *testing.T) {
	// Rect percentages resolve against the viewport: x, width and rx
	// against its width, y, height and ry against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect x="10%" y="10%" width="50%" height="50%"/></svg>`
	img := drawSVG(t, src)
	// The rect spans (10,10) to (60,60).
	for _, p := range [][2]int{{30, 30}, {15, 55}, {55, 15}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 5}, {65, 65}, {55, 5}, {5, 55}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}
}

func TestPercentRectCornerRadii(t *testing.T) {
	// rx takes the viewport width and ry the viewport height: on a 200x100
	// viewport rx="25%" is 50 and ry="10%" is 10, so the 100x100 rect at
	// the origin keeps a square corner past x=50 or y=10.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><rect width="100" height="100" rx="25%" ry="10%"/></svg>`
	img := drawSVG(t, src)
	for _, p := range [][2]int{{25, 5}, {60, 60}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	// Swapping the two references would fill (12,1) and empty (1,12).
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{12, 1}, 0}, {[2]int{1, 12}, 0xFFFF}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentCircleGeometry(t *testing.T) {
	// Circle percentages resolve against the viewport: cx and r against its
	// width, cy against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50%" cy="50%" r="25%"/></svg>`
	img := drawSVG(t, src)
	// The circle is centered at (50,50) with radius 25, spanning (25,25) to (75,75).
	for _, p := range [][2]int{{50, 50}, {35, 50}, {60, 40}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{21, 50}, {79, 50}, {50, 21}, {50, 79}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// An ellipse takes rx from the viewport width and ry from its height:
	// on a 200x100 viewport, rx="25%" is 50 and ry="10%" is 10.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><ellipse cx="50" cy="50" rx="25%" ry="10%"/></svg>`
	img = drawSVG(t, esrc)
	// Swapping the two references would fill (50,35) and empty (90,50).
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{90, 50}, 0xFFFF}, {[2]int{50, 45}, 0xFFFF}, {[2]int{50, 35}, 0}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentLineGeometry(t *testing.T) {
	// Line percentages resolve against the viewport: x1 and x2 against its
	// width, y1 and y2 against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><line x1="10%" y1="10%" x2="90%" y2="90%" stroke="black"/></svg>`
	img := drawSVG(t, src)
	// The line runs from (10,10) to (90,90), one pixel wide.
	for _, p := range [][2]int{{50, 50}, {30, 30}, {70, 70}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a == 0 {
			t.Errorf("pixel %v should be covered, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 5}, {95, 95}, {50, 20}, {20, 50}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// On a 200x100 viewport a horizontal line at half height runs from
	// x=50 to x=150: x takes the width, y the height.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><line x1="25%" y1="50%" x2="75%" y2="50%" stroke="black"/></svg>`
	img = drawSVG(t, esrc)
	// Taking x from the height would end the line at x=75, and taking y from
	// the width would put it at y=100, off the canvas.
	var cover uint32
	for y := 0; y < 100; y++ {
		_, _, _, a := img.At(100, y).RGBA()
		cover += a
	}
	if cover < 0xFFFF*9/10 || cover > 0xFFFF*11/10 {
		t.Errorf("column x=100 covered %d of 65535, want one pixel", cover)
	}
	for _, p := range [][2]int{{30, 50}, {170, 50}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}
}

func TestPercentUseGeometry(t *testing.T) {
	// Use percentages resolve against the viewport: x against its width,
	// y against its height. They translate the referenced definition.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` +
		`<defs><rect id="r" width="20" height="20"/></defs>` +
		`<use href="#r" x="10%" y="20%"/></svg>`
	img := drawSVG(t, src)
	// The rect moves to (10,20) and spans (10,20) to (30,40).
	for _, p := range [][2]int{{15, 25}, {25, 35}, {12, 38}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 25}, {35, 25}, {15, 15}, {15, 45}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// On a 200x100 viewport the rect moves to (20,20): x takes the width
	// and y the height.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<defs><rect id="r" width="20" height="20"/></defs>` +
		`<use href="#r" x="10%" y="20%"/></svg>`
	img = drawSVG(t, esrc)
	// Taking x from the height would move the rect to x=10, and taking y
	// from the width would move it to y=40.
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{25, 25}, 0xFFFF}, {[2]int{35, 25}, 0xFFFF}, {[2]int{15, 25}, 0}, {[2]int{25, 45}, 0}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentTextGeometry(t *testing.T) {
	// Text percentages resolve against the viewport: x against its width,
	// y against its height. Rendering at a percentage position must give the
	// same image as rendering at the matching absolute position.
	const body = `<text x="%s" y="%s" font-size="20">Hi</text>`
	render := func(vb, x, y string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, x, y))
	}

	img := render("0 0 100 100", "10%", "50%")
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	if n := countPixels(img); n < 20 {
		t.Fatalf("percent text covered %d pixels, want glyph pixels", n)
	}
	// The pen sits left of the glyphs, so pixels well behind its start stay empty.
	if _, _, _, a := img.At(3, 45).RGBA(); a != 0 {
		t.Errorf("pixel (3, 45) should be empty, got %v", img.At(3, 45))
	}
	if !sameImage(img, render("0 0 100 100", "10", "50")) {
		t.Error(`x="10%" y="50%" on a 100x100 viewport differs from x="10" y="50"`)
	}

	// On a 200x100 viewport x="5%" y="50%" lands at (10, 50): x takes the
	// width and y the height. Taking x from the height would put the pen at
	// x=5, and taking y from the width would put it at y=100, off the canvas.
	img = render("0 0 200 100", "5%", "50%")
	if n := countPixels(img); n < 20 {
		t.Fatalf("percent text covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 200 100", "10", "50")) {
		t.Error(`x="5%" y="50%" on a 200x100 viewport differs from x="10" y="50"`)
	}
}

func TestPercentFontSizeGeometry(t *testing.T) {
	// font-size percentages resolve against the inherited font-size, not the
	// viewport: 150% of the default 12 is 18 on any viewport. The glyphs are
	// placed at x=10 y=50 so they stay inside the canvas.
	const body = `<text x="10" y="50" font-size="%s">Hi</text>`
	render := func(vb, size string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, size))
	}

	img := render("0 0 100 100", "150%")
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	if n := countPixels(img); n < 20 {
		t.Fatalf("percent font-size covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 100 100", "18")) {
		t.Error(`font-size="150%" on a 100x100 viewport differs from font-size="18"`)
	}

	// On a 200x100 viewport the percentage still resolves against the
	// font-size: a viewport reference would scale the glyphs by 3 instead of
	// 1.5, changing the image.
	img = render("0 0 200 100", "150%")
	if n := countPixels(img); n < 20 {
		t.Fatalf("percent font-size covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 200 100", "18")) {
		t.Error(`font-size="150%" on a 200x100 viewport differs from font-size="18"`)
	}
}

func TestPercentTextPathGeometry(t *testing.T) {
	// textPath percentages: startOffset takes a fraction of the path's own
	// length, textLength takes the viewport width. Both are checked against
	// the absolute values they must equal, on a path from x=0 to x=100.
	const body = `<text><textPath href="#p" %s>Hi</textPath></text>`
	render := func(vb, attrs string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+
				`<defs><path id="p" d="M0 50H100"/></defs>`+body+`</svg>`, vb, attrs))
	}
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	drawn := func(img image.Image, what string) {
		if n := countPixels(img); n < 20 {
			t.Fatalf("%s covered %d pixels, want glyph pixels", what, n)
		}
	}

	// startOffset="50%" of a 100 long path is 50, the same as startOffset="50".
	// On a 200 wide viewport it is still 50: the path length is the reference,
	// not the viewport. Taking the viewport width would start the run at x=100.
	img := render("0 0 100 100", `startOffset="50%"`)
	drawn(img, "percent startOffset")
	if !sameImage(img, render("0 0 100 100", `startOffset="50"`)) {
		t.Error(`startOffset="50%" differs from startOffset="50"`)
	}
	drawn(render("0 0 200 100", `startOffset="50%"`), "percent startOffset on a 200 wide viewport")
	if !sameImage(render("0 0 200 100", `startOffset="50%"`), render("0 0 200 100", `startOffset="50"`)) {
		t.Error(`startOffset="50%" on a 200x100 viewport differs from startOffset="50"`)
	}

	// textLength="50%" of a 100 wide viewport is 50, the same as
	// textLength="50". On a 200 wide viewport it is 100, which stretches the
	// run further than the absolute 50 does, so the reference is the viewport
	// width and not the path length.
	drawn(render("0 0 100 100", `textLength="50%"`), "percent textLength")
	if !sameImage(render("0 0 100 100", `textLength="50%"`), render("0 0 100 100", `textLength="50"`)) {
		t.Error(`textLength="50%" differs from textLength="50"`)
	}
	drawn(render("0 0 200 100", `textLength="50%"`), "percent textLength on a 200 wide viewport")
	if !sameImage(render("0 0 200 100", `textLength="50%"`), render("0 0 200 100", `textLength="100"`)) {
		t.Error(`textLength="50%" on a 200x100 viewport differs from textLength="100"`)
	}
	if sameImage(render("0 0 200 100", `textLength="50%"`), render("0 0 200 100", `textLength="50"`)) {
		t.Error(`textLength="50%" on a 200x100 viewport still matches textLength="50"`)
	}
}

func TestPercentOpacityGeometry(t *testing.T) {
	// An opacity percentage is a fraction of full opacity, so it takes no
	// viewport dimension as its reference: 50% is 0.5 on any viewport. Taking
	// the viewport width or height instead would scale it by 1 or 2 and clamp
	// it back to fully opaque, so a wrong reference shows up as opaque pixels.
	const (
		filled = `<rect width="100" height="100" fill="black" %s/>`
		// A filled rect hides its own stroke, so stroke-opacity is checked on
		// a stroke wide enough to cover the probe point on its own.
		stroked = `<rect width="100" height="100" fill="none" stroke="black" stroke-width="100" %s/>`
	)
	render := func(vb, body, attrs string) image.Image {
		return drawSVG(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, attrs))
	}
	for _, tc := range []struct {
		name, body, attr string
		p                [2]int
	}{
		{"opacity attr", filled, `opacity="50%"`, [2]int{50, 50}},
		{"opacity style", filled, `style="opacity:50%"`, [2]int{50, 50}},
		{"fill-opacity", filled, `fill-opacity="50%"`, [2]int{50, 50}},
		{"stroke-opacity", stroked, `stroke-opacity="50%"`, [2]int{50, 50}},
	} {
		// Half opacity over black is alpha 127 of 255, so a viewport reference
		// that clamps back to 1 shows up as an opaque pixel here.
		abs := strings.ReplaceAll(tc.attr, "50%", "0.5")
		for _, vb := range []string{"0 0 100 100", "0 0 200 100"} {
			img := render(vb, tc.body, tc.attr)
			if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a == 0 || a == 0xFFFF {
				t.Errorf("%s on %s: pixel %v = %v, want a partly transparent black",
					tc.name, vb, tc.p, img.At(tc.p[0], tc.p[1]))
			}
			if !sameImage(img, render(vb, tc.body, abs)) {
				t.Errorf("%s=%s on %s differs from %s", tc.name, tc.attr, vb, abs)
			}
		}
	}
}

func TestPercentStrokeWidthGeometry(t *testing.T) {
	// A stroke-width percentage is a fraction of the viewport diagonal,
	// sqrt(w^2+h^2)/sqrt(2), not of either side. On a 200x100 viewport the
	// diagonal is 158.114, so 10% is 15.811, where the width would give 20 and
	// the height 10. On a square viewport all three agree, so only the
	// non-square case tells the reference apart.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" stroke-width="%s"/></svg>`
	render := func(vb, w string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, w))
	}
	// The square viewport case passes with a side as the reference too, so it
	// only checks the percentage parses at all.
	if !sameImage(render("0 0 100 100", "10%"), render("0 0 100 100", "10")) {
		t.Errorf(`stroke-width="10%%" on a 100x100 viewport differs from 10`)
	}
	img := render("0 0 200 100", "10%")
	if !sameImage(img, render("0 0 200 100", "15.811388300841895")) {
		t.Errorf(`stroke-width="10%%" on a 200x100 viewport differs from 15.811388300841895`)
	}
	for _, wrong := range []string{"20", "10"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`stroke-width="10%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}
}

func TestPercentStrokeDashGeometry(t *testing.T) {
	// A dash length takes the viewport diagonal, sqrt(w^2+h^2)/sqrt(2), as
	// stroke-width does. On a 200x100 viewport that is 158.114, so 10% is
	// 15.811 where the width would give 20 and the height 10; on a square
	// viewport all three agree. The dash pattern of the drawn line has to be
	// visible for the offset and the array to affect any pixel, so the pattern
	// below is 10 on, 30 off, a period of 40 that no reference multiple hits.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" ` +
		`stroke-dasharray="10 30" stroke-dashoffset="%s"/></svg>`
	render := func(vb, off string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, off))
	}
	// The square viewport case passes with a side as the reference too, so it
	// only checks the percentage parses at all.
	if !sameImage(render("0 0 100 100", "10%"), render("0 0 100 100", "10")) {
		t.Errorf(`stroke-dashoffset="10%%" on a 100x100 viewport differs from 10`)
	}
	img := render("0 0 200 100", "10%")
	if !sameImage(img, render("0 0 200 100", "15.811388300841896")) {
		t.Errorf(`stroke-dashoffset="10%%" on a 200x100 viewport differs from 15.811388300841896`)
	}
	for _, wrong := range []string{"20", "10"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`stroke-dashoffset="10%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}

	// Every entry of an array takes the same diagonal, so 10%,20% on 200x100 is
	// 15.811,31.623 and not the 20,40 the width would give.
	const arraySrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" stroke-dasharray="%s"/></svg>`
	renderArray := func(vb, dash string) image.Image {
		return drawSVG(t, fmt.Sprintf(arraySrc, vb, dash))
	}
	if !sameImage(renderArray("0 0 200 100", "10%,20%"),
		renderArray("0 0 200 100", "15.811388300841896 31.622776601683793")) {
		t.Errorf(`stroke-dasharray="10%%,20%%" on a 200x100 viewport differs from 15.811388300841896 31.622776601683793`)
	}
	if !sameImage(renderArray("0 0 100 100", "10%,20%"), renderArray("0 0 100 100", "10 20")) {
		t.Errorf(`stroke-dasharray="10%%,20%%" on a 100x100 viewport differs from 10 20`)
	}
	img = renderArray("0 0 200 100", "10%,20%")
	for _, wrong := range []string{"20 40", "10 20"} {
		if sameImage(img, renderArray("0 0 200 100", wrong)) {
			t.Errorf(`stroke-dasharray="10%%,20%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}
}

func TestPercentStopOpacityGeometry(t *testing.T) {
	// A stop-opacity percentage is a fraction of full opacity, so it takes no
	// viewport dimension as its reference: 50% is 0.5 on any viewport. Taking
	// the viewport width or height instead would scale it by 1 or 2, and the
	// alpha the gradient applies wraps or clamps to a different value, so a
	// wrong reference shows up as a different pixel.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<defs><linearGradient id="g">` +
		`<stop offset="0" stop-color="red" %s/>` +
		`<stop offset="1" stop-color="blue"/>` +
		`</linearGradient></defs>` +
		`<rect width="100" height="100" fill="url(#g)"/></svg>`
	render := func(vb, stopAttr string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, stopAttr))
	}
	for _, tc := range []struct{ name, attr string }{
		{"stop-opacity attr", `stop-opacity="50%"`},
		{"stop-opacity style", `style="stop-opacity:50%"`},
	} {
		// Half opacity over the red stop is alpha 127 of 255, so a viewport
		// reference that wraps or clamps the alpha shows up as a different
		// pixel here.
		abs := strings.ReplaceAll(tc.attr, "50%", "0.5")
		for _, vb := range []string{"0 0 100 100", "0 0 200 100"} {
			img := render(vb, tc.attr)
			if _, _, _, a := img.At(0, 0).RGBA(); a == 0 || a == 0xFFFF {
				t.Errorf("%s on %s: pixel (0,0) = %v, want a partly transparent red",
					tc.name, vb, img.At(0, 0))
			}
			if !sameImage(img, render(vb, abs)) {
				t.Errorf("%s=%s on %s differs from %s", tc.name, tc.attr, vb, abs)
			}
		}
	}
}

func TestPercentPointsGeometry(t *testing.T) {
	// A point list alternates the two reference dimensions, as its entries do:
	// an x takes the viewport width and a y the viewport height. The scanner
	// reads plain numbers only, so without resolving first a percentage would
	// be read as the number before its sign, silently placing the point at the
	// percentage rather than at the fraction of the reference.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<%s points="%s" fill="black"/></svg>`
	render := func(tag, vb, pts string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, tag, pts))
	}
	// A triangle with its apex at 50%,50%, filled down the left edge.
	for _, tc := range []struct{ tag, vb, absApex, unresolved string }{
		{"polygon", "0 0 100 100", "50,50", "50,50"},
		{"polyline", "0 0 100 100", "50,50", "50,50"},
		{"polygon", "0 0 200 100", "100,50", "50,50"},
		{"polyline", "0 0 200 100", "100,50", "50,50"},
	} {
		img := render(tc.tag, tc.vb, "0,0 50%,50% 0,100")
		// On the square viewport the two references agree, so that case only
		// checks the percentage is resolved at all rather than dropped.
		if !sameImage(img, render(tc.tag, tc.vb, "0,0 "+tc.absApex+" 0,100")) {
			t.Errorf("%s points 50%%,50%% on %s differs from the resolved %s",
				tc.tag, tc.vb, tc.absApex)
		}
		// Dropping the percent signs would leave the apex at 50,50, which on
		// the 200x100 viewport is half of where it belongs.
		if tc.vb == "0 0 200 100" && sameImage(img, render(tc.tag, tc.vb, "0,0 "+tc.unresolved+" 0,100")) {
			t.Errorf("%s points 50%%,50%% on %s matches the unresolved %s",
				tc.tag, tc.vb, tc.unresolved)
		}
	}

	// The alternating reference is only visible when the two dimensions
	// differ: on a 200x100 viewport a point at 25%,75% is x=50 and y=75,
	// where taking both from the width would give y=150 and taking both from
	// the height would give x=25.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<polygon points="0,0 %s 0,100" fill="black"/></svg>`
	erender := func(pts string) image.Image {
		return drawSVG(t, fmt.Sprintf(esrc, pts))
	}
	// A filled triangle whose apex is the probe: (50,75) is inside it, while
	// (25,75) and (150,75) sit outside on either side.
	img := erender("25%,75%")
	for _, p := range [][2]int{{10, 50}, {20, 60}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	if !sameImage(img, erender("50,75")) {
		t.Errorf(`points="25%%,75%%" on a 200x100 viewport differs from 50,75`)
	}
	for _, wrong := range []string{"25,75", "50,150"} {
		if sameImage(img, erender(wrong)) {
			t.Errorf(`points="25%%,75%%" on a 200x100 viewport matches the %s point`, wrong)
		}
	}

	// A mixed list advances the reference on every entry, not only on the
	// percentage ones: 10,20% 30%,40 on 200x100 is 10,20 60,40. Advancing
	// only on percentages would give 10,40 30,40.
	mixed := erender("10,20% 30%,40")
	if !sameImage(mixed, erender("10,20 60,40")) {
		t.Errorf(`points="10,20%% 30%%,40" on a 200x100 viewport differs from 10,20 60,40`)
	}
	if sameImage(mixed, erender("10,40 30,40")) {
		t.Errorf(`points="10,20%% 30%%,40" on a 200x100 viewport matches the misaligned 10,40 30,40`)
	}
}

func TestPercentNestedViewportRestore(t *testing.T) {
	// A nested <svg> replaces the ViewBox for its children and restores the
	// parent's when it ends. The first child must not restore it early, and a
	// sibling after </svg> must see the parent viewport again.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<svg x="0" y="0" width="100" height="100" viewBox="0 0 100 100">` +
		`<rect width="10" height="10"/>` +
		`<rect x="50%" y="0" width="10" height="10"/>` +
		`</svg>` +
		`<rect x="50%" y="50" width="10" height="10"/>` +
		`</svg>`
	img := drawSVG(t, src)
	// The second nested child is at x=50 of the nested 100 wide viewport.
	if _, _, _, a := img.At(55, 5).RGBA(); a != 0xFFFF {
		t.Errorf("nested second child at (55,5) should be filled, got %v", img.At(55, 5))
	}
	// The sibling after </svg> is at x=100 of the root 200 wide viewport.
	if _, _, _, a := img.At(105, 55).RGBA(); a != 0xFFFF {
		t.Errorf("sibling after </svg> at (105,55) should be filled, got %v", img.At(105, 55))
	}
	// Restoring early would put the second nested child at x=100, and failing
	// to restore would put the sibling at x=50.
	if _, _, _, a := img.At(105, 5).RGBA(); a != 0 {
		t.Errorf("pixel (105,5) should be empty, got %v", img.At(105, 5))
	}
	if _, _, _, a := img.At(55, 55).RGBA(); a != 0 {
		t.Errorf("pixel (55,55) should be empty, got %v", img.At(55, 55))
	}
}

func TestPercentTransformGeometry(t *testing.T) {
	// A translate percentage takes the viewport width for x and its height for
	// y, as the other lengths do. On a 200x100 viewport translate(10%,20%) is
	// translate(20,20), not translate(10,20) or translate(20,40).
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<g transform="translate(%s)"><rect width="10" height="10"/></g></svg>`
	render := func(vb, tr string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, tr))
	}
	img := render("0 0 200 100", "10%,20%")
	if !sameImage(img, render("0 0 200 100", "20,20")) {
		t.Errorf(`translate(10%%,20%%) on a 200x100 viewport differs from translate(20,20)`)
	}
	for _, wrong := range []string{"10,20", "20,40"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`translate(10%%,20%%) on a 200x100 viewport matches translate(%s)`, wrong)
		}
	}

	// gradientTransform goes through the same parser. User space units and a
	// diagonal gradient keep the translation visible instead of clamping.
	const gsrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<defs><linearGradient id="g" gradientUnits="userSpaceOnUse"` +
		` x1="0" y1="0" x2="100" y2="100" gradientTransform="translate(%s)">` +
		`<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>` +
		`</linearGradient></defs>` +
		`<rect width="100" height="100" fill="url(#g)"/></svg>`
	grender := func(vb, tr string) image.Image {
		return drawSVG(t, fmt.Sprintf(gsrc, vb, tr))
	}
	gimg := grender("0 0 200 100", "10%,20%")
	if !sameImage(gimg, grender("0 0 200 100", "20,20")) {
		t.Errorf(`gradientTransform translate(10%%,20%%) on a 200x100 viewport differs from translate(20,20)`)
	}
	for _, wrong := range []string{"10,20", "20,40"} {
		if sameImage(gimg, grender("0 0 200 100", wrong)) {
			t.Errorf(`gradientTransform translate(10%%,20%%) on a 200x100 viewport matches translate(%s)`, wrong)
		}
	}
}

func TestPercentTextDxDyGeometry(t *testing.T) {
	// dx takes the viewport width and dy its height. On a 200x100 viewport
	// dx="10%" dy="20%" is dx="20" dy="20", not dx="10" dy="40".
	const body = `<text x="10" y="50" dx="%s" dy="%s" font-size="20">Hi</text>`
	render := func(vb, dx, dy string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, dx, dy))
	}
	img := render("0 0 200 100", "10%", "20%")
	if !sameImage(img, render("0 0 200 100", "20", "20")) {
		t.Errorf(`dx="10%%" dy="20%%" on a 200x100 viewport differs from dx="20" dy="20"`)
	}
	for _, wrong := range []struct{ dx, dy string }{{"10", "20"}, {"20", "40"}} {
		if sameImage(img, render("0 0 200 100", wrong.dx, wrong.dy)) {
			t.Errorf(`dx="10%%" dy="20%%" on a 200x100 viewport matches dx=%q dy=%q`,
				wrong.dx, wrong.dy)
		}
	}
}

func TestPercentNumberListRejectsPercent(t *testing.T) {
	// A percentage must be resolved by the caller, never read as the number
	// before its sign.
	var pc PathCursor
	if err := pc.GetPoints("10%,20%"); err == nil {
		t.Error("GetPoints accepted a percentage")
	}
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` +
		`<path d="M0 0L50% 50%"/></svg>`
	if _, err := ReadIconStream(strings.NewReader(src), StrictErrorMode); err == nil {
		t.Error("path data percentage was accepted")
	}
}

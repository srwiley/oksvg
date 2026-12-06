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
		"restartAlt", "musicScore", "fourty4",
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

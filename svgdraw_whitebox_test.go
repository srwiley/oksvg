// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
package oksvg

import (
	"image/color"
	"strings"
	"testing"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// TestSVGStartTagEnd covers the offset helper behind EmbedTinyFont.
func TestSVGStartTagEnd(t *testing.T) {
	// The offset lands just past the '>' that closes the opening tag.
	const doc = `<svg viewBox="0 0 1 1"><rect/></svg>`
	off, err := svgStartTagEnd([]byte(doc))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := doc[:off]; got != `<svg viewBox="0 0 1 1">` {
		t.Errorf("offset %d splits at %q", off, got)
	}

	if _, err := svgStartTagEnd([]byte(`<<<`)); err == nil {
		t.Error("expected an error for malformed XML")
	}
	if _, err := svgStartTagEnd([]byte(`<html></html>`)); err == nil {
		t.Error("expected an error for a non-svg root element")
	}
}

// TestTinyFontEndTags checks that </tiny-font> and </glyph> clear the parser
// state, so later glyphs, contours and points do not leak into the previous
// declaration or glyph.
func TestTinyFontEndTags(t *testing.T) {
	const doc = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<tiny-font name="x" units-per-em="2048">` +
		`<glyph name="A" code="65" width="100">` +
		`<contour><pt x="0" y="0" on="1"/></contour>` +
		`</glyph>` +
		`<contour><pt x="9" y="9" on="1"/></contour>` +
		`</tiny-font>` +
		`<glyph name="B" code="66" width="200"/>` +
		`</svg>`
	c := NewIconCursor()
	if _, err := c.ReadIconStream(strings.NewReader(doc), StrictErrorMode); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.fonts) != 1 {
		t.Fatalf("got %d fonts, want 1", len(c.fonts))
	}
	if _, ok := c.fonts[0].GlyphTable["B"]; ok {
		t.Error("glyph after </tiny-font> leaked into the tiny-font")
	}
	if got := len(c.fonts[0].GlyphTable["A"].Contours); got != 1 {
		t.Errorf("contour after </glyph> leaked into glyph A: got %d contours, want 1", got)
	}
}

// TestSVGPathData covers the path data writer behind CompileSVG.
func TestSVGPathData(t *testing.T) {
	p := rasterx.Path{
		fixed.Int26_6(rasterx.PathMoveTo), 64, 128,
		fixed.Int26_6(rasterx.PathLineTo), 192, 256,
		fixed.Int26_6(rasterx.PathQuadTo), 64, 64, 128, 128,
		fixed.Int26_6(rasterx.PathCubicTo), 64, 64, 128, 128, 192, 192,
		fixed.Int26_6(rasterx.PathClose),
	}
	const want = "M1,2 L3,4 Q1,1,2,2 C1,1,2,2,3,3 Z"
	if got := svgPathData(p); got != want {
		t.Errorf("svgPathData = %q, want %q", got, want)
	}

	// A 26.6 value of 1 is 1/64, which must round-trip exactly.
	frac := rasterx.Path{fixed.Int26_6(rasterx.PathMoveTo), 1, -1}
	if got := svgPathData(frac); got != "M0.015625,-0.015625" {
		t.Errorf("svgPathData = %q, want %q", got, "M0.015625,-0.015625")
	}
}

func TestReadFloat(t *testing.T) {
	c := new(PathCursor)

	fStr := "23.4.56"
	c.ReadFloat(fStr)
	if len(c.points) != 2 || c.points[0] != 23.4 || c.points[1] != 0.56 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil

	fStr = "23.4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.4 {
		t.Error("read float failed", fStr)
	}
	c.points = nil

	fStr = "23"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.0 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = ".4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 0.4 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = "23.4.56.67.32"
	c.ReadFloat(fStr)
	if len(c.points) != 4 || c.points[0] != 23.4 || c.points[1] != 0.56 ||
		c.points[2] != 0.67 || c.points[3] != 0.32 {
		t.Error("read float failed", fStr, c.points)
	}

}

// TestParseColorValuePercent covers percentage components in rgb() colors.
// Percentages are floating point numbers per the SVG specification, so a
// value such as 50.5% must parse rather than fail on the decimal point.
func TestParseColorValuePercent(t *testing.T) {
	tests := []struct {
		in   string
		want uint8
	}{
		{"0%", 0},
		{"50.5%", 128},
		{"12.5%", 31},
		{"100%", 255},
		{"128", 128},
		{"300", 255},
	}
	for _, tc := range tests {
		got, err := parseColorValue(tc.in)
		if err != nil {
			t.Errorf("parseColorValue(%q) returned error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseColorValue(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	if _, err := parseColorValue("abc%"); err == nil {
		t.Error("parseColorValue(\"abc%\") returned no error")
	}
}

func TestPathCursorScientificNotation(t *testing.T) {
	pointCases := []struct {
		in   string
		want []float64
	}{
		{"1e-2,20", []float64{0.01, 20}},
		{"1E-2,20", []float64{0.01, 20}},
		{"1e+2,20", []float64{100, 20}},
		{"1E+2,-3E-1", []float64{100, -0.3}},
		{"+10,+20", []float64{10, 20}},
		{"1e+2+3E-1", []float64{100, 0.3}},
	}
	for _, tc := range pointCases {
		c := new(PathCursor)
		if err := c.GetPoints(tc.in); err != nil {
			t.Errorf("GetPoints(%q) returned error: %v", tc.in, err)
			continue
		}
		if len(c.points) != len(tc.want) {
			t.Errorf("GetPoints(%q) = %v, want %v", tc.in, c.points, tc.want)
			continue
		}
		for i := range tc.want {
			if c.points[i] != tc.want[i] {
				t.Errorf("GetPoints(%q)[%d] = %v, want %v", tc.in, i, c.points[i], tc.want[i])
			}
		}
	}

	pathCases := []string{
		"M1E-2,20 L1e+2,20 L2E+1,-3E-1 Z",
		"M+10,+20 L1E2,3E+1",
	}
	for _, d := range pathCases {
		c := new(PathCursor)
		if err := c.CompilePath(d); err != nil {
			t.Errorf("CompilePath(%q) returned error: %v", d, err)
		}
	}
}

func TestMalformedClassFillKeepsTheInheritedFill(t *testing.T) {
	// The class rule's colour is malformed, so the rect keeps the fill of its group.
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
<style>.c { fill: rgb(1,2) }</style>
<g fill="red"><rect class="c" width="5" height="5"/></g></svg>`
	icon, err := ReadIconStream(strings.NewReader(src), StrictErrorMode)
	if err != nil {
		t.Fatal(err)
	}
	want := color.NRGBA{255, 0, 0, 255}
	if got := icon.SVGPaths[0].fillerColor; got != want {
		t.Errorf("fill %v, want the inherited %v", got, want)
	}
}

func TestMalformedStopColorBeforeAnotherPropertyIsAnError(t *testing.T) {
	// The stop-opacity after the malformed stop-color must not hide its error.
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">
<defs><linearGradient id="g"><stop offset="0" style="stop-color:rgb(1,2);stop-opacity:0.5"/></linearGradient></defs>
<rect fill="url(#g)" width="5" height="5"/></svg>`
	if _, err := ReadIconStream(strings.NewReader(src), StrictErrorMode); err == nil {
		t.Error("no error for a malformed stop-color followed by stop-opacity")
	}
}

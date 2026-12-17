// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
//
// White-box tests: the package's own helpers, exercised from inside oksvg.
package oksvg

import (
	"image/color"
	"math"
	"os"
	"strings"
	"testing"
)

// TestTextWidthKerning checks that textWidth applies the font's kern pairs,
// so a <textArea> box is measured the way the pen advances.
func TestTextWidthKerning(t *testing.T) {
	file, err := os.Open("testdata/testfonts/luxirr.ttx")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	font, err := ParseTTX(file)
	if err != nil {
		t.Fatal(err)
	}
	gA, okA := font.GlyphForRune('A')
	gC, okC := font.GlyphForRune('C')
	if !okA || !okC {
		t.Fatalf("luxirr lacks glyphs for A (%v) or C (%v)", okA, okC)
	}
	k, ok := font.KernTable[gA.Name+":"+gC.Name]
	if !ok {
		t.Fatalf("luxirr has no %s:%s kern pair", gA.Name, gC.Name)
	}

	c := NewIconCursor()
	c.SetFonts([]Ttx{font})
	scale := 16.0 * fontScale
	plain := c.textWidth("AC", scale, 0, false, 0)
	kerned := c.textWidth("AC", scale, 0, true, 0)
	if want := plain + float64(k)/64*scale; math.Abs(kerned-want) > 1e-9 {
		t.Errorf("textWidth(AC, kerning) = %.6f, want %.6f", kerned, want)
	}
	if kerned >= plain {
		t.Errorf("kern pair %d did not narrow the measured text", k)
	}
}

// TestTextWidthMissingGlyphResetsKerning checks that a missing glyph breaks
// the kern pair, matching how drawTextRun advances the pen.
func TestTextWidthMissingGlyphResetsKerning(t *testing.T) {
	file, err := os.Open("testdata/testfonts/luxirr.ttx")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	font, err := ParseTTX(file)
	if err != nil {
		t.Fatal(err)
	}
	c := NewIconCursor()
	c.SetFonts([]Ttx{font})
	scale := 16.0 * fontScale
	gA, okA := font.GlyphForRune('A')
	gC, okC := font.GlyphForRune('C')
	if !okA || !okC {
		t.Fatalf("luxirr lacks glyphs for A (%v) or C (%v)", okA, okC)
	}
	if _, ok := font.KernTable[gA.Name+":"+gC.Name]; !ok {
		t.Fatalf("luxirr has no %s:%s kern pair", gA.Name, gC.Name)
	}
	missing := rune(0xE000)
	if _, ok := font.GlyphForRune(missing); ok {
		t.Fatalf("luxirr unexpectedly has a glyph for %U", missing)
	}
	s := "A" + string(missing) + "C"
	plain := c.textWidth(s, scale, 0, false, 0)
	kerned := c.textWidth(s, scale, 0, true, 0)
	if math.Abs(kerned-plain) > 1e-9 {
		t.Errorf("textWidth(%q, kerning) = %.6f, want %.6f; missing glyph must reset kerning",
			s, kerned, plain)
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

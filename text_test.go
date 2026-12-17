// Copyright 2026 The oksvg Authors. All rights reserved.
//
// Text layout: the attributes that move the pen, the textArea box, and the
// guards around a missing or malformed font.
package oksvg_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

// textInk renders an SVG with the text font set and measures its ink.
func textInk(t *testing.T, svg string) inkBox {
	t.Helper()
	return ink(drawSVG(t, svg, textFonts(t)...))
}

// TestTextAttributes covers rotate, dx and dy, singly and as a list per glyph,
// and their combinations.
func TestTextAttributes(t *testing.T) {
	testCases := []struct {
		name string
		attr string
	}{
		{"single rotate", `rotate="45"`},
		{"rotate list", `rotate="0 15 30 45"`},
		{"rotate list shorter than the text", `rotate="0 15">Testing`},
		{"single dx", `dx="5"`},
		{"dx list", `dx="0 5 10 15"`},
		{"dx list shorter than the text", `dx="1 2">Testing`},
		{"dy list", `dy="0 5 10 15"`},
		{"all three", `dx="1 2 3 4" dy="5 6 7 8" rotate="0 10 20 30"`},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svg := `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
				`<text x="10" y="50" font-size="20" ` + tc.attr + `>Test</text></svg>`
			c := NewIconCursor()
			c.SetFonts(textFonts(t))
			icon, err := c.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(icon.SVGPaths) != 1 {
				t.Errorf("expected 1 path, got %d", len(icon.SVGPaths))
			}
		})
	}
}

// TestTextWithoutFonts covers the guard that skips text layout when no font has
// been registered, and the error returned for a malformed font-size.
func TestTextWithoutFonts(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="50" font-size="20">Test</text></svg>`

	c := NewIconCursor()
	icon, err := c.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) != 0 {
		t.Errorf("expected no paths without fonts, got %d", len(icon.SVGPaths))
	}

	c.SetFonts(textFonts(t))
	bad := strings.Replace(svg, `font-size="20"`, `font-size="huge"`, 1)
	if _, err := c.ReadIconStream(strings.NewReader(bad), StrictErrorMode); err == nil {
		t.Error("expected an error for a malformed font-size")
	}
}

// TestTextAreaRendered is a regression test for <textArea>. The public
// ReadIconStream path used to drop the element entirely, so an icon with a
// textArea rendered without it while CompileSVG rendered it fine.
func TestTextAreaRendered(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12">Hello</textArea></svg>`
	c := NewIconCursor()
	c.SetFonts(textFonts(t))
	icon, err := c.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) == 0 {
		t.Error("textArea produced no paths")
	}
}

// TestTextAreaAlign checks that text-align moves the ink: start hugs the
// left edge, center splits the slack, end hugs the right. Values are
// case-insensitive, as textPathF's side and method already were.
func TestTextAreaAlign(t *testing.T) {
	const box = `<svg viewBox="0 0 300 60" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="20" y="30" width="260" font-size="16" text-align="%s">Hello World</textArea></svg>`
	render := func(align string) inkBox {
		b := textInk(t, fmt.Sprintf(box, align))
		if b.n == 0 {
			t.Errorf("text-align=%q drew no ink", align)
		}
		return b
	}
	start, center, end := render("start"), render("center"), render("end")
	if !(start.minX < center.minX && center.minX < end.minX) {
		t.Errorf("want start < center < end ink, got %.1f, %.1f, %.1f",
			start.minX, center.minX, end.minX)
	}
	if mid := (start.minX + end.minX) / 2; math.Abs(center.minX-mid) > 1 {
		t.Errorf("center ink %.1f is not midway between %.1f and %.1f",
			center.minX, start.minX, end.minX)
	}
	for _, tc := range []struct{ in, want string }{
		{"CENTER", "center"}, {"End", "end"},
	} {
		got, base := render(tc.in), center
		if tc.want == "end" {
			base = end
		}
		if math.Abs(got.minX-base.minX) > 1 {
			t.Errorf("text-align=%s ink %.1f differs from %s %.1f",
				tc.in, got.minX, tc.want, base.minX)
		}
	}
}

// TestTextAreaPercentLength checks that x, y, width and height resolve
// percentages against the viewport instead of erroring out.
func TestTextAreaPercentLength(t *testing.T) {
	testCases := []struct {
		name string
		abs  [4]string // x, y, width, height as absolute lengths
		pct  [4]string // the same box as percentages
	}{
		{"all percent", [4]string{"20", "30", "120", "60"}, [4]string{"10%", "30%", "60%", "60%"}},
		{"width percent only", [4]string{"20", "30", "60", "60"}, [4]string{"20", "30", "30%", "60"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			const box = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
				`<textArea x="%s" y="%s" width="%s" height="%s" font-size="12">Hello World</textArea></svg>`
			a := textInk(t, fmt.Sprintf(box, tc.abs[0], tc.abs[1], tc.abs[2], tc.abs[3]))
			p := textInk(t, fmt.Sprintf(box, tc.pct[0], tc.pct[1], tc.pct[2], tc.pct[3]))
			if a.n == 0 || p.n == 0 {
				t.Fatalf("ink: abs=%d pct=%d", a.n, p.n)
			}
			for _, d := range []float64{
				math.Abs(a.minX - p.minX), math.Abs(a.minY - p.minY),
				math.Abs(a.maxX - p.maxX), math.Abs(a.maxY - p.maxY),
			} {
				if d > 0.5 {
					t.Errorf("percent box ink differs from absolute by %.1f", d)
					break
				}
			}
		})
	}
}

// TestTextAreaClip checks that a word too long for the box is cut at the
// right edge rather than overhanging it.
func TestTextAreaClip(t *testing.T) {
	const svg = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="20" y="30" width="90" font-size="14">Antidisestablishmentarianism</textArea></svg>`
	b := textInk(t, svg)
	if b.n == 0 {
		t.Fatal("clipped textArea drew no ink")
	}
	if b.maxX > 20+90+0.5 {
		t.Errorf("ink extends to %.1f, past the box edge at 110", b.maxX)
	}
}

// TestTextAreaLineHeight checks that line-height spaces the wrapped lines:
// a bare number is a multiple of the font-size and a percentage the same
// multiple, with normal the same as the default.
func TestTextAreaLineHeight(t *testing.T) {
	const box = `<svg viewBox="0 0 200 80" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="60" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		b := textInk(t, fmt.Sprintf(box, attr))
		if b.n == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return b.maxY
	}
	def, normal := maxY(""), maxY(`line-height="normal"`)
	half, oneFive := maxY(`line-height="0.5"`), maxY(`line-height="1.5"`)
	pctFive, two := maxY(`line-height="150%"`), maxY(`line-height="2"`)
	if math.Abs(normal-def) > 0.5 {
		t.Errorf("line-height=normal ink %.1f differs from the default %.1f", normal, def)
	}
	if !(half < normal && normal < oneFive && oneFive < two) {
		t.Errorf("want 0.5 < normal < 1.5 < 2 ink bottoms, got %.1f, %.1f, %.1f, %.1f",
			half, normal, oneFive, two)
	}
	if math.Abs(oneFive-pctFive) > 0.5 {
		t.Errorf("line-height=150%% ink %.1f differs from 1.5 %.1f", pctFive, oneFive)
	}
}

// TestTextAreaLineHeightLength checks that a line-height with a unit is an
// absolute length in user units, not a multiple of the font-size, that em is
// a multiple, and that line-height works through style and inheritance.
func TestTextAreaLineHeightLength(t *testing.T) {
	const box = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="100" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		b := textInk(t, fmt.Sprintf(box, attr))
		if b.n == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return b.maxY
	}
	abs, two := maxY(`line-height="24px"`), maxY(`line-height="2"`)
	if math.Abs(abs-two) > 0.5 {
		t.Errorf("line-height=24px ink %.1f differs from 2 (%.1f)", abs, two)
	}
	em, oneFive := maxY(`line-height="1.5em"`), maxY(`line-height="1.5"`)
	if math.Abs(em-oneFive) > 0.5 {
		t.Errorf("line-height=1.5em ink %.1f differs from 1.5 (%.1f)", em, oneFive)
	}
	style := maxY(`style="line-height:1.5"`)
	if math.Abs(style-oneFive) > 0.5 {
		t.Errorf("style line-height ink %.1f differs from attribute %.1f", style, oneFive)
	}
	const inherit = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<g line-height="1.5"><textArea x="10" y="20" width="180" height="100" font-size="12">` +
		`Alpha<tbreak/>Beta</textArea></g></svg>`
	inherited := textInk(t, inherit)
	if inherited.n == 0 {
		t.Error("inherited line-height drew no ink")
	}
	if math.Abs(inherited.maxY-oneFive) > 0.5 {
		t.Errorf("inherited line-height ink %.1f differs from attribute %.1f", inherited.maxY, oneFive)
	}
	const bad = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12" line-height="-1">Hi</textArea></svg>`
	c := NewIconCursor()
	c.SetFonts(textFonts(t))
	if _, err := c.ReadIconStream(strings.NewReader(bad), StrictErrorMode); err == nil {
		t.Error("expected an error for a negative line-height")
	}
}

// TestTextAreaTopLeftOrigin checks that x and y are the top-left corner of
// the textArea region, as SVG Tiny 1.2 specifies, so the first line's ink
// starts below y rather than with its baseline on y.
func TestTextAreaTopLeftOrigin(t *testing.T) {
	const svg = `<svg viewBox="0 0 200 80" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" font-size="20">Alpha</textArea></svg>`
	b := textInk(t, svg)
	if b.n == 0 {
		t.Fatal("textArea drew no ink")
	}
	if b.minY < 20 {
		t.Errorf("textArea ink starts at y=%.1f, above the region top at 20", b.minY)
	}
}

// TestTextAreaHeightClipsLineBox checks that height clips whole line boxes,
// as SVG Tiny 1.2 specifies: a line whose line box extends past the bottom of
// the region is not rendered, even when its baseline is inside the region.
func TestTextAreaHeightClipsLineBox(t *testing.T) {
	// line-increment 20 with height 20 fits exactly one line.
	const oneLine = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="20" font-size="12" line-increment="20">` +
		`Alpha<tbreak/>Beta</textArea></svg>`
	b := textInk(t, oneLine)
	if b.n == 0 {
		t.Fatal("first line drew no ink")
	}
	if b.maxY > 20+20+0.5 {
		t.Errorf("second line rendered past the box bottom: ink bottom %.1f", b.maxY)
	}
	// A height shorter than the first line box renders no line at all, even
	// though the baseline would fall inside the region.
	const noLine = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="18" font-size="12" line-increment="20">` +
		`Alpha</textArea></svg>`
	if b := textInk(t, noLine); b.n != 0 {
		t.Errorf("line whose line box overflows the region rendered %d ink pixels", b.n)
	}
}

// TestTextAreaLineIncrement checks the SVG Tiny 1.2 line-increment property:
// a number is the line box size in user units, auto is 1.1 times the
// font-size, and the property inherits and works through style.
func TestTextAreaLineIncrement(t *testing.T) {
	const box = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="100" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		b := textInk(t, fmt.Sprintf(box, attr))
		if b.n == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return b.maxY
	}
	auto, explicitAuto := maxY(""), maxY(`line-increment="auto"`)
	if math.Abs(auto-explicitAuto) > 0.5 {
		t.Errorf("line-increment=auto ink %.1f differs from default %.1f", explicitAuto, auto)
	}
	if want := maxY(`line-height="1.1"`); math.Abs(auto-want) > 0.5 {
		t.Errorf("auto line-increment ink %.1f differs from 1.1 (%.1f)", auto, want)
	}
	if num, lh := maxY(`line-increment="30"`), maxY(`line-height="30px"`); math.Abs(num-lh) > 0.5 {
		t.Errorf("line-increment=30 ink %.1f differs from 30px (%.1f)", num, lh)
	}
	if style, attr := maxY(`style="line-increment:30"`), maxY(`line-increment="30"`); math.Abs(style-attr) > 0.5 {
		t.Errorf("style line-increment ink %.1f differs from attribute %.1f", style, attr)
	}
	const inherit = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<g line-increment="30"><textArea x="10" y="20" width="180" height="100" font-size="12">` +
		`Alpha<tbreak/>Beta</textArea></g></svg>`
	inherited := textInk(t, inherit)
	if inherited.n == 0 {
		t.Error("inherited line-increment drew no ink")
	}
	if attr := maxY(`line-increment="30"`); math.Abs(inherited.maxY-attr) > 0.5 {
		t.Errorf("inherited line-increment ink %.1f differs from attribute %.1f", inherited.maxY, attr)
	}
	const inheritKeyword = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<g line-increment="30"><textArea x="10" y="20" width="180" height="100" font-size="12" ` +
		`line-increment="inherit">Alpha<tbreak/>Beta</textArea></g></svg>`
	keyword := textInk(t, inheritKeyword)
	if keyword.n == 0 {
		t.Error("line-increment=inherit drew no ink")
	}
	if attr := maxY(`line-increment="30"`); math.Abs(keyword.maxY-attr) > 0.5 {
		t.Errorf("line-increment=inherit ink %.1f differs from attribute %.1f", keyword.maxY, attr)
	}
	const bad = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12" line-increment="-1">Hi</textArea></svg>`
	c := NewIconCursor()
	c.SetFonts(textFonts(t))
	if _, err := c.ReadIconStream(strings.NewReader(bad), StrictErrorMode); err == nil {
		t.Error("expected an error for a negative line-increment")
	}
}

// TestSVGText renders the text icons and saves the result beside the tests.
func TestSVGText(t *testing.T) {
	fonts := testFonts(t)
	for _, name := range []string{
		"SimpleText", "multiFont", "simpleTspan", "textArea",
		"plato", "plato-left", "plato-right", "plato-justify",
	} {
		saveIcon(t, "testdata/testIcons/"+name+".svg", fonts...)
	}
}

// TestTextWhitespaceOnlyTspan checks that a <tspan> holding only white space
// collapses to a single space, matching a literal space between the spans.
func TestTextWhitespaceOnlyTspan(t *testing.T) {
	const box = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="30" font-size="20">%s</text></svg>`
	want := textInk(t, fmt.Sprintf(box, "A B"))
	space := textInk(t, fmt.Sprintf(box, `<tspan>A</tspan><tspan> </tspan><tspan>B</tspan>`))
	sibling := textInk(t, fmt.Sprintf(box, `<tspan>A</tspan> <tspan>B</tspan>`))
	if want.n == 0 || space.n == 0 || sibling.n == 0 {
		t.Fatal("text drew no ink")
	}
	if math.Abs(space.maxX-want.maxX) > 0.5 {
		t.Errorf("whitespace-only tspan ink right edge %.1f differs from A B %.1f",
			space.maxX, want.maxX)
	}
	if math.Abs(sibling.maxX-want.maxX) > 0.5 {
		t.Errorf("space between tspans ink right edge %.1f differs from A B %.1f",
			sibling.maxX, want.maxX)
	}
}

// TestTextSpacePreserve checks that xml:space="preserve" keeps a run of
// white space, advancing the pen further than the collapsed default.
func TestTextSpacePreserve(t *testing.T) {
	const box = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="30" font-size="20"%s>A   B</text></svg>`
	def, pre := textInk(t, fmt.Sprintf(box, "")), textInk(t, fmt.Sprintf(box, ` xml:space="preserve"`))
	if def.n == 0 || pre.n == 0 {
		t.Fatal("text drew no ink")
	}
	if pre.maxX-def.maxX < 1 {
		t.Errorf("xml:space=preserve ink right edge %.1f does not exceed the default %.1f",
			pre.maxX, def.maxX)
	}
}

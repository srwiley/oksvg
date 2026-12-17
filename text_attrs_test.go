package oksvg

import (
	"fmt"
	"image"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/srwiley/rasterx"
)

func TestTextRotateAttribute(t *testing.T) {
	fonts := loadTestFonts()

	testCases := []struct {
		name   string
		svg    string
		want   int
		hasErr bool
	}{
		{
			name: "Single rotate value",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="45">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple rotate values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="0 15 30 45">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple rotate with more chars than values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="0 15">Testing</text></svg>`,
			want: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts(fonts)

			icon, err := cursor.ReadIconStream(strings.NewReader(tc.svg), WarnErrorMode)
			if err != nil && !tc.hasErr {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(icon.SVGPaths) != tc.want {
				t.Errorf("expected %d path(s), got %d", tc.want, len(icon.SVGPaths))
			}
		})
	}
}

func TestTextDxDyAttributes(t *testing.T) {
	fonts := loadTestFonts()

	testCases := []struct {
		name   string
		svg    string
		want   int
		hasErr bool
	}{
		{
			name: "Single dx value",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="5">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dx values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="0 5 10 15">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dx with reuse",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="1 2">Testing</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dy values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dy="0 5 10 15">Test</text></svg>`,
			want: 1,
		},
		{
			name: "All attributes together",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="1 2 3 4" dy="5 6 7 8" rotate="0 10 20 30">Test</text></svg>`,
			want: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts(fonts)

			icon, err := cursor.ReadIconStream(strings.NewReader(tc.svg), WarnErrorMode)
			if err != nil && !tc.hasErr {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(icon.SVGPaths) != tc.want {
				t.Errorf("expected %d path(s), got %d", tc.want, len(icon.SVGPaths))
			}
		})
	}
}

// TestTextWithoutFonts covers the guard that skips text layout when no font
// has been registered, and the error returned for a malformed font-size.
func TestTextWithoutFonts(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="50" font-size="20">Test</text></svg>`

	cursor := NewIconCursor()
	icon, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) != 0 {
		t.Errorf("expected no paths without fonts, got %d", len(icon.SVGPaths))
	}
}

func TestTextMalformedFontSize(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="50" font-size="huge">Test</text></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(loadTestFonts())
	if _, err := cursor.ReadIconStream(strings.NewReader(svg), StrictErrorMode); err == nil {
		t.Error("expected an error for a malformed font-size")
	}
}

// TestTextAreaRendered is a regression test for <textArea>. The public
// ReadIconStream path used to drop the element entirely, so an icon with a
// textArea rendered without it while CompileSVG rendered it fine.
func TestTextAreaRendered(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12">Hello</textArea></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(loadTestFonts())
	icon, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) == 0 {
		t.Error("textArea produced no paths")
	}
}

// inkBounds rasterizes the icon and returns the bounding box of its ink in
// user units, along with the number of inked pixels.
func inkBounds(icon *SvgIcon) (minX, minY, maxX, maxY float64, ink int) {
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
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

// renderText parses an SVG with the given fonts and returns the ink bounds
// of the result.
func renderText(t *testing.T, fonts []Ttx, svg string) (minX, minY, maxX, maxY float64, ink int) {
	t.Helper()
	c := NewIconCursor()
	c.SetFonts(fonts)
	icon, err := c.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return inkBounds(icon)
}

// TestTextAreaAlign checks that text-align moves the ink: start hugs the
// left edge, center splits the slack, end hugs the right. Values are
// case-insensitive, as textPathF's side and method already were.
func TestTextAreaAlign(t *testing.T) {
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 300 60" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="20" y="30" width="260" font-size="16" text-align="%s">Hello World</textArea></svg>`
	render := func(align string) float64 {
		minX, _, _, _, ink := renderText(t, fonts, fmt.Sprintf(box, align))
		if ink == 0 {
			t.Errorf("text-align=%q drew no ink", align)
		}
		return minX
	}
	start, center, end := render("start"), render("center"), render("end")
	if !(start < center && center < end) {
		t.Errorf("want start < center < end ink, got %.1f, %.1f, %.1f", start, center, end)
	}
	if mid := (start + end) / 2; math.Abs(center-mid) > 1 {
		t.Errorf("center ink %.1f is not midway between %.1f and %.1f", center, start, end)
	}
	if up := render("CENTER"); math.Abs(up-center) > 1 {
		t.Errorf("text-align=CENTER ink %.1f differs from center %.1f", up, center)
	}
	if up := render("End"); math.Abs(up-end) > 1 {
		t.Errorf("text-align=End ink %.1f differs from end %.1f", up, end)
	}
}

// TestTextAreaPercentLength checks that x, y, width and height resolve
// percentages against the viewport instead of erroring out.
func TestTextAreaPercentLength(t *testing.T) {
	fonts := loadTestFonts()
	testCases := []struct {
		name string
		abs  [4]string // x, y, width, height as absolute lengths
		pct  [4]string // the same box as percentages
	}{
		{
			name: "all percent",
			abs:  [4]string{"20", "30", "120", "60"},
			pct:  [4]string{"10%", "30%", "60%", "60%"},
		},
		{
			name: "width percent only",
			abs:  [4]string{"20", "30", "60", "60"},
			pct:  [4]string{"20", "30", "30%", "60"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			const box = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
				`<textArea x="%s" y="%s" width="%s" height="%s" font-size="12">Hello World</textArea></svg>`
			aMinX, aMinY, aMaxX, aMaxY, aInk := renderText(t, fonts, fmt.Sprintf(box, tc.abs[0], tc.abs[1], tc.abs[2], tc.abs[3]))
			pMinX, pMinY, pMaxX, pMaxY, pInk := renderText(t, fonts, fmt.Sprintf(box, tc.pct[0], tc.pct[1], tc.pct[2], tc.pct[3]))
			if aInk == 0 || pInk == 0 {
				t.Fatalf("ink: abs=%d pct=%d", aInk, pInk)
			}
			for _, d := range []float64{
				math.Abs(aMinX - pMinX), math.Abs(aMinY - pMinY),
				math.Abs(aMaxX - pMaxX), math.Abs(aMaxY - pMaxY),
			} {
				if d > 0.5 {
					t.Errorf("percent box ink differs from absolute by %.1f", d)
					break
				}
			}
		})
	}
}

// TestTextWidthKerning checks that textWidth applies the font's kern pairs,
// so a <textArea> box is measured the way the pen advances.
func TestTextWidthKerning(t *testing.T) {
	font := loadFont("luxirr")
	c := NewIconCursor()
	c.SetFonts([]Ttx{font})
	scale := 16.0 * fontScale
	gA, okA := font.GlyphForRune('A')
	gC, okC := font.GlyphForRune('C')
	if !okA || !okC {
		t.Fatalf("luxirr lacks glyphs for A (%v) or C (%v)", okA, okC)
	}
	k, ok := font.KernTable[gA.Name+":"+gC.Name]
	if !ok {
		t.Fatalf("luxirr has no %s:%s kern pair", gA.Name, gC.Name)
	}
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
	font := loadFont("luxirr")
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

// TestTextAreaClip checks that a word too long for the box is cut at the
// right edge rather than overhanging it.
func TestTextAreaClip(t *testing.T) {
	fonts := loadTestFonts()
	const svg = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="20" y="30" width="90" font-size="14">Antidisestablishmentarianism</textArea></svg>`
	_, _, maxX, _, ink := renderText(t, fonts, svg)
	if ink == 0 {
		t.Fatal("clipped textArea drew no ink")
	}
	if maxX > 20+90+0.5 {
		t.Errorf("ink extends to %.1f, past the box edge at 110", maxX)
	}
}

// TestTextAreaLineHeight checks that line-height spaces the wrapped lines:
// a bare number is a multiple of the font-size and a percentage the same
// multiple, with normal the same as the default.
func TestTextAreaLineHeight(t *testing.T) {
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 200 80" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="60" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		_, _, _, maxY, ink := renderText(t, fonts, fmt.Sprintf(box, attr))
		if ink == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return maxY
	}
	def, normal := maxY(""), maxY(`line-height="normal"`)
	half, oneFive, pctFive, two := maxY(`line-height="0.5"`), maxY(`line-height="1.5"`),
		maxY(`line-height="150%"`), maxY(`line-height="2"`)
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
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="100" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		_, _, _, maxY, ink := renderText(t, fonts, fmt.Sprintf(box, attr))
		if ink == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return maxY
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
	_, _, _, inherited, ink := renderText(t, fonts, inherit)
	if ink == 0 {
		t.Error("inherited line-height drew no ink")
	}
	if math.Abs(inherited-oneFive) > 0.5 {
		t.Errorf("inherited line-height ink %.1f differs from attribute %.1f", inherited, oneFive)
	}
	const bad = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12" line-height="-1">Hi</textArea></svg>`
	c := NewIconCursor()
	c.SetFonts(fonts)
	if _, err := c.ReadIconStream(strings.NewReader(bad), StrictErrorMode); err == nil {
		t.Error("expected an error for a negative line-height")
	}
}

// TestTextAreaTopLeftOrigin checks that x and y are the top-left corner of
// the textArea region, as SVG Tiny 1.2 specifies, so the first line's ink
// starts below y rather than with its baseline on y.
func TestTextAreaTopLeftOrigin(t *testing.T) {
	fonts := loadTestFonts()
	const svg = `<svg viewBox="0 0 200 80" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" font-size="20">Alpha</textArea></svg>`
	_, minY, _, _, ink := renderText(t, fonts, svg)
	if ink == 0 {
		t.Fatal("textArea drew no ink")
	}
	if minY < 20 {
		t.Errorf("textArea ink starts at y=%.1f, above the region top at 20", minY)
	}
}

// TestTextAreaHeightClipsLineBox checks that height clips whole line boxes,
// as SVG Tiny 1.2 specifies: a line whose line box extends past the bottom of
// the region is not rendered, even when its baseline is inside the region.
func TestTextAreaHeightClipsLineBox(t *testing.T) {
	fonts := loadTestFonts()
	// line-increment 20 with height 20 fits exactly one line.
	const oneLine = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="20" font-size="12" line-increment="20">` +
		`Alpha<tbreak/>Beta</textArea></svg>`
	_, _, _, maxY, ink := renderText(t, fonts, oneLine)
	if ink == 0 {
		t.Fatal("first line drew no ink")
	}
	if maxY > 20+20+0.5 {
		t.Errorf("second line rendered past the box bottom: ink bottom %.1f", maxY)
	}
	// A height shorter than the first line box renders no line at all, even
	// though the baseline would fall inside the region.
	const noLine = `<svg viewBox="0 0 200 100" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="18" font-size="12" line-increment="20">` +
		`Alpha</textArea></svg>`
	if _, _, _, _, ink := renderText(t, fonts, noLine); ink != 0 {
		t.Errorf("line whose line box overflows the region rendered %d ink pixels", ink)
	}
}

// TestTextAreaLineIncrement checks the SVG Tiny 1.2 line-increment property:
// a number is the line box size in user units, auto is 1.1 times the
// font-size, and the property inherits and works through style.
func TestTextAreaLineIncrement(t *testing.T) {
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="10" y="20" width="180" height="100" font-size="12" %s>Alpha<tbreak/>Beta</textArea></svg>`
	maxY := func(attr string) float64 {
		_, _, _, maxY, ink := renderText(t, fonts, fmt.Sprintf(box, attr))
		if ink == 0 {
			t.Errorf("%q drew no ink", attr)
		}
		return maxY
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
	_, _, _, inherited, ink := renderText(t, fonts, inherit)
	if ink == 0 {
		t.Error("inherited line-increment drew no ink")
	}
	if attr := maxY(`line-increment="30"`); math.Abs(inherited-attr) > 0.5 {
		t.Errorf("inherited line-increment ink %.1f differs from attribute %.1f", inherited, attr)
	}
	const inheritKeyword = `<svg viewBox="0 0 200 120" xmlns="http://www.w3.org/2000/svg">` +
		`<g line-increment="30"><textArea x="10" y="20" width="180" height="100" font-size="12" ` +
		`line-increment="inherit">Alpha<tbreak/>Beta</textArea></g></svg>`
	_, _, _, keyword, ink := renderText(t, fonts, inheritKeyword)
	if ink == 0 {
		t.Error("line-increment=inherit drew no ink")
	}
	if attr := maxY(`line-increment="30"`); math.Abs(keyword-attr) > 0.5 {
		t.Errorf("line-increment=inherit ink %.1f differs from attribute %.1f", keyword, attr)
	}
	const bad = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12" line-increment="-1">Hi</textArea></svg>`
	c := NewIconCursor()
	c.SetFonts(fonts)
	if _, err := c.ReadIconStream(strings.NewReader(bad), StrictErrorMode); err == nil {
		t.Error("expected an error for a negative line-increment")
	}
}

// TestTextSpacePreserve checks that xml:space="preserve" keeps a run of
// white space, advancing the pen further than the collapsed default.
func TestTextSpacePreserve(t *testing.T) {
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="30" font-size="20"%s>A   B</text></svg>`
	_, _, defMax, _, defInk := renderText(t, fonts, fmt.Sprintf(box, ""))
	_, _, preMax, _, preInk := renderText(t, fonts, fmt.Sprintf(box, ` xml:space="preserve"`))
	if defInk == 0 || preInk == 0 {
		t.Fatal("text drew no ink")
	}
	if preMax-defMax < 1 {
		t.Errorf("xml:space=preserve ink right edge %.1f does not exceed the default %.1f", preMax, defMax)
	}
}

// TestTextWhitespaceOnlyTspan checks that a <tspan> holding only white space
// collapses to a single space, matching a literal space between the spans.
func TestTextWhitespaceOnlyTspan(t *testing.T) {
	fonts := loadTestFonts()
	const box = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="30" font-size="20">%s</text></svg>`
	_, _, wantMax, _, wantInk := renderText(t, fonts, fmt.Sprintf(box, "A B"))
	_, _, spaceMax, _, spaceInk := renderText(t, fonts,
		fmt.Sprintf(box, `<tspan>A</tspan><tspan> </tspan><tspan>B</tspan>`))
	_, _, siblingMax, _, siblingInk := renderText(t, fonts,
		fmt.Sprintf(box, `<tspan>A</tspan> <tspan>B</tspan>`))
	if wantInk == 0 || spaceInk == 0 || siblingInk == 0 {
		t.Fatal("text drew no ink")
	}
	if math.Abs(spaceMax-wantMax) > 0.5 {
		t.Errorf("whitespace-only tspan ink right edge %.1f differs from A B %.1f",
			spaceMax, wantMax)
	}
	if math.Abs(siblingMax-wantMax) > 0.5 {
		t.Errorf("space between tspans ink right edge %.1f differs from A B %.1f",
			siblingMax, wantMax)
	}
}

func loadFont(name string) Ttx {
	file, err := os.Open("testdata/testfonts/" + name + ".ttx")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	tx, err := ParseTTX(file)
	if err != nil {
		panic(err)
	}
	return tx
}

func loadTestFonts() []Ttx {
	file, err := os.Open("testdata/testfonts/luximr.ttx")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	tx, err := ParseTTX(file)
	if err != nil {
		panic(err)
	}
	return []Ttx{tx}
}

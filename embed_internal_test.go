//go:build !noembed

// Copyright 2026 The oksvg Authors. All rights reserved.
//
// White-box tests for the embedding compiler: these exercise embed.go's own
// unexported helpers, so they live in the package and go with it.
package oksvg

import (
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

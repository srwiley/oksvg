// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 12/5/2026 by S.R.Wiley

package oksvg

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// A <tiny-font> element is a compact, self-contained font declaration. It
// carries the glyphs for exactly the runes an SVG rendered, so a compiled SVG
// draws its text without any external font file:
//
//	<tiny-font name="luxirr" units-per-em="2048">
//	  <glyph name="H" code="72" width="1479" height="0" lsb="0" tsb="0"
//	         xmin="201" ymin="0" xmax="1279" ymax="1493">
//	    <contour>
//	      <pt x="201" y="0" on="1"/>
//	    </contour>
//	  </glyph>
//	</tiny-font>
//
// The glyph attributes mirror the TTX tables ParseTTX reads, so the metrics
// (width and height included) and the outlines round-trip without loss. The
// kerning pairs among the used glyphs are emitted too, so kerned text
// round-trips as well.
//
// A <tiny-font> registers itself as a font when it is parsed, so a later
// <text> reaches it through font-name, or by default when it is the first font.

// tinyFontBuilder tracks the <tiny-font> being parsed.
type tinyFontBuilder struct {
	font      int    // index of the font in IconCursor.fonts
	glyphName string // glyph receiving contours, empty outside <glyph>
}

// tinyFontF starts a <tiny-font> declaration and registers it as a font.
func tinyFontF(c *IconCursor, attrs []xml.Attr) error {
	ttx := Ttx{
		GlyphTable: make(map[string]Glyph),
		CodeTable:  make(map[uint16]string),
		KernTable:  make(map[string]int16),
	}
	for _, a := range attrs {
		switch a.Name.Local {
		case "name":
			ttx.Name = a.Value
		case "units-per-em":
			v, err := strconv.Atoi(a.Value)
			if err != nil {
				return err
			}
			ttx.UnitsPerEm = int16(v)
		}
	}
	c.fonts = append(c.fonts, ttx)
	c.tinyFont = &tinyFontBuilder{font: len(c.fonts) - 1}
	return nil
}

// tinyFontEnd closes the <tiny-font> being parsed, so elements after it are
// not added to the declaration.
func tinyFontEnd(c *IconCursor) {
	c.tinyFont = nil
}

// tinyGlyphF adds one glyph to the enclosing <tiny-font>.
func tinyGlyphF(c *IconCursor, attrs []xml.Attr) error {
	b := c.tinyFont
	if b == nil {
		return nil
	}
	g, err := parseGlyphAttrs(attrs)
	if err != nil {
		return err
	}
	for _, a := range attrs {
		if a.Name.Local == "code" {
			v, err := strconv.Atoi(a.Value)
			if err != nil {
				return err
			}
			g.Code = uint16(v)
		}
	}
	f := &c.fonts[b.font]
	f.GlyphTable[g.Name] = g
	f.CodeTable[g.Code] = g.Name
	b.glyphName = g.Name
	return nil
}

// tinyGlyphEnd closes the <glyph> being parsed, so later contours and points
// do not leak into it.
func tinyGlyphEnd(c *IconCursor) {
	if c.tinyFont != nil {
		c.tinyFont.glyphName = ""
	}
}

// tinyContourF opens a new contour on the glyph being collected.
func tinyContourF(c *IconCursor, attrs []xml.Attr) error {
	b := c.tinyFont
	if b == nil || b.glyphName == "" {
		return nil
	}
	f := &c.fonts[b.font]
	g := f.GlyphTable[b.glyphName]
	g.Contours = append(g.Contours, Contour{})
	f.GlyphTable[b.glyphName] = g
	return nil
}

// tinyPtF appends a point to the contour being collected.
func tinyPtF(c *IconCursor, attrs []xml.Attr) error {
	b := c.tinyFont
	if b == nil || b.glyphName == "" {
		return nil
	}
	var p CPoint
	for _, a := range attrs {
		switch a.Name.Local {
		case "x":
			v, err := strconv.Atoi(a.Value)
			if err != nil {
				return err
			}
			p.X = int16(v)
		case "y":
			v, err := strconv.Atoi(a.Value)
			if err != nil {
				return err
			}
			p.Y = int16(v)
		case "on":
			p.On = a.Value == "1"
		}
	}
	f := &c.fonts[b.font]
	g := f.GlyphTable[b.glyphName]
	if len(g.Contours) == 0 {
		return nil
	}
	last := len(g.Contours) - 1
	g.Contours[last] = append(g.Contours[last], p)
	f.GlyphTable[b.glyphName] = g
	return nil
}

// tinyKernF adds a kerning pair to the enclosing <tiny-font>.
func tinyKernF(c *IconCursor, attrs []xml.Attr) error {
	b := c.tinyFont
	if b == nil {
		return nil
	}
	var from, to string
	var val int
	for _, a := range attrs {
		switch a.Name.Local {
		case "from":
			from = a.Value
		case "to":
			to = a.Value
		case "value":
			v, err := strconv.Atoi(a.Value)
			if err != nil {
				return err
			}
			val = v
		}
	}
	f := &c.fonts[b.font]
	if f.KernTable == nil {
		f.KernTable = make(map[string]int16)
	}
	f.KernTable[from+":"+to] = int16(val)
	return nil
}

// noteRune records that fontIndex rendered r, so TinyFontSVG emits only the
// glyphs an SVG actually used.
func (c *IconCursor) noteRune(fontIndex int, r rune) {
	if c.usedRunes == nil {
		c.usedRunes = make(map[int]map[rune]bool)
	}
	used := c.usedRunes[fontIndex]
	if used == nil {
		used = make(map[rune]bool)
		c.usedRunes[fontIndex] = used
	}
	used[r] = true
}

// xmlAttr escapes s for use as an XML attribute value.
func xmlAttr(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// TinyFontSVG returns a <tiny-font> declaration for every font the parsed SVG
// rendered text with, holding the glyphs for exactly the runes used. Insert it
// at the start of the SVG, before any <text>, to make the document
// self-contained. It returns "" when no text was rendered.
func (c *IconCursor) TinyFontSVG() string {
	var b strings.Builder
	for i := range c.fonts {
		used := c.usedRunes[i]
		if len(used) == 0 {
			continue
		}
		f := &c.fonts[i]
		fmt.Fprintf(&b, "<tiny-font name=\"%s\" units-per-em=\"%d\">\n", xmlAttr(f.Name), f.UnitsPerEm)
		codes := make([]int, 0, len(used))
		for r := range used {
			codes = append(codes, int(r))
		}
		sort.Ints(codes)
		for _, code := range codes {
			g, ok := f.GlyphForRune(rune(code))
			if !ok {
				continue
			}
			fmt.Fprintf(&b, "  <glyph name=\"%s\" code=\"%d\" width=\"%d\" height=\"%d\"\n"+
				"         lsb=\"%d\" tsb=\"%d\" xmin=\"%d\" ymin=\"%d\"\n"+
				"         xmax=\"%d\" ymax=\"%d\">\n",
				xmlAttr(g.Name), g.Code, g.Width, g.Height, g.Lsb, g.Tsb, g.MinX, g.MinY, g.MaxX, g.MaxY)
			for _, ct := range g.Contours {
				b.WriteString("    <contour>\n")
				for _, p := range ct {
					on := 0
					if p.On {
						on = 1
					}
					fmt.Fprintf(&b, "      <pt x=\"%d\" y=\"%d\" on=\"%d\"/>\n", p.X, p.Y, on)
				}
				b.WriteString("    </contour>\n")
			}
			b.WriteString("  </glyph>\n")
		}
		// Kern pairs among the used glyphs, in code order for stable output,
		// so kerned text round-trips without the font.
		seen := make(map[string]bool, len(used))
		names := make([]string, 0, len(used))
		for _, code := range codes {
			if g, ok := f.GlyphForRune(rune(code)); ok && !seen[g.Name] {
				seen[g.Name] = true
				names = append(names, g.Name)
			}
		}
		for _, g1 := range names {
			for _, g2 := range names {
				if k, ok := f.KernTable[g1+":"+g2]; ok {
					fmt.Fprintf(&b, "  <kern from=\"%s\" to=\"%s\" value=\"%d\"/>\n", xmlAttr(g1), xmlAttr(g2), k)
				}
			}
		}
		b.WriteString("</tiny-font>\n")
	}
	return b.String()
}

//go:build !noembed

// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// EmbedFileText compiles the SVG in fileIn with EmbedText and writes the
// result to fileOut. The fonts supply the glyph data, and embedType selects
// how the glyphs are embedded, as EmbedText documents.
func EmbedFileText(fonts []Ttx, fileIn, fileOut, embedType string) error {
	fin, err := os.Open(fileIn)
	if err != nil {
		return err
	}
	defer fin.Close()
	out, err := EmbedText(fonts, fin, embedType)
	if err != nil {
		return err
	}
	return os.WriteFile(fileOut, out, 0o644)
}

// EmbedText compiles an SVG that draws text into an equivalent SVG that needs
// no font set to render it. The fonts supply the glyph data, and a <tiny-font>
// embedded in the SVG supplies its own, so fonts may be nil.
//
// The text argument selects how the glyphs are embedded, by its first letter:
//
//   - "tiny" embeds a <tiny-font> element holding the glyphs the document
//     renders, leaving the text elements in place. <tiny-font> is an oksvg
//     extension, so only oksvg draws the text; a browser falls back to its
//     default font. Use "path" or "defs" for output a browser renders.
//   - "path" replaces every text element with <g> and <path> elements holding
//     the glyph outlines.
//   - "defs" replaces every text element with <g> and <use> elements and
//     defines each glyph once in a <defs> block. This is the default.
//
// The match ignores case, and any other value selects "defs".
func EmbedText(fonts []Ttx, stream io.Reader, embedType string) ([]byte, error) {
	switch mode := strings.ToLower(strings.TrimSpace(embedType)); {
	case strings.HasPrefix(mode, "t"):
		return embedTinyFont(fonts, stream)
	case strings.HasPrefix(mode, "p"):
		return embedPaths(fonts, stream)
	default:
		return embedDefs(fonts, stream)
	}
}

// embedTinyFont compiles an SVG into a self-contained SVG by embedding a
// <tiny-font> element that holds the glyphs for exactly the runes the document
// renders. The fonts supply the glyph data; the returned SVG draws its text
// without them, so it renders with no font set loaded.
//
// The declaration is inserted directly after the opening <svg> tag, ahead of
// any <text>, which is where a <tiny-font> must sit to be in scope. An SVG that
// renders no text is returned unchanged.
func embedTinyFont(fonts []Ttx, stream io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("%w: read data: %v", errParamMismatch, err)
	}
	data, err := decodeSVGUTF8(raw)
	if err != nil {
		return nil, err
	}

	cursor := NewIconCursor()
	cursor.SetFonts(fonts)
	if _, err := cursor.ReadIconStream(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("%w: load: %v", errParamMismatch, err)
	}
	tiny := cursor.TinyFontSVG()
	off, err := svgStartTagEnd(data)
	if err != nil {
		return nil, err
	}
	if tiny == "" {
		return raw, nil
	}
	out := make([]byte, 0, len(data)+len(tiny)+1)
	out = append(out, data[:off]...)
	out = append(out, '\n')
	out = append(out, tiny...)
	out = append(out, data[off:]...)
	return out, nil
}

// svgStartTagEnd returns the offset just past the closing '>' of the opening
// <svg> tag, so content can be inserted directly after it.
func svgStartTagEnd(data []byte) (int64, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = NewReaderLabel
	for {
		tok, err := decoder.Token()
		if err != nil {
			return 0, fmt.Errorf("%w: find svg element: %v", errParamMismatch, err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			if se.Name.Local != "svg" {
				return 0, fmt.Errorf("%w: expected svg element, found %s",
					errParamMismatch, se.Name.Local)
			}
			return decoder.InputOffset(), nil
		}
	}
}

// embedPaths compiles an SVG that draws text into an equivalent SVG in which
// every text element is replaced by <g> and <path> elements holding the glyph
// outlines, and every <tiny-font> element is removed. The fonts supply the
// glyph data, and a <tiny-font> embedded in the SVG supplies its own, so fonts
// may be nil. Text that has no font available compiles to nothing, exactly as
// it renders. Non-text content is copied unchanged.
func embedPaths(fonts []Ttx, stream io.Reader) ([]byte, error) {
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("%w: read data: %v", errParamMismatch, err)
	}
	data, err = decodeSVGUTF8(data)
	if err != nil {
		return nil, err
	}
	cursor := NewIconCursor()
	cursor.SetFonts(fonts)
	return compileSVG(cursor, data,
		func() int { return len(cursor.icon.SVGPaths) },
		func(out *bytes.Buffer, n int) { writeTextPaths(out, cursor.icon.SVGPaths, n) })
}

// compileSVG rewrites the text in data, calling writeGlyphs to emit the glyph
// output recorded since index n whenever a text element starts or ends. count
// returns the current number of recorded glyphs.
func compileSVG(cursor *IconCursor, data []byte, count func() int,
	writeGlyphs func(out *bytes.Buffer, n int)) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = NewReaderLabel

	out := bytes.NewBuffer(make([]byte, 0, len(data)))
	var prev int64
	textDepth, fontDepth := 0, 0
	for {
		t, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("%w: load: %v", errParamMismatch, err)
		}
		off := decoder.InputOffset()
		n := count()
		if err := cursor.readToken(t); err != nil {
			return nil, fmt.Errorf("%w: load: %v", errParamMismatch, err)
		}
		inText, inFont := textDepth > 0, fontDepth > 0
		switch se := t.(type) {
		case xml.StartElement:
			switch se.Name.Local {
			case "tiny-font":
				fontDepth++
			case "tbreak":
				textDepth++
			case "text", "tspan", "textPath", "textArea":
				// A span flushes its parent's pending text on its start tag.
				writeGlyphs(out, n)
				writeTextGroup(out, se.Attr)
				textDepth++
			}
		case xml.EndElement:
			switch se.Name.Local {
			case "tiny-font":
				fontDepth--
			case "tbreak":
				textDepth--
			case "text", "tspan", "textPath", "textArea":
				writeGlyphs(out, n)
				out.WriteString("</g>")
				textDepth--
			}
		}
		if inText || inFont || textDepth > 0 || fontDepth > 0 {
			prev = off
			continue
		}
		out.Write(data[prev:off])
		prev = off
	}
	return out.Bytes(), nil
}

// embedDefs compiles an SVG that draws text into an equivalent SVG in which
// every text element is replaced by <g> and <use> elements and each glyph is
// defined once in a <defs> block. Kerning is folded into the <use> placement,
// so a glyph is defined once per font and letter. The fonts supply the glyph
// data, and a <tiny-font> embedded in the SVG supplies its own, so fonts may
// be nil. Text that has no font available compiles to nothing, exactly as it
// renders. Non-text content is copied unchanged.
func embedDefs(fonts []Ttx, stream io.Reader) ([]byte, error) {
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("%w: read data: %v", errParamMismatch, err)
	}
	data, err = decodeSVGUTF8(data)
	if err != nil {
		return nil, err
	}
	svgEnd, err := svgStartTagEnd(data)
	if err != nil {
		return nil, err
	}

	cursor := NewIconCursor()
	cursor.SetFonts(fonts)
	cursor.recordGlyphs = true
	ids := make(map[glyphKey]string)
	used := make(map[string]bool)
	var order []glyphKey
	useID := func(g glyphPlacement) string {
		k := glyphKey{g.fontIndex, g.name}
		id, ok := ids[k]
		if !ok {
			// Name the definition after the glyph, and only add a suffix
			// when another font already defined a glyph of that name.
			id = "glyph_" + g.name
			for i := 1; used[id]; i++ {
				id = "glyph_" + g.name + "_" + strconv.Itoa(i)
			}
			used[id] = true
			ids[k] = id
			order = append(order, k)
		}
		return id
	}
	out, err := compileSVG(cursor, data,
		func() int { return len(cursor.glyphs) },
		func(out *bytes.Buffer, n int) {
			for _, g := range cursor.glyphs[n:] {
				out.WriteString("<use href=\"#")
				out.WriteString(xmlAttr(useID(g)))
				out.WriteString("\" transform=\"")
				writeMatrix(out, g.m)
				out.WriteString("\"/>\n")
			}
		})
	if err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return out, nil
	}
	defs := glyphDefs(cursor.fonts, order, ids)
	res := make([]byte, 0, len(out)+len(defs))
	res = append(res, out[:svgEnd]...)
	res = append(res, defs...)
	res = append(res, out[svgEnd:]...)
	return res, nil
}

// glyphKey identifies a glyph definition by font and glyph name.
type glyphKey struct {
	fontIndex int
	name      string
}

// glyphDefs writes the <defs> block holding one path per glyph in order. Each
// path carries vector-effect="non-scaling-stroke": the glyph outline is in font
// units and the <use> that places it scales those units to user space, so
// without it a stroke-width of 1 would be scaled up by the same factor and the
// text would render with a much thicker stroke than the original.
func glyphDefs(fonts []Ttx, order []glyphKey, ids map[glyphKey]string) []byte {
	var b bytes.Buffer
	b.WriteString("<defs>\n")
	for _, k := range order {
		g, ok := fonts[k.fontIndex].GlyphTable[k.name]
		if !ok {
			continue
		}
		var p rasterx.Path
		for _, c := range g.Contours {
			c.ContourToPath(fixed.Point26_6{}, &p)
		}
		b.WriteString("<path id=\"")
		b.WriteString(xmlAttr(ids[k]))
		b.WriteString("\" vector-effect=\"non-scaling-stroke\" d=\"")
		b.WriteString(svgPathData(p))
		b.WriteString("\"/>\n")
	}
	b.WriteString("</defs>\n")
	return b.Bytes()
}

// writeMatrix writes m as an SVG matrix transform.
func writeMatrix(b *bytes.Buffer, m rasterx.Matrix2D) {
	b.WriteString("matrix(")
	for i, v := range [6]float64{m.A, m.B, m.C, m.D, m.E, m.F} {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	}
	b.WriteByte(')')
}

// textLayoutAttrs are the attributes that only lay text out, so the <g> that
// replaces a text element drops them.
var textLayoutAttrs = map[string]bool{
	"x": true, "y": true, "dx": true, "dy": true, "rotate": true,
	"width": true, "height": true, "font-size": true, "font-name": true,
	"font-family": true, "font-kerning": true, "font-weight": true,
	"font-style": true, "letter-spacing": true, "word-spacing": true,
	"text-align": true, "text-anchor": true, "textLength": true,
	"lengthAdjust": true, "href": true, "path": true, "d": true,
	"startOffset": true, "side": true, "method": true, "spacing": true,
	"line-increment": true, "line-height": true, "editable": true,
}

// writeTextGroup writes the <g> that replaces a text element, keeping every
// attribute that is not a text layout name.
func writeTextGroup(out *bytes.Buffer, attrs []xml.Attr) {
	out.WriteString("<g")
	for _, a := range attrs {
		if a.Name.Space != "" || textLayoutAttrs[a.Name.Local] {
			continue
		}
		out.WriteString(" ")
		out.WriteString(a.Name.Local)
		out.WriteString("=\"")
		xml.EscapeText(out, []byte(a.Value))
		out.WriteString("\"")
	}
	out.WriteString(">")
}

// writeTextPaths writes the glyph paths recorded since index n as <path>
// elements.
func writeTextPaths(out *bytes.Buffer, paths []SvgPath, n int) {
	for _, p := range paths[n:] {
		out.WriteString("<path d=\"")
		out.WriteString(svgPathData(p.Path))
		out.WriteString("\"/>\n")
	}
}

// svgPathData returns the SVG path data for p, writing every coordinate
// exactly so the 26.6 fixed point values round-trip.
func svgPathData(p rasterx.Path) string {
	var b strings.Builder
	num := func(v fixed.Int26_6) {
		b.WriteString(strconv.FormatFloat(float64(v)/64, 'f', -1, 64))
	}
	for i := 0; i < len(p); {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch rasterx.PathCommand(p[i]) {
		case rasterx.PathMoveTo:
			b.WriteByte('M')
			num(p[i+1])
			b.WriteByte(',')
			num(p[i+2])
			i += 3
		case rasterx.PathLineTo:
			b.WriteByte('L')
			num(p[i+1])
			b.WriteByte(',')
			num(p[i+2])
			i += 3
		case rasterx.PathQuadTo:
			b.WriteByte('Q')
			num(p[i+1])
			b.WriteByte(',')
			num(p[i+2])
			b.WriteByte(',')
			num(p[i+3])
			b.WriteByte(',')
			num(p[i+4])
			i += 5
		case rasterx.PathCubicTo:
			b.WriteByte('C')
			num(p[i+1])
			b.WriteByte(',')
			num(p[i+2])
			b.WriteByte(',')
			num(p[i+3])
			b.WriteByte(',')
			num(p[i+4])
			b.WriteByte(',')
			num(p[i+5])
			b.WriteByte(',')
			num(p[i+6])
			i += 7
		case rasterx.PathClose:
			b.WriteByte('Z')
			i++
		default:
			i++
		}
	}
	return b.String()
}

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

// init registers the <tiny-font> element parsers in drawFuncs, keeping the
// feature in this file so it can be build-tagged out.
func init() {
	drawFuncs["tiny-font"] = tinyFontF
	drawFuncs["glyph"] = tinyGlyphF
	drawFuncs["contour"] = tinyContourF
	drawFuncs["pt"] = tinyPtF
	drawFuncs["kern"] = tinyKernF
}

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
				xmlAttr(g.Name), code, g.Width, g.Height, g.Lsb, g.Tsb, g.MinX, g.MinY, g.MaxX, g.MaxY)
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

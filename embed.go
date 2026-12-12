// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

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
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("%w: read data: %v", errParamMismatch, err)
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
		return data, nil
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
	var pending bytes.Buffer // glyph output of text inside <defs>
	var prev int64
	textDepth, fontDepth, defsDepth := 0, 0, 0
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
		// The reader draws text inside <defs>, so its output has to land
		// outside the definitions to render the same.
		textOut := out
		if defsDepth > 0 {
			textOut = &pending
		}
		switch se := t.(type) {
		case xml.StartElement:
			switch se.Name.Local {
			case "tiny-font":
				fontDepth++
			case "defs":
				defsDepth++
			case "tbreak":
				textDepth++
			case "text", "tspan", "textPath", "textArea":
				// A span flushes its parent's pending text on its start tag.
				writeGlyphs(textOut, n)
				writeTextGroup(textOut, se.Attr)
				textDepth++
			}
		case xml.EndElement:
			switch se.Name.Local {
			case "tiny-font":
				fontDepth--
			case "defs":
				defsDepth--
			case "tbreak":
				textDepth--
			case "text", "tspan", "textPath", "textArea":
				writeGlyphs(textOut, n)
				textOut.WriteString("</g>")
				textDepth--
			}
		}
		if inText || inFont || textDepth > 0 || fontDepth > 0 {
			prev = off
			continue
		}
		out.Write(data[prev:off])
		prev = off
		if se, ok := t.(xml.EndElement); ok && se.Name.Local == "defs" && defsDepth == 0 {
			out.Write(pending.Bytes())
			pending.Reset()
		}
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
				out.WriteString(useID(g))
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
		b.WriteString(ids[k])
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

// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/color"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/colornames"
	"golang.org/x/image/math/fixed"
)

// ReadIconStream reads the Icon from the given io.Reader.
// This only supports a sub-set of SVG, but
// is enough to draw many icons. If errMode is provided,
// the first value determines if the icon ignores, errors out, or logs a warning
// if it does not handle an element found in the icon file. Ignore warnings is
// the default if no ErrorMode value is provided.
func ReadIconStream(stream io.Reader, errMode ...ErrorMode) (*SvgIcon, error) {
	cursor := NewIconCursor()
	return cursor.ReadIconStream(stream, errMode...)
}

// NewIconCursor returns an IconCursor with the default style and no icon set.
func NewIconCursor() *IconCursor {
	icon := &SvgIcon{Defs: make(map[string][]definition), Grads: make(map[string]*rasterx.Gradient), Transform: rasterx.Identity}
	return &IconCursor{states: []state{{style: DefaultStyle}}, icon: icon}
}

// SetFonts adds a set of fonts.
// Without fonts, text elements are not rendered.
func (c *IconCursor) SetFonts(fonts []Ttx) {
	c.fonts = fonts
}

// ReadIconStream reads the Icon from the stream using the cursor
func (cursor *IconCursor) ReadIconStream(stream io.Reader, errMode ...ErrorMode) (*SvgIcon, error) {
	icon := cursor.icon
	cursor.activeUses = nil
	cursor.useExpansions = 0
	cursor.rootSvgSeen = false
	if len(errMode) > 0 {
		cursor.ErrorMode = errMode[0]
	}
	decoder := xml.NewDecoder(stream)
	decoder.CharsetReader = NewReaderLabel
	for {
		t, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return icon, err
		}
		if err := cursor.readToken(t); err != nil {
			return icon, err
		}
	}
	return icon, nil
}

// ReadReplacingCurrentColor replaces currentColor value with specified value and loads SvgIcon as ReadIconStream do.
// currentColor value should be valid hex, rgb or named color value.
func ReadReplacingCurrentColor(stream io.Reader, currentColor string, errMode ...ErrorMode) (icon *SvgIcon, err error) {
	var (
		data []byte
	)

	if data, err = io.ReadAll(stream); err != nil {
		return nil, fmt.Errorf("%w: read data: %v", errParamMismatch, err)
	}

	if currentColor != "" && strings.Contains(string(data), "currentColor") {
		data = []byte(strings.ReplaceAll(string(data), "currentColor", currentColor))
	}

	if icon, err = ReadIconStream(bytes.NewBuffer(data), errMode...); err != nil {
		return nil, fmt.Errorf("%w: load: %v", errParamMismatch, err)
	}

	return icon, nil
}

// EmbedTinyFont compiles an SVG into a self-contained SVG by embedding a
// <tiny-font> element that holds the glyphs for exactly the runes the document
// renders. The fonts supply the glyph data; the returned SVG draws its text
// without them, so it renders with no font set loaded.
//
// The declaration is inserted directly after the opening <svg> tag, ahead of
// any <text>, which is where a <tiny-font> must sit to be in scope. An SVG that
// renders no text is returned unchanged.
func EmbedTinyFont(fonts []Ttx, stream io.Reader) ([]byte, error) {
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

// CompileSVG compiles an SVG that draws text into an equivalent SVG in which
// every text element is replaced by <g> and <path> elements holding the glyph
// outlines, and every <tiny-font> element is removed. The fonts supply the
// glyph data, and a <tiny-font> embedded in the SVG supplies its own, so fonts
// may be nil. Text that has no font available compiles to nothing, exactly as
// it renders. Non-text content is copied unchanged.
func CompileSVG(fonts []Ttx, stream io.Reader) ([]byte, error) {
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

// Compile2SVG compiles an SVG that draws text into an equivalent SVG in which
// every text element is replaced by <g> and <use> elements and each glyph is
// defined once in a <defs> block. Kerning is folded into the <use> placement,
// so a glyph is defined once per font and letter. The fonts supply the glyph
// data, and a <tiny-font> embedded in the SVG supplies its own, so fonts may
// be nil. Text that has no font available compiles to nothing, exactly as it
// renders. Non-text content is copied unchanged.
func Compile2SVG(fonts []Ttx, stream io.Reader) ([]byte, error) {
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
	var order []glyphKey
	useID := func(g glyphPlacement) string {
		k := glyphKey{g.fontIndex, g.name}
		id, ok := ids[k]
		if !ok {
			id = "glyph" + strconv.Itoa(len(order))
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

// glyphDefs writes the <defs> block holding one path per glyph in order.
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
		b.WriteString("\" d=\"")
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

// ReadIcon reads the Icon from the named file.
// This only supports a sub-set of SVG, but is enough to draw many icons.
// If errMode is provided, the first value determines if the icon ignores, errors out, or logs a warning
// if it does not handle an element found in the icon file.
// Ignore warnings is the default if no ErrorMode value is provided.
func ReadIcon(iconFile string, errMode ...ErrorMode) (*SvgIcon, error) {
	fin, errf := os.Open(iconFile)
	if errf != nil {
		return nil, errf
	}
	defer fin.Close()
	return ReadIconStream(fin, errMode...)
}

// ParseSVGColor parses an SVG color string in all forms
// including all SVG1.1 names, obtained from the image.colornames package
func ParseSVGColor(colorStr string) (color.Color, error) {

	type parseColorFunc func(colorStr string) (color color.Color, done bool, oops error)

	var ( //type parseColorFunc functions that parse different color string formats

		readNone parseColorFunc = func(colorStr string) (color.Color, bool, error) {
			if colorStr == "none" || colorStr == "" {
				// nil color signals that the function (fill or stroke) is off;
				// not the same as black or zero alpha
				return nil, true, nil
			}
			return nil, false, nil
		}

		readNamed parseColorFunc = func(colorStr string) (color.Color, bool, error) {
			cn, ok := colornames.Map[colorStr]
			if ok {
				r, g, b, a := cn.RGBA()
				return color.NRGBA{uint8(r), uint8(g), uint8(b), uint8(a)}, true, nil
			}
			return nil, false, nil
		}

		readHexNum parseColorFunc = func(colorStr string) (color.Color, bool, error) {
			if colorStr[0] != '#' {
				return nil, false, nil
			}
			colorStr = colorStr[1:]
			if len(colorStr) != 6 {
				if len(colorStr) != 3 {
					err := fmt.Errorf("color string %s is not length 3 or 6 as required by SVG specification",
						colorStr)
					return nil, true, err
				}
				// SVG specs say duplicate characters in case of 3 digit hex number
				colorStr = string([]byte{colorStr[0], colorStr[0],
					colorStr[1], colorStr[1], colorStr[2], colorStr[2]})
			}
			puint := func(s string, v *uint8) error {
				t, err := strconv.ParseUint(s, 16, 8)
				*v = uint8(t)
				return err
			}
			var r, g, b uint8
			for _, v := range [3]func() error{
				func() error { return puint(colorStr[0:2], &r) },
				func() error { return puint(colorStr[2:4], &g) },
				func() error { return puint(colorStr[4:6], &b) },
			} {
				if err := v(); err != nil {
					return nil, true, err
				}
			}
			return color.NRGBA{r, g, b, 0xFF}, true, nil
		}

		readRGB parseColorFunc = func(colorStr string) (color.Color, bool, error) {
			cStr := strings.TrimPrefix(colorStr, "rgba(")
			hasAlpha := cStr != colorStr
			if !hasAlpha {
				cStr = strings.TrimPrefix(colorStr, "rgb(")
				if cStr == colorStr {
					return nil, false, nil
				}
			}
			cStr = strings.TrimSuffix(cStr, ")")
			vals := strings.Split(cStr, ",")
			want := 3
			if hasAlpha {
				want = 4
			}
			if len(vals) != want {
				return color.NRGBA{}, true, errParamMismatch
			}
			var cvals [3]uint8
			var err error
			for i := range cvals {
				cvals[i], err = parseColorValue(vals[i])
				if err != nil {
					return nil, true, err
				}
			}
			alpha := uint8(0xFF)
			if hasAlpha {
				alpha, err = parseColorAlpha(vals[3])
				if err != nil {
					return nil, true, err
				}
			}
			return color.NRGBA{cvals[0], cvals[1], cvals[2], alpha}, true, nil
		}

		readHSL parseColorFunc = func(colorStr string) (color.Color, bool, error) {
			cStr := strings.TrimPrefix(colorStr, "hsl(")
			if cStr == colorStr {
				return nil, false, nil
			}
			cStr = strings.TrimSuffix(cStr, ")")
			vals := strings.Split(cStr, ",")
			if len(vals) != 3 {
				return color.NRGBA{}, true, errParamMismatch
			}
			H, err := strconv.ParseInt(strings.TrimSpace(vals[0]), 10, 64)
			if err != nil {
				return color.NRGBA{}, true, fmt.Errorf("invalid hue in hsl: '%s' (%s)", vals[0], err)
			}
			H = (H%360 + 360) % 360 // the hue is an angle, so -120 is 240

			S, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(vals[1]), "%"), 64)
			if err != nil {
				return color.NRGBA{}, true, fmt.Errorf("invalid saturation in hsl: '%s' (%s)", vals[1], err)
			}
			S = S / 100

			L, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(vals[2]), "%"), 64)
			if err != nil {
				return color.NRGBA{}, true, fmt.Errorf("invalid lightness in hsl: '%s' (%s)", vals[2], err)
			}
			L = L / 100

			C := (1 - math.Abs((2*L)-1)) * S
			X := C * (1 - math.Abs(math.Mod((float64(H)/60), 2)-1))
			m := L - C/2

			var rp, gp, bp float64
			[6]func(){
				func() { rp, gp, bp = float64(C), float64(X), float64(0) },
				func() { rp, gp, bp = float64(X), float64(C), float64(0) },
				func() { rp, gp, bp = float64(0), float64(C), float64(X) },
				func() { rp, gp, bp = float64(0), float64(X), float64(C) },
				func() { rp, gp, bp = float64(X), float64(0), float64(C) },
				func() { rp, gp, bp = float64(C), float64(0), float64(X) },
			}[(H%360)/60]()

			mround := func(v float64) uint8 {
				r := math.Round((v + m) * 255)
				if r > 255 {
					r = 255
				}
				return uint8(r)
			}
			return color.NRGBA{mround(rp), mround(gp), mround(bp), 0xFF}, true, nil
		}
	)

	parseBinder := func(input string, funcs ...parseColorFunc) (color.Color, error) {
		for _, f := range funcs {
			col, ok, err := f(input)
			if ok { // the function recognized the color string format
				// and either parsed it successfully or errored out.
				return col, err
			}
		}
		// Nothing parsed, format of color was not detected
		return nil, fmt.Errorf("cannot read color string %s", input)
	}

	// try to detect the colorStr format
	// with the following parsing functions in order
	return parseBinder(strings.ToLower(colorStr),
		readNone,
		readHexNum,
		readNamed,
		readRGB,
		readHSL,
	)
}

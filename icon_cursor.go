// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"image/color"
	"log"
	"math"
	"strings"

	"github.com/srwiley/rasterx"
)

type (
	// state saves parsing state information
	state struct {
		name                   string // element name of the state
		style                  PathStyle
		attr                   []xml.Attr // Stored for some tags
		text                   string     // Text accumulates here
		textPath               *textPath  // Set by a <textPath> ancestor
		textArea               *textArea  // Set by a <textArea> ancestor
		inGrad, inDefs, inText bool
		// savedViewBox holds the ViewBox a nested <svg> element replaced,
		// restored when the element's state is popped, so the parent's
		// viewport is in effect again after </svg>. Only the svg draw
		// function sets it.
		savedViewBox    struct{ X, Y, W, H float64 }
		hasSavedViewBox bool
		// pathStart is the length of SvgIcon.SVGPaths when the element
		// started, and group is the group built for it when its opacity is
		// less than one.
		pathStart int
		opacity   float64
		group     *svgGroup
	}

	// textArea holds the layout box of a <textArea> element. A width or height
	// that is auto leaves the corresponding flag clear.
	textArea struct {
		x, y, width, height float64
		hasWidth, hasHeight bool
		align               string
	}

	// textPath holds the geometry and layout attributes of a <textPath> element.
	// spacing is accepted but has no effect: auto is treated as exact.
	textPath struct {
		d, href, side, method, lengthAdjust string
		startOffset, textLength             float64
		percent, hasTextLength              bool
	}

	// definition is used to store XML-tags of SVG source definitions data.
	definition struct {
		ID, Tag string
		Attrs   []xml.Attr
	}

	// glyphPlacement is one glyph drawn by text layout: the font and glyph it
	// came from and the matrix that places its outline.
	glyphPlacement struct {
		fontIndex int
		name      string
		m         rasterx.Matrix2D
	}

	// IconCursor is used while parsing SVG files.
	IconCursor struct {
		PathCursor
		icon   *SvgIcon
		states []state
		grad   *rasterx.Gradient
		fonts  []Ttx
		// tinyFont tracks the <tiny-font> being parsed, if any.
		tinyFont *tinyFontBuilder
		// usedRunes records the runes each font rendered, keyed by font index,
		// so TinyFontSVG can emit only the glyphs an SVG used.
		usedRunes    map[int]map[rune]bool
		textX, textY float64 // current text pen position
		currentDef   []definition
		// activeUses is the set of href ids whose <use> expansion is in progress.
		activeUses map[string]bool
		// useExpansions counts <use> expansions in this parse, so a
		// non-cyclic expansion bomb hits a bound instead of exhausting
		// memory or time.
		useExpansions int
		// rootSvgSeen marks that the document's root <svg> element has been
		// processed, so a later <svg> element is a nested viewport rather
		// than another root.
		rootSvgSeen bool
		// recordGlyphs makes text layout record each glyph placement in
		// glyphs instead of merging the glyph outlines into one path.
		recordGlyphs bool
		glyphs       []glyphPlacement
		// groups is the flat pre-order list of groups being built.
		groups []*svgGroup
	}
)

// ReadGradURL reads an SVG format gradient url
// Since the context of the gradient can affect the colors
// the current fill or line color is passed in and used in
// the case of a nil stopClor value
func (c *IconCursor) ReadGradURL(v string, defaultColor interface{}) (grad rasterx.Gradient, ok bool) {
	if strings.HasPrefix(v, "url(") && strings.HasSuffix(v, ")") {
		urlStr := strings.TrimSpace(v[4 : len(v)-1])
		if strings.HasPrefix(urlStr, "#") {
			var g *rasterx.Gradient
			g, ok = c.icon.Grads[urlStr[1:]]
			if ok {
				grad = localizeGradIfStopClrNil(g, defaultColor)
			}
		}
	}
	return
}

// ReadGradAttr reads an SVG gradient attribute.
func (c *IconCursor) ReadGradAttr(attr xml.Attr) (err error) {
	switch attr.Name.Local {
	case "gradientTransform":
		c.grad.Matrix, err = c.parseTransform(attr.Value)
	case "gradientUnits":
		switch strings.TrimSpace(attr.Value) {
		case "userSpaceOnUse":
			c.grad.Units = rasterx.UserSpaceOnUse
		case "objectBoundingBox":
			c.grad.Units = rasterx.ObjectBoundingBox
		}
	case "spreadMethod":
		switch strings.TrimSpace(attr.Value) {
		case "pad":
			c.grad.Spread = rasterx.PadSpread
		case "reflect":
			c.grad.Spread = rasterx.ReflectSpread
		case "repeat":
			c.grad.Spread = rasterx.RepeatSpread
		}
	}
	return
}

// PushState parses the style element, and push it on the style stack. Only color and opacity are supported
// for fill. Note that this parses both the contents of a style attribute plus
// direct fill and opacity attributes.
func (c *IconCursor) PushState(name string, attrs []xml.Attr) error {
	var pairs, stylePairs []string
	className := ""
	for _, attr := range attrs {
		switch strings.ToLower(attr.Name.Local) {
		case "style":
			stylePairs = append(stylePairs, strings.Split(attr.Value, ";")...)
		case "class":
			className = attr.Value
		default:
			pairs = append(pairs, attr.Name.Local+":"+attr.Value)
		}
	}
	// Make a copy of the top state
	state := c.states[len(c.states)-1]
	state.text = "" // Text does not pass though to the new item
	state.name = name
	// A saved ViewBox belongs to the element that replaced it, so it must
	// not be inherited by its children.
	state.hasSavedViewBox = false
	// vector-effect is not an inherited property.
	state.style.nonScalingStroke = false
	// Opacity applies to the element as a whole and is not inherited.
	state.opacity = 1
	state.group = nil
	state.pathStart = len(c.icon.SVGPaths)
	// In CSS the style attribute wins over a class, and a class wins over a
	// presentation attribute, so they are read in the opposite order.
	if err := c.readStylePairs(&state, pairs); err != nil {
		return err
	}
	c.adaptClasses(&state, className)
	if err := c.readStylePairs(&state, stylePairs); err != nil {
		return err
	}
	// currentColor is inherited as a keyword, so it takes the color property of
	// this element, wherever among its attributes that was set.
	if state.style.fillCurrentColor {
		state.style.fillerColor = state.style.currentColor
	}
	if state.style.lineCurrentColor {
		state.style.linerColor = state.style.currentColor
	}
	if state.opacity < 1 {
		state.group = &svgGroup{start: state.pathStart, opacity: state.opacity}
		c.groups = append(c.groups, state.group)
	}
	c.states = append(c.states, state) // Push style onto stack
	return nil
}

// readStylePairs reads a list of "name:value" properties into st.
func (c *IconCursor) readStylePairs(st *state, pairs []string) error {
	for _, pair := range pairs {
		kv := strings.Split(pair, ":")
		if len(kv) >= 2 {
			k := strings.ToLower(kv[0])
			k = strings.TrimSpace(k)
			v := strings.TrimSpace(kv[1])
			err := c.readStyleAttr(st, k, v)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// popState pops the top state, restoring the ViewBox a nested <svg> element
// saved in it, so the parent's viewport is in effect again after </svg>.
func (c *IconCursor) popState() {
	st := c.states[len(c.states)-1]
	if st.hasSavedViewBox {
		c.icon.ViewBox = st.savedViewBox
	}
	if st.group != nil {
		st.group.end = len(c.icon.SVGPaths)
	}
	c.states = c.states[:len(c.states)-1]
}

func (c *IconCursor) readTransformAttr(m1 rasterx.Matrix2D, k string) (rasterx.Matrix2D, error) {
	ln := len(c.points)
	switch k {
	case "rotate":
		switch ln {
		case 1:
			m1 = m1.Rotate(c.points[0] * math.Pi / 180)
		case 3:
			m1 = m1.Translate(c.points[1], c.points[2]).
				Rotate(c.points[0]*math.Pi/180).
				Translate(-c.points[1], -c.points[2])
		default:
			return m1, errParamMismatch
		}
	case "translate":
		switch ln {
		case 1:
			m1 = m1.Translate(c.points[0], 0)
		case 2:
			m1 = m1.Translate(c.points[0], c.points[1])
		default:
			return m1, errParamMismatch
		}
	case "skewx":
		if ln == 1 {
			m1 = m1.SkewX(c.points[0] * math.Pi / 180)
		} else {
			return m1, errParamMismatch
		}
	case "skewy":
		if ln == 1 {
			m1 = m1.SkewY(c.points[0] * math.Pi / 180)
		} else {
			return m1, errParamMismatch
		}
	case "scale":
		switch ln {
		case 1:
			m1 = m1.Scale(c.points[0], c.points[0])
		case 2:
			m1 = m1.Scale(c.points[0], c.points[1])
		default:
			return m1, errParamMismatch
		}
	case "matrix":
		if ln == 6 {
			m1 = m1.Mult(rasterx.Matrix2D{
				A: c.points[0],
				B: c.points[1],
				C: c.points[2],
				D: c.points[3],
				E: c.points[4],
				F: c.points[5]})
		} else {
			return m1, errParamMismatch
		}
	default:
		return m1, errParamMismatch
	}
	return m1, nil
}

func (c *IconCursor) parseTransform(v string) (rasterx.Matrix2D, error) {
	ts := strings.Split(v, ")")
	m1 := c.states[len(c.states)-1].style.mAdder.M
	for _, t := range ts {
		t = strings.TrimSpace(t)
		if len(t) == 0 {
			continue
		}
		d := strings.Split(t, "(")
		if len(d) != 2 || len(d[1]) < 1 {
			return m1, errParamMismatch // badly formed transformation
		}
		name := strings.ToLower(strings.TrimSpace(d[0]))
		args := d[1]
		if name == "translate" {
			// A translate percentage takes the viewport width for x and its
			// height for y; the other functions take numbers only.
			args = resolvePercentList(args, c.icon.ViewBox.W, c.icon.ViewBox.H)
		}
		err := c.GetPoints(args)
		if err != nil {
			return m1, err
		}
		m1, err = c.readTransformAttr(m1, name)
		if err != nil {
			return m1, err
		}
	}
	return m1, nil
}

func (c *IconCursor) readStyleAttr(st *state, k, v string) error {
	curStyle := &st.style
	switch k {
	case "fill":
		if isCurrentColor(v) {
			curStyle.fillCurrentColor = true // resolved by PushState
			break
		}
		gradient, ok := c.ReadGradURL(v, curStyle.fillerColor)
		if ok {
			curStyle.fillerColor = gradient
			curStyle.fillCurrentColor = false
			break
		}
		col, err := ParseSVGColor(v)
		if err != nil {
			return err
		}
		curStyle.fillerColor = col
		curStyle.fillCurrentColor = false
	case "fill-rule":
		switch v {
		case "nonzero":
			curStyle.UseNonZeroWinding = true
		case "evenodd":
			curStyle.UseNonZeroWinding = false
		}
	case "stroke":
		if isCurrentColor(v) {
			curStyle.lineCurrentColor = true // resolved by PushState
			break
		}
		gradient, ok := c.ReadGradURL(v, curStyle.linerColor)
		if ok {
			curStyle.linerColor = gradient
			curStyle.lineCurrentColor = false
			break
		}
		col, errc := ParseSVGColor(v)
		if errc != nil {
			return errc
		}
		curStyle.lineCurrentColor = false
		if col != nil {
			curStyle.linerColor = col.(color.NRGBA)
		} else {
			curStyle.linerColor = nil
		}
	case "stroke-linegap":
		switch v {
		case "flat":
			curStyle.LineGap = rasterx.FlatGap
		case "round":
			curStyle.LineGap = rasterx.RoundGap
		case "cubic":
			curStyle.LineGap = rasterx.CubicGap
		case "quadratic":
			curStyle.LineGap = rasterx.QuadraticGap
		}
	case "stroke-leadlinecap":
		switch v {
		case "butt":
			curStyle.LeadLineCap = rasterx.ButtCap
		case "round":
			curStyle.LeadLineCap = rasterx.RoundCap
		case "square":
			curStyle.LeadLineCap = rasterx.SquareCap
		case "cubic":
			curStyle.LeadLineCap = rasterx.CubicCap
		case "quadratic":
			curStyle.LeadLineCap = rasterx.QuadraticCap
		}
	case "stroke-linecap":
		switch v {
		case "butt":
			curStyle.LineCap = rasterx.ButtCap
		case "round":
			curStyle.LineCap = rasterx.RoundCap
		case "square":
			curStyle.LineCap = rasterx.SquareCap
		case "cubic":
			curStyle.LineCap = rasterx.CubicCap
		case "quadratic":
			curStyle.LineCap = rasterx.QuadraticCap
		}
	case "stroke-linejoin":
		switch v {
		case "miter":
			curStyle.LineJoin = rasterx.Miter
		case "miter-clip":
			curStyle.LineJoin = rasterx.MiterClip
		case "arc-clip":
			curStyle.LineJoin = rasterx.ArcClip
		case "round":
			curStyle.LineJoin = rasterx.Round
		case "arc":
			curStyle.LineJoin = rasterx.Arc
		case "bevel":
			curStyle.LineJoin = rasterx.Bevel
		}
	case "stroke-miterlimit":
		mLimit, err := parseFloat(v, 64)
		if err != nil {
			return err
		}
		curStyle.MiterLimit = mLimit
	case "stroke-width":
		// A percentage is a fraction of the viewport diagonal, not of either
		// of its sides.
		width, err := resolveDiagonalLength(v, c.icon.ViewBox.W, c.icon.ViewBox.H)
		if err != nil {
			return err
		}
		curStyle.LineWidth = width
	case "stroke-dashoffset":
		// A percentage takes the viewport diagonal, as stroke-width does.
		dashOffset, err := resolveDiagonalLength(v, c.icon.ViewBox.W, c.icon.ViewBox.H)
		if err != nil {
			return err
		}
		curStyle.DashOffset = dashOffset
	case "stroke-dasharray":
		if v != "none" {
			// Every entry of the pattern takes the same diagonal reference.
			dList, err := resolveDiagonalList(v, c.icon.ViewBox.W, c.icon.ViewBox.H)
			if err != nil {
				return err
			}
			curStyle.Dash = dList
			break
		}
	case "opacity":
		op, err := resolveOpacity(v)
		if err != nil {
			return err
		}
		st.opacity = op
	case "stroke-opacity", "fill-opacity":
		// A percentage is a fraction of full opacity, so it resolves the same
		// way on any viewport.
		op, err := resolveOpacity(v)
		if err != nil {
			return err
		}
		if k != "stroke-opacity" {
			curStyle.FillOpacity = op
		}
		if k != "fill-opacity" {
			curStyle.LineOpacity = op
		}
	case "vector-effect":
		curStyle.nonScalingStroke = v == "non-scaling-stroke"
	case "line-height":
		lh, abs, set, err := parseLineHeight(v)
		if err != nil {
			return err
		}
		curStyle.lineHeight = lh
		curStyle.lineHeightAbs = abs
		curStyle.lineHeightSet = set
	case "line-increment":
		if strings.EqualFold(strings.TrimSpace(v), "inherit") {
			break
		}
		li, auto, err := parseLineIncrement(v)
		if err != nil {
			return err
		}
		curStyle.lineIncrement = li
		curStyle.lineIncrementAuto = auto
	case "font-name":
		curStyle.fontIndex = 0
		for i, f := range c.fonts {
			if f.Name == v {
				curStyle.fontIndex = i
				break
			}
		}
	case "color":
		if isCurrentColor(v) {
			break // the inherited color
		}
		col, err := ParseSVGColor(v)
		if err != nil {
			return err
		}
		if col != nil {
			curStyle.currentColor = col
		}
	case "transform":
		m, err := c.parseTransform(v)
		if err != nil {
			return err
		}
		curStyle.mAdder.M = m
	}
	return nil
}

// isCurrentColor reports whether a color value is the currentColor keyword.
func isCurrentColor(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), "currentColor")
}

// parseStopColor parses a stop-color value, resolving currentColor to the
// inherited color property.
func (c *IconCursor) parseStopColor(v string) (color.Color, error) {
	if isCurrentColor(v) {
		return c.states[len(c.states)-1].style.currentColor, nil
	}
	return ParseSVGColor(v)
}

func (c *IconCursor) readStartElement(se xml.StartElement) (err error) {
	var skipDef bool
	if se.Name.Local == "radialGradient" || se.Name.Local == "linearGradient" || c.states[len(c.states)-1].inGrad {
		skipDef = true
	}
	if c.states[len(c.states)-1].inDefs && !skipDef {
		ID := ""
		for _, attr := range se.Attr {
			if attr.Name.Local == "id" {
				ID = attr.Value
			}
		}
		if ID != "" && len(c.currentDef) > 0 {
			c.icon.Defs[c.currentDef[0].ID] = c.currentDef
			c.currentDef = make([]definition, 0)
		}
		c.currentDef = append(c.currentDef, definition{
			ID:    ID,
			Tag:   se.Name.Local,
			Attrs: se.Attr,
		})
		return nil
	}
	df, ok := drawFuncs[se.Name.Local]
	if !ok {
		errStr := "Cannot process svg element " + se.Name.Local
		if c.returnError(errStr) {
			return errors.New(errStr)
		}
		return nil
	}
	err = df(c, se.Attr)
	if err != nil {
		e := fmt.Sprintf("error during processing svg element %s: %s", se.Name.Local, err.Error())
		if c.returnError(e) {
			return errors.New(e)
		}
		err = nil
	}

	if len(c.Path) > 0 {
		//The cursor parsed a path from the xml element
		pathCopy := make(rasterx.Path, len(c.Path))
		copy(pathCopy, c.Path)
		c.icon.SVGPaths = append(c.icon.SVGPaths,
			SvgPath{c.states[len(c.states)-1].style, pathCopy})
		c.Path = c.Path[:0]
	}
	return
}

// adaptClasses applies the rules of every class in the space separated list
// classNames. Where two classes set the same property, the rule that comes later
// in the style sheet wins, whatever the order of the names in the list.
func (c *IconCursor) adaptClasses(st *state, classNames string) {
	if classNames == "" || len(c.icon.classes) == 0 {
		return
	}
	merged := map[string]classValue{}
	for _, name := range strings.Fields(classNames) {
		for k, v := range c.icon.classes[name] {
			if prev, ok := merged[k]; !ok || v.rule > prev.rule {
				merged[k] = v
			}
		}
	}
	for k, v := range merged {
		c.readStyleAttr(st, k, v.value)
	}
}

func (c *IconCursor) returnError(errMsg string) bool {
	if c.ErrorMode == StrictErrorMode {
		return true
	}
	if c.ErrorMode == WarnErrorMode {
		log.Println(errMsg)
	}

	return false
}

func (cursor *IconCursor) readToken(t xml.Token) error {
	var err error
	state := cursor.states[len(cursor.states)-1]
	// Inspect the type of the XML token
	switch se := t.(type) {
	case xml.StartElement:
		// Reads all recognized style attributes from the start element
		// and places it on top of the styleStack
		err = cursor.PushState(se.Name.Local, se.Attr)
		if err != nil {
			return err
		}
		return cursor.readStartElement(se)
	case xml.EndElement:
		switch se.Name.Local {
		case "g":
			if state.inDefs {
				cursor.currentDef = append(cursor.currentDef, definition{
					Tag: "endg",
				})
			}
		case "title":
			cursor.icon.Titles = append(cursor.icon.Titles, state.text)
		case "desc":
			cursor.icon.Descriptions = append(cursor.icon.Descriptions, state.text)
		case "style":
			cursor.icon.classes, err = parseClasses(state.text)
			if err != nil {
				return err
			}
		case "text", "tspan", "textPath", "textArea":
			// Content inside <defs> is not rendered directly.
			if !state.inDefs {
				err = cursor.writeText(&cursor.states[len(cursor.states)-1])
				if err != nil {
					return err
				}
			}
		case "defs":
			if len(cursor.currentDef) > 0 {
				cursor.icon.Defs[cursor.currentDef[0].ID] = cursor.currentDef
				cursor.currentDef = make([]definition, 0)
			}
		case "tiny-font":
			tinyFontEnd(cursor)
		case "glyph":
			tinyGlyphEnd(cursor)
		}
		// pop state
		cursor.popState()
	case xml.CharData:
		cursor.states[len(cursor.states)-1].text += string(se)
	}
	return nil
}

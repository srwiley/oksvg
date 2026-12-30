// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"encoding/xml"
	"errors"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

const (
	// fontScale converts an SVG font-size into the units the glyph outlines are
	// built in: the 90 dpi to 72 pt ratio oksvg has always used, over the
	// fixed.Int26_6 sub-pixel resolution of the font tables.
	fontScale = 125.0 / 72.0 / 64.0

	// textPath attribute values that change layout.
	sideRight     = "right"
	methodStretch = "stretch"
	adjustGlyphs  = "spacingandglyphs"

	// textAreaBreak marks a forced line break recorded by <tbreak>. XML text
	// cannot contain a NUL — not even as a character reference — so the
	// sentinel cannot collide with document content.
	textAreaBreak = "\x00"

	// xmlSpaceNS is the namespace encoding/xml expands the predefined "xml"
	// prefix to, so xml:space attributes arrive under either form.
	xmlSpaceNS = "http://www.w3.org/XML/1998/namespace"

	// textArea text-align values. start is the SVG Tiny 1.2 initial value and
	// resolves to left for left-to-right text, the only direction oksvg lays
	// out. justify is an extension; the specification does not define it.
	alignStart   = "start"
	alignEnd     = "end"
	alignCenter  = "center"
	alignRight   = "right"
	alignJustify = "justify"
)

// svgFunc defines function interface to use as drawing implementation.
type svgFunc func(c *IconCursor, attrs []xml.Attr) error

const (
	// A valid icon does not need deep <use> nesting.
	maxUseDepth = 32
	// This is the real bound: depth alone still allows 2^depth work.
	maxUseExpansions = 10000
)

var (
	drawFuncs = map[string]svgFunc{
		"svg":            svgF,
		"g":              gF,
		"line":           lineF,
		"stop":           stopF,
		"rect":           rectF,
		"circle":         circleF,
		"ellipse":        circleF, //circleF handels ellipse
		"polyline":       polylineF,
		"polygon":        polygonF,
		"path":           pathF,
		"desc":           descF,
		"defs":           defsF,
		"style":          styleF,
		"title":          titleF,
		"text":           textF,
		"tspan":          tSpanF,
		"textPath":       textPathF,
		"textArea":       textAreaF,
		"tbreak":         tbreakF,
		"linearGradient": linearGradientF,
		"radialGradient": radialGradientF,
	}

	// textPathShapes holds the draw functions a <textPath> href may reference.
	textPathShapes = map[string]svgFunc{}

	svgF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		// The root <svg> sets the icon's ViewBox, which sizes the raster.
		// oksvg sizes the raster from the viewBox and ignores the root
		// width and height when a viewBox is present, so the viewport
		// fitting preserveAspectRatio defines is not applied here.
		// A nested <svg> instead establishes a viewport: it saves the
		// ViewBox in effect to restore when the element ends, replaces it
		// with its own for its children's percentage reference, and
		// transforms its children from its viewBox into its viewport.
		root := !c.rootSvgSeen
		c.rootSvgSeen = true
		parentW, parentH := c.icon.ViewBox.W, c.icon.ViewBox.H
		var vbX, vbY, vbW, vbH float64
		var width, height, x, y float64
		var hasViewBox, hasWidth, hasHeight bool
		var err error
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "viewBox":
				err = c.GetPoints(attr.Value)
				if len(c.points) != 4 {
					return errParamMismatch
				}
				vbX, vbY = c.points[0], c.points[1]
				vbW, vbH = c.points[2], c.points[3]
				hasViewBox = true
			case "width":
				if root {
					width, err = parseRootLength(attr.Value)
				} else {
					width, err = resolveLength(attr.Value, parentW)
				}
				hasWidth = true
			case "height":
				if root {
					height, err = parseRootLength(attr.Value)
				} else {
					height, err = resolveLength(attr.Value, parentH)
				}
				hasHeight = true
			case "x":
				if !root {
					x, err = resolveLength(attr.Value, parentW)
				}
			case "y":
				if !root {
					y, err = resolveLength(attr.Value, parentH)
				}
			}
			if err != nil {
				return err
			}
		}
		if root {
			c.icon.ViewBox.X = 0
			c.icon.ViewBox.Y = 0
			c.icon.ViewBox.W = 0
			c.icon.ViewBox.H = 0
			if hasViewBox {
				c.icon.ViewBox.X = vbX
				c.icon.ViewBox.Y = vbY
				c.icon.ViewBox.W = vbW
				c.icon.ViewBox.H = vbH
			}
			if c.icon.ViewBox.W == 0 {
				c.icon.ViewBox.W = width
			}
			if c.icon.ViewBox.H == 0 {
				c.icon.ViewBox.H = height
			}
			return nil
		}
		st := &c.states[len(c.states)-1]
		st.savedViewBox = c.icon.ViewBox
		st.hasSavedViewBox = true
		// A viewport with no width or height takes the full parent
		// viewport, the 100% the SVG specification defines as the default.
		vw, vh := parentW, parentH
		if hasWidth {
			vw = width
		}
		if hasHeight {
			vh = height
		}
		// Map the viewBox into the viewport with the default preserve-
		// AspectRatio of xMidYMid meet, and place the viewport at x, y.
		m := st.style.mAdder.M
		if hasViewBox && vbW > 0 && vbH > 0 && vw > 0 && vh > 0 {
			s := math.Min(vw/vbW, vh/vbH)
			m = m.Translate(x+(vw-vbW*s)/2-vbX*s, y+(vh-vbH*s)/2-vbY*s).Scale(s, s)
		} else {
			m = m.Translate(x, y)
		}
		st.style.mAdder.M = m
		// Children resolve percentages against the nested viewport: its
		// viewBox where it has one, its viewport size where it does not.
		c.icon.ViewBox.X = vbX
		c.icon.ViewBox.Y = vbY
		if hasViewBox {
			c.icon.ViewBox.W = vbW
			c.icon.ViewBox.H = vbH
		} else {
			c.icon.ViewBox.W = vw
			c.icon.ViewBox.H = vh
		}
		return nil
	}

	gF svgFunc = func(*IconCursor, []xml.Attr) error { return nil } // g does nothing but push the style

	rectF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var x, y, w, h, rx, ry float64
		var err error
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "x":
				x, err = resolveLength(attr.Value, vbW)
			case "y":
				y, err = resolveLength(attr.Value, vbH)
			case "width":
				w, err = resolveLength(attr.Value, vbW)
			case "height":
				h, err = resolveLength(attr.Value, vbH)
			case "rx":
				rx, err = resolveLength(attr.Value, vbW)
			case "ry":
				ry, err = resolveLength(attr.Value, vbH)
			}
			if err != nil {
				return err
			}
		}
		if w == 0 || h == 0 {
			return nil
		}
		rasterx.AddRoundRect(x, y, w+x, h+y, rx, ry, 0, rasterx.RoundGap, &c.Path)
		return nil
	}

	circleF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var cx, cy, rx, ry float64
		var err error
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "cx":
				cx, err = resolveLength(attr.Value, vbW)
			case "cy":
				cy, err = resolveLength(attr.Value, vbH)
			case "r":
				rx, err = resolveLength(attr.Value, vbW)
				ry = rx
			case "rx":
				rx, err = resolveLength(attr.Value, vbW)
			case "ry":
				ry, err = resolveLength(attr.Value, vbH)
			}
			if err != nil {
				return err
			}
		}
		if rx == 0 || ry == 0 { // not drawn, but not an error
			return nil
		}
		c.EllipseAt(cx, cy, rx, ry)
		return nil
	}

	lineF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var x1, x2, y1, y2 float64
		var err error
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "x1":
				x1, err = resolveLength(attr.Value, vbW)
			case "x2":
				x2, err = resolveLength(attr.Value, vbW)
			case "y1":
				y1, err = resolveLength(attr.Value, vbH)
			case "y2":
				y2, err = resolveLength(attr.Value, vbH)
			}
			if err != nil {
				return err
			}
		}
		c.Path.Start(fixed.Point26_6{
			X: fixed.Int26_6((x1) * 64),
			Y: fixed.Int26_6((y1) * 64)})
		c.Path.Line(fixed.Point26_6{
			X: fixed.Int26_6((x2) * 64),
			Y: fixed.Int26_6((y2) * 64)})
		return nil
	}

	polylineF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var err error
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "points":
				// The point scanner reads plain numbers only, so a percentage
				// pair is resolved before it runs. Entries alternate the two
				// reference dimensions: an x takes the viewport width, a y the
				// height.
				err = c.GetPoints(resolvePercentList(attr.Value, vbW, vbH))
				if len(c.points)%2 != 0 {
					return errors.New("polygon has odd number of points")
				}
			}
			if err != nil {
				return err
			}
		}
		if len(c.points) >= 4 {
			c.Path.Start(fixed.Point26_6{
				X: fixed.Int26_6((c.points[0]) * 64),
				Y: fixed.Int26_6((c.points[1]) * 64)})
			for i := 2; i < len(c.points)-1; i += 2 {
				c.Path.Line(fixed.Point26_6{
					X: fixed.Int26_6((c.points[i]) * 64),
					Y: fixed.Int26_6((c.points[i+1]) * 64)})
			}
		}
		return nil
	}

	polygonF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		err := polylineF(c, attrs)
		if len(c.points) > 4 {
			c.Path.Stop(true)
		}
		return err
	}

	pathF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var err error
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "d":
				err = c.CompilePath(attr.Value)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}

	descF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		c.icon.Descriptions = append(c.icon.Descriptions, "")
		return nil
	}

	titleF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		c.icon.Titles = append(c.icon.Titles, "")
		return nil
	}

	textF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		c.states[len(c.states)-1].inText = true
		c.states[len(c.states)-1].attr = attrs
		c.textX, c.textY = 0, 0
		return nil
	}

	tSpanF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		// Flush the parent's pending text so the span continues from its pen.
		parent := &c.states[len(c.states)-2]
		if err := c.writeText(parent); err != nil {
			return err
		}
		c.markTextRunStart()
		// Inherit the parent's text attributes, overridden by the span's own.
		st := &c.states[len(c.states)-1]
		st.attr = append(slices.Clone(parent.attr), attrs...)
		return nil
	}

	textPathF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		// Flush the parent's pending text so the path run starts on its own.
		parent := &c.states[len(c.states)-2]
		if err := c.writeText(parent); err != nil {
			return err
		}
		c.markTextRunStart()
		// Inherit the parent's text attributes, overridden by the path's own.
		st := &c.states[len(c.states)-1]
		st.attr = append(slices.Clone(parent.attr), attrs...)
		tp := &textPath{side: "left", method: "align", lengthAdjust: "spacing"}
		var d, path string
		var err error
		vbW := c.icon.ViewBox.W
		for _, a := range attrs {
			switch a.Name.Local {
			case "d":
				d = a.Value
			case "path":
				path = a.Value
			case "href":
				// href takes precedence over the legacy xlink:href.
				if a.Name.Space == "" || tp.href == "" {
					tp.href = a.Value
				}
			case "startOffset":
				// A percentage of startOffset is a fraction of the path's own
				// length, which is not known until the path is drawn, so it is
				// resolved there.
				num, isPercent := cutPercent(a.Value)
				tp.startOffset, err = parseFloat(num, 64)
				tp.percent = isPercent
			case "side":
				tp.side = strings.ToLower(strings.TrimSpace(a.Value))
			case "method":
				tp.method = strings.ToLower(strings.TrimSpace(a.Value))
			case "textLength":
				// A percentage of textLength takes the viewport width, the
				// reference a plain length takes.
				tp.textLength, err = resolveLength(a.Value, vbW)
				tp.hasTextLength = true
			case "lengthAdjust":
				tp.lengthAdjust = strings.ToLower(strings.TrimSpace(a.Value))
			}
			if err != nil {
				return err
			}
		}
		// d is the SVG 2 name; path is its deprecated alias.
		if d != "" {
			tp.d = d
		} else {
			tp.d = path
		}
		st.textPath = tp
		return nil
	}

	textAreaF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		st := &c.states[len(c.states)-1]
		st.inText = true
		st.attr = attrs
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		ta := &textArea{align: alignStart}
		var err error
		for _, a := range attrs {
			switch a.Name.Local {
			case "x":
				ta.x, err = resolveLength(a.Value, vbW)
			case "y":
				ta.y, err = resolveLength(a.Value, vbH)
			case "width":
				if v := strings.TrimSpace(a.Value); v != "auto" {
					ta.width, err = resolveLength(v, vbW)
					ta.hasWidth = true
				}
			case "height":
				if v := strings.TrimSpace(a.Value); v != "auto" {
					ta.height, err = resolveLength(v, vbH)
					ta.hasHeight = true
				}
			case "text-align":
				ta.align = strings.ToLower(strings.TrimSpace(a.Value))
			}
			if err != nil {
				return err
			}
		}
		st.textArea = ta
		c.textX, c.textY = ta.x, ta.y
		return nil
	}

	// tbreak forces a line break in the enclosing text content. The break is
	// recorded on the parent state, which owns the text being accumulated.
	tbreakF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		if len(c.states) > 1 {
			c.states[len(c.states)-2].text += textAreaBreak
		}
		return nil
	}

	defsF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		c.states[len(c.states)-1].inDefs = true
		return nil
	}

	styleF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		return nil
	}

	linearGradientF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var err error
		c.states[len(c.states)-1].inGrad = true
		c.grad = &rasterx.Gradient{Points: [5]float64{0, 0, 1, 0, 0},
			IsRadial: false, Bounds: c.icon.ViewBox, Matrix: rasterx.Identity}
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "id":
				id := attr.Value
				if len(id) >= 0 {
					c.icon.Grads[id] = c.grad
				} else {
					return errZeroLengthID
				}
			case "x1":
				c.grad.Points[0], err = readFraction(attr.Value)
			case "y1":
				c.grad.Points[1], err = readFraction(attr.Value)
			case "x2":
				c.grad.Points[2], err = readFraction(attr.Value)
			case "y2":
				c.grad.Points[3], err = readFraction(attr.Value)
			case "href":
				if strings.HasPrefix(attr.Value, "#") {
					gradID := attr.Value[1:]
					if refGrad, ok := c.icon.Grads[gradID]; ok {
						c.grad.Points = refGrad.Points
						c.grad.Matrix = refGrad.Matrix
						c.grad.Units = refGrad.Units
						c.grad.Spread = refGrad.Spread
						c.grad.Stops = refGrad.Stops
					}
				}
			default:
				err = c.ReadGradAttr(attr)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}

	radialGradientF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		c.states[len(c.states)-1].inGrad = true
		c.grad = &rasterx.Gradient{Points: [5]float64{0.5, 0.5, 0.5, 0.5, 0.5},
			IsRadial: true, Bounds: c.icon.ViewBox, Matrix: rasterx.Identity}
		var setFx, setFy bool
		var err error
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "id":
				id := attr.Value
				if len(id) >= 0 {
					c.icon.Grads[id] = c.grad
				} else {
					return errZeroLengthID
				}
			case "r":
				c.grad.Points[4], err = readFraction(attr.Value)
			case "cx":
				c.grad.Points[0], err = readFraction(attr.Value)
			case "cy":
				c.grad.Points[1], err = readFraction(attr.Value)
			case "fx":
				setFx = true
				c.grad.Points[2], err = readFraction(attr.Value)
			case "fy":
				setFy = true
				c.grad.Points[3], err = readFraction(attr.Value)
			case "href":
				if strings.HasPrefix(attr.Value, "#") {
					gradID := attr.Value[1:]
					if refGrad, ok := c.icon.Grads[gradID]; ok {
						c.grad.Points = refGrad.Points
						c.grad.Matrix = refGrad.Matrix
						c.grad.Units = refGrad.Units
						c.grad.Spread = refGrad.Spread
						c.grad.Stops = refGrad.Stops
					}
				}
			default:
				err = c.ReadGradAttr(attr)
			}
			if err != nil {
				return err
			}
		}
		if !setFx { // set fx to cx by default
			c.grad.Points[2] = c.grad.Points[0]
		}
		if !setFy { // set fy to cy by default
			c.grad.Points[3] = c.grad.Points[1]
		}
		return nil
	}

	stopF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		var err error
		if c.states[len(c.states)-1].inGrad {
			stop := rasterx.GradStop{Opacity: 1.0}
			for _, attr := range attrs {
				switch attr.Name.Local {
				case "offset":
					stop.Offset, err = readFraction(attr.Value)
				case "style":
					for _, style := range strings.Split(attr.Value, ";") {
						keyValue := strings.SplitN(style, ":", 2)
						if len(keyValue) != 2 {
							continue
						}
						key := strings.TrimSpace(keyValue[0])
						value := strings.TrimSpace(keyValue[1])
						switch key {
						case "stop-color":
							stop.StopColor, err = c.parseStopColor(value)
						case "stop-opacity":
							// A percentage is a fraction of full opacity, so it
							// takes no viewport dimension as its reference.
							stop.Opacity, err = resolveOpacity(value)
						}
						if err != nil {
							return err
						}
					}
				case "stop-color":
					stop.StopColor, err = c.parseStopColor(attr.Value)
				case "stop-opacity":
					// A percentage is a fraction of full opacity, so it takes no
					// viewport dimension as its reference.
					stop.Opacity, err = resolveOpacity(attr.Value)
				}
				if err != nil {
					return err
				}
			}
			c.grad.Stops = append(c.grad.Stops, stop)
		}
		return nil
	}
	useF svgFunc = func(c *IconCursor, attrs []xml.Attr) error {
		entry := len(c.states)
		defer func() {
			// On an error path the definition's states were pushed but
			// never popped. Drop them so later elements inherit the
			// correct style, restoring any nested <svg> viewport.
			for len(c.states) > entry {
				c.popState()
			}
		}()
		var (
			href string
			x, y float64
			err  error
		)
		vbW, vbH := c.icon.ViewBox.W, c.icon.ViewBox.H
		for _, attr := range attrs {
			switch attr.Name.Local {
			case "href":
				href = attr.Value
			case "x":
				x, err = resolveLength(attr.Value, vbW)
			case "y":
				y, err = resolveLength(attr.Value, vbH)
			}
			if err != nil {
				return err
			}
		}
		// Translate the Style adder matrix by use's x and y
		c.states[len(c.states)-1].style.mAdder.M =
			c.states[len(c.states)-1].style.mAdder.M.Translate(x, y)
		if href == "" {
			return errors.New("only use tags with href is supported")
		}
		if !strings.HasPrefix(href, "#") {
			return errors.New("only the ID CSS selector is supported")
		}
		id := href[1:]
		if c.activeUses[id] {
			return errors.New("recursive <use> reference to \"" + href + "\"")
		}
		defs, ok := c.icon.Defs[id]
		if !ok {
			return errors.New("href ID in use statement was not found in saved defs")
		}
		if c.activeUses == nil {
			c.activeUses = make(map[string]bool)
		}
		if len(c.activeUses) >= maxUseDepth {
			return errors.New("maximum <use> depth exceeded")
		}
		if c.useExpansions >= maxUseExpansions {
			return errors.New("maximum <use> expansion count exceeded")
		}
		c.useExpansions++
		c.activeUses[id] = true
		defer delete(c.activeUses, id)
		for _, def := range defs {
			if def.Tag == "endg" {
				// pop style
				c.popState()
				continue
			}
			if err = c.PushState(def.Tag, def.Attrs); err != nil {
				return err
			}
			df, ok := drawFuncs[def.Tag]
			if !ok {
				errStr := "Cannot process svg element " + def.Tag
				switch c.ErrorMode {
				case StrictErrorMode:
					return errors.New(errStr)
				case WarnErrorMode:
					log.Println(errStr)
				}
				return nil
			}
			if err := df(c, def.Attrs); err != nil {
				return err
			}
			//Did c.Path get added to during the drawFunction call iteration?
			if len(c.Path) > 0 {
				//The cursor parsed a path from the xml element
				pathCopy := make(rasterx.Path, len(c.Path))
				copy(pathCopy, c.Path)
				c.icon.SVGPaths = append(c.icon.SVGPaths, SvgPath{c.states[len(c.states)-1].style, pathCopy})
				c.Path = c.Path[:0]
			}
			if def.Tag != "g" {
				// pop style
				c.popState()
			}
		}
		return nil
	}
)

func init() {
	// avoids cyclical static declaration
	// called on package initialization
	drawFuncs["use"] = useF
	// textPathShapes resolves the basic shapes a <textPath> href may reference.
	for _, tag := range []string{"path", "rect", "circle", "ellipse", "line", "polyline", "polygon"} {
		textPathShapes[tag] = drawFuncs[tag]
	}
}

// markTextRunStart excludes text flushed from a parent while entering a
// nested text element from that element's own opacity group.
func (cursor *IconCursor) markTextRunStart() {
	st := &cursor.states[len(cursor.states)-1]
	st.pathStart = len(cursor.icon.SVGPaths)
	if st.group != nil {
		st.group.start = st.pathStart
	}
}

func (cursor *IconCursor) writeText(st *state) (err error) {
	if len(cursor.fonts) == 0 {
		return
	}
	tx, ty := cursor.textX, cursor.textY
	vbW, vbH := cursor.icon.ViewBox.W, cursor.icon.ViewBox.H
	kerning := true
	letterSpacing := 0.0
	fontSize := 12.0
	// xml:space="preserve" keeps runs of white space as written; the default
	// collapses them. A <textArea> always wraps at word boundaries, so it
	// does not honor the attribute.
	preserve := false
	var rotateList, dxList, dyList []float64

	// A letter-spacing percentage resolves against the computed font-size,
	// which a font-size attr may set after letter-spacing in st.attr, so
	// font-size is resolved before the attribute loop. A font-size percentage
	// resolves against the inherited font-size, not the viewport; parent attrs
	// precede the span's own in st.attr, so fontSize holds the inherited value
	// as each is resolved.
	for _, a := range st.attr {
		if a.Name.Local == "font-size" {
			fontSize, err = resolveLength(a.Value, fontSize)
			if err != nil {
				return err
			}
		}
	}

	for _, a := range st.attr {
		switch a.Name.Local {
		case "x":
			tx, err = resolveLength(a.Value, vbW)
		case "y":
			ty, err = resolveLength(a.Value, vbH)
		case "dx":
			dxList, err = resolveLengthList(a.Value, vbW)
		case "dy":
			dyList, err = resolveLengthList(a.Value, vbH)
		case "rotate":
			rotateList, err = ReadFloatList(a.Value)
		case "font-kerning":
			v := strings.ToLower(a.Value)
			if v == "none" || v == "false" || v == "no" || v == "0" {
				kerning = false
			}
		case "letter-spacing":
			// A percentage resolves against the computed font-size, not the
			// viewport; the scale below converts the result to user units.
			letterSpacing, err = resolveLength(a.Value, fontSize)
		case "space":
			preserve = (a.Name.Space == "xml" || a.Name.Space == xmlSpaceNS) &&
				strings.TrimSpace(a.Value) == "preserve"
		}
		if err != nil {
			return err
		}
	}
	// Positioning attributes apply once; later spans continue from the pen.
	st.attr = slices.DeleteFunc(st.attr, func(a xml.Attr) bool {
		switch a.Name.Local {
		case "x", "y", "dx", "dy", "rotate":
			return true
		}
		return false
	})
	raw := st.text
	st.text = ""

	scale := fontSize * fontScale
	letterSpacing *= scale
	curStyle := st.style
	fontIndex := min(curStyle.fontIndex, len(cursor.fonts)-1)

	if st.textArea != nil {
		cursor.writeTextArea(st, raw, scale, letterSpacing, kerning, fontIndex)
		cursor.textX, cursor.textY = tx, ty
		return
	}

	posX, posY := tx, ty

	if len(dxList) == 0 {
		dxList = []float64{0}
	}
	if len(dyList) == 0 {
		dyList = []float64{0}
	}
	if len(rotateList) == 0 {
		rotateList = []float64{0}
	}

	if len(raw) > 0 {
		text := raw
		if !preserve {
			// Collapse runs of white space, as xml:space="default" requires.
			text = strings.Join(strings.Fields(raw), " ")
			if text == "" {
				// A run of only white space collapses to a single space,
				// keeping sibling spans separated without doubling it.
				text = " "
			} else {
				// A span keeps one boundary space so it stays separated from
				// its siblings; the text run itself is trimmed at its start.
				// A trailing space only advances the pen, which is discarded
				// at the run's end.
				if st.name == "tspan" && raw[0] <= ' ' {
					text = " " + text
				}
				if raw[len(raw)-1] <= ' ' {
					text += " "
				}
			}
		}
		// A run with nothing to draw skips the glyph loop entirely; a
		// preserved run of white space still advances the pen.
		if text != "" {
			if st.textPath != nil {
				cursor.writeTextPath(st, text, scale, letterSpacing, kerning, fontIndex)
				cursor.textX, cursor.textY = posX, posY
				return
			}
			posX, posY = cursor.drawTextRun(st, text, scale, letterSpacing, 0, kerning, fontIndex,
				posX, posY, dxList, dyList, rotateList, 0)
		}
	}
	cursor.textX, cursor.textY = posX, posY
	return
}

// drawTextRun renders text from posX, posY, stepping through the per-glyph dx,
// dy and rotate lists, and returns the advanced pen position. A positive maxX
// drops the glyphs that would extend past it. wordSpacing widens every space,
// which is how a justified line is stretched.
func (cursor *IconCursor) drawTextRun(st *state, text string, scale, letterSpacing, wordSpacing float64,
	kerning bool, fontIndex int, posX, posY float64,
	dxList, dyList, rotateList []float64, maxX float64) (float64, float64) {
	var allPaths rasterx.Path
	dxIdx, dyIdx, rotateIdx := 0, 0, 0
	lastGName := ""
	for i, r := range text {
		dx, dy, rotate := 0.0, 0.0, 0.0
		if len(dxList) > 0 {
			dx = dxList[dxIdx]
			if dxIdx < len(dxList)-1 {
				dxIdx++
			}
		}
		if len(dyList) > 0 {
			dy = dyList[dyIdx]
			if dyIdx < len(dyList)-1 {
				dyIdx++
			}
		}
		if len(rotateList) > 0 {
			rotate = rotateList[rotateIdx]
			if rotateIdx < len(rotateList)-1 {
				rotateIdx++
			}
		}

		m := rasterx.Identity.Translate(posX+dx, posY+dy).Rotate(rotate*math.Pi/180).Scale(scale, scale)
		gname, p, advance, kern := cursor.fonts[fontIndex].runeToPaths(r, lastGName, m, kerning)
		lastGName = gname
		// Drop a glyph that would extend past the right edge rather than
		// letting it overhang the box. The advance carries the kern
		// adjustment and the glyph's own width, so a kerned pair is not
		// dropped for room it no longer needs.
		if maxX > 0 && posX+float64(advance.X)/64*scale > maxX {
			break
		}
		cursor.noteRune(fontIndex, r)

		if cursor.recordGlyphs {
			if gname != "" {
				cursor.glyphs = append(cursor.glyphs, glyphPlacement{
					fontIndex, gname, m.Translate(float64(kern)/64, 0)})
			}
		} else if len(p) > 0 {
			allPaths = append(allPaths, p...)
		}

		posX += float64(advance.X) / 64 * scale
		posY += float64(advance.Y) / 64 * scale

		if r == ' ' {
			posX += wordSpacing
		}
		if i < len(text)-1 {
			posX += letterSpacing
		}
	}

	if len(allPaths) > 0 {
		cursor.icon.SVGPaths = append(cursor.icon.SVGPaths, SvgPath{st.style, allPaths})
	}
	return posX, posY
}

// textAreaLine is one laid-out line of a <textArea>. last marks the final line
// of its paragraph, which justify leaves unstretched.
type textAreaLine struct {
	text string
	last bool
}

// textWidth returns the advance width of s at the given scale, kern pairs and
// letter-spacing included, as drawTextRun advances the pen.
func (cursor *IconCursor) textWidth(s string, scale, letterSpacing float64, kerning bool, fontIndex int) float64 {
	font := &cursor.fonts[fontIndex]
	sum, n := 0.0, 0
	lastG := ""
	for _, r := range s {
		if g, ok := font.GlyphForRune(r); ok {
			if len(lastG) > 0 && kerning {
				if k, ok := font.KernTable[lastG+":"+g.Name]; ok {
					sum += float64(k) / 64 * scale
				}
			}
			sum += float64(g.Width) / 64 * scale
			lastG = g.Name
		} else {
			lastG = ""
		}
		n++
	}
	if n > 1 {
		sum += letterSpacing * float64(n-1)
	}
	return sum
}

// textAreaLines breaks raw into the lines a <textArea> renders. A forced break
// starts a new line, and a positive width wraps at word boundaries.
func (cursor *IconCursor) textAreaLines(raw string, width, scale, letterSpacing float64, kerning bool, fontIndex int) []textAreaLine {
	var lines []textAreaLine
	for _, para := range strings.Split(raw, textAreaBreak) {
		words := strings.Fields(para)
		if len(words) == 0 {
			lines = append(lines, textAreaLine{last: true})
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if width <= 0 || cursor.textWidth(line+" "+w, scale, letterSpacing, kerning, fontIndex) <= width {
				line += " " + w
				continue
			}
			lines = append(lines, textAreaLine{text: line})
			line = w
		}
		lines = append(lines, textAreaLine{text: line, last: true})
	}
	return lines
}

// textAreaLineIncrement returns the block-progression size of a line in user
// units. An explicit line-increment takes precedence, then an explicit
// line-height, and otherwise SVG Tiny 1.2's auto value: 1.1 times the largest
// font-size in the line.
func (cursor *IconCursor) textAreaLineIncrement(st *state, fontSize float64) float64 {
	if !st.style.lineIncrementAuto {
		return st.style.lineIncrement
	}
	if st.style.lineHeightSet {
		if st.style.lineHeightAbs {
			return st.style.lineHeight
		}
		return st.style.lineHeight * fontSize
	}
	return 1.1 * fontSize
}

// textAreaBaselineOffset returns how far below the top of a line box the
// baseline sits. SVG Tiny 1.2 places the dominant baseline where it would
// appear for the first character's font at a font-size equal to the line
// increment, so the ascent scales with the line increment.
func (cursor *IconCursor) textAreaBaselineOffset(fontIndex int, lineIncrement float64) float64 {
	return cursor.fonts[fontIndex].Ascent() * lineIncrement * fontScale / 64
}

// writeTextArea lays a <textArea> run out in wrapped lines inside its box.
// As SVG Tiny 1.2 specifies, x and y are the top-left corner of the region,
// each line box starts at the top of the region and steps down by the line
// increment, and any line that does not fit inside the region is not rendered.
func (cursor *IconCursor) writeTextArea(st *state, raw string, scale, letterSpacing float64,
	kerning bool, fontIndex int) {
	ta := st.textArea
	maxX := 0.0
	if ta.hasWidth {
		maxX = ta.x + ta.width
	}
	fontSize := scale / fontScale
	lineIncrement := cursor.textAreaLineIncrement(st, fontSize)
	ascent := cursor.textAreaBaselineOffset(fontIndex, lineIncrement)
	lineTop := ta.y
	for _, line := range cursor.textAreaLines(raw, ta.width, scale, letterSpacing, kerning, fontIndex) {
		if ta.hasHeight && lineTop+lineIncrement > ta.y+ta.height+1e-9 {
			break
		}
		baseline := lineTop + ascent
		lineTop += lineIncrement
		if line.text == "" {
			continue
		}
		x, wordSpacing := ta.x, 0.0
		if ta.hasWidth {
			slack := ta.width - cursor.textWidth(line.text, scale, letterSpacing, kerning, fontIndex)
			switch ta.align {
			case alignEnd, alignRight:
				x += slack
			case alignCenter:
				x += slack / 2
			case alignJustify:
				if gaps := strings.Count(line.text, " "); gaps > 0 && !line.last {
					wordSpacing = slack / float64(gaps)
				}
			}
		}
		clip := maxX
		if wordSpacing > 0 {
			// A stretched line ends exactly at the box edge, so clipping it
			// would only risk dropping its last glyph to rounding.
			clip = 0
		}
		cursor.drawTextRun(st, line.text, scale, letterSpacing, wordSpacing, kerning, fontIndex,
			x, baseline, nil, nil, nil, clip)
	}
}
func (c *IconCursor) textPathGeometry(tp *textPath) rasterx.Path {
	if tp.d != "" {
		pc := &PathCursor{ErrorMode: c.ErrorMode}
		// A valid prefix before an error is used as is; only a path with no
		// segments at all falls back to the referenced element.
		if err := pc.CompilePath(tp.d); err == nil || len(pc.Path) > 0 {
			return pc.Path
		}
	}
	if !strings.HasPrefix(tp.href, "#") {
		return nil
	}
	defs, ok := c.icon.Defs[tp.href[1:]]
	if !ok {
		return nil
	}
	// The shape functions read only the embedded PathCursor, so share the
	// parent's icon rather than allocating a fresh one with unused maps.
	pc := &IconCursor{PathCursor: PathCursor{ErrorMode: c.ErrorMode}, icon: c.icon}
	for _, def := range defs {
		if def.Tag == "endg" {
			continue
		}
		if df, ok := textPathShapes[def.Tag]; ok {
			df(pc, def.Attrs)
		}
		break
	}
	return pc.Path
}

// pathPoint is a point on a flattened path with its distance from the start.
type pathPoint struct {
	x, y, dist float64
}

// flattenPath approximates a path with a polyline and cumulative arc lengths.
func flattenPath(p rasterx.Path) []pathPoint {
	pts := make([]pathPoint, 0, len(p))
	dist := 0.0
	var cur, start [2]float64
	add := func(x, y float64) {
		if n := len(pts); n > 0 {
			dist += math.Hypot(x-pts[n-1].x, y-pts[n-1].y)
		}
		pts = append(pts, pathPoint{x, y, dist})
	}
	f := func(i int) float64 { return float64(p[i]) / 64 }
	for i := 0; i < len(p); {
		switch rasterx.PathCommand(p[i]) {
		case rasterx.PathMoveTo:
			cur = [2]float64{f(i + 1), f(i + 2)}
			start = cur
			add(cur[0], cur[1])
			i += 3
		case rasterx.PathLineTo:
			cur = [2]float64{f(i + 1), f(i + 2)}
			add(cur[0], cur[1])
			i += 3
		case rasterx.PathQuadTo:
			c := [2]float64{f(i + 1), f(i + 2)}
			e := [2]float64{f(i + 3), f(i + 4)}
			n := curveSteps(cur, c, e)
			for s := 1; s <= n; s++ {
				t := float64(s) / float64(n)
				u := 1 - t
				add(u*u*cur[0]+2*u*t*c[0]+t*t*e[0], u*u*cur[1]+2*u*t*c[1]+t*t*e[1])
			}
			cur = e
			i += 5
		case rasterx.PathCubicTo:
			c1 := [2]float64{f(i + 1), f(i + 2)}
			c2 := [2]float64{f(i + 3), f(i + 4)}
			e := [2]float64{f(i + 5), f(i + 6)}
			n := curveSteps(cur, c1, c2, e)
			for s := 1; s <= n; s++ {
				t := float64(s) / float64(n)
				u := 1 - t
				add(u*u*u*cur[0]+3*u*u*t*c1[0]+3*u*t*t*c2[0]+t*t*t*e[0],
					u*u*u*cur[1]+3*u*u*t*c1[1]+3*u*t*t*c2[1]+t*t*t*e[1])
			}
			cur = e
			i += 7
		case rasterx.PathClose:
			cur = start
			add(cur[0], cur[1])
			i++
		default:
			i++
		}
	}
	return pts
}

// curveSteps returns a flattening step count proportional to the control polygon length.
func curveSteps(pts ...[2]float64) int {
	ln := 0.0
	for i := 1; i < len(pts); i++ {
		ln += math.Hypot(pts[i][0]-pts[i-1][0], pts[i][1]-pts[i-1][1])
	}
	return int(math.Min(math.Max(ln/2, 4), 100))
}

// reversePath returns pts reversed, with distances measured from the new start.
func reversePath(pts []pathPoint) []pathPoint {
	total := pts[len(pts)-1].dist
	out := make([]pathPoint, len(pts))
	for i, p := range pts {
		out[len(pts)-1-i] = pathPoint{p.x, p.y, total - p.dist}
	}
	return out
}

// pointAt returns the position and unit tangent at distance d along pts.
func pointAt(pts []pathPoint, d float64) (x, y, tx, ty float64) {
	if len(pts) < 2 {
		if len(pts) == 1 {
			return pts[0].x, pts[0].y, 1, 0
		}
		return 0, 0, 1, 0
	}
	lo, hi := 1, len(pts)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if pts[mid].dist < d {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	a, b := pts[lo-1], pts[lo]
	t := 0.0
	if seg := b.dist - a.dist; seg > 0 {
		t = (d - a.dist) / seg
	}
	x, y = a.x+t*(b.x-a.x), a.y+t*(b.y-a.y)
	dx, dy := b.x-a.x, b.y-a.y
	if l := math.Hypot(dx, dy); l > 0 {
		tx, ty = dx/l, dy/l
	} else {
		tx = 1
	}
	return
}

// writeTextPath lays a text run along the path of a <textPath> element.
func (cursor *IconCursor) writeTextPath(st *state, text string, scale, letterSpacing float64,
	kerning bool, fontIndex int) {
	tp := st.textPath
	pts := flattenPath(cursor.textPathGeometry(tp))
	if len(pts) < 2 {
		return
	}
	if tp.side == sideRight {
		pts = reversePath(pts)
	}
	total := pts[len(pts)-1].dist
	start := tp.startOffset
	if tp.percent {
		start *= total / 100
	}
	font := &cursor.fonts[fontIndex]

	// Advance widths in user units, and the run's total advance.
	runes := []rune(text)
	adv := make([]float64, len(runes))
	sum := 0.0
	for i, r := range runes {
		if g, ok := font.GlyphForRune(r); ok {
			adv[i] = float64(g.Width) / 64 * scale
		}
		sum += adv[i]
	}
	sum += letterSpacing * float64(len(adv)-1)

	// textLength forces the run's total advance; stretch fits it to the path.
	glyphScale, gap := 1.0, letterSpacing
	if tp.hasTextLength && sum > 0 {
		if tp.lengthAdjust == adjustGlyphs {
			glyphScale = tp.textLength / sum
		} else if n := len(adv) - 1; n > 0 {
			gap += (tp.textLength - sum) / float64(n)
		}
	}
	if tp.method == methodStretch && sum > 0 {
		glyphScale *= (total - start) / sum
	}

	var allPaths rasterx.Path
	pen := start
	lastGName := ""
	for i, r := range runes {
		a := adv[i] * glyphScale
		d := pen + a/2
		pen += a + gap*glyphScale
		if d > total {
			break // the rest of the run lies past the end of the path
		}
		if d < 0 {
			continue
		}
		px, py, tx, ty := pointAt(pts, d)
		// Back the glyph up by half its advance so its midpoint sits on d.
		px -= a / 2 * tx
		py -= a / 2 * ty
		angle := math.Atan2(ty, tx)
		m := rasterx.Identity.Translate(px, py).Rotate(angle).
			Scale(scale*glyphScale, scale)
		gname, p, _, kern := font.runeToPaths(r, lastGName, m, kerning)
		lastGName = gname
		cursor.noteRune(fontIndex, r)
		if cursor.recordGlyphs {
			if gname != "" {
				cursor.glyphs = append(cursor.glyphs, glyphPlacement{
					fontIndex, gname, m.Translate(float64(kern)/64, 0)})
			}
		} else {
			allPaths = append(allPaths, p...)
		}
	}
	if len(allPaths) > 0 {
		cursor.icon.SVGPaths = append(cursor.icon.SVGPaths, SvgPath{st.style, allPaths})
	}
}

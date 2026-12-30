// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"github.com/srwiley/rasterx"
)

// svgGroup is a range of SvgIcon.SVGPaths drawn together and composited with
// opacity before being drawn into its parent.
type svgGroup struct {
	start, end int
	opacity    float64
	children   []*svgGroup
}

// SvgIcon holds data from parsed SVGs.
type SvgIcon struct {
	ViewBox      struct{ X, Y, W, H float64 }
	Titles       []string // Title elements collect here
	Descriptions []string // Description elements collect here
	Grads        map[string]*rasterx.Gradient
	Defs         map[string][]definition
	SVGPaths     []SvgPath
	Transform    rasterx.Matrix2D
	classes      map[string]map[string]classValue
	groups       []*svgGroup
}

// Draw the compiled SVG icon into the GraphicContext.
// All elements should be contained by the Bounds rectangle of the SvgIcon.
func (s *SvgIcon) Draw(r *rasterx.Dasher, opacity float64) {
	s.draw(r, opacity)
}

// SetTarget sets the Transform matrix to draw within the bounds of the
// rectangle arguments. The viewBox is fitted to the w and h of those
// arguments, so its origin need not be 0 0.
func (s *SvgIcon) SetTarget(x, y, w, h float64) {
	// A viewBox of either size zero has nothing to scale, so the icon
	// draws unit for unit at x, y rather than dividing by zero.
	scaleW, scaleH := 1.0, 1.0
	if s.ViewBox.W > 0 {
		scaleW = w / s.ViewBox.W
	}
	if s.ViewBox.H > 0 {
		scaleH = h / s.ViewBox.H
	}
	// rasterx's Translate and Scale each right-multiply, so the Scale
	// reaches a point first. The translation must therefore already be
	// expressed in scaled units, which is what puts the viewBox origin,
	// and with it the whole icon, on the target rectangle.
	s.Transform = rasterx.Identity.
		Translate(x-s.ViewBox.X*scaleW, y-s.ViewBox.Y*scaleH).
		Scale(scaleW, scaleH)
}

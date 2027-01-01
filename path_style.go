// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"image/color"

	"github.com/srwiley/rasterx"
)

// PathStyle holds the state of the SVG style.
type PathStyle struct {
	FillOpacity, LineOpacity          float64
	LineWidth, DashOffset, MiterLimit float64
	Dash                              []float64
	UseNonZeroWinding                 bool
	fillerColor, linerColor           interface{} // either color.Color or rasterx.Gradient
	LineGap                           rasterx.GapFunc
	LeadLineCap                       rasterx.CapFunc // This is used if different than LineCap
	LineCap                           rasterx.CapFunc
	LineJoin                          rasterx.JoinMode
	mAdder                            rasterx.MatrixAdder // current transform
	fontIndex                         int                 // index into IconCursor.fonts
	currentColor                      color.Color         // the color property, used by currentColor
	fillCurrentColor                  bool                // fill is currentColor, so it follows currentColor
	lineCurrentColor                  bool                // stroke is currentColor, so it follows currentColor
	lineHeight                        float64             // multiple of font-size, or user units when lineHeightAbs
	lineHeightAbs                     bool                // lineHeight is an absolute length, not a multiple
	lineHeightSet                     bool                // line-height was specified, not the normal default
	lineIncrement                     float64             // line-increment in user units when not auto
	lineIncrementAuto                 bool                // line-increment is auto, the Tiny 1.2 initial value
	nonScalingStroke                  bool                // vector-effect is non-scaling-stroke
}

// styleAttribute describes draw options, such as {"fill":"black"; "stroke":"white"}.
type styleAttribute = map[string]string

// classValue is the value a class gives to a property, with the position in the
// style sheet of the rule that set it.
type classValue struct {
	value string
	rule  int
}

// DefaultStyle sets the default PathStyle to fill black, nonzero winding rule,
// full opacity, no stroke, a stroke width of 1, ButtCap line end and Miter line
// connect with a miter limit of 4, as the SVG specification defines them.
var DefaultStyle = PathStyle{
	FillOpacity:       1,
	LineOpacity:       1,
	LineWidth:         1,
	MiterLimit:        4,
	UseNonZeroWinding: true,
	fillerColor:       color.NRGBA{0x00, 0x00, 0x00, 0xff},
	LineCap:           rasterx.ButtCap,
	LineJoin:          rasterx.Miter,
	mAdder:            rasterx.MatrixAdder{M: rasterx.Identity},
	currentColor:      color.NRGBA{0x00, 0x00, 0x00, 0xff},
	lineHeight:        1.2,
	lineIncrementAuto: true,
}

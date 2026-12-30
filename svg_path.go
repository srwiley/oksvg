// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"image/color"
	"math"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// SvgPath binds a style to a path.
type SvgPath struct {
	PathStyle
	Path rasterx.Path
}

// transformScanner warps the points a rasterx.Scanner receives through a matrix.
// It lets a Dasher build a stroke outline in one coordinate space while the
// outline is accumulated in another.
type transformScanner struct {
	rasterx.Scanner
	matrix rasterx.Matrix2D
}

// Start starts a new path at the given point, transformed by the matrix.
func (ts *transformScanner) Start(a fixed.Point26_6) {
	ts.Scanner.Start(ts.matrix.TFixed(a))
}

// Line adds a line segment to the path, transformed by the matrix.
func (ts *transformScanner) Line(b fixed.Point26_6) {
	ts.Scanner.Line(ts.matrix.TFixed(b))
}

// isAnisotropic reports whether m is not a uniform scale plus rotation and
// reflection, that is, whether it scales the x and y axes differently or shears.
func isAnisotropic(m rasterx.Matrix2D) bool {
	x2 := m.A*m.A + m.B*m.B
	y2 := m.C*m.C + m.D*m.D
	dot := m.A*m.C + m.B*m.D
	scale := math.Max(x2, y2)
	if scale == 0 {
		return false
	}
	const eps = 1e-9
	return math.Abs(x2-y2) > eps*scale || math.Abs(dot) > eps*scale
}

// Keep the paint's unpremultiplied channels and scale its own alpha.
// rasterx.ApplyOpacity replaces the alpha instead.
func solidPaint(c color.Color, opacity float64) color.NRGBA {
	paint := color.NRGBAModel.Convert(c).(color.NRGBA)
	paint.A = uint8(float64(paint.A) * opacity)
	return paint
}

// Draw the compiled SvgPath into the Dasher.
func (svgp *SvgPath) Draw(r *rasterx.Dasher, opacity float64) {
	svgp.DrawTransformed(r, opacity, rasterx.Identity)
}

// DrawTransformed draws the compiled SvgPath into the Dasher while applying transform t.
func (svgp *SvgPath) DrawTransformed(r *rasterx.Dasher, opacity float64, t rasterx.Matrix2D) {
	m := svgp.mAdder.M
	total := t.Mult(m)
	svgp.mAdder.M = total
	defer func() { svgp.mAdder.M = m }() // Restore untransformed matrix
	if svgp.fillerColor != nil {
		r.Clear()
		rf := &r.Filler
		rf.SetWinding(svgp.UseNonZeroWinding)
		svgp.mAdder.Adder = rf // This allows transformations to be applied
		svgp.Path.AddTo(&svgp.mAdder)

		switch fillerColor := svgp.fillerColor.(type) {
		case color.Color:
			rf.SetColor(solidPaint(fillerColor, svgp.FillOpacity*opacity))
		case rasterx.Gradient:
			if fillerColor.Units == rasterx.ObjectBoundingBox {
				fRect := rf.Scanner.GetPathExtent()
				mnx, mny := float64(fRect.Min.X)/64, float64(fRect.Min.Y)/64
				mxx, mxy := float64(fRect.Max.X)/64, float64(fRect.Max.Y)/64
				fillerColor.Bounds.X, fillerColor.Bounds.Y = mnx, mny
				fillerColor.Bounds.W, fillerColor.Bounds.H = mxx-mnx, mxy-mny
			}
			rf.SetColor(fillerColor.GetColorFunction(svgp.FillOpacity * opacity))
		}
		rf.Draw()
		// default is true
		rf.SetWinding(true)
	}
	if svgp.linerColor != nil {
		r.Clear()
		lineGap := svgp.LineGap
		if lineGap == nil {
			lineGap = DefaultStyle.LineGap
		}
		lineCap := svgp.LineCap
		if lineCap == nil {
			lineCap = DefaultStyle.LineCap
		}
		leadLineCap := lineCap
		if svgp.LeadLineCap != nil {
			leadLineCap = svgp.LeadLineCap
		}
		// A non-scaling stroke keeps its lengths in device units.
		scaled := !svgp.nonScalingStroke
		anisotropic := scaled && isAnisotropic(total)
		lineWidth, dash, dashOffset := svgp.LineWidth, svgp.Dash, svgp.DashOffset
		if scaled && !anisotropic {
			// The path is stroked in device space, so the lengths that shape
			// the stroke have to be in device units too.
			scale := math.Hypot(total.A, total.B)
			lineWidth *= scale
			dashOffset *= scale
			dash = make([]float64, len(svgp.Dash))
			for i, d := range svgp.Dash {
				dash[i] = d * scale
			}
		}
		r.SetStroke(fixed.Int26_6(lineWidth*64),
			fixed.Int26_6(svgp.MiterLimit*64), leadLineCap, lineCap,
			lineGap, svgp.LineJoin, dash, dashOffset)
		if anisotropic {
			// A non-uniform transform turns the circular pen into an ellipse.
			// Stroke the untransformed path in local space so the pen stays
			// circular there, then warp the stroke outline into device space.
			scanner := r.Scanner
			r.Scanner = &transformScanner{Scanner: scanner, matrix: total}
			svgp.Path.AddTo(r)
			r.Scanner = scanner
		} else {
			svgp.mAdder.Adder = r
			svgp.Path.AddTo(&svgp.mAdder)
		}
		switch linerColor := svgp.linerColor.(type) {
		case color.Color:
			r.SetColor(solidPaint(linerColor, svgp.LineOpacity*opacity))
		case rasterx.Gradient:
			if linerColor.Units == rasterx.ObjectBoundingBox {
				fRect := r.Scanner.GetPathExtent()
				mnx, mny := float64(fRect.Min.X)/64, float64(fRect.Min.Y)/64
				mxx, mxy := float64(fRect.Max.X)/64, float64(fRect.Max.Y)/64
				linerColor.Bounds.X, linerColor.Bounds.Y = mnx, mny
				linerColor.Bounds.W, linerColor.Bounds.H = mxx-mnx, mxy-mny
			}
			r.SetColor(linerColor.GetColorFunction(svgp.LineOpacity * opacity))
		}
		r.Draw()
	}
}

// GetFillColor returns the fill color of the SvgPath if one is defined and otherwise returns colornames.Black
func (svgp *SvgPath) GetFillColor() color.Color {
	return getColor(svgp.fillerColor)
}

// GetLineColor returns the stroke color of the SvgPath if one is defined and otherwise returns colornames.Black
func (svgp *SvgPath) GetLineColor() color.Color {
	return getColor(svgp.linerColor)
}

// SetFillColor sets the fill color of the SvgPath
func (svgp *SvgPath) SetFillColor(clr color.Color) {
	svgp.fillerColor = clr
}

// SetLineColor sets the line color of the SvgPath
func (svgp *SvgPath) SetLineColor(clr color.Color) {
	svgp.linerColor = clr
}

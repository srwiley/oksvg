package oksvg

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/srwiley/rasterx"
)

// scannerOffsets describes geometry offsets (painted spans) and source offsets
// (color sampling), which are different for the supported rasterx scanners.
type scannerOffsets struct {
	geometry image.Point
	source   image.Point
}

// renderTarget is either the destination scanner or an offscreen RGBA layer.
// Layers use path coordinates before the destination scanner's geometry offset.
type renderTarget struct {
	dasher    *rasterx.Dasher
	dst       draw.Image
	rgba      *image.RGBA
	offsets   scannerOffsets
	transform rasterx.Matrix2D
	direct    bool
}

func newOffscreenTarget(bounds image.Rectangle, offsets scannerOffsets, transform rasterx.Matrix2D) renderTarget {
	img := image.NewRGBA(bounds)
	scanner := rasterx.NewScannerGV(bounds.Dx(), bounds.Dy(), img, bounds)
	scanner.Offset = offsets.geometry.Add(offsets.source)
	return renderTarget{
		dasher:    rasterx.NewDasher(bounds.Dx(), bounds.Dy(), scanner),
		dst:       img,
		rgba:      img,
		offsets:   offsets,
		transform: transform,
	}
}

// Draw renders the icon, using an offscreen layer whenever opacity has to be
// applied to a collection of paths rather than to each path independently.
func (s *SvgIcon) draw(r *rasterx.Dasher, opacity float64) {
	if len(s.SVGPaths) == 0 {
		return
	}
	// The Draw argument is paint opacity, as in the original implementation.
	// SVG group opacity is a separate whole-group composite operation.
	if len(s.groups) == 0 {
		for i := range s.SVGPaths {
			s.SVGPaths[i].DrawTransformed(r, opacity, s.Transform)
		}
		return
	}
	if opacity <= 0 {
		return
	}

	offsets := scannerOffsetsFor(r.Scanner)
	if gv := scannerGV(r.Scanner); gv != nil && gv.Dest != nil && !gv.Dest.Bounds().Empty() {
		target := renderTarget{
			dasher: r, dst: gv.Dest, offsets: offsets,
			transform: s.Transform, direct: true,
		}
		s.drawRange(&target, 0, len(s.SVGPaths), s.groups, opacity)
		return
	}

	// Render in path coordinates, then paint through scanners which do not
	// expose a destination image.
	transform := s.Transform
	bounds := s.contentBounds(transform)
	if bounds.Empty() {
		return
	}
	target := newOffscreenTarget(bounds, offsets, transform)
	s.drawRange(&target, 0, len(s.SVGPaths), s.groups, opacity)
	compositeScanner(r, target.rgba, 1, offsets)
}

// drawRange draws paths [start, end) in document order. An opacity group is
// rendered into a new layer and composited once, after all of its children.
func (s *SvgIcon) drawRange(target *renderTarget, start, end int, groups []*svgGroup, paintOpacity float64) {
	end = min(end, len(s.SVGPaths))
	i, gi := start, 0
	for i < end {
		if gi < len(groups) && groups[gi].start == i {
			g := groups[gi]
			gi++
			groupEnd := min(g.end, end)
			if g.opacity > 0 {
				if g.opacity < 1 {
					layer := newOffscreenTarget(target.dst.Bounds(), target.offsets, target.transform)
					s.drawRange(&layer, g.start, groupEnd, g.children, paintOpacity)
					if target.direct {
						compositeScanner(target.dasher, layer.rgba, g.opacity, target.offsets)
					} else {
						compositeOver(target.dst, layer.rgba, g.opacity)
					}
				} else {
					s.drawRange(target, g.start, groupEnd, g.children, paintOpacity)
				}
			}
			i = groupEnd
			continue
		}
		s.SVGPaths[i].DrawTransformed(target.dasher, paintOpacity, target.transform)

		i++
	}
}

// compositeOver draws src over dst with the given opacity.
func compositeOver(dst draw.Image, src *image.RGBA, opacity float64) {
	if opacity <= 0 || src.Bounds().Empty() {
		return
	}
	if opacity >= 1 {
		draw.Draw(dst, src.Bounds(), src, src.Bounds().Min, draw.Over)
		return
	}
	draw.Draw(dst, src.Bounds(), scaledRGBA{src, opacity}, src.Bounds().Min, draw.Over)
}

// compositeScanner paints an offscreen layer through the original scanner.
// This preserves its clip and painter. Layers use path coordinates, so the
// original scanner supplies the geometry offset. Its color function also has
// the geometry and source offsets; subtract both when sampling the layer.
func compositeScanner(r *rasterx.Dasher, src *image.RGBA, opacity float64, offsets scannerOffsets) {
	if opacity <= 0 || src.Bounds().Empty() {
		return
	}
	if opacity > 1 {
		opacity = 1
	}
	source := scaledRGBA{src, opacity}
	bounds := src.Bounds()
	sampling := offsets.geometry.Add(offsets.source)

	r.Clear()
	r.Filler.SetWinding(true)
	r.SetColor(rasterx.ColorFunc(func(x, y int) color.Color {
		return source.At(x-sampling.X, y-sampling.Y)
	}))
	rasterx.AddRect(float64(bounds.Min.X), float64(bounds.Min.Y),
		float64(bounds.Max.X), float64(bounds.Max.Y), 0, &r.Filler)
	r.Filler.Draw()
	r.Clear()
}

// scaledRGBA scales the premultiplied channels of an RGBA image by opacity.
type scaledRGBA struct {
	src     *image.RGBA
	opacity float64
}

func (s scaledRGBA) ColorModel() color.Model { return color.RGBAModel }
func (s scaledRGBA) Bounds() image.Rectangle { return s.src.Bounds() }
func (s scaledRGBA) At(x, y int) color.Color {
	c := s.src.RGBAAt(x, y)
	return color.RGBA{
		R: uint8(float64(c.R) * s.opacity),
		G: uint8(float64(c.G) * s.opacity),
		B: uint8(float64(c.B) * s.opacity),
		A: uint8(float64(c.A) * s.opacity),
	}
}

// buildGroupTree nests the flat pre-order list of groups into a tree of
// top-level groups.
func buildGroupTree(flat []*svgGroup) []*svgGroup {
	// A group may already have been linked by an earlier call. Rebuilding the
	// tree must replace those links rather than append duplicate children.
	for _, g := range flat {
		if g != nil {
			g.children = nil
		}
	}

	var root []*svgGroup
	var stack []*svgGroup
	for _, g := range flat {
		// Empty groups have no paths to composite; invalid ranges cannot be
		// drawn safely. Omitting both also ensures drawRange always advances.
		if g == nil || g.end <= g.start {
			continue
		}
		for len(stack) > 0 && g.start >= stack[len(stack)-1].end {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			root = append(root, g)
		} else {
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, g)
		}
		stack = append(stack, g)
	}
	return root
}

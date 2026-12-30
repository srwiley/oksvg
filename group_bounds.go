package oksvg

import (
	"image"
	reflectpkg "reflect"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// boundsScanner records the device-space extents of paths without painting
// them. It is used only when the destination scanner does not expose its
// canvas bounds.
type boundsScanner struct {
	current, total         fixed.Rectangle26_6
	haveCurrent, haveTotal bool
}

func (b *boundsScanner) add(p fixed.Point26_6) {
	if !b.haveCurrent {
		b.current.Min, b.current.Max = p, p
		b.haveCurrent = true
		return
	}
	if p.X < b.current.Min.X {
		b.current.Min.X = p.X
	}
	if p.Y < b.current.Min.Y {
		b.current.Min.Y = p.Y
	}
	if p.X > b.current.Max.X {
		b.current.Max.X = p.X
	}
	if p.Y > b.current.Max.Y {
		b.current.Max.Y = p.Y
	}
}

func (b *boundsScanner) Start(p fixed.Point26_6) { b.add(p) }
func (b *boundsScanner) Line(p fixed.Point26_6)  { b.add(p) }

func (b *boundsScanner) Draw() {
	if !b.haveCurrent {
		return
	}
	if !b.haveTotal {
		b.total = b.current
		b.haveTotal = true
		return
	}
	if b.current.Min.X < b.total.Min.X {
		b.total.Min.X = b.current.Min.X
	}
	if b.current.Min.Y < b.total.Min.Y {
		b.total.Min.Y = b.current.Min.Y
	}
	if b.current.Max.X > b.total.Max.X {
		b.total.Max.X = b.current.Max.X
	}
	if b.current.Max.Y > b.total.Max.Y {
		b.total.Max.Y = b.current.Max.Y
	}
}

func (b *boundsScanner) GetPathExtent() fixed.Rectangle26_6 {
	if !b.haveCurrent {
		return fixed.Rectangle26_6{}
	}
	return b.current
}

func (b *boundsScanner) SetBounds(int, int)      {}
func (b *boundsScanner) SetColor(interface{})    {}
func (b *boundsScanner) SetWinding(bool)         {}
func (b *boundsScanner) SetClip(image.Rectangle) {}
func (b *boundsScanner) Clear()                  { b.current = fixed.Rectangle26_6{}; b.haveCurrent = false }

// contentBounds measures transformed path geometry without painting it. The
// extra pixel on each side keeps antialiased edge coverage inside the layer.
func (s *SvgIcon) contentBounds(transform rasterx.Matrix2D) image.Rectangle {
	scanner := new(boundsScanner)
	r := rasterx.NewDasher(0, 0, scanner)
	for i := range s.SVGPaths {
		s.SVGPaths[i].DrawTransformed(r, 1, transform)
	}
	if !scanner.haveTotal {
		return image.Rectangle{}
	}
	return image.Rect(
		int(scanner.total.Min.X>>6)-1,
		int(scanner.total.Min.Y>>6)-1,
		int(scanner.total.Max.X>>6)+2,
		int(scanner.total.Max.Y>>6)+2,
	)
}

// scannerGV returns the standard ScannerGV, including one embedded in a
// wrapper scanner. It is nil for scanners whose destination is not exposed.
func scannerGV(scanner rasterx.Scanner) *rasterx.ScannerGV {
	if gv, ok := scanner.(*rasterx.ScannerGV); ok {
		return gv
	}
	return scannerGVValue(reflectpkg.ValueOf(scanner))
}

func scannerGVValue(v reflectpkg.Value) *rasterx.ScannerGV {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflectpkg.Ptr || v.Kind() == reflectpkg.Interface {
		if v.IsNil() {
			return nil
		}
		if v.CanInterface() {
			if gv, ok := v.Interface().(*rasterx.ScannerGV); ok {
				return gv
			}
		}
		return scannerGVValue(v.Elem())
	}
	if v.Kind() != reflectpkg.Struct {
		return nil
	}
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		if !t.Field(i).Anonymous || !v.Field(i).CanInterface() {
			continue
		}
		if nested, ok := v.Field(i).Interface().(rasterx.Scanner); ok {
			if gv := scannerGV(nested); gv != nil {
				return gv
			}
		}
	}
	return nil
}

// scannerOffsetsFor identifies the standard scanners without making oksvg
// depend on the optional ScanFT module. ScannerGV has a source offset only;
// ScannerFT has geometry offsets Dx/Dy and samples colors at painted spans.
func scannerOffsetsFor(scanner rasterx.Scanner) scannerOffsets {
	if gv := scannerGV(scanner); gv != nil {
		return scannerOffsets{source: gv.Offset}
	}
	return scannerOffsetsValue(reflectpkg.ValueOf(scanner))
}

func scannerOffsetsValue(v reflectpkg.Value) scannerOffsets {
	for v.IsValid() && (v.Kind() == reflectpkg.Ptr || v.Kind() == reflectpkg.Interface) {
		if v.IsNil() {
			return scannerOffsets{}
		}
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflectpkg.Struct {
		return scannerOffsets{}
	}
	if x, ok := scannerInt(v, "Dx"); ok {
		if y, ok := scannerInt(v, "Dy"); ok {
			return scannerOffsets{geometry: image.Pt(x, y)}
		}
	}
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if !t.Field(i).Anonymous || !field.CanInterface() {
			continue
		}
		if nested, ok := field.Interface().(rasterx.Scanner); ok {
			return scannerOffsetsFor(nested)
		}
	}
	return scannerOffsets{}
}

func scannerInt(v reflectpkg.Value, name string) (int, bool) {
	field := v.FieldByName(name)
	if !field.IsValid() {
		return 0, false
	}
	switch field.Kind() {
	case reflectpkg.Int, reflectpkg.Int8, reflectpkg.Int16, reflectpkg.Int32, reflectpkg.Int64:
		return int(field.Int()), true
	}
	return 0, false
}

// Copyright 2026 The oksvg Authors. All rights reserved.
//
// Issue 65: percentage lengths. Every case checks that a percentage resolves to
// the same pixels the equivalent absolute length produces.
package oksvg_test

import (
	"fmt"
	"image"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

func TestPercentRootDimensions(t *testing.T) {
	// Issue 65: percentage root width/height are valid SVG and carry no
	// absolute size, so they must not fail parsing or crowd out the viewBox.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%" viewBox="0 0 40 40"><rect width="40" height="40"/></svg>`
	for _, mode := range []ErrorMode{StrictErrorMode, IgnoreErrorMode} {
		icon, err := ReadIconStream(strings.NewReader(src), mode)
		if err != nil {
			t.Fatalf("%v: %v", mode, err)
		}
		if icon.ViewBox.W != 40 || icon.ViewBox.H != 40 {
			t.Fatalf("%v: ViewBox = %v, want 0 0 40 40", mode, icon.ViewBox)
		}
		img := drawSVG(t, src)
		if _, _, _, a := img.At(20, 20).RGBA(); a != 0xFFFF {
			t.Errorf("%v: center pixel should be opaque, got %v", mode, img.At(20, 20))
		}
	}
}

func TestPercentRectGeometry(t *testing.T) {
	// Rect percentages resolve against the viewport: x, width and rx
	// against its width, y, height and ry against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect x="10%" y="10%" width="50%" height="50%"/></svg>`
	img := drawSVG(t, src)
	// The rect spans (10,10) to (60,60).
	for _, p := range [][2]int{{30, 30}, {15, 55}, {55, 15}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 5}, {65, 65}, {55, 5}, {5, 55}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}
}

func TestPercentRectCornerRadii(t *testing.T) {
	// rx takes the viewport width and ry the viewport height: on a 200x100
	// viewport rx="25%" is 50 and ry="10%" is 10, so the 100x100 rect at
	// the origin keeps a square corner past x=50 or y=10.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><rect width="100" height="100" rx="25%" ry="10%"/></svg>`
	img := drawSVG(t, src)
	for _, p := range [][2]int{{25, 5}, {60, 60}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	// Swapping the two references would fill (12,1) and empty (1,12).
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{12, 1}, 0}, {[2]int{1, 12}, 0xFFFF}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentCircleGeometry(t *testing.T) {
	// Circle percentages resolve against the viewport: cx and r against its
	// width, cy against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50%" cy="50%" r="25%"/></svg>`
	img := drawSVG(t, src)
	// The circle is centered at (50,50) with radius 25, spanning (25,25) to (75,75).
	for _, p := range [][2]int{{50, 50}, {35, 50}, {60, 40}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{21, 50}, {79, 50}, {50, 21}, {50, 79}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// An ellipse takes rx from the viewport width and ry from its height:
	// on a 200x100 viewport, rx="25%" is 50 and ry="10%" is 10.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><ellipse cx="50" cy="50" rx="25%" ry="10%"/></svg>`
	img = drawSVG(t, esrc)
	// Swapping the two references would fill (50,35) and empty (90,50).
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{90, 50}, 0xFFFF}, {[2]int{50, 45}, 0xFFFF}, {[2]int{50, 35}, 0}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentLineGeometry(t *testing.T) {
	// Line percentages resolve against the viewport: x1 and x2 against its
	// width, y1 and y2 against its height.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><line x1="10%" y1="10%" x2="90%" y2="90%" stroke="black"/></svg>`
	img := drawSVG(t, src)
	// The line runs from (10,10) to (90,90), one pixel wide.
	for _, p := range [][2]int{{50, 50}, {30, 30}, {70, 70}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a == 0 {
			t.Errorf("pixel %v should be covered, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 5}, {95, 95}, {50, 20}, {20, 50}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// On a 200x100 viewport a horizontal line at half height runs from
	// x=50 to x=150: x takes the width, y the height.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><line x1="25%" y1="50%" x2="75%" y2="50%" stroke="black"/></svg>`
	img = drawSVG(t, esrc)
	// Taking x from the height would end the line at x=75, and taking y from
	// the width would put it at y=100, off the canvas.
	var cover uint32
	for y := 0; y < 100; y++ {
		_, _, _, a := img.At(100, y).RGBA()
		cover += a
	}
	if cover < 0xFFFF*9/10 || cover > 0xFFFF*11/10 {
		t.Errorf("column x=100 covered %d of 65535, want one pixel", cover)
	}
	for _, p := range [][2]int{{30, 50}, {170, 50}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}
}

func TestPercentUseGeometry(t *testing.T) {
	// Use percentages resolve against the viewport: x against its width,
	// y against its height. They translate the referenced definition.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` +
		`<defs><rect id="r" width="20" height="20"/></defs>` +
		`<use href="#r" x="10%" y="20%"/></svg>`
	img := drawSVG(t, src)
	// The rect moves to (10,20) and spans (10,20) to (30,40).
	for _, p := range [][2]int{{15, 25}, {25, 35}, {12, 38}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	for _, p := range [][2]int{{5, 25}, {35, 25}, {15, 15}, {15, 45}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("pixel %v should be empty, got %v", p, img.At(p[0], p[1]))
		}
	}

	// On a 200x100 viewport the rect moves to (20,20): x takes the width
	// and y the height.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<defs><rect id="r" width="20" height="20"/></defs>` +
		`<use href="#r" x="10%" y="20%"/></svg>`
	img = drawSVG(t, esrc)
	// Taking x from the height would move the rect to x=10, and taking y
	// from the width would move it to y=40.
	for _, tc := range []struct {
		p    [2]int
		want uint32
	}{{[2]int{25, 25}, 0xFFFF}, {[2]int{35, 25}, 0xFFFF}, {[2]int{15, 25}, 0}, {[2]int{25, 45}, 0}} {
		if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a != tc.want {
			t.Errorf("pixel %v: alpha = %d, want %d", tc.p, a, tc.want)
		}
	}
}

func TestPercentTextGeometry(t *testing.T) {
	// Text percentages resolve against the viewport: x against its width,
	// y against its height. Rendering at a percentage position must give the
	// same image as rendering at the matching absolute position.
	const body = `<text x="%s" y="%s" font-size="20">Hi</text>`
	render := func(vb, x, y string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, x, y))
	}

	img := render("0 0 100 100", "10%", "50%")
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	if n := ink(img).n; n < 20 {
		t.Fatalf("percent text covered %d pixels, want glyph pixels", n)
	}
	// The pen sits left of the glyphs, so pixels well behind its start stay empty.
	if _, _, _, a := img.At(3, 45).RGBA(); a != 0 {
		t.Errorf("pixel (3, 45) should be empty, got %v", img.At(3, 45))
	}
	if !sameImage(img, render("0 0 100 100", "10", "50")) {
		t.Error(`x="10%" y="50%" on a 100x100 viewport differs from x="10" y="50"`)
	}

	// On a 200x100 viewport x="5%" y="50%" lands at (10, 50): x takes the
	// width and y the height. Taking x from the height would put the pen at
	// x=5, and taking y from the width would put it at y=100, off the canvas.
	img = render("0 0 200 100", "5%", "50%")
	if n := ink(img).n; n < 20 {
		t.Fatalf("percent text covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 200 100", "10", "50")) {
		t.Error(`x="5%" y="50%" on a 200x100 viewport differs from x="10" y="50"`)
	}
}

func TestPercentFontSizeGeometry(t *testing.T) {
	// font-size percentages resolve against the inherited font-size, not the
	// viewport: 150% of the default 12 is 18 on any viewport. The glyphs are
	// placed at x=10 y=50 so they stay inside the canvas.
	const body = `<text x="10" y="50" font-size="%s">Hi</text>`
	render := func(vb, size string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, size))
	}

	img := render("0 0 100 100", "150%")
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	if n := ink(img).n; n < 20 {
		t.Fatalf("percent font-size covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 100 100", "18")) {
		t.Error(`font-size="150%" on a 100x100 viewport differs from font-size="18"`)
	}

	// On a 200x100 viewport the percentage still resolves against the
	// font-size: a viewport reference would scale the glyphs by 3 instead of
	// 1.5, changing the image.
	img = render("0 0 200 100", "150%")
	if n := ink(img).n; n < 20 {
		t.Fatalf("percent font-size covered %d pixels, want glyph pixels", n)
	}
	if !sameImage(img, render("0 0 200 100", "18")) {
		t.Error(`font-size="150%" on a 200x100 viewport differs from font-size="18"`)
	}
}

func TestPercentTextPathGeometry(t *testing.T) {
	// textPath percentages: startOffset takes a fraction of the path's own
	// length, textLength takes the viewport width. Both are checked against
	// the absolute values they must equal, on a path from x=0 to x=100.
	const body = `<text><textPath href="#p" %s>Hi</textPath></text>`
	render := func(vb, attrs string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+
				`<defs><path id="p" d="M0 50H100"/></defs>`+body+`</svg>`, vb, attrs))
	}
	// The glyphs must really be drawn, so the identity checks below cannot
	// pass by comparing two empty images.
	drawn := func(img image.Image, what string) {
		if n := ink(img).n; n < 20 {
			t.Fatalf("%s covered %d pixels, want glyph pixels", what, n)
		}
	}

	// startOffset="50%" of a 100 long path is 50, the same as startOffset="50".
	// On a 200 wide viewport it is still 50: the path length is the reference,
	// not the viewport. Taking the viewport width would start the run at x=100.
	img := render("0 0 100 100", `startOffset="50%"`)
	drawn(img, "percent startOffset")
	if !sameImage(img, render("0 0 100 100", `startOffset="50"`)) {
		t.Error(`startOffset="50%" differs from startOffset="50"`)
	}
	drawn(render("0 0 200 100", `startOffset="50%"`), "percent startOffset on a 200 wide viewport")
	if !sameImage(render("0 0 200 100", `startOffset="50%"`), render("0 0 200 100", `startOffset="50"`)) {
		t.Error(`startOffset="50%" on a 200x100 viewport differs from startOffset="50"`)
	}

	// textLength="50%" of a 100 wide viewport is 50, the same as
	// textLength="50". On a 200 wide viewport it is 100, which stretches the
	// run further than the absolute 50 does, so the reference is the viewport
	// width and not the path length.
	drawn(render("0 0 100 100", `textLength="50%"`), "percent textLength")
	if !sameImage(render("0 0 100 100", `textLength="50%"`), render("0 0 100 100", `textLength="50"`)) {
		t.Error(`textLength="50%" differs from textLength="50"`)
	}
	drawn(render("0 0 200 100", `textLength="50%"`), "percent textLength on a 200 wide viewport")
	if !sameImage(render("0 0 200 100", `textLength="50%"`), render("0 0 200 100", `textLength="100"`)) {
		t.Error(`textLength="50%" on a 200x100 viewport differs from textLength="100"`)
	}
	if sameImage(render("0 0 200 100", `textLength="50%"`), render("0 0 200 100", `textLength="50"`)) {
		t.Error(`textLength="50%" on a 200x100 viewport still matches textLength="50"`)
	}
}

func TestPercentOpacityGeometry(t *testing.T) {
	// An opacity percentage is a fraction of full opacity, so it takes no
	// viewport dimension as its reference: 50% is 0.5 on any viewport. Taking
	// the viewport width or height instead would scale it by 1 or 2 and clamp
	// it back to fully opaque, so a wrong reference shows up as opaque pixels.
	const (
		filled = `<rect width="100" height="100" fill="black" %s/>`
		// A filled rect hides its own stroke, so stroke-opacity is checked on
		// a stroke wide enough to cover the probe point on its own.
		stroked = `<rect width="100" height="100" fill="none" stroke="black" stroke-width="100" %s/>`
	)
	render := func(vb, body, attrs string) image.Image {
		return drawSVG(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, attrs))
	}
	for _, tc := range []struct {
		name, body, attr string
		p                [2]int
	}{
		{"opacity attr", filled, `opacity="50%"`, [2]int{50, 50}},
		{"opacity style", filled, `style="opacity:50%"`, [2]int{50, 50}},
		{"fill-opacity", filled, `fill-opacity="50%"`, [2]int{50, 50}},
		{"stroke-opacity", stroked, `stroke-opacity="50%"`, [2]int{50, 50}},
	} {
		// Half opacity over black is alpha 127 of 255, so a viewport reference
		// that clamps back to 1 shows up as an opaque pixel here.
		abs := strings.ReplaceAll(tc.attr, "50%", "0.5")
		for _, vb := range []string{"0 0 100 100", "0 0 200 100"} {
			img := render(vb, tc.body, tc.attr)
			if _, _, _, a := img.At(tc.p[0], tc.p[1]).RGBA(); a == 0 || a == 0xFFFF {
				t.Errorf("%s on %s: pixel %v = %v, want a partly transparent black",
					tc.name, vb, tc.p, img.At(tc.p[0], tc.p[1]))
			}
			if !sameImage(img, render(vb, tc.body, abs)) {
				t.Errorf("%s=%s on %s differs from %s", tc.name, tc.attr, vb, abs)
			}
		}
	}
}

func TestPercentStrokeWidthGeometry(t *testing.T) {
	// A stroke-width percentage is a fraction of the viewport diagonal,
	// sqrt(w^2+h^2)/sqrt(2), not of either side. On a 200x100 viewport the
	// diagonal is 158.114, so 10% is 15.811, where the width would give 20 and
	// the height 10. On a square viewport all three agree, so only the
	// non-square case tells the reference apart.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" stroke-width="%s"/></svg>`
	render := func(vb, w string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, w))
	}
	// The square viewport case passes with a side as the reference too, so it
	// only checks the percentage parses at all.
	if !sameImage(render("0 0 100 100", "10%"), render("0 0 100 100", "10")) {
		t.Errorf(`stroke-width="10%%" on a 100x100 viewport differs from 10`)
	}
	img := render("0 0 200 100", "10%")
	if !sameImage(img, render("0 0 200 100", "15.811388300841895")) {
		t.Errorf(`stroke-width="10%%" on a 200x100 viewport differs from 15.811388300841895`)
	}
	for _, wrong := range []string{"20", "10"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`stroke-width="10%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}
}

func TestPercentStrokeWidthInheritance(t *testing.T) {
	// The normalized diagonals of 140x20 and 70x10 are 100 and 50.
	const line = `<path d="M0 5H70" stroke="black"/>`
	for _, tc := range []struct{ name, doc, width string }{
		{"root", `<svg viewBox="0 0 140 20" stroke-width="%s">` + line + `</svg>`, "14"},
		{"nested", `<svg viewBox="0 0 140 20"><svg width="70" height="10" style="stroke-width:%s">` + line + `</svg></svg>`, "7"},
		{"inherited", `<svg viewBox="0 0 140 20"><g stroke-width="%s"><svg viewBox="0 0 70 10">` + line + `</svg></g></svg>`, "7"},
		{"overridden", `<svg viewBox="0 0 140 20" stroke-width="%s"><g stroke-width="3">` + line + `</g></svg>`, "3"},
	} {
		got := drawSVG(t, fmt.Sprintf(tc.doc, "14%"))
		want := drawSVG(t, fmt.Sprintf(tc.doc, tc.width))
		if !sameImage(got, want) {
			t.Errorf("%s: inherited 14%% stroke differs from %s", tc.name, tc.width)
		}
	}
}

func TestPercentStrokeDashGeometry(t *testing.T) {
	// A dash length takes the viewport diagonal, sqrt(w^2+h^2)/sqrt(2), as
	// stroke-width does. On a 200x100 viewport that is 158.114, so 10% is
	// 15.811 where the width would give 20 and the height 10; on a square
	// viewport all three agree. The dash pattern of the drawn line has to be
	// visible for the offset and the array to affect any pixel, so the pattern
	// below is 10 on, 30 off, a period of 40 that no reference multiple hits.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" ` +
		`stroke-dasharray="10 30" stroke-dashoffset="%s"/></svg>`
	render := func(vb, off string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, off))
	}
	// The square viewport case passes with a side as the reference too, so it
	// only checks the percentage parses at all.
	if !sameImage(render("0 0 100 100", "10%"), render("0 0 100 100", "10")) {
		t.Errorf(`stroke-dashoffset="10%%" on a 100x100 viewport differs from 10`)
	}
	img := render("0 0 200 100", "10%")
	if !sameImage(img, render("0 0 200 100", "15.811388300841896")) {
		t.Errorf(`stroke-dashoffset="10%%" on a 200x100 viewport differs from 15.811388300841896`)
	}
	for _, wrong := range []string{"20", "10"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`stroke-dashoffset="10%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}

	// Every entry of an array takes the same diagonal, so 10%,20% on 200x100 is
	// 15.811,31.623 and not the 20,40 the width would give.
	const arraySrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<path d="M0 50H200" fill="none" stroke="black" stroke-dasharray="%s"/></svg>`
	renderArray := func(vb, dash string) image.Image {
		return drawSVG(t, fmt.Sprintf(arraySrc, vb, dash))
	}
	if !sameImage(renderArray("0 0 200 100", "10%,20%"),
		renderArray("0 0 200 100", "15.811388300841896 31.622776601683793")) {
		t.Errorf(`stroke-dasharray="10%%,20%%" on a 200x100 viewport differs from 15.811388300841896 31.622776601683793`)
	}
	if !sameImage(renderArray("0 0 100 100", "10%,20%"), renderArray("0 0 100 100", "10 20")) {
		t.Errorf(`stroke-dasharray="10%%,20%%" on a 100x100 viewport differs from 10 20`)
	}
	img = renderArray("0 0 200 100", "10%,20%")
	for _, wrong := range []string{"20 40", "10 20"} {
		if sameImage(img, renderArray("0 0 200 100", wrong)) {
			t.Errorf(`stroke-dasharray="10%%,20%%" on a 200x100 viewport matches the %s reference`, wrong)
		}
	}
}

func TestPercentStopOpacityGeometry(t *testing.T) {
	// A stop-opacity percentage is a fraction of full opacity, so it takes no
	// viewport dimension as its reference: 50% is 0.5 on any viewport. Taking
	// the viewport width or height instead would scale it by 1 or 2, and the
	// alpha the gradient applies wraps or clamps to a different value, so a
	// wrong reference shows up as a different pixel.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<defs><linearGradient id="g">` +
		`<stop offset="0" stop-color="red" %s/>` +
		`<stop offset="1" stop-color="blue"/>` +
		`</linearGradient></defs>` +
		`<rect width="100" height="100" fill="url(#g)"/></svg>`
	render := func(vb, stopAttr string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, stopAttr))
	}
	for _, tc := range []struct{ name, attr string }{
		{"stop-opacity attr", `stop-opacity="50%"`},
		{"stop-opacity style", `style="stop-opacity:50%"`},
	} {
		// Half opacity over the red stop is alpha 127 of 255, so a viewport
		// reference that wraps or clamps the alpha shows up as a different
		// pixel here.
		abs := strings.ReplaceAll(tc.attr, "50%", "0.5")
		for _, vb := range []string{"0 0 100 100", "0 0 200 100"} {
			img := render(vb, tc.attr)
			if _, _, _, a := img.At(0, 0).RGBA(); a == 0 || a == 0xFFFF {
				t.Errorf("%s on %s: pixel (0,0) = %v, want a partly transparent red",
					tc.name, vb, img.At(0, 0))
			}
			if !sameImage(img, render(vb, abs)) {
				t.Errorf("%s=%s on %s differs from %s", tc.name, tc.attr, vb, abs)
			}
		}
	}
}

func TestPercentPointsGeometry(t *testing.T) {
	// A point list alternates the two reference dimensions, as its entries do:
	// an x takes the viewport width and a y the viewport height. The scanner
	// reads plain numbers only, so without resolving first a percentage would
	// be read as the number before its sign, silently placing the point at the
	// percentage rather than at the fraction of the reference.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<%s points="%s" fill="black"/></svg>`
	render := func(tag, vb, pts string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, tag, pts))
	}
	// A triangle with its apex at 50%,50%, filled down the left edge.
	for _, tc := range []struct{ tag, vb, absApex, unresolved string }{
		{"polygon", "0 0 100 100", "50,50", "50,50"},
		{"polyline", "0 0 100 100", "50,50", "50,50"},
		{"polygon", "0 0 200 100", "100,50", "50,50"},
		{"polyline", "0 0 200 100", "100,50", "50,50"},
	} {
		img := render(tc.tag, tc.vb, "0,0 50%,50% 0,100")
		// On the square viewport the two references agree, so that case only
		// checks the percentage is resolved at all rather than dropped.
		if !sameImage(img, render(tc.tag, tc.vb, "0,0 "+tc.absApex+" 0,100")) {
			t.Errorf("%s points 50%%,50%% on %s differs from the resolved %s",
				tc.tag, tc.vb, tc.absApex)
		}
		// Dropping the percent signs would leave the apex at 50,50, which on
		// the 200x100 viewport is half of where it belongs.
		if tc.vb == "0 0 200 100" && sameImage(img, render(tc.tag, tc.vb, "0,0 "+tc.unresolved+" 0,100")) {
			t.Errorf("%s points 50%%,50%% on %s matches the unresolved %s",
				tc.tag, tc.vb, tc.unresolved)
		}
	}

	// The alternating reference is only visible when the two dimensions
	// differ: on a 200x100 viewport a point at 25%,75% is x=50 and y=75,
	// where taking both from the width would give y=150 and taking both from
	// the height would give x=25.
	const esrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<polygon points="0,0 %s 0,100" fill="black"/></svg>`
	erender := func(pts string) image.Image {
		return drawSVG(t, fmt.Sprintf(esrc, pts))
	}
	// A filled triangle whose apex is the probe: (50,75) is inside it, while
	// (25,75) and (150,75) sit outside on either side.
	img := erender("25%,75%")
	for _, p := range [][2]int{{10, 50}, {20, 60}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0xFFFF {
			t.Errorf("pixel %v should be filled, got %v", p, img.At(p[0], p[1]))
		}
	}
	if !sameImage(img, erender("50,75")) {
		t.Errorf(`points="25%%,75%%" on a 200x100 viewport differs from 50,75`)
	}
	for _, wrong := range []string{"25,75", "50,150"} {
		if sameImage(img, erender(wrong)) {
			t.Errorf(`points="25%%,75%%" on a 200x100 viewport matches the %s point`, wrong)
		}
	}

	// A mixed list advances the reference on every entry, not only on the
	// percentage ones: 10,20% 30%,40 on 200x100 is 10,20 60,40. Advancing
	// only on percentages would give 10,40 30,40.
	mixed := erender("10,20% 30%,40")
	if !sameImage(mixed, erender("10,20 60,40")) {
		t.Errorf(`points="10,20%% 30%%,40" on a 200x100 viewport differs from 10,20 60,40`)
	}
	if sameImage(mixed, erender("10,40 30,40")) {
		t.Errorf(`points="10,20%% 30%%,40" on a 200x100 viewport matches the misaligned 10,40 30,40`)
	}
}

func TestPercentNestedViewportRestore(t *testing.T) {
	// A nested <svg> replaces the ViewBox for its children and restores the
	// parent's when it ends. The first child must not restore it early, and a
	// sibling after </svg> must see the parent viewport again.
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100">` +
		`<svg x="0" y="0" width="100" height="100" viewBox="0 0 100 100">` +
		`<rect width="10" height="10"/>` +
		`<rect x="50%" y="0" width="10" height="10"/>` +
		`</svg>` +
		`<rect x="50%" y="50" width="10" height="10"/>` +
		`</svg>`
	img := drawSVG(t, src)
	// The second nested child is at x=50 of the nested 100 wide viewport.
	if _, _, _, a := img.At(55, 5).RGBA(); a != 0xFFFF {
		t.Errorf("nested second child at (55,5) should be filled, got %v", img.At(55, 5))
	}
	// The sibling after </svg> is at x=100 of the root 200 wide viewport.
	if _, _, _, a := img.At(105, 55).RGBA(); a != 0xFFFF {
		t.Errorf("sibling after </svg> at (105,55) should be filled, got %v", img.At(105, 55))
	}
	// Restoring early would put the second nested child at x=100, and failing
	// to restore would put the sibling at x=50.
	if _, _, _, a := img.At(105, 5).RGBA(); a != 0 {
		t.Errorf("pixel (105,5) should be empty, got %v", img.At(105, 5))
	}
	if _, _, _, a := img.At(55, 55).RGBA(); a != 0 {
		t.Errorf("pixel (55,55) should be empty, got %v", img.At(55, 55))
	}
}

func TestPercentTransformGeometry(t *testing.T) {
	// A translate percentage takes the viewport width for x and its height for
	// y, as the other lengths do. On a 200x100 viewport translate(10%,20%) is
	// translate(20,20), not translate(10,20) or translate(20,40).
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<g transform="translate(%s)"><rect width="10" height="10"/></g></svg>`
	render := func(vb, tr string) image.Image {
		return drawSVG(t, fmt.Sprintf(src, vb, tr))
	}
	img := render("0 0 200 100", "10%,20%")
	if !sameImage(img, render("0 0 200 100", "20,20")) {
		t.Errorf(`translate(10%%,20%%) on a 200x100 viewport differs from translate(20,20)`)
	}
	for _, wrong := range []string{"10,20", "20,40"} {
		if sameImage(img, render("0 0 200 100", wrong)) {
			t.Errorf(`translate(10%%,20%%) on a 200x100 viewport matches translate(%s)`, wrong)
		}
	}

	// gradientTransform goes through the same parser. User space units and a
	// diagonal gradient keep the translation visible instead of clamping.
	const gsrc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">` +
		`<defs><linearGradient id="g" gradientUnits="userSpaceOnUse"` +
		` x1="0" y1="0" x2="100" y2="100" gradientTransform="translate(%s)">` +
		`<stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/>` +
		`</linearGradient></defs>` +
		`<rect width="100" height="100" fill="url(#g)"/></svg>`
	grender := func(vb, tr string) image.Image {
		return drawSVG(t, fmt.Sprintf(gsrc, vb, tr))
	}
	gimg := grender("0 0 200 100", "10%,20%")
	if !sameImage(gimg, grender("0 0 200 100", "20,20")) {
		t.Errorf(`gradientTransform translate(10%%,20%%) on a 200x100 viewport differs from translate(20,20)`)
	}
	for _, wrong := range []string{"10,20", "20,40"} {
		if sameImage(gimg, grender("0 0 200 100", wrong)) {
			t.Errorf(`gradientTransform translate(10%%,20%%) on a 200x100 viewport matches translate(%s)`, wrong)
		}
	}
}

func TestPercentTextDxDyGeometry(t *testing.T) {
	// dx takes the viewport width and dy its height. On a 200x100 viewport
	// dx="10%" dy="20%" is dx="20" dy="20", not dx="10" dy="40".
	const body = `<text x="10" y="50" dx="%s" dy="%s" font-size="20">Hi</text>`
	render := func(vb, dx, dy string) image.Image {
		return drawSVGFonts(t, fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s">`+body+`</svg>`, vb, dx, dy))
	}
	img := render("0 0 200 100", "10%", "20%")
	if !sameImage(img, render("0 0 200 100", "20", "20")) {
		t.Errorf(`dx="10%%" dy="20%%" on a 200x100 viewport differs from dx="20" dy="20"`)
	}
	for _, wrong := range []struct{ dx, dy string }{{"10", "20"}, {"20", "40"}} {
		if sameImage(img, render("0 0 200 100", wrong.dx, wrong.dy)) {
			t.Errorf(`dx="10%%" dy="20%%" on a 200x100 viewport matches dx=%q dy=%q`,
				wrong.dx, wrong.dy)
		}
	}
}

func TestPercentNumberListRejectsPercent(t *testing.T) {
	// A percentage must be resolved by the caller, never read as the number
	// before its sign.
	var pc PathCursor
	if err := pc.GetPoints("10%,20%"); err == nil {
		t.Error("GetPoints accepted a percentage")
	}
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` +
		`<path d="M0 0L50% 50%"/></svg>`
	if _, err := ReadIconStream(strings.NewReader(src), StrictErrorMode); err == nil {
		t.Error("path data percentage was accepted")
	}
}

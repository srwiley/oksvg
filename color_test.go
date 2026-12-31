// Copyright 2026 The oksvg Authors. All rights reserved.
//
// Colour parsing and gradient stop handling.
package oksvg_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

// TestGradientStopStyle is the regression test for PR #42: stop-color and
// stop-opacity supplied only through the style attribute must be honoured,
// with or without the spaces a real author leaves around a declaration.
func TestGradientStopStyle(t *testing.T) {
	img := drawFile(t, "testdata/testIcons/gradstopstyle.svg")
	if img == nil {
		t.Fatal("icon did not render")
	}
	assertColor(t, img, 3, 50, 255, 0, 0, "gradient start")
	assertColor(t, img, 96, 50, 0, 0, 255, "gradient end")

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0" style="%s"/>
      <stop offset="1" style="%s"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="20" height="20" fill="url(#g)"/>
</svg>`
	got := drawSVG(t, fmt.Sprintf(svg, " stop-color: #00ff00 ; stop-opacity: 1 ", " stop-color: #00ff00 ; stop-opacity: 1 "))
	assertColor(t, got, 10, 10, 0, 255, 0, "whitespace style")

	// A declaration with no colon is ignored rather than panicking.
	if drawSVG(t, fmt.Sprintf(svg, "stop-color", "stop-opacity")) == nil {
		t.Error("a malformed stop declaration did not render")
	}
}

// assertColor checks the colour of one pixel. The tolerance is generous
// because a gradient is interpolated across the shape it fills.
func assertColor(t *testing.T, img image.Image, x, y int, wantR, wantG, wantB uint8, what string) {
	t.Helper()
	r, g, b := rgbAt(img, x, y)
	near := func(got, want uint8) bool {
		d := int(got) - int(want)
		return d > -70 && d < 70
	}
	if !near(r, wantR) || !near(g, wantG) || !near(b, wantB) {
		t.Errorf("%s at (%d,%d): got rgb(%d,%d,%d), want about rgb(%d,%d,%d)",
			what, x, y, r, g, b, wantR, wantG, wantB)
	}
}

func TestRGBA(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want color.NRGBA
	}{
		{"rgb(255,255,255)", color.NRGBA{255, 255, 255, 255}},
		{"rgba(255,255,255,1.0)", color.NRGBA{255, 255, 255, 255}},
		{"rgba(255, 0, 0, 0.5)", color.NRGBA{255, 0, 0, 128}},
		{"rgba(0,0,0,0)", color.NRGBA{0, 0, 0, 0}},
		{"rgba(0,0,255,50%)", color.NRGBA{0, 0, 255, 128}},
	} {
		c, err := ParseSVGColor(tc.in)
		if err != nil {
			t.Errorf("%s: %v", tc.in, err)
			continue
		}
		if got := c.(color.NRGBA); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.in, got, tc.want)
		}
	}

	if _, err := ParseSVGColor("rgba(255,255,255)"); err == nil {
		t.Error("rgba with 3 values should error")
	}
	if _, err := ParseSVGColor("rgba(255,255,255,1.0,2)"); err == nil {
		t.Error("rgba with 5 values should error")
	}
}

// TestCurrentColorPaint checks that a fill or stroke of currentColor takes the
// color property, issue #26.
func TestCurrentColorPaint(t *testing.T) {
	const rect = `<rect width="20" height="20"/>`
	const line = `<path stroke-width="20" d="M0 10H20"/>`
	red, blue, black := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}, color.NRGBA{0, 0, 0, 255}
	for _, tc := range []struct {
		name, body string
		want       color.NRGBA
	}{
		{"black by default", `<g fill="currentColor">` + rect + `</g>`, black},
		{"any case", `<g color="red" fill="CURRENTCOLOR">` + rect + `</g>`, red},
		{"style", `<g style="color:red;fill:currentColor">` + rect + `</g>`, red},
		{"class", `<style>.a{fill:currentColor}</style><g color="red" class="a">` + rect + `</g>`, red},
		{"color after fill", `<g fill="currentColor" color="red">` + rect + `</g>`, red},
		// The keyword is inherited rather than the color it named on the parent.
		{"color of a descendant", `<g fill="currentColor" color="red"><g color="blue">` + rect + `</g></g>`, blue},
		{"color of a use", `<defs><g id="a" fill="currentColor">` + rect + `</g></defs><use href="#a" color="blue"/>`, blue},
		{"overridden", `<g fill="currentColor" color="red"><g fill="blue">` + rect + `</g></g>`, blue},
		{"color of currentColor", `<g color="red"><g color="currentColor" fill="currentColor">` + rect + `</g></g>`, red},
		{"stroke", `<g fill="none" stroke="currentColor" color="red">` + line + `</g>`, red},
		{"stroke of a descendant", `<g fill="none" stroke="currentColor" color="red"><g color="blue">` + line + `</g></g>`, blue},
		{"stroke overridden", `<g fill="none" stroke="currentColor" color="red"><g stroke="blue">` + line + `</g></g>`, blue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := drawSVG(t, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">`+tc.body+`</svg>`)
			if got := color.NRGBAModel.Convert(img.At(10, 10)); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// TestReadReplacingCurrentColorCaseInsensitive checks that the public
// replacement API handles every spelling accepted by the SVG parser.
func TestReadReplacingCurrentColorCaseInsensitive(t *testing.T) {
	for _, keyword := range []string{"currentColor", "CURRENTCOLOR", "CurrentColor", "cUrReNtCoLoR"} {
		t.Run(keyword, func(t *testing.T) {
			doc := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><rect width="20" height="20" fill="%s"/></svg>`, keyword)
			icon, err := ReadReplacingCurrentColor(strings.NewReader(doc), "red")
			if err != nil {
				t.Fatalf("ReadReplacingCurrentColor: %v", err)
			}
			img := drawIcon(t, icon)
			want := color.NRGBA{255, 0, 0, 255}
			if got := color.NRGBAModel.Convert(img.At(10, 10)); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestCurrentColorWithOpacityGroup(t *testing.T) {
	const doc = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20">` +
		`<rect width="20" height="20" fill="white"/>` +
		`<g color="red" opacity="0.5"><g color="%s"><rect width="20" height="20" fill="%s"/></g></g></svg>`
	got := drawSVG(t, fmt.Sprintf(doc, "blue", "currentColor"))
	want := drawSVG(t, fmt.Sprintf(doc, "blue", "blue"))
	if !sameImage(got, want) {
		t.Error("currentColor inside an opacity group differs from an explicit color")
	}
}

func TestDonutHole(t *testing.T) {
	// donut.svg is two arcs: an outer circle and an inner circle wound the
	// opposite way, so the nonzero fill rule must leave a hole in the middle.
	img := drawFile(t, "testdata/testIcons/donut.svg")
	if img == nil {
		return
	}
	b := img.Bounds()
	cx, cy := b.Dx()/2, b.Dy()/2
	if _, _, _, a := img.At(cx, cy).RGBA(); a != 0 {
		t.Errorf("center pixel (%d,%d) should be transparent, got %v", cx, cy, img.At(cx, cy))
	}
	// A point on the ring, between the inner radius (96) and outer (256).
	if _, _, _, a := img.At(cx+176, cy).RGBA(); a != 0xFFFF {
		t.Errorf("ring pixel (%d,%d) should be opaque, got %v", cx+176, cy, img.At(cx+176, cy))
	}
}

func TestHSL(t *testing.T) {
	c, err := ParseSVGColor("hsl(198, 47%, 65%)")
	if err != nil {
		t.Error(err)
		return
	}

	rgb := c.(color.NRGBA)
	if rgb.R != 124 || rgb.G != 183 || rgb.B != 208 || rgb.A != 255 {
		t.Errorf("Invalid conversion: rgba(%d, %d, %d, %d)", rgb.R, rgb.G, rgb.B, rgb.A)
		return
	}
}
func TestColorEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want color.NRGBA
	}{
		{"hsl(-120, 100%, 50%)", color.NRGBA{0, 0, 255, 255}}, // the same hue as 240
		{"hsl(480, 100%, 50%)", color.NRGBA{0, 255, 0, 255}},  // the same hue as 120
		{"rgb(-10, 300, 0)", color.NRGBA{0, 255, 0, 255}},
		{"rgb(150%, 0%, 0% )", color.NRGBA{255, 0, 0, 255}},
		{"hsl(0, 200%, 50%)", color.NRGBA{255, 0, 0, 255}},      // saturation clamps to 100%
		{"hsl(0, -50%, 50%)", color.NRGBA{128, 128, 128, 255}},  // saturation clamps to 0%
		{"hsl(0, 100%, 150%)", color.NRGBA{255, 255, 255, 255}}, // lightness clamps to 100%
		{"hsl(0, 100%, -50%)", color.NRGBA{0, 0, 0, 255}},       // lightness clamps to 0%
	} {
		c, err := ParseSVGColor(tc.in)
		if err != nil {
			t.Errorf("%s: %v", tc.in, err)
			continue
		}
		if got := c.(color.NRGBA); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.in, got, tc.want)
		}
	}
	// Malformed values are errors, not panics.
	for _, in := range []string{"rgb(,0,0)", "rgba(0,0,0,)", "hsl(0,,50%)", "hsl(0,100%,)"} {
		if _, err := ParseSVGColor(in); err == nil {
			t.Errorf("%s: want an error", in)
		}
	}
}

func TestAlphaColors(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want color.NRGBA
	}{
		{"transparent", color.NRGBA{}},
		{"hsla(120,100%,25%,0.5)", color.NRGBA{0, 128, 0, 128}},
		{"HSLA(-120, 100%, 50%, 25%)", color.NRGBA{0, 0, 255, 64}},
	} {
		got, err := ParseSVGColor(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %v, %v; want %v", tc.in, got, err, tc.want)
		}
	}
	for _, in := range []string{"hsla(0,0%,0%)", "hsla(0,0%,0%,)", "hsla(0,0%,0%,bad)", "hsla(0,0%,0%,1,2)"} {
		if _, err := ParseSVGColor(in); err == nil {
			t.Errorf("%s: want an error", in)
		}
	}
}

func TestSolidPaintAlpha(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 30 10">
		<rect width="10" height="10" fill="transparent"/>
		<rect x="10" width="10" height="10" fill="hsla(120,100%,50%,0.5)" fill-opacity="0.5"/>
		<path d="M20 5H30" stroke="rgba(255,0,0,0.5)" stroke-width="4"/>
	</svg>`
	icon, err := readSVG(t, svg)
	if err != nil {
		t.Fatal(err)
	}
	img := drawIcon(t, icon)
	for _, tc := range []struct {
		x    int
		want color.RGBA
	}{
		{5, color.RGBA{}},
		{15, color.RGBA{0, 64, 0, 64}},
		{25, color.RGBA{128, 0, 0, 128}},
	} {
		if got := img.At(tc.x, 5); got != tc.want {
			t.Errorf("pixel at (%d,5): got %v, want %v", tc.x, got, tc.want)
		}
	}
}

func TestMalformedAlpha(t *testing.T) {
	for _, in := range []string{
		"hsla(120,100%,25%,NaN)",
		"hsla(120,100%,25%,+Inf)",
		"hsla(120,100%,25%,-Inf%)",
		"hsla(120,100%,25%,.5",
		"rgba(0,128,0,NaN%)",
		"rgba(0,128,0,Infinity)",
	} {
		if _, err := ParseSVGColor(in); err == nil {
			t.Errorf("%s: want an error", in)
		}
	}
}

func TestNonFiniteColorChannels(t *testing.T) {
	for _, in := range []string{
		"hsla(120,NaN%,25%,.5)",
		"hsla(120,100%,Infinity%,.5)",
		"rgba(NaN%,50%,0%,.5)",
	} {
		if _, err := ParseSVGColor(in); err == nil {
			t.Errorf("%s: want an error", in)
		}
	}
}

func TestUnclosedRGBA(t *testing.T) {
	if _, err := ParseSVGColor("rgba(0,128,0,.5"); err == nil {
		t.Error("missing closing parenthesis")
	}
}

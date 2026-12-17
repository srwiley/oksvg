package oksvg_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

func TestSVGText(t *testing.T) {
	fonts := GetFonts(t)
	SaveIconF(t, fonts, "testdata/testIcons/SimpleText.svg")
	SaveIconF(t, fonts, "testdata/testIcons/multiFont.svg")
	SaveIconF(t, fonts, "testdata/testIcons/simpleTspan.svg")
	SaveIconF(t, fonts, "testdata/testIcons/textArea.svg")
	SaveIconF(t, fonts, "testdata/testIcons/plato.svg")
	SaveIconF(t, fonts, "testdata/testIcons/plato-left.svg")
	SaveIconF(t, fonts, "testdata/testIcons/plato-right.svg")
	SaveIconF(t, fonts, "testdata/testIcons/plato-justify.svg")
}

// TestTinyFont compiles an SVG that draws text with a loaded font into a
// self-contained SVG carrying a <tiny-font> element, then renders the compiled
// SVG with no font set loaded to prove the embedded glyphs are enough.
func TestTinyFont(t *testing.T) {
	const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(GetFonts(t))
	if _, err := cursor.ReadIconStream(strings.NewReader(start), WarnErrorMode); err != nil {
		t.Fatalf("reading the start SVG: %v", err)
	}

	tiny := cursor.TinyFontSVG()
	if tiny == "" {
		t.Fatal("TinyFontSVG returned nothing after rendering text")
	}
	// Every rune of "Hello World" must be present, and nothing else.
	for _, want := range []string{
		`code="32"`, `code="72"`, `code="87"`, `code="100"`,
		`code="101"`, `code="108"`, `code="111"`, `code="114"`,
	} {
		if !strings.Contains(tiny, want) {
			t.Errorf("tiny-font is missing %s", want)
		}
	}
	if strings.Contains(tiny, `code="90"`) { // 'Z' was never drawn
		t.Error("tiny-font contains a glyph for an unused rune")
	}
	for _, want := range []string{`width="`, `height="`, "<contour>", "<pt "} {
		if !strings.Contains(tiny, want) {
			t.Errorf("tiny-font is missing %s", want)
		}
	}

	compiled := strings.Replace(start, ">", ">\n"+tiny, 1)
	compiledPath := "testdata/testIcons/tinyFont.svg"
	if err := os.WriteFile(compiledPath, []byte(compiled), 0o644); err != nil {
		t.Fatal(err)
	}

	// Render the compiled SVG with no fonts loaded: only the tiny-font can
	// supply the glyphs.
	img := DrawIcon(t, compiledPath)
	if img == nil {
		t.Fatal("compiled SVG did not render")
	}
	ink := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("compiled SVG drew no text without a font set")
	}
	if err := SaveToPngFile("testdata/tinyFont.svg.png", img); err != nil {
		t.Error(err)
	}
}

// TestEmbedTinyFont compiles an SVG through the public EmbedTinyFont function
// and renders the result with no font set loaded, proving the embedded glyphs
// are enough on their own.
func TestEmbedTinyFont(t *testing.T) {
	const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`

	out, err := EmbedTinyFont(GetFonts(t), strings.NewReader(start))
	if err != nil {
		t.Fatalf("EmbedTinyFont: %v", err)
	}
	compiled := string(out)
	if !strings.Contains(compiled, "<tiny-font") {
		t.Fatal("compiled SVG has no tiny-font element")
	}
	// The declaration must precede the text that uses it.
	if strings.Index(compiled, "<tiny-font") > strings.Index(compiled, "<text") {
		t.Error("tiny-font is not ahead of the text element")
	}
	if !strings.Contains(compiled, `code="72"`) { // 'H'
		t.Error("compiled SVG is missing the glyph for H")
	}

	compiledPath := "testdata/testIcons/tinyFontEmbedded.svg"
	if err := os.WriteFile(compiledPath, out, 0o644); err != nil {
		t.Fatal(err)
	}

	img := DrawIcon(t, compiledPath)
	if img == nil {
		t.Fatal("compiled SVG did not render")
	}
	ink := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("compiled SVG drew no text without a font set")
	}
	if err := SaveToPngFile("testdata/tinyFontEmbedded.svg.png", img); err != nil {
		t.Error(err)
	}
}

// TestEmbedTinyFontNoText checks that an SVG with no text is returned unchanged.
func TestEmbedTinyFontNoText(t *testing.T) {
	const start = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	out, err := EmbedTinyFont(GetFonts(t), strings.NewReader(start))
	if err != nil {
		t.Fatalf("EmbedTinyFont: %v", err)
	}
	if string(out) != start {
		t.Errorf("expected the SVG unchanged, got %q", out)
	}
}

// TestEmbedTinyFontErrors covers a stream that cannot be read and one that is
// not an SVG document.
func TestEmbedTinyFontErrors(t *testing.T) {
	if _, err := EmbedTinyFont(nil, errReader{}); err == nil {
		t.Error("expected an error for an unreadable stream")
	}
	if _, err := EmbedTinyFont(GetFonts(t), strings.NewReader(`<html></html>`)); err == nil {
		t.Error("expected an error for a document that is not an SVG")
	}
	if _, err := EmbedTinyFont(GetFonts(t),
		strings.NewReader(`<svg>&undefined;</svg>`)); err == nil {
		t.Error("expected an error for malformed XML")
	}
}

// TestCompileSVG compiles the text icons into plain path SVGs and checks that
// the compiled bytes render pixel for pixel like the original with its fonts.
func TestCompileSVG(t *testing.T) {
	fonts := GetFonts(t)
	names := []string{"plato", "plato-left", "plato-right", "plato-justify",
		"textArea", "SimpleText", "multiFont", "simpleTspan", "textPath", "emblem"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			path := "testdata/testIcons/" + name + ".svg"
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			out, err := CompileSVG(fonts, bytes.NewReader(src))
			if err != nil {
				t.Fatalf("CompileSVG: %v", err)
			}
			checkCompiled(t, name, src, out, DrawIconF(t, fonts, path))
		})
	}

	t.Run("tinyFontEmbedded", func(t *testing.T) {
		const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
			`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`
		src, err := os.ReadFile("testdata/testIcons/tinyFontEmbedded.svg")
		if err != nil {
			if src, err = EmbedTinyFont(fonts, strings.NewReader(start)); err != nil {
				t.Fatalf("EmbedTinyFont: %v", err)
			}
		}
		out, err := CompileSVG(nil, bytes.NewReader(src))
		if err != nil {
			t.Fatalf("CompileSVG: %v", err)
		}
		checkCompiled(t, "tinyFontEmbedded", src, out,
			drawSVGBytes(t, fonts, []byte(start)))
	})
}

// checkCompiled asserts that out holds no text element, renders with no font
// set loaded exactly like want, and saves both the SVG and its render.
func checkCompiled(t *testing.T, name string, src, out []byte, want image.Image) {
	t.Helper()
	for _, bad := range []string{"<text", "<tspan", "<textArea", "<textPath",
		"<tbreak", "<tiny-font"} {
		if bytes.Contains(out, []byte(bad)) {
			t.Errorf("compiled SVG still contains %s", bad)
		}
	}
	if !bytes.Contains(out, []byte("<path")) {
		t.Error("compiled SVG has no path element")
	}
	got := drawSVGBytes(t, nil, out)
	if got == nil || want == nil {
		t.Fatal("render failed")
	}
	if got.Bounds() != want.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), want.Bounds())
	}
	diff, maxDelta := 0, uint32(0)
	for y := want.Bounds().Min.Y; y < want.Bounds().Max.Y; y++ {
		for x := want.Bounds().Min.X; x < want.Bounds().Max.X; x++ {
			r1, g1, b1, a1 := want.At(x, y).RGBA()
			r2, g2, b2, a2 := got.At(x, y).RGBA()
			d := max(max(absDiff(r1, r2), absDiff(g1, g2)), max(absDiff(b1, b2), absDiff(a1, a2)))
			if d != 0 {
				diff++
				maxDelta = max(maxDelta, d)
			}
		}
	}
	if diff != 0 {
		t.Errorf("%d pixels differ, max channel delta %d", diff, maxDelta)
	}
	if err := os.WriteFile("testdata/"+name+".compiled.svg", out, 0o644); err != nil {
		t.Error(err)
	}
	if err := SaveToPngFile("testdata/"+name+".compiled.svg.png", got); err != nil {
		t.Error(err)
	}
	t.Logf("%s: %d bytes in, %d bytes out", name, len(src), len(out))
}

// absDiff returns the difference between two 16 bit channel values.
func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// drawSVGBytes renders SVG bytes with the given fonts, at the size DrawIconF uses.
func drawSVGBytes(t *testing.T, fonts []Ttx, data []byte) image.Image {
	cursor := NewIconCursor()
	cursor.SetFonts(fonts)
	icon, err := cursor.ReadIconStream(bytes.NewReader(data), WarnErrorMode)
	if err != nil {
		t.Error(err)
		return nil
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scannerGV := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scannerGV)
	icon.Draw(raster, 1.0)
	return img
}

// TestTextInsideDefsNotRendered checks that text inside <defs> is not drawn,
// as the SVG spec requires, and that CompileSVG compiles it to nothing that
// renders.
func TestTextInsideDefsNotRendered(t *testing.T) {
	fonts := GetFonts(t)
	const doc = `<svg viewBox="0 0 400 200" xmlns="http://www.w3.org/2000/svg">` +
		`<defs><g transform="translate(50,100)" fill="red">` +
		`<text x="5" y="40" font-size="30" font-name="luxirr">Hi</text>` +
		`</g></defs></svg>`
	if ink := countPixels(drawSVGBytes(t, fonts, []byte(doc))); ink != 0 {
		t.Errorf("text inside <defs> drew %d pixels, want 0", ink)
	}
	out, err := CompileSVG(fonts, strings.NewReader(doc))
	if err != nil {
		t.Fatalf("CompileSVG: %v", err)
	}
	if bytes.Contains(out, []byte("<text")) {
		t.Errorf("compiled SVG still contains a text element: %s", out)
	}
	if ink := countPixels(drawSVGBytes(t, nil, out)); ink != 0 {
		t.Errorf("compiled SVG drew %d pixels, want 0", ink)
	}
}

// TestCompileSVGErrors covers a stream that cannot be read and malformed XML.
func TestCompileSVGErrors(t *testing.T) {
	if _, err := CompileSVG(nil, errReader{}); err == nil {
		t.Error("expected an error for an unreadable stream")
	}
	if _, err := CompileSVG(GetFonts(t),
		strings.NewReader(`<svg>&undefined;</svg>`)); err == nil {
		t.Error("expected an error for malformed XML")
	}
}

// TestCompileSVGNoText checks that an SVG with no text is returned unchanged.
func TestCompileSVGNoText(t *testing.T) {
	const start = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	out, err := CompileSVG(GetFonts(t), strings.NewReader(start))
	if err != nil {
		t.Fatalf("CompileSVG: %v", err)
	}
	if string(out) != start {
		t.Errorf("expected the SVG unchanged, got %q", out)
	}
}

// TestEmbedNonUTF8 checks that EmbedTinyFont and CompileSVG normalize an SVG
// whose XML declaration names a non-UTF-8 encoding before slicing the original
// bytes: encoding/xml reports offsets into the converted UTF-8 stream, which
// would otherwise split the document in the wrong place.
func TestEmbedNonUTF8(t *testing.T) {
	fonts := GetFonts(t)
	const latin1 = "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n" +
		"<!-- caf\xe9 -->\n" +
		"<svg viewBox=\"0 0 200 40\" xmlns=\"http://www.w3.org/2000/svg\">" +
		"<text x=\"5\" y=\"28\" font-size=\"24\" font-name=\"luxirr\">Hi</text></svg>"

	check := func(t *testing.T, out []byte) {
		t.Helper()
		if !bytes.Contains(out, []byte(`encoding="UTF-8"`)) {
			t.Errorf("declaration was not rewritten to UTF-8: %q", out[:min(len(out), 80)])
		}
		if bytes.IndexByte(out, 0) >= 0 {
			t.Error("compiled SVG contains a NUL byte")
		}
		if !bytes.HasSuffix(bytes.TrimSpace(out), []byte("</svg>")) {
			t.Errorf("compiled SVG is truncated or corrupted: %q", out[max(0, len(out)-40):])
		}
		img := drawSVGBytes(t, nil, out)
		if img == nil {
			t.Fatal("compiled SVG did not render")
		}
		ink := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
					ink++
				}
			}
		}
		if ink == 0 {
			t.Error("compiled SVG drew no ink")
		}
	}

	t.Run("EmbedTinyFont", func(t *testing.T) {
		out, err := EmbedTinyFont(fonts, strings.NewReader(latin1))
		if err != nil {
			t.Fatalf("EmbedTinyFont: %v", err)
		}
		if !bytes.Contains(out, []byte("<svg viewBox=\"0 0 200 40\" xmlns=\"http://www.w3.org/2000/svg\">\n<tiny-font")) {
			t.Errorf("tiny-font was not inserted after the svg tag: %q", out)
		}
		check(t, out)
	})

	t.Run("CompileSVG", func(t *testing.T) {
		out, err := CompileSVG(fonts, strings.NewReader(latin1))
		if err != nil {
			t.Fatalf("CompileSVG: %v", err)
		}
		check(t, out)
	})

	t.Run("CompileSVG UTF-16", func(t *testing.T) {
		const src = "<?xml version=\"1.0\" encoding=\"UTF-16\"?>\n" +
			"<svg viewBox=\"0 0 200 40\" xmlns=\"http://www.w3.org/2000/svg\">" +
			"<text x=\"5\" y=\"28\" font-size=\"24\" font-name=\"luxirr\">Hi</text></svg>"
		data := []byte{0xFF, 0xFE}
		for _, r := range src {
			data = append(data, byte(r), byte(r>>8))
		}
		out, err := CompileSVG(fonts, bytes.NewReader(data))
		if err != nil {
			t.Fatalf("CompileSVG: %v", err)
		}
		check(t, out)
	})
}

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// TestTinyFontErrors covers the malformed <tiny-font> inputs and the guards
// that keep glyph, contour and pt elements harmless outside a declaration.
func TestTinyFontErrors(t *testing.T) {
	const head = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">`
	const tail = `</svg>`

	testCases := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name:    "bad units-per-em",
			body:    `<tiny-font name="x" units-per-em="abc"/>`,
			wantErr: true,
		},
		{
			name:    "bad glyph code",
			body:    `<tiny-font name="x" units-per-em="2048"><glyph name="A" code="bad"/></tiny-font>`,
			wantErr: true,
		},
		{
			name:    "bad point x",
			body:    `<tiny-font name="x" units-per-em="2048"><glyph name="A" code="65"><contour><pt x="bad" y="0" on="1"/></contour></glyph></tiny-font>`,
			wantErr: true,
		},
		{
			name:    "bad point y",
			body:    `<tiny-font name="x" units-per-em="2048"><glyph name="A" code="65"><contour><pt x="0" y="bad" on="1"/></contour></glyph></tiny-font>`,
			wantErr: true,
		},
		{
			name:    "bad glyph metric",
			body:    `<tiny-font name="x" units-per-em="2048"><glyph name="A" code="65" width="bad"/></tiny-font>`,
			wantErr: true,
		},
		{
			name: "point without a contour",
			body: `<tiny-font name="x" units-per-em="2048">` +
				`<glyph name="A" code="65"><pt x="1" y="2" on="1"/></glyph></tiny-font>`,
		},
		{
			name: "contour and point outside a glyph",
			body: `<tiny-font name="x" units-per-em="2048"><contour>` +
				`<pt x="1" y="2" on="1"/></contour></tiny-font>`,
		},
		{
			name: "glyph contour and point outside a tiny-font",
			body: `<glyph name="A" code="65"/><contour/><pt x="1" y="2" on="1"/>`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			_, err := cursor.ReadIconStream(strings.NewReader(head+tc.body+tail), StrictErrorMode)
			if tc.wantErr && err == nil {
				t.Error("expected an error")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestTinyFontEscapesXML checks that names with XML metacharacters are
// escaped in the generated declaration and round-trip through the parser.
func TestTinyFontEscapesXML(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<tiny-font name="a&amp;&quot;&lt;b" units-per-em="2048">` +
		`<glyph name="g&amp;&quot;&lt;1" code="65" width="100" height="0" lsb="0" tsb="0" xmin="0" ymin="0" xmax="50" ymax="50">` +
		`<contour><pt x="0" y="0" on="1"/><pt x="50" y="0" on="1"/><pt x="50" y="50" on="1"/></contour>` +
		`</glyph>` +
		`<kern from="g&amp;&quot;&lt;1" to="g&amp;&quot;&lt;1" value="-10"/>` +
		`</tiny-font>` +
		`<text x="5" y="28" font-size="20">AA</text></svg>`
	cursor := NewIconCursor()
	if _, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tiny := cursor.TinyFontSVG()
	if tiny == "" {
		t.Fatal("TinyFontSVG returned nothing")
	}
	dec := xml.NewDecoder(strings.NewReader(tiny))
	var gotFont, gotGlyph, gotKern string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("TinyFontSVG output is not valid XML: %v\n%s", err, tiny)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		for _, a := range se.Attr {
			switch {
			case se.Name.Local == "tiny-font" && a.Name.Local == "name":
				gotFont = a.Value
			case se.Name.Local == "glyph" && a.Name.Local == "name":
				gotGlyph = a.Value
			case se.Name.Local == "kern" && a.Name.Local == "from":
				gotKern = a.Value
			}
		}
	}
	if gotFont != `a&"<b` {
		t.Errorf("tiny-font name = %q, want %q", gotFont, `a&"<b`)
	}
	if gotGlyph != `g&"<1` {
		t.Errorf("glyph name = %q, want %q", gotGlyph, `g&"<1`)
	}
	if gotKern != `g&"<1` {
		t.Errorf("kern from = %q, want %q", gotKern, `g&"<1`)
	}
}

// TestTinyFontSkipsMissingGlyphs checks that a rune the font has no glyph for
// is recorded but left out of the declaration.
func TestTinyFontSkipsMissingGlyphs(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="20" font-name="luxirr">Hi 世界</text></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(GetFonts(t))
	if _, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tiny := cursor.TinyFontSVG()
	if tiny == "" {
		t.Fatal("expected a declaration for the glyphs that did render")
	}
	if strings.Contains(tiny, `code="19990"`) {
		t.Error("tiny-font contains a glyph the font does not have")
	}
	SaveIconF(t, GetFonts(t), "testdata/testIcons/percentsTest.svg")
}

func GetFonts(t *testing.T) (fonts []Ttx) {
	fs := []string{
		"testdata/testfonts/luxisr.ttx",
		"testdata/testfonts/luximr.ttx", // Has no kerning data
		"testdata/testfonts/luxirr.ttx",
	}
	for _, fstr := range fs {
		file, err := os.Open(fstr)
		if err != nil {
			t.Error(err)
		}
		defer file.Close()
		tx, err := ParseTTX(file)
		if err != nil {
			t.Error(err)
			return
		}
		filename := filepath.Base(fstr)
		tx.Name = strings.TrimSuffix(filename, filepath.Ext(filename))
		fonts = append(fonts, tx)
	}
	return
}

func SaveAsSVG(filename string, p rasterx.Path) (err error) {
	fout, errf := os.Create(filename)
	if errf != nil {
		return errf
	}
	defer fout.Close()
	fmt.Fprintf(fout, "<svg width=\"15cm\" height=\"8cm\" viewBox=\"%d %d %d %d\" ",
		-400, -700, 8000, 1000)
	fmt.Fprintf(fout, "xmlns=\"http://www.w3.org/2000/svg\" version=\"1.1\">\n")
	fmt.Fprintf(fout, "<title>ttx letter %s</title>", "hello")
	fmt.Fprintf(fout, "<circle cx=\"0\" cy=\"0\" r=\"35\" fill = \"red\"/>\n")
	fmt.Fprintf(fout, "<path d=\"")
	fmt.Fprintf(fout, "%s", p.ToSVGPath())
	fmt.Fprintf(fout, "\" fill = \"black\"  />\n</svg>\n")
	return
}

func SaveIconF(t *testing.T, fonts []Ttx, iconPath string) {
	img := DrawIconF(t, fonts, iconPath)
	if img != nil {
		p := strings.Split(iconPath, "/")
		err := SaveToPngFile(fmt.Sprintf("testdata/%s.png", p[len(p)-1]), img)
		if err != nil {
			t.Error(err)
		}
	}
}

func DrawIconF(t *testing.T, fonts []Ttx, iconPath string) image.Image {
	cursor := NewIconCursor()
	cursor.SetFonts(fonts)

	fin, errf := os.Open(iconPath)
	if errf != nil {
		t.Error(errf)
		return nil
	}
	defer fin.Close()
	icon, errSvg := cursor.ReadIconStream(fin, WarnErrorMode)
	if errSvg != nil {
		t.Error(errSvg)
		return nil
	}
	w, h := int(icon.ViewBox.W), int(icon.ViewBox.H)
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Uncomment the next three lines and comment the three after to use ScannerFT
	//	painter := scanFT.NewRGBAPainter(img)
	//	scannerFT := scanFT.NewScannerFT(w, h, painter)
	//	raster := NewDasher(w, h, scannerFT)
	//tb := img.Bounds()
	//tb.Max.X /= 2
	scannerGV := rasterx.NewScannerGV(w, h, img, img.Bounds())
	raster := rasterx.NewDasher(w, h, scannerGV)
	icon.Draw(raster, 1.0)
	return img
}

func TestReadTTx(t *testing.T) {
	fs := []string{}
	for _, fstr := range fs {
		file, err := os.Open(fstr)
		if err != nil {
			t.Error(err)
		}
		defer file.Close()
		ttx, err := ParseTTX(file)
		if err != nil {
			t.Error(err)
			return
		}

		for k, v := range ttx.CodeTable {
			g, ok := ttx.GlyphTable[v]
			if !ok {
				continue
			}
			if g.Code != k {
				t.Log("warning: code and glyph do not match ", g.Code, g.Name, k)
			}
		}

		ttx.KernTable["q:j"] = int16(105) // Delete this line and the q and j will clash in the text
	}

}

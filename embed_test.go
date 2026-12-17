//go:build !noembed

package oksvg_test

import (
	"bytes"
	"encoding/xml"
	"image"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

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
	cursor.SetFonts(testFonts(t))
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
	saveIcon(t, "testdata/testIcons/percentsTest.svg", testFonts(t)...)
}

// TestEmbedTextTinyMultiCodeGlyph checks that a glyph reachable from more than
// one code keeps the code the text uses. third-street maps both 32 and 160 to
// its space glyph, and emitting the wrong one dropped the spaces.
func TestEmbedTextTinyMultiCodeGlyph(t *testing.T) {
	fonts := testFonts(t)
	const src = `<svg viewBox="0 0 800 200" xmlns="http://www.w3.org/2000/svg">` +
		`<text font-size="60" font-name="third-street" x="10" y="120">if you don't come back.</text></svg>`

	out, err := EmbedText(fonts, strings.NewReader(src), "tiny")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	if !bytes.Contains(out, []byte(`code="32"`)) {
		t.Error("tiny-font has no glyph for the space code")
	}
	if !sameImage(drawSVGBytes(t, []byte(src), fonts...), drawSVGBytes(t, out)) {
		t.Error("tiny-font render differs from the font render")
	}
}

// TestEmbedTextModes checks that the first letter of the text argument selects
// the embedding, ignoring case, and that anything else selects defs.
func TestEmbedTextModes(t *testing.T) {
	const src = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hi</text></svg>`

	testCases := []struct {
		text string
		want string
	}{
		{"tiny", "<tiny-font"},
		{"Tiny", "<tiny-font"},
		{"t", "<tiny-font"},
		{"path", "<path d="},
		{"Path", "<path d="},
		{"p", "<path d="},
		{"defs", "<defs>"},
		{"Defs", "<defs>"},
		{"d", "<defs>"},
		{"", "<defs>"},
		{"other", "<defs>"},
	}

	for _, tc := range testCases {
		t.Run(tc.text, func(t *testing.T) {
			out, err := EmbedText(testFonts(t), strings.NewReader(src), tc.text)
			if err != nil {
				t.Fatalf("EmbedText(%q): %v", tc.text, err)
			}
			if !bytes.Contains(out, []byte(tc.want)) {
				t.Errorf("EmbedText(%q) output has no %s", tc.text, tc.want)
			}
		})
	}
}

// TestEmbedFileText checks that EmbedFileText reads fileIn, embeds the glyphs
// and writes the result to fileOut.
func TestEmbedFileText(t *testing.T) {
	const src = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hi</text></svg>`

	testCases := []struct {
		name string
		text string
		want string
	}{
		{"tiny", "tiny", "<tiny-font"},
		{"path", "path", "<path d="},
		{"defs", "defs", "<defs>"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			in := filepath.Join(dir, "in.svg")
			out := filepath.Join(dir, "out.svg")
			if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := EmbedFileText(testFonts(t), in, out, tc.text); err != nil {
				t.Fatalf("EmbedFileText(%q): %v", tc.text, err)
			}
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(data, []byte(tc.want)) {
				t.Errorf("EmbedFileText(%q) output has no %s", tc.text, tc.want)
			}
		})
	}
}

// TestEmbedFileTextErrors covers a missing input file, a document that is not
// an SVG, and an output file that cannot be written.
func TestEmbedFileTextErrors(t *testing.T) {
	const src = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	dir := t.TempDir()
	in := filepath.Join(dir, "in.svg")
	out := filepath.Join(dir, "out.svg")
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EmbedFileText(testFonts(t), filepath.Join(dir, "missing.svg"), out, "tiny"); err == nil {
		t.Error("expected an error for a missing input file")
	}
	if err := os.WriteFile(in, []byte(`<html></html>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EmbedFileText(testFonts(t), in, out, "tiny"); err == nil {
		t.Error("expected an error for a document that is not an SVG")
	}
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EmbedFileText(testFonts(t), in, filepath.Join(dir, "nodir", "out.svg"), "tiny"); err == nil {
		t.Error("expected an error for an unwritable output file")
	}
}

// TestEmbedTextTiny compiles an SVG through EmbedText in tiny mode and renders
// the result with no font set loaded, proving the embedded glyphs are enough on
// their own.
func TestEmbedTextTiny(t *testing.T) {
	const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`

	out, err := EmbedText(testFonts(t), strings.NewReader(start), "tiny")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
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

	compiledPath := "testdata/tinyFontEmbedded.svg"
	if err := os.WriteFile(compiledPath, out, 0o644); err != nil {
		t.Fatal(err)
	}

	img := drawFile(t, compiledPath)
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
	if err := savePNG("testdata/tinyFontEmbedded.svg.png", img); err != nil {
		t.Error(err)
	}
}

// TestEmbedTextTinyNoText checks that an SVG with no text is returned unchanged.
func TestEmbedTextTinyNoText(t *testing.T) {
	const start = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	out, err := EmbedText(testFonts(t), strings.NewReader(start), "tiny")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	if string(out) != start {
		t.Errorf("expected the SVG unchanged, got %q", out)
	}
}

// TestEmbedTextTinyErrors covers a stream that cannot be read and one that is
// not an SVG document.
func TestEmbedTextTinyErrors(t *testing.T) {
	if _, err := EmbedText(nil, errReader{}, "tiny"); err == nil {
		t.Error("expected an error for an unreadable stream")
	}
	if _, err := EmbedText(testFonts(t), strings.NewReader(`<html></html>`), "tiny"); err == nil {
		t.Error("expected an error for a document that is not an SVG")
	}
	if _, err := EmbedText(testFonts(t),
		strings.NewReader(`<svg>&undefined;</svg>`), "tiny"); err == nil {
		t.Error("expected an error for malformed XML")
	}
}

// TestEmbedTextPaths compiles the text icons into plain path SVGs and checks
// that the compiled bytes render pixel for pixel like the original with its
// fonts.
func TestEmbedTextPaths(t *testing.T) {
	fonts := testFonts(t)
	names := []string{"plato", "plato-left", "plato-right", "plato-justify",
		"textArea", "SimpleText", "multiFont", "simpleTspan", "textPath", "emblem"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			path := "testdata/testIcons/" + name + ".svg"
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			out, err := EmbedText(fonts, bytes.NewReader(src), "path")
			if err != nil {
				t.Fatalf("EmbedText: %v", err)
			}
			checkCompiled(t, name, src, out, drawFile(t, path, fonts...))
		})
	}
}

// TestEmbedTextPathsEmbedded compiles an SVG carrying a tiny-font into plain
// paths using only the embedded glyphs.
func TestEmbedTextPathsEmbedded(t *testing.T) {
	fonts := testFonts(t)
	const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`
	src, err := os.ReadFile("testdata/testIcons/tinyFontEmbedded.svg")
	if err != nil {
		if src, err = EmbedText(fonts, strings.NewReader(start), "tiny"); err != nil {
			t.Fatalf("EmbedText: %v", err)
		}
	}
	out, err := EmbedText(nil, bytes.NewReader(src), "path")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	checkCompiled(t, "tinyFontEmbedded", src, out,
		drawSVGBytes(t, []byte(start), fonts...))
}

// TestEmbedTextDefs compiles the text icons into <defs>/<use> SVGs and checks
// that the compiled bytes render like the original with its fonts.
func TestEmbedTextDefs(t *testing.T) {
	fonts := testFonts(t)
	names := []string{"plato", "plato-left", "plato-right", "plato-justify",
		"textArea", "SimpleText", "multiFont", "simpleTspan", "textPath", "emblem"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			path := "testdata/testIcons/" + name + ".svg"
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			out, err := EmbedText(fonts, bytes.NewReader(src), "defs")
			if err != nil {
				t.Fatalf("EmbedText: %v", err)
			}
			if !bytes.Contains(out, []byte("<defs>")) || !bytes.Contains(out, []byte("<use ")) {
				t.Error("compiled SVG has no defs or use element")
			}
			checkCompiledTol(t, name+"-use", src, out, drawFile(t, path, fonts...), 16*257, 0.005)
		})
	}

	t.Run("tinyFontEmbedded", func(t *testing.T) {
		const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
			`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`
		src, err := os.ReadFile("testdata/testIcons/tinyFontEmbedded.svg")
		if err != nil {
			if src, err = EmbedText(fonts, strings.NewReader(start), "tiny"); err != nil {
				t.Fatalf("EmbedText: %v", err)
			}
		}
		out, err := EmbedText(nil, bytes.NewReader(src), "defs")
		if err != nil {
			t.Fatalf("EmbedText: %v", err)
		}
		checkCompiledTol(t, "tinyFontEmbedded-use", src, out,
			drawSVGBytes(t, []byte(start), fonts...), 16*257, 0.005)
	})

	t.Run("textTransform", func(t *testing.T) {
		const src = `<svg viewBox="0 0 200 60" xmlns="http://www.w3.org/2000/svg">` +
			`<text x="5" y="28" font-size="24" font-name="luxirr"` +
			` transform="rotate(10 100 30)">Hello</text></svg>`
		out, err := EmbedText(fonts, strings.NewReader(src), "defs")
		if err != nil {
			t.Fatalf("EmbedText: %v", err)
		}
		checkCompiledTol(t, "textTransform-use", []byte(src), out,
			drawSVGBytes(t, []byte(src), fonts...), 16*257, 0.005)
	})
}

// TestEmbedTextDefsReusesGlyphs checks that a repeated letter shares one glyph
// definition, that each definition is emitted once, and that a definition is
// named after its glyph.
func TestEmbedTextDefsReusesGlyphs(t *testing.T) {
	const src = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`

	out, err := EmbedText(testFonts(t), strings.NewReader(src), "defs")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	defs := bytes.Count(out, []byte("<path id="))
	uses := bytes.Count(out, []byte("<use "))
	if defs == 0 || defs >= uses {
		t.Errorf("%d glyph definitions for %d uses, want fewer definitions", defs, uses)
	}
	seen := make(map[string]bool)
	for _, m := range regexp.MustCompile(`<path id="([^"]+)"`).FindAllSubmatch(out, -1) {
		id := string(m[1])
		if !strings.HasPrefix(id, "glyph_") {
			t.Errorf("glyph id %q is not named after its glyph", id)
		}
		if seen[id] {
			t.Errorf("glyph %q defined more than once", id)
		}
		seen[id] = true
	}
}

// TestEmbedTextDefsErrors covers a stream that cannot be read and malformed XML.
func TestEmbedTextDefsErrors(t *testing.T) {
	if _, err := EmbedText(nil, errReader{}, "defs"); err == nil {
		t.Error("expected an error for an unreadable stream")
	}
	if _, err := EmbedText(testFonts(t),
		strings.NewReader(`<svg>&undefined;</svg>`), "defs"); err == nil {
		t.Error("expected an error for malformed XML")
	}
}

// TestEmbedTextDefsNoText checks that an SVG with no text is returned unchanged.
func TestEmbedTextDefsNoText(t *testing.T) {
	const start = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	out, err := EmbedText(testFonts(t), strings.NewReader(start), "defs")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	if string(out) != start {
		t.Errorf("expected the SVG unchanged, got %q", out)
	}
}

// TestEmbedTextPathsErrors covers a stream that cannot be read and malformed XML.
func TestEmbedTextPathsErrors(t *testing.T) {
	if _, err := EmbedText(nil, errReader{}, "path"); err == nil {
		t.Error("expected an error for an unreadable stream")
	}
	if _, err := EmbedText(testFonts(t),
		strings.NewReader(`<svg>&undefined;</svg>`), "path"); err == nil {
		t.Error("expected an error for malformed XML")
	}
}

// TestEmbedTextPathsNoText checks that an SVG with no text is returned unchanged.
func TestEmbedTextPathsNoText(t *testing.T) {
	const start = `<svg viewBox="0 0 10 10" xmlns="http://www.w3.org/2000/svg">` +
		`<rect x="0" y="0" width="10" height="10"/></svg>`

	out, err := EmbedText(testFonts(t), strings.NewReader(start), "path")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	if string(out) != start {
		t.Errorf("expected the SVG unchanged, got %q", out)
	}
}

// checkCompiled asserts that out holds no text element, renders with no font
// set loaded exactly like want, and saves both the SVG and its render.
func checkCompiled(t *testing.T, name string, src, out []byte, want image.Image) {
	t.Helper()
	checkCompiledTol(t, name, src, out, want, 0, 0)
}

// checkCompiledTol is checkCompiled allowing pixels to differ by up to
// maxDelta (16 bit channels) as long as no more than maxDiffFrac of them do.
func checkCompiledTol(t *testing.T, name string, src, out []byte, want image.Image,
	maxDelta uint32, maxDiffFrac float64) {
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
	got := drawSVGBytes(t, out)
	if got == nil || want == nil {
		t.Fatal("render failed")
	}
	if got.Bounds() != want.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), want.Bounds())
	}
	diff, worst := 0, uint32(0)
	for y := want.Bounds().Min.Y; y < want.Bounds().Max.Y; y++ {
		for x := want.Bounds().Min.X; x < want.Bounds().Max.X; x++ {
			r1, g1, b1, a1 := want.At(x, y).RGBA()
			r2, g2, b2, a2 := got.At(x, y).RGBA()
			d := max(max(absDiff(r1, r2), absDiff(g1, g2)), max(absDiff(b1, b2), absDiff(a1, a2)))
			if d > maxDelta {
				diff++
				worst = max(worst, d)
			}
		}
	}
	if limit := int(maxDiffFrac * float64(want.Bounds().Dx()*want.Bounds().Dy())); diff > limit {
		t.Errorf("%d pixels differ by more than %d, max channel delta %d", diff, maxDelta, worst)
	}
	if err := os.WriteFile("testdata/"+name+".compiled.svg", out, 0o644); err != nil {
		t.Error(err)
	}
	if err := savePNG("testdata/"+name+".compiled.svg.png", got); err != nil {
		t.Error(err)
	}
	t.Logf("%s: %d bytes in, %d bytes out", name, len(src), len(out))
}

// TestTextInsideDefsNotRendered checks that text inside <defs> is not drawn,
// as the SVG spec requires, and that EmbedText compiles it to nothing that
// renders.
func TestTextInsideDefsNotRendered(t *testing.T) {
	fonts := testFonts(t)
	const doc = `<svg viewBox="0 0 400 200" xmlns="http://www.w3.org/2000/svg">` +
		`<defs><g transform="translate(50,100)" fill="red">` +
		`<text x="5" y="40" font-size="30" font-name="luxirr">Hi</text>` +
		`</g></defs></svg>`
	if n := countPixels(drawSVGBytes(t, []byte(doc), fonts...)); n != 0 {
		t.Errorf("text inside <defs> drew %d pixels, want 0", n)
	}
	for _, mode := range []string{"tiny", "path", "defs"} {
		out, err := EmbedText(fonts, strings.NewReader(doc), mode)
		if err != nil {
			t.Fatalf("EmbedText(%q): %v", mode, err)
		}
		if mode != "tiny" && bytes.Contains(out, []byte("<text")) {
			t.Errorf("%s compiled SVG still contains a text element: %s", mode, out)
		}
		if n := countPixels(drawSVGBytes(t, out)); n != 0 {
			t.Errorf("%s compiled SVG drew %d pixels, want 0", mode, n)
		}
	}
}

// TestEmbedNonUTF8 checks that EmbedText normalizes an SVG whose XML
// declaration names a non-UTF-8 encoding before slicing the original bytes:
// encoding/xml reports offsets into the converted UTF-8 stream, which would
// otherwise split the document in the wrong place.
func TestEmbedNonUTF8(t *testing.T) {
	fonts := testFonts(t)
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
		img := drawSVGBytes(t, out)
		if img == nil {
			t.Fatal("compiled SVG did not render")
		}
		if countPixels(img) == 0 {
			t.Error("compiled SVG drew no ink")
		}
	}

	for _, mode := range []string{"tiny", "path", "defs"} {
		t.Run(mode, func(t *testing.T) {
			out, err := EmbedText(fonts, strings.NewReader(latin1), mode)
			if err != nil {
				t.Fatalf("EmbedText(%q): %v", mode, err)
			}
			if mode == "tiny" && !bytes.Contains(out, []byte("<svg viewBox=\"0 0 200 40\" xmlns=\"http://www.w3.org/2000/svg\">\n<tiny-font")) {
				t.Errorf("tiny-font was not inserted after the svg tag: %q", out)
			}
			check(t, out)
		})
	}

	t.Run("UTF-16", func(t *testing.T) {
		const src = "<?xml version=\"1.0\" encoding=\"UTF-16\"?>\n" +
			"<svg viewBox=\"0 0 200 40\" xmlns=\"http://www.w3.org/2000/svg\">" +
			"<text x=\"5\" y=\"28\" font-size=\"24\" font-name=\"luxirr\">Hi</text></svg>"
		data := []byte{0xFF, 0xFE}
		for _, r := range src {
			data = append(data, byte(r), byte(r>>8))
		}
		out, err := EmbedText(fonts, bytes.NewReader(data), "defs")
		if err != nil {
			t.Fatalf("EmbedText: %v", err)
		}
		check(t, out)
	})
}

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// TestTinyFont compiles an SVG that draws text with a loaded font into a
// self-contained SVG carrying a <tiny-font> element, then renders the compiled
// SVG with no font set loaded to prove the embedded glyphs are enough.
func TestTinyFont(t *testing.T) {
	const start = `<svg viewBox="0 0 200 40" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="5" y="28" font-size="24" font-name="luxirr">Hello World</text></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(testFonts(t))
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
	compiledPath := "testdata/tinyFont.svg"
	if err := os.WriteFile(compiledPath, []byte(compiled), 0o644); err != nil {
		t.Fatal(err)
	}

	// Render the compiled SVG with no fonts loaded: only the tiny-font can
	// supply the glyphs.
	img := drawFile(t, compiledPath)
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
	if err := savePNG("testdata/tinyFont.svg.png", img); err != nil {
		t.Error(err)
	}
}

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

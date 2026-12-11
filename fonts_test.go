package oksvg_test

import (
	"fmt"
	"image"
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
	compiledPath := "testdata/tinyFont.svg"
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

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
	SaveIconF(t, fonts, "testdata/testIcons/percentsTest.svg")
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

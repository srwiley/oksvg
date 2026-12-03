package oksvg

import (
	"os"
	"strings"
	"testing"

	"github.com/srwiley/rasterx"
)

func TestTextRotateAttribute(t *testing.T) {
	fonts := loadTestFonts()
	
	testCases := []struct {
		name   string
		svg    string
		want   int
		hasErr bool
	}{
		{
			name: "Single rotate value",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="45">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple rotate values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="0 15 30 45">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple rotate with more chars than values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="50" y="50" font-size="20" rotate="0 15">Testing</text></svg>`,
			want: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts(fonts)
			
			icon, err := cursor.ReadIconStream(strings.NewReader(tc.svg), WarnErrorMode)
			if err != nil && !tc.hasErr {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if len(icon.SVGPaths) != tc.want {
				t.Errorf("expected %d path(s), got %d", tc.want, len(icon.SVGPaths))
			}
		})
	}
}

func TestTextDxDyAttributes(t *testing.T) {
	fonts := loadTestFonts()
	
	testCases := []struct {
		name   string
		svg    string
		want   int
		hasErr bool
	}{
		{
			name: "Single dx value",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="5">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dx values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="0 5 10 15">Test</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dx with reuse",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="1 2">Testing</text></svg>`,
			want: 1,
		},
		{
			name: "Multiple dy values",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dy="0 5 10 15">Test</text></svg>`,
			want: 1,
		},
		{
			name: "All attributes together",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" dx="1 2 3 4" dy="5 6 7 8" rotate="0 10 20 30">Test</text></svg>`,
			want: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts(fonts)
			
			icon, err := cursor.ReadIconStream(strings.NewReader(tc.svg), WarnErrorMode)
			if err != nil && !tc.hasErr {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if len(icon.SVGPaths) != tc.want {
				t.Errorf("expected %d path(s), got %d", tc.want, len(icon.SVGPaths))
			}
		})
	}
}

func loadTestFonts() []Ttx {
	file, err := os.Open("testdata/testfonts/luximr.ttx")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	tx, err := ParseTTX(file)
	if err != nil {
		panic(err)
	}
	return []Ttx{tx}
}

func TestTextFontKerningAttribute(t *testing.T) {
	file, err := os.Open("testdata/testfonts/luxirr.ttx")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	tx, err := ParseTTX(file)
	if err != nil {
		t.Fatal(err)
	}
	fonts := []Ttx{tx}

	testCases := []struct {
		name   string
		svg    string
		desc   string
		want   int
	}{
		{
			name: "font-kerning=none",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" font-kerning="none">AV</text></svg>`,
			desc: "Should render with kerning disabled",
			want: 1,
		},
		{
			name: "font-kerning=auto",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" font-kerning="auto">AV</text></svg>`,
			desc: "Should render with kerning enabled (default behavior)",
			want: 1,
		},
		{
			name: "font-kerning=normal",
			svg:  `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg"><text x="10" y="50" font-size="20" font-kerning="normal">AV</text></svg>`,
			desc: "Should render with kerning enabled",
			want: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts(fonts)

			icon, err := cursor.ReadIconStream(strings.NewReader(tc.svg), WarnErrorMode)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(icon.SVGPaths) != tc.want {
				t.Errorf("expected %d path(s), got %d", tc.want, len(icon.SVGPaths))
			}
		})
	}

	t.Run("kerning-verification", func(t *testing.T) {
		ttx := fonts[0]
		
		_, advanceKerning, _ := ttx.StringToPaths("AV", rasterx.Identity.Scale(20, 20), true)
		_, advanceNoKerning, _ := ttx.StringToPaths("AV", rasterx.Identity.Scale(20, 20), false)

		if advanceKerning.X == advanceNoKerning.X {
			t.Errorf("kerning not applied: advance with kerning (%d) equals advance without kerning (%d)", advanceKerning.X, advanceNoKerning.X)
		}

		t.Logf("Advance with kerning: %d, without kerning: %d", advanceKerning.X, advanceNoKerning.X)
		key := "A" + ":" + "V"
		t.Logf("Kerning lookup key: %q", key)
		t.Logf("Kerning value for A->V: %d", ttx.KernTable[key])
		for k, v := range ttx.KernTable {
			if len(k) > 0 && k[0] == 'A' {
				t.Logf("Found key %q with value %d", k, v)
				break
			}
		}
	})
}

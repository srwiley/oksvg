package oksvg

import (
	"os"
	"strings"
	"testing"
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

// TestTextWithoutFonts covers the guard that skips text layout when no font
// has been registered, and the error returned for a malformed font-size.
func TestTextWithoutFonts(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="50" font-size="20">Test</text></svg>`

	cursor := NewIconCursor()
	icon, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) != 0 {
		t.Errorf("expected no paths without fonts, got %d", len(icon.SVGPaths))
	}
}

func TestTextMalformedFontSize(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 100" xmlns="http://www.w3.org/2000/svg">` +
		`<text x="10" y="50" font-size="huge">Test</text></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(loadTestFonts())
	if _, err := cursor.ReadIconStream(strings.NewReader(svg), StrictErrorMode); err == nil {
		t.Error("expected an error for a malformed font-size")
	}
}

// TestTextAreaRendered is a regression test for <textArea>. The public
// ReadIconStream path used to drop the element entirely, so an icon with a
// textArea rendered without it while CompileSVG rendered it fine.
func TestTextAreaRendered(t *testing.T) {
	const svg = `<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">` +
		`<textArea x="5" y="20" width="90" font-size="12">Hello</textArea></svg>`

	cursor := NewIconCursor()
	cursor.SetFonts(loadTestFonts())
	icon, err := cursor.ReadIconStream(strings.NewReader(svg), WarnErrorMode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(icon.SVGPaths) == 0 {
		t.Error("textArea produced no paths")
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

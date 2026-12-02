// Copyright 2018 The oksvg Authors. All rights reserved.
// created: 2018 by S.R.Wiley
package oksvg

import "testing"

func TestReadFloat(t *testing.T) {
	c := new(PathCursor)

	fStr := "23.4.56"
	c.ReadFloat(fStr)
	if len(c.points) != 2 || c.points[0] != 23.4 || c.points[1] != 0.56 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil

	fStr = "23.4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.4 {
		t.Error("read float failed", fStr)
	}
	c.points = nil

	fStr = "23"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 23.0 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = ".4"
	c.ReadFloat(fStr)
	if len(c.points) != 1 || c.points[0] != 0.4 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = "23.4.56.67.32"
	c.ReadFloat(fStr)
	if len(c.points) != 4 || c.points[0] != 23.4 || c.points[1] != 0.56 ||
		c.points[2] != 0.67 || c.points[3] != 0.32 {
		t.Error("read float failed", fStr, c.points)
	}

}

// TestParseColorValuePercent covers percentage components in rgb() colors.
// Percentages are floating point numbers per the SVG specification, so a
// value such as 50.5% must parse rather than fail on the decimal point.
func TestParseColorValuePercent(t *testing.T) {
	tests := []struct {
		in   string
		want uint8
	}{
		{"0%", 0},
		{"50.5%", 128},
		{"12.5%", 31},
		{"100%", 255},
		{"128", 128},
		{"300", 255},
	}
	for _, tc := range tests {
		got, err := parseColorValue(tc.in)
		if err != nil {
			t.Errorf("parseColorValue(%q) returned error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseColorValue(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	if _, err := parseColorValue("abc%"); err == nil {
		t.Error("parseColorValue(\"abc%\") returned no error")
	}
}

// TestGetPointsExponent covers scientific notation in path number lists.
// Per the SVG path grammar a number may carry an exponent introduced by
// either "e" or "E" and followed by an optional "+" or "-" sign, so values
// such as "1e+5" and "1E5" must parse to the same floats as "100000".
func TestGetPointsExponent(t *testing.T) {
	tests := []struct {
		in   string
		want []float64
	}{
		{"1e5 2e5", []float64{100000, 200000}},
		{"1e+5 2e-5", []float64{100000, 0.00002}},
		{"1E5 2E5", []float64{100000, 200000}},
		{"1E+5 2E-5", []float64{100000, 0.00002}},
		{"1.5e3", []float64{1500}},
		{"1.5E-3", []float64{0.0015}},
		{"1e5-2e5", []float64{100000, -200000}},
	}
	for _, tc := range tests {
		c := new(PathCursor)
		if err := c.GetPoints(tc.in); err != nil {
			t.Errorf("GetPoints(%q) returned error: %v", tc.in, err)
			continue
		}
		if len(c.points) != len(tc.want) {
			t.Errorf("GetPoints(%q) = %v, want %v", tc.in, c.points, tc.want)
			continue
		}
		for i, w := range tc.want {
			if c.points[i] != w {
				t.Errorf("GetPoints(%q)[%d] = %v, want %v", tc.in, i, c.points[i], w)
			}
		}
	}
}

// TestCompilePathExponent ensures an uppercase "E" exponent inside a number is
// not mistaken for a path command, and that signed exponents compile cleanly.
func TestCompilePathExponent(t *testing.T) {
	for _, p := range []string{
		"M1e5,0 L2e5,0",
		"M1e+5,0 L2e+5,0",
		"M1E5,0 L2E5,0",
		"M1E+5,0 L2E-5,0",
	} {
		c := &PathCursor{ErrorMode: StrictErrorMode}
		if err := c.CompilePath(p); err != nil {
			t.Errorf("CompilePath(%q) returned error: %v", p, err)
		}
	}
}

// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 2/12/2017 by S.R.Wiley

package oksvg

import (
	"errors"
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/colornames"
)

// unitSuffixes are suffixes sometimes applied to the width and height attributes
// of the svg element.
var unitSuffixes = []string{"cm", "mm", "px", "pt"}

func parseColorValue(v string) (uint8, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, errParamMismatch
	}
	if v[len(v)-1] == '%' {
		n, err := strconv.ParseFloat(strings.TrimSpace(v[:len(v)-1]), 64)
		if err != nil {
			return 0, err
		}
		return uint8(max(0, min(100, n)) * 0xFF / 100), nil
	}
	n, err := strconv.Atoi(v)
	return uint8(max(0, min(255, n))), err
}

// parseColorAlpha parses an SVG alpha value, either a number in the range 0 to 1
// or a percentage, and returns it as an 8 bit alpha value.
func parseColorAlpha(v string) (uint8, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, errParamMismatch
	}
	if v[len(v)-1] == '%' {
		n, err := strconv.ParseFloat(strings.TrimSpace(v[:len(v)-1]), 64)
		if err != nil {
			return 0, err
		}
		return clampAlpha(n / 100), nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, err
	}
	return clampAlpha(n), nil
}

// clampAlpha converts a 0 to 1 alpha value to an 8 bit alpha value.
func clampAlpha(a float64) uint8 {
	if a <= 0 {
		return 0
	}
	if a >= 1 {
		return 0xFF
	}
	return uint8(math.Round(a * 0xFF))
}

// trimSuffixes removes unitSuffixes from any number that is not just numeric
func trimSuffixes(a string) (b string) {
	if a == "" || (a[len(a)-1] >= '0' && a[len(a)-1] <= '9') {
		return a
	}
	b = a
	for _, v := range unitSuffixes {
		b = strings.TrimSuffix(b, v)
	}
	return
}

// parseFloat is a helper function that strips suffixes before passing to strconv.ParseFloat
func parseFloat(s string, bitSize int) (float64, error) {
	val := trimSuffixes(s)
	return strconv.ParseFloat(val, bitSize)
}

// hasLengthUnit reports whether s ends in one of the unit suffixes parseFloat
// strips.
func hasLengthUnit(s string) bool {
	for _, u := range unitSuffixes {
		if strings.HasSuffix(s, u) {
			return true
		}
	}
	return false
}

// parseLineHeight parses a line-height value into a multiple of the font-size
// or an absolute length in user units. normal and empty leave the line height
// unset, so the Tiny 1.2 auto line-increment applies. A bare number and a
// percentage are multiples of the font-size, em is the same multiple, and a
// length with a unit is absolute. A negative value is invalid.
func parseLineHeight(v string) (value float64, absolute, set bool, err error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" || v == "normal" {
		return 0, false, false, nil
	}
	num, isPercent := cutPercent(v)
	if isPercent {
		f, err := parseFloat(num, 64)
		if err != nil {
			return 0, false, false, err
		}
		if f < 0 {
			return 0, false, false, errParamMismatch
		}
		return f / 100, false, true, nil
	}
	if strings.HasSuffix(num, "em") {
		f, err := parseFloat(strings.TrimSuffix(num, "em"), 64)
		if err != nil {
			return 0, false, false, err
		}
		if f < 0 {
			return 0, false, false, errParamMismatch
		}
		return f, false, true, nil
	}
	absolute = hasLengthUnit(num)
	f, err := parseFloat(num, 64)
	if err != nil {
		return 0, false, false, err
	}
	if f < 0 {
		return 0, false, false, errParamMismatch
	}
	return f, absolute, true, nil
}

// parseLineIncrement parses the SVG Tiny 1.2 line-increment property. auto
// leaves the increment automatic, and a number is an absolute length in user
// units. Negative values are unsupported.
func parseLineIncrement(v string) (value float64, auto bool, err error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" || v == "auto" {
		return 0, true, nil
	}
	f, err := parseFloat(v, 64)
	if err != nil {
		return 0, false, err
	}
	if f < 0 {
		return 0, false, errParamMismatch
	}
	return f, false, nil
}

// cutPercent splits an SVG value that may be a percentage, returning its
// numeric part and whether a "%" suffix was present.
func cutPercent(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if num, ok := strings.CutSuffix(v, "%"); ok {
		return strings.TrimSpace(num), true
	}
	return v, false
}

// resolveLength resolves one SVG length against ref. A percentage is that
// fraction of ref. A zero ref, as before the viewport is known, resolves a
// percentage to zero instead of failing to parse it.
func resolveLength(v string, ref float64) (float64, error) {
	num, isPercent := cutPercent(v)
	f, err := parseFloat(num, 64)
	if err != nil || !isPercent {
		return f, err
	}
	return f / 100 * ref, nil
}

// resolvePercentList rewrites the percentage entries of an SVG length list,
// such as the points of a polygon, into absolute numbers so the plain number
// scanners can read the result. Entries alternate between the two reference
// dimensions, as the entries of a point list do. A list holding no percentage
// is returned unchanged, so lists that never carried one parse exactly as before.
func resolvePercentList(s string, refX, refY float64) string {
	if !strings.Contains(s, "%") {
		return s
	}
	toks := splitOnCommaOrSpace(s)
	out := make([]string, len(toks))
	for i, tok := range toks {
		num, isPercent := cutPercent(tok)
		f, err := parseFloat(num, 64)
		if err != nil || !isPercent {
			out[i] = tok // leave it as it is for the scanner to reject
			continue
		}
		ref := refX
		if i%2 == 1 {
			ref = refY
		}
		out[i] = strconv.FormatFloat(f/100*ref, 'g', -1, 64)
	}
	return strings.Join(out, " ")
}

// resolveOpacity parses an SVG opacity. Its percentage form is a fraction of
// full opacity rather than of a viewport dimension, so it takes no reference:
// 50% is 0.5 on any viewport.
func resolveOpacity(v string) (float64, error) {
	return resolveLength(v, 1)
}

// resolveDiagonalLength resolves one length against the normalized viewport
// diagonal, sqrt(w^2+h^2)/sqrt(2), the reference a percentage length that
// belongs to neither axis takes, as stroke-width is. It equals the side on a
// square viewport, so only a non-square viewport tells it apart from the
// width or the height.
func resolveDiagonalLength(v string, w, h float64) (float64, error) {
	return resolveLength(v, math.Hypot(w, h)/math.Sqrt2)
}

// resolveLengthList parses a list of lengths, resolving every entry against
// the same reference.
func resolveLengthList(s string, ref float64) ([]float64, error) {
	toks := splitOnCommaOrSpace(s)
	out := make([]float64, len(toks))
	for i, tok := range toks {
		f, err := resolveLength(tok, ref)
		if err != nil {
			return out, err
		}
		out[i] = f
	}
	return out, nil
}

// resolveDiagonalList parses a list of lengths that belong to neither axis,
// such as a dash array, resolving every entry against the same diagonal
// reference resolveDiagonalLength takes, unlike resolvePercentList whose
// entries alternate between two references.
func resolveDiagonalList(s string, w, h float64) ([]float64, error) {
	return resolveLengthList(s, math.Hypot(w, h)/math.Sqrt2)
}

// parseRootLength parses a root width/height attribute. A percentage has no
// absolute meaning without a viewport, so it is treated as unspecified (0)
// instead of an error; the viewBox supplies the size.
func parseRootLength(s string) (float64, error) {
	num, isPercent := cutPercent(s)
	if !isPercent {
		return parseFloat(s, 64)
	}
	if _, err := parseFloat(num, 64); err != nil {
		return 0, err
	}
	return 0, nil
}

// splitOnCommaOrSpace returns a list of strings after splitting the input on comma and space delimiters
func splitOnCommaOrSpace(s string) []string {
	return strings.FieldsFunc(s,
		func(r rune) bool {
			return r == ',' || unicode.IsSpace(r)
		})
}

func parseClasses(data string) (map[string]styleAttribute, error) {
	res := map[string]styleAttribute{}
	arr := strings.Split(data, "}")
	for _, v := range arr {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		valueIndex := strings.Index(v, "{")
		if valueIndex == -1 || valueIndex == len(v)-1 {
			return res, errors.New(v + "}: invalid map format in class definitions")
		}
		classesStr := v[:valueIndex]
		attrStr := v[valueIndex+1:]
		attrMap, err := parseAttrs(attrStr)
		if err != nil {
			return res, err
		}
		classes := strings.Split(classesStr, ",")
		for _, class := range classes {
			class = strings.TrimSpace(class)
			if len(class) > 0 && class[0] == '.' {
				class = class[1:]
			}
			for attrKey, attrVal := range attrMap {
				if res[class] == nil {
					res[class] = make(styleAttribute, len(attrMap))
				}
				res[class][attrKey] = attrVal
			}
		}
	}
	return res, nil
}

func parseAttrs(attrStr string) (styleAttribute, error) {
	arr := strings.Split(attrStr, ";")
	res := make(styleAttribute, len(arr))
	for _, kv := range arr {
		kv = strings.TrimSpace(kv)
		if kv == "" {
			continue
		}
		tmp := strings.SplitN(kv, ":", 2)
		if len(tmp) != 2 {
			return res, errors.New(kv + ": invalid attribute format")
		}
		k := strings.TrimSpace(tmp[0])
		v := strings.TrimSpace(tmp[1])
		res[k] = v
	}
	return res, nil
}

func readFraction(v string) (f float64, err error) {
	num, isPercent := cutPercent(v)
	f, err = parseFloat(num, 64)
	if isPercent {
		f /= 100
	}
	return
}

// getColor is a helper function to get the background color
// if ReadGradUrl needs it.
func getColor(clr interface{}) color.Color {
	switch c := clr.(type) {
	case rasterx.Gradient: // This is a bit lazy but oh well
		for _, s := range c.Stops {
			if s.StopColor != nil {
				return s.StopColor
			}
		}
	case color.NRGBA:
		return c
	}
	return colornames.Black
}

func localizeGradIfStopClrNil(g *rasterx.Gradient, defaultColor interface{}) (grad rasterx.Gradient) {
	grad = *g
	for _, s := range grad.Stops {
		if s.StopColor == nil { // This means we need copy the gradient's Stop slice
			// and fill in the default color

			// Copy the stops
			stops := make([]rasterx.GradStop, len(grad.Stops))
			copy(stops, grad.Stops)
			grad.Stops = stops
			// Use the background color when a stop color is nil
			clr := getColor(defaultColor)
			for i, s := range stops {
				if s.StopColor == nil {
					grad.Stops[i].StopColor = clr
				}
			}
			break // Only need to do this once
		}
	}
	return
}

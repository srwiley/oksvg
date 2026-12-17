//go:build noembed

// Copyright 2017 The oksvg Authors. All rights reserved.
// created: 12/5/2026 by S.R.Wiley

// Counterparts to the tiny-font pieces in embed.go that the rest of the package
// refers to by name. With noembed the feature is absent: a document containing
// <tiny-font> elements gets the usual "cannot process svg element" treatment per
// ErrorMode, and the text layout calls into noteRune are no-ops.
package oksvg

// tinyFontBuilder tracks the <tiny-font> being parsed. Unused here, but the
// IconCursor field in icon_cursor.go is typed by it in both builds.
type tinyFontBuilder struct{}

// tinyFontEnd closes the <tiny-font> being parsed. There is none here.
func tinyFontEnd(c *IconCursor) {}

// tinyGlyphEnd closes the <glyph> being parsed. There is none here.
func tinyGlyphEnd(c *IconCursor) {}

// noteRune records a rendered rune for TinyFontSVG to emit. Nothing renders text
// through a <tiny-font> here, so it records nothing.
func (c *IconCursor) noteRune(fontIndex int, r rune) {}

// TinyFontSVG returns a <tiny-font> declaration for the fonts this cursor used.
// It is always empty, as no font was reached through a tiny-font element.
func (c *IconCursor) TinyFontSVG() string { return "" }

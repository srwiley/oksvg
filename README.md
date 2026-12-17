# oksvg
oksvg is a rasterizer for a partial implementation of the SVG2.0 specification in golang.

Although many SVG elements will not be read by oksvg, it is good enough to faithfully produce thousands, but certainly not all, SVG icons available both for free and commercially. A list of valid and invalid elements is in the doc folder.

oksvg uses the [rasterx](https://github.com/srwiley/rasterx) rasterizer package which implements full SVG2.0 path functions, including the newer 'arc' join-mode.

![arcs and caps](doc/TestShapes.png)

### Extra non-standard features.

In addition to 'arc' as a valid join mode value, oksvg also allows 'arc-clip' which is the arc analog of miter-clip and some extra capping and gap values. It can also specify different capping functions for line starts and ends.

#### Rasterizations of SVG to PNG from creative commons 3.0 sources.

Example renderings of unedited open source SVG files by oksvg and rasterx are shown below.

Thanks to [Freepik](http://www.freepik.com) from [Flaticon](https://www.flaticon.com/)
Licensed by [Creative Commons 3.0](http://creativecommons.org/licenses/by/3.0/) for the example icons shown below, and also used as test icons in the testdata folder.

![Jupiter](doc/jupiter.png)

![lander](doc/lander.png)

![mountains](doc/mountains.png)

![bus](doc/school-bus.png)

### Non-standard library dependencies
oksvg requires the following imports which are not included in the go standard library:

* golang.org/x/image/colornames
* golang.org/x/image/math/fixed
* golang.org/x/text/encoding
* golang.org/x/text/encoding/htmlindex
* golang.org/x/text/transform


oksvg also requires the rasterx package located here:

* github.com/srwiley/rasterx

## New: Text features

To use the new text features of oksvg, the user must load font files in the .ttx format.
`ParseTTX(stream io.Reader)` parses one .ttx file and returns a `Ttx`. It takes a reader
rather than a name, so it cannot fill in `Ttx.Name` for you — set that field yourself,
and match it with the non-standard `font-name` attribute to choose a font. Hand the slice
of loaded `Ttx` structs to `IconCursor.SetFonts`. Without fonts, `<text>`, `<tspan>`,
`<textArea>`, and `<textPath>` elements are skipped. See `loadTTx` and `testFonts` near
the top of `helper_test.go` for a simple example of loading a font set.

```go
f, err := os.Open("LuxiSerif.ttx")
if err != nil {
    return err
}
defer f.Close()

font, err := oksvg.ParseTTX(f)
if err != nil {
    return err
}
font.Name = "Luxi Serif"

icon := oksvg.NewIconCursor()
icon.SetFonts([]oksvg.Ttx{font})
```

Because oksvg does not implement CSS, the `kerning` attribute is still honored
rather than the CSS `font-kerning` property. The non-standard `font-name` attribute
is also supported, giving explicit control over which loaded font is used: its value
is matched against `Ttx.Name`, and the matching font is used within that element. An unknown name falls back to the first loaded font.

### Embedding text with EmbedText

Have you ever created an image with a fancy, but rare font, and want it to appear the same
on all systems whether or not the font is installed? You want the spacing and everything
picture perfect identical? We got you! Relax baby. oksvg is here for you — and we have
three different options.

`EmbedText(fonts, stream, embedType)` and its helper `EmbedFileText(fonts, fileIn, fileOut,
embedType)` bake the glyphs straight into your SVG, so once it is embedded oksvg no longer
needs the font loaded to render the PNG — the artwork stands entirely on its own! The
`embedType` argument picks the flavor by its first letter, ignoring case:

| `embedType` | What you get | Drawn by |
| --- | --- | --- |
| `"tiny"` | A `<tiny-font>` declaration holding exactly the glyphs the document renders, inserted just after the opening `<svg>` tag. The `<text>` elements stay in place. | oksvg only |
| `"path"` | Every `<text>` element replaced by `<g>` and `<path>` elements holding the glyph outlines. | any SVG renderer |
| `"defs"` *(default)* | Each glyph defined once in a `<defs>` block, with `<text>` elements replaced by `<g>` and `<use>` elements referring to it. | any SVG renderer |

Do keep one thing in mind: the tiny option only draws text in SVG renderers that understand
tiny-font elements, which at this point is only oksvg itself. The path and defs options
draw in any standard SVG renderer. Between those two, path is the flatter and simpler
output, while defs writes each glyph once and reuses it with `<use>`, so it gives the much
smaller file when a lot of text repeats the same characters — at the cost of a more complex
SVG, and without the free re-flowing of text that an embedded font still allows.

### Building with and without embedding support

Embedding is the only optional part of oksvg, and the `noembed` tag removes it whole: the
`EmbedText` and `EmbedFileText` API, the `<tiny-font>` element parsers, and
`IconCursor.TinyFontSVG`.

```
go build ./...                 # with embedding
go build -tags noembed ./...   # without embedding
```

Four files carry the build constraint — `embed.go` and `embed_noembed.go`, plus the
two embedding test files. The rest of the package has only inert hooks (glyph
recording and rune tracking) that `embed.go` drives, so a `noembed` build is a
complete oksvg. Every standard SVG element, text layout, gradient and `<use>` still
works. `embed_noembed.go` exists only to answer the names the rest of the package
refers to by name, making `noteRune` and `TinyFontSVG` no-ops and `tinyFontBuilder`
an empty struct. A document that carries a `<tiny-font>` declaration under `noembed`
therefore draws its text through the usual "cannot process svg element" path,
governed by the ErrorMode, rather than through the embedded glyphs.

The embedding tests are tagged out with the code, so they are skipped rather than failing to
build. Embedding accounts for most of the test suite's run time, because it renders the
test fonts to compare output, so the tagged build runs considerably faster:

```
go test ./...                 # all tests, including embedding
go test -tags noembed ./...   # everything but embedding
```

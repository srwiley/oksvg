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



oksvg also requires the rasterx package located here:

* github.com/srwiley/rasterx

### OKSVG update:
After a four year hiatus an updated version of OKSVG has been released on 11/2026.
Several bug fixes and enhancements were made (see Monad pull request),
as well as limited support for the text. This feature is still being developed.
And, yes, AI is helping, although the main author is responsible for guiding the prompts and reviewing every commit.

## New: Text features

To use the new text features of oksvg, the user must load font files in the .ttx format.
Load each font with a call to `ParseTTX(filepathName string)` this will parse the ttx file and store the root file name minus the .ttx suffix into the Ttx.Name field.  Set the IconCursor.SetFonts = to a slice of the loaded Ttx structs. Without fonts, `<text>`, `<tspan>`
and `<textPath>` elements are skipped. See `GetFonts` near the top of `fonts_test.go` for a simple
example of loading a font set.

Because oksvg does not implement CSS, the `kerning` attribute is still honoured
rather than the CSS `font-kerning` property. The non-standard `font-name` attribute
is also supported, giving explicit control over which loaded font is used: its value
is matched against `Ttx.Name`, and the matching font is used within that element. An unknown name falls back to the first loaded font.




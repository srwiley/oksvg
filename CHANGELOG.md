# Changelog

## v0.1.0 — 2026-12-12

Fifty-seven commits since `checkpoint-2026-11-28`, 74 files,
+9,313/−1,154, from seven authors.

### Text embedding

The headline change. oksvg can now bake text into an SVG so the result renders
identically everywhere, with or without the font installed.

- `EmbedText(fonts []Ttx, stream io.Reader, embedType string) ([]byte, error)`
  and `EmbedFileText(fonts []Ttx, fileIn, fileOut, embedType string) error`,
  replacing `EmbedTinyFont` and `CompileSVG`.
- Three flavors, picked by the first letter of `embedType`: `"tiny"` emits a
  `<tiny-font>` declaration holding exactly the glyphs the document uses;
  `"path"` replaces each `<text>` with `<path>` outlines that any renderer draws;
  `"defs"` (the default) defines each glyph once in `<defs>` and refers to it with
  `<use>`, which wins on file size when text repeats.
- `ParseTTX(stream io.Reader) (Ttx, error)` reads a TTX font into a `Ttx`. It takes
  a reader, so it cannot fill in `Ttx.Name` — set it yourself; `font-name` matches
  against it.
- `IconCursor.TinyFontSVG` returns the `<tiny-font>` declaration for the runes a
  document actually rendered, kern pairs included, so kerned text round-trips
  without the font.

### Build isolation

Embedding is the only optional part of oksvg. `-tags noembed` removes it whole —
the `EmbedText`/`EmbedFileText` API, the `<tiny-font>` parsers, and
`IconCursor.TinyFontSVG` — leaving a complete renderer. Four files carry the
constraint: `embed.go` and `embed_noembed.go`, plus the two embedding test files.
The rest of the package has only inert hooks that `embed.go` drives.

### Fixes

- `SetTarget` scales the viewBox origin and guards a zero-size viewBox.
- Percent lengths and transforms resolve correctly; nested `<svg>` restores viewBox
  state.
- `<textArea>` resolves `x`/`y`/`width`/`height` against the viewBox, lowercases
  `text-align`, and parses `line-height` as a multiple or percentage (default 1.2).
  Text runs honor `xml:space="preserve"`, collapsing only otherwise.
- `ReadIconStream` handles `<textArea>` and the nested-`<svg>` restore in its
  single token loop.
- Non-cyclic `<use>` expansion is bounded instead of exhausting memory or time.
- Malformed colour values return an error instead of panicking.
- Single-character misdraw in `musicScore.svg` (issue #47); `musicScore`-style
  documents from issue #44 covered by testdata.
- Font parameters are variadic (`fonts...`) for cleaner call sites.

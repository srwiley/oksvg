// Copyright 2026 The oksvg Authors. All rights reserved.
package oksvg_test

import (
	"fmt"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

// TestUseExpansionBomb builds the non-cyclic doubling example: l(N) expands
// two copies of l(N-1). There is no cycle, so the active-id check never
// fires; the expansion budget must stop it with a normal error.
func TestUseExpansionBomb(t *testing.T) {
	const levels = 16 // 2^16 expansions, well past the 10k budget
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><defs>`)
	b.WriteString(`<g id="l0"><rect width="1" height="1"/></g>`)
	for i := 1; i <= levels; i++ {
		fmt.Fprintf(&b, `<g id="l%d"><use href="#l%d"/><use href="#l%d"/></g>`, i, i-1, i-1)
	}
	b.WriteString(`</defs>`)
	fmt.Fprintf(&b, `<use href="#l%d"/>`, levels)
	b.WriteString(`</svg>`)

	_, err := ReadIconStream(strings.NewReader(b.String()), StrictErrorMode)
	if err == nil {
		t.Fatal("ReadIconStream returned nil error; expansion bomb was not bounded")
	}
	if !strings.Contains(err.Error(), "maximum <use> expansion count exceeded") {
		t.Fatalf("error %q, want the expansion limit", err)
	}
}

// TestUseDepthLimit covers a long, non-cyclic chain of distinct ids. The
// expansion count would eventually stop it too, but depth is the intended
// bound for deeply nested references.
func TestUseDepthLimit(t *testing.T) {
	const depth = 40
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><defs>`)
	b.WriteString(`<g id="n0"><rect width="1" height="1"/></g>`)
	for i := 1; i <= depth; i++ {
		fmt.Fprintf(&b, `<g id="n%d"><use href="#n%d"/></g>`, i, i-1)
	}
	b.WriteString(`</defs>`)
	fmt.Fprintf(&b, `<use href="#n%d"/></svg>`, depth)

	_, err := ReadIconStream(strings.NewReader(b.String()), StrictErrorMode)
	if err == nil {
		t.Fatal("ReadIconStream returned nil error; deep <use> chain was not bounded")
	}
	if !strings.Contains(err.Error(), "maximum <use> depth exceeded") {
		t.Fatalf("error %q, want the depth limit", err)
	}
}

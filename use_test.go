// Copyright 2026 The oksvg Authors. All rights reserved.
//
// <use>: cycles, expansion budgets and repeated references.
package oksvg_test

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strings"
	"testing"

	. "github.com/srwiley/oksvg"
)

// limitStack lowers the goroutine stack ceiling so a missed <use> cycle
// fails quickly, and restores the previous ceiling afterwards. A real
// stack overflow is fatal and cannot be recovered from.
func limitStack(t *testing.T) {
	t.Helper()
	prev := debug.SetMaxStack(1 << 20)
	t.Cleanup(func() { debug.SetMaxStack(prev) })
}

const recursiveUseMsg = `recursive <use> reference to "#a"`

const directUseSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <defs><g id="a"><use href="#a"/></g></defs>
  <use href="#a"/>
</svg>`

const indirectUseSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <defs>
    <g id="a"><use href="#b"/></g>
    <g id="b"><use href="#a"/></g>
  </defs>
  <use href="#a"/>
</svg>`

// TestRecursiveUseDirect covers a definition that references itself:
// <g id="a"><use href="#a"/></g>.
func TestRecursiveUseDirect(t *testing.T) {
	limitStack(t)

	t.Run("strict", func(t *testing.T) {
		_, err := readSVG(t, directUseSVG, StrictErrorMode)
		if err == nil {
			t.Fatal("ReadIconStream returned nil error")
		}
		if !strings.Contains(err.Error(), recursiveUseMsg) {
			t.Fatalf("ReadIconStream error %q, want it to contain %q", err, recursiveUseMsg)
		}
	})

	t.Run("warn", func(t *testing.T) {
		var buf bytes.Buffer
		log.SetOutput(&buf)
		t.Cleanup(func() { log.SetOutput(os.Stderr) })

		icon, err := readSVG(t, directUseSVG, WarnErrorMode)
		if err != nil {
			t.Fatalf("ReadIconStream: %v", err)
		}
		if icon == nil {
			t.Fatal("icon is nil")
		}
		if !strings.Contains(buf.String(), recursiveUseMsg) {
			t.Fatalf("log %q, want it to contain %q", buf.String(), recursiveUseMsg)
		}
	})

	t.Run("ignore", func(t *testing.T) {
		icon, err := readSVG(t, directUseSVG)
		if err != nil {
			t.Fatalf("ReadIconStream: %v", err)
		}
		if icon == nil {
			t.Fatal("icon is nil")
		}
	})
}

// TestRecursiveUseIndirect covers a cycle through two definitions (a→b→a).
func TestRecursiveUseIndirect(t *testing.T) {
	limitStack(t)

	t.Run("strict", func(t *testing.T) {
		_, err := readSVG(t, indirectUseSVG, StrictErrorMode)
		if err == nil {
			t.Fatal("ReadIconStream returned nil error")
		}
		if !strings.Contains(err.Error(), recursiveUseMsg) {
			t.Fatalf("ReadIconStream error %q, want it to contain %q", err, recursiveUseMsg)
		}
	})

	t.Run("ignore", func(t *testing.T) {
		icon, err := readSVG(t, indirectUseSVG, IgnoreErrorMode)
		if err != nil {
			t.Fatalf("ReadIconStream: %v", err)
		}
		if icon == nil {
			t.Fatal("icon is nil")
		}
	})
}

// TestRecursiveUseRepeated checks that a non-nested repeat of the same id
// still produces geometry. The id is active only while that expansion runs.
func TestRecursiveUseRepeated(t *testing.T) {
	const twice = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <defs><rect id="r" width="8" height="8" fill="black"/></defs>
  <use href="#r" x="0" y="0"/>
  <use href="#r" x="10" y="0"/>
</svg>`
	const twiceInGroup = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <defs>
    <rect id="r" width="8" height="8" fill="black"/>
    <g id="g">
      <use href="#r" x="0" y="0"/>
      <use href="#r" x="10" y="0"/>
    </g>
  </defs>
  <use href="#g"/>
</svg>`
	const nested = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20">
  <defs>
    <rect id="r" width="8" height="8" fill="black"/>
    <g id="b"><use href="#r"/></g>
    <g id="a"><use href="#b"/></g>
  </defs>
  <use href="#a"/>
</svg>`

	assertRendered := func(t *testing.T, doc string, paths int, samples ...[2]int) {
		t.Helper()
		icon, err := readSVG(t, doc, StrictErrorMode)
		if err != nil {
			t.Fatalf("ReadIconStream: %v", err)
		}
		if got := len(icon.SVGPaths); got != paths {
			t.Fatalf("got %d paths, want %d", got, paths)
		}
		img := drawIcon(t, icon)
		for _, s := range samples {
			if alphaAt(img, s[0], s[1]) == 0 {
				t.Errorf("pixel (%d,%d) is transparent; use did not render", s[0], s[1])
			}
		}
	}

	t.Run("top level", func(t *testing.T) {
		assertRendered(t, twice, 2, [2]int{4, 4}, [2]int{14, 4})
		icon, err := readSVG(t, twice, StrictErrorMode)
		if err != nil {
			t.Fatalf("ReadIconStream: %v", err)
		}
		img := drawIcon(t, icon)
		if alphaAt(img, 9, 4) != 0 {
			t.Error("pixel (9,4) is painted; the two uses overlapped")
		}
	})

	t.Run("inside group", func(t *testing.T) {
		assertRendered(t, twiceInGroup, 2, [2]int{4, 4}, [2]int{14, 4})
	})

	t.Run("nested distinct ids", func(t *testing.T) {
		assertRendered(t, nested, 1, [2]int{4, 4})
	})
}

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

// Copyright 2026 The oksvg Authors. All rights reserved.
//
// White-box tests for the opacity-group range tree.
package oksvg

import (
	"os"
	reflectpkg "reflect"
	"strings"
	"testing"
)

type groupTreeShape struct {
	start, end int
	children   []groupTreeShape
}

func shapeGroupTree(groups []*svgGroup) []groupTreeShape {
	if len(groups) == 0 {
		return nil
	}
	shapes := make([]groupTreeShape, len(groups))
	for i, g := range groups {
		shapes[i].start = g.start
		shapes[i].end = g.end
		shapes[i].children = shapeGroupTree(g.children)
	}
	return shapes
}

func TestBuildGroupTree(t *testing.T) {
	tests := []struct {
		name string
		flat []*svgGroup
		want []groupTreeShape
	}{
		{
			name: "nested and adjacent groups",
			flat: []*svgGroup{
				{start: 0, end: 4},
				{start: 0, end: 2},
				{start: 1, end: 2},
				{start: 2, end: 3},
				{start: 4, end: 5},
			},
			want: []groupTreeShape{
				{start: 0, end: 4, children: []groupTreeShape{
					{start: 0, end: 2, children: []groupTreeShape{{start: 1, end: 2}}},
					{start: 2, end: 3},
				}},
				{start: 4, end: 5},
			},
		},
		{
			name: "empty and invalid groups",
			flat: []*svgGroup{
				nil,
				{start: 0, end: 2},
				{start: 1, end: 1},
				{start: 1, end: 0},
				{start: 1, end: 2},
			},
			want: []groupTreeShape{
				{start: 0, end: 2, children: []groupTreeShape{{start: 1, end: 2}}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildGroupTree(tc.flat)
			if !reflectpkg.DeepEqual(shapeGroupTree(got), tc.want) {
				t.Errorf("tree = %#v, want %#v", shapeGroupTree(got), tc.want)
			}
		})
	}
}

func TestBuildGroupTreeRebuild(t *testing.T) {
	parent := &svgGroup{start: 0, end: 2}
	child := &svgGroup{start: 0, end: 1}
	flat := []*svgGroup{parent, child}
	buildGroupTree(flat)
	buildGroupTree(flat)
	if len(parent.children) != 1 || parent.children[0] != child {
		t.Fatalf("rebuilding duplicated or changed children: %#v", parent.children)
	}
}

func TestNestedTextOpacityStartsAfterParentText(t *testing.T) {
	file, err := os.Open("testdata/testfonts/luxirr.ttx")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	font, err := ParseTTX(file)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		nested string
	}{
		{name: "tspan", nested: `<tspan opacity="0.5">B</tspan>`},
		{name: "textPath", nested: `<textPath d="M0 20H100" opacity="0.5">B</textPath>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cursor := NewIconCursor()
			cursor.SetFonts([]Ttx{font})
			icon, err := cursor.ReadIconStream(strings.NewReader(
				`<svg viewBox="0 0 100 40" xmlns="http://www.w3.org/2000/svg">`+
					`<text x="0" y="20" font-size="20" opacity="0.5">A`+
					tc.nested+`C</text></svg>`), StrictErrorMode)
			if err != nil {
				t.Fatal(err)
			}
			if len(icon.SVGPaths) != 3 {
				t.Fatalf("got %d text paths, want 3", len(icon.SVGPaths))
			}
			if len(icon.groups) != 1 || len(icon.groups[0].children) != 1 {
				t.Fatalf("got group tree %#v, want one parent and one child", icon.groups)
			}
			child := icon.groups[0].children[0]
			if child.start != 1 || child.end != 2 {
				t.Errorf("nested text range = [%d,%d], want [1,2]", child.start, child.end)
			}
		})
	}
}

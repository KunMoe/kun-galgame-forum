package markdown

import (
	"slices"
	"testing"

	"github.com/yuin/goldmark/ast"
)

func nodes[T ast.Node](source string) []T {
	root, _ := ParseStored(source)
	var out []T
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := n.(T); ok && entering {
			out = append(out, t)
		}
		return ast.WalkContinue, nil
	})
	return out
}

func TestHeadingIDs(t *testing.T) {
	cases := []struct {
		md   string
		want []string
	}{
		{"# Hello World", []string{"hello-world"}},
		{"## 引入", []string{"引入"}},
		{"## x\n\n## x", []string{"x", "x-1"}},
		{"## Hello\n\n## Hello\n\n## Hello", []string{"hello", "hello-1", "hello-2"}},
		{"#", []string{"heading-0"}},
		{"> ## Quoted\n\n- ## InList", []string{"quoted", "inlist"}},
	}
	for _, c := range cases {
		var got []string
		for _, h := range nodes[*ast.Heading](c.md) {
			got = append(got, HeadingID(h))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.md, got, c.want)
		}
	}
}

func TestParseStoredNormalizesImageTokens(t *testing.T) {
	hash, ok := LegacyStickerHash(1, 1)
	if !ok {
		t.Fatal("missing sticker 1/1")
	}
	images := nodes[*ast.Image]("![](https://sticker.kungal.com/stickers/KUNgal1/1.webp)")
	if len(images) != 1 || string(images[0].Destination) != "/image/"+hash+"_320" {
		t.Errorf("images %v, want one at /image/%s_320", images, hash)
	}
}

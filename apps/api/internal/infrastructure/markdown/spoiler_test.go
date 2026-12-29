package markdown

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// outline writes the tree as nested parentheses: s(…) an inline spoiler, S(…) a
// block one, p(…) a paragraph, / a soft break and // a hard one.
func outline(n ast.Node, src []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		name := map[ast.NodeKind]string{
			ast.KindDocument: "", ast.KindParagraph: "p", ast.KindTextBlock: "", ast.KindEmphasis: "em",
			ast.KindCodeSpan: "code", ast.KindList: "ul", ast.KindListItem: "li",
			KindSpoilerInline: "s", KindSpoilerBlock: "S",
		}
		switch t := n.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
			if t.HardLineBreak() {
				b.WriteString("//")
			} else if t.SoftLineBreak() {
				b.WriteString("/")
			}
			return
		case *ast.FencedCodeBlock:
			b.WriteString("fence(" + strings.TrimSpace(string(lines(t.Lines(), src))) + ")")
			return
		}
		tag, known := name[n.Kind()]
		if !known {
			tag = n.Kind().String()
		}
		if tag != "" {
			b.WriteString(tag + "(")
			defer b.WriteString(")")
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func lines(l *text.Segments, src []byte) []byte {
	var out []byte
	for i := range l.Len() {
		seg := l.At(i)
		out = append(out, seg.Value(src)...)
	}
	return out
}

func TestSpoilers(t *testing.T) {
	cases := []struct{ name, md, want string }{
		{"soft break", "||第一行\n第二行||", "p(s(第一行/第二行))"},
		{"hard break", "||第一行  \n第二行||", "p(s(第一行//第二行))"},
		{"three lines", "||一\n二\n三||", "p(s(一/二/三))"},
		{"a blank line ends the paragraph, so the bars stay literal", "||第一行\n\n第二行||", "p(||第一行)p(第二行||)"},
		{"padding spaces are kept", "|| 带空格 ||", "p(s( 带空格 ))"},
		{"inline markup inside", "||**粗体**||", "p(s(em(粗体)))"},
		{"a code block is not spoiler syntax", "```\n||代码块里的||\n```", "fence(||代码块里的||)"},
		{"a code span is not spoiler syntax", "`||行内代码||`", "p(code(||行内代码||))"},
		{"unpaired runs stay literal", "好长的文||||||||||||", "p(好长的文||||||||||||)"},
		{"table cells are untouched", "| a | b |\n| - | - |\n| c | d |",
			"Table(TableHeader(TableCell(a)TableCell(b))TableRow(TableCell(c)TableCell(d)))"},

		{"a block wraps several paragraphs", ":::spoiler\n第一段\n\n第二段\n:::", "S(p(第一段)p(第二段))"},
		{"block children keep their own shape", ":::spoiler\n- 一\n- 二\n\n```go\nx()\n```\n:::", "S(ul(li(一)li(二))fence(x()))"},
		{"a block interrupts and resumes the text", "前\n\n:::spoiler\n中\n:::\n\n后", "p(前)S(p(中))p(后)"},
		{"an unclosed fence runs to the end", ":::spoiler\n没有闭合", "S(p(没有闭合))"},
		{"a longer fence nests a shorter one", "::::spoiler\n外\n\n:::spoiler\n内\n:::\n::::", "S(p(外)S(p(内)))"},
		{"a code fence keeps the fence literal", "```\n:::spoiler\nx\n:::\n```", "fence(:::spoiler\nx\n:::)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := outline(ParseStored(c.md)); got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}

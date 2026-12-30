package tg

import (
	"strings"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram/message/rich"
	"github.com/gotd/td/tg"
)

// received sends the blocks through the wire format: gotd's getters read
// flags that only encoding sets.
func received(t *testing.T, blocks ...tg.PageBlockClass) []tg.PageBlockClass {
	t.Helper()

	var buf bin.Buffer
	sent := tg.RichMessage{Blocks: blocks}
	if err := sent.Encode(&buf); err != nil {
		t.Fatal(err)
	}
	var got tg.RichMessage
	if err := got.Decode(&buf); err != nil {
		t.Fatal(err)
	}

	return got.Blocks
}

func TestRichMarkdownRoundTrip(t *testing.T) {
	for name, want := range map[string]string{
		"styles":    "Plain **bold _nested_** ~~gone~~ `code` <u>under</u> x<sup>2</sup>",
		"link":      "See [the docs](https://core.telegram.org/)",
		"headings":  "# One\n\n## Two\n\n###### Six",
		"code":      "```go\nfmt.Println(1)\n```",
		"lists":     "- one\n- two\n\n1. first\n2. second",
		"checklist": "- [ ] todo\n- [x] done",
		"divider":   "above\n\n---\n\nbelow",
		"table":     "| Metric | Value |\n| --- | --- |\n| Speed | **42** |",
	} {
		t.Run(name, func(t *testing.T) {
			blocks, err := rich.ParseMarkdown(strings.NewReader(want))
			if err != nil {
				t.Fatal(err)
			}
			if got := (richRenderer{}).blocks(received(t, blocks...)); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestRichBlock(t *testing.T) {
	plain := func(s string) tg.RichTextClass { return rich.Plain(s) }
	none := rich.Empty()

	report := &tg.Document{ID: 5, Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "notes.txt"}}}
	merged := rich.Cell(plain("merged"))
	merged.SetRowspan(2)
	wide := rich.HeaderCell(plain("wide"))
	wide.SetColspan(2)

	for name, tc := range map[string]struct {
		block tg.PageBlockClass
		want  string
	}{
		"quote of blocks": {
			rich.BlockquoteBlocks(plain("Author"), rich.Paragraph(plain("one")), rich.Paragraph(plain("two"))),
			"> one\n>\n> two\n> — Author",
		},
		"nested list": {
			rich.OrderedList(rich.OrderedListItemBlocks("10", rich.Paragraph(plain("outer")), rich.List(rich.ListItem(plain("inner"))))),
			"10. outer\n\n    - inner",
		},
		"details": {
			rich.Details(true, plain("Title"), rich.Paragraph(plain("body"))),
			"<details><summary>Title</summary>\n\nbody\n\n</details>",
		},
		"captioned photo": {
			rich.Photo(7, rich.Caption(plain(`a "cat"`), plain("me"))),
			`![photo](tg://photo?id=7 "a \"cat\" — me")`,
		},
		"named document": {
			&tg.PageBlockDocument{DocumentID: 5, Caption: rich.Caption(none, none)},
			"![notes.txt](tg://document?id=5)",
		},
		"merged cells": {
			rich.Table(none,
				rich.Row(rich.HeaderCell(plain("a")), wide),
				rich.Row(merged, rich.Cell(plain("1")), rich.Cell(plain("2"))),
				rich.Row(rich.Cell(plain("3")), rich.Cell(plain("x|y"))),
			),
			"| a | wide |  |\n| --- | --- | --- |\n| merged | 1 | 2 |\n|  | 3 | x\\|y |",
		},
		"table without a header": {
			rich.Table(plain("Title"), rich.Row(rich.Cell(plain("1")), rich.Cell(plain("2")))),
			"Title\n\n|  |  |\n| --- | --- |\n| 1 | 2 |",
		},
		"fence in code": {
			rich.Preformatted(plain("```"), ""),
			"````\n```\n````",
		},
		"footnote link": {
			rich.Paragraph(rich.Concat(plain("fact"), rich.Superscript(rich.Anchor(none, "ref"), rich.AnchorLink(plain("1"), "note")))),
			"fact<sup>1</sup>",
		},
		"buttons": {
			&tg.PageBlockButtonRow{Buttons: []tg.PageButton{
				{Text: plain("Open"), Type: &tg.InlineButtonTypeURL{URL: "https://t.me"}},
				{Text: plain("Vote"), Type: &tg.InlineButtonTypeCallback{}},
			}},
			"[Open](https://t.me) [Vote]",
		},
		"unknown block": {
			&tg.PageBlockUnsupported{},
			"[pageBlockUnsupported]",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := (richRenderer{[]tg.DocumentClass{report}}).blocks(received(t, tc.block)); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestMessageText(t *testing.T) {
	const heading = "# Hi"

	message := &tg.Message{}
	message.SetRichMessage(tg.RichMessage{Blocks: []tg.PageBlockClass{rich.Heading1(rich.Plain("Hi"))}, Part: true})

	if got := messageText(message); got != heading {
		t.Errorf("messageText() of a rich message = %q", got)
	}
	if got := messageText(&tg.Message{Message: heading}); got != heading {
		t.Errorf("messageText() of a plain message = %q", got)
	}
	if info := (&history{}).info(message); !info.Truncated {
		t.Error("info() of a partial rich message is not marked truncated")
	}
}

package tg

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

type textSource interface {
	GetMessage() string
	GetRichMessage() (tg.RichMessage, bool)
}

func messageText(m textSource) string {
	rich, ok := m.GetRichMessage()
	if !ok {
		return m.GetMessage()
	}

	return cmp.Or(richRenderer{rich.Documents}.blocks(rich.Blocks), m.GetMessage())
}

// richRenderer writes the Markdown dialect that Telegram itself accepts for
// rich messages: https://core.telegram.org/bots/api#rich-markdown-style
type richRenderer struct {
	documents []tg.DocumentClass
}

func (r richRenderer) blocks(blocks []tg.PageBlockClass) string {
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if s := r.block(b); s != "" {
			parts = append(parts, s)
		}
	}

	return strings.Join(parts, "\n\n")
}

func (r richRenderer) block(block tg.PageBlockClass) string {
	switch b := block.(type) {
	case *tg.PageBlockAnchor:
		return ""
	case *tg.PageBlockDivider:
		return "---"
	case *tg.PageBlockPreformatted:
		return codeBlock(richInline(b.Text), b.Language)
	case *tg.PageBlockMath:
		return "$$" + b.Source + "$$"
	case *tg.PageBlockList:
		return r.list(b.Items)
	case *tg.PageBlockOrderedList:
		return r.orderedList(b.Items)
	case *tg.PageBlockBlockquote:
		return quote(richInline(b.Text), b.Caption)
	case *tg.PageBlockPullquote:
		return quote(richInline(b.Text), b.Caption)
	case *tg.PageBlockBlockquoteBlocks:
		return quote(r.blocks(b.Blocks), b.Caption)
	case *tg.PageBlockTable:
		return joinNonEmpty("\n\n", richInline(b.Title), table(b.Rows))
	case *tg.PageBlockDetails:
		return fmt.Sprintf("<details><summary>%s</summary>\n\n%s\n\n</details>", richInline(b.Title), r.blocks(b.Blocks))
	case *tg.PageBlockButtonRow:
		buttons := make([]string, 0, len(b.Buttons))
		for _, button := range b.Buttons {
			buttons = append(buttons, richButton(button.Text, button.Type))
		}

		return strings.Join(buttons, " ")
	case interface{ GetText() tg.RichTextClass }:
		return heading(block) + richInline(b.GetText())
	default:
		return r.media(block)
	}
}

func (r richRenderer) media(block tg.PageBlockClass) string {
	switch b := block.(type) {
	case *tg.PageBlockPhoto:
		return mediaLink("photo", "photo", b.PhotoID, b.Caption)
	case *tg.PageBlockVideo:
		return mediaLink("video", r.fileName(b.VideoID, "video"), b.VideoID, b.Caption)
	case *tg.PageBlockAudio:
		return mediaLink("audio", r.fileName(b.AudioID, "audio"), b.AudioID, b.Caption)
	case *tg.PageBlockDocument:
		return mediaLink("document", r.fileName(b.DocumentID, "document"), b.DocumentID, b.Caption)
	case *tg.PageBlockCollage:
		return joinNonEmpty("\n\n", r.blocks(b.Items), mediaCaption(b.Caption))
	case *tg.PageBlockSlideshow:
		return joinNonEmpty("\n\n", r.blocks(b.Items), mediaCaption(b.Caption))
	case *tg.PageBlockMap:
		var place string
		if geo, ok := b.Geo.(*tg.GeoPoint); ok {
			place = fmt.Sprintf(`<tg-map lat="%.6f" long="%.6f" zoom="%d"/>`, geo.Lat, geo.Long, b.Zoom)
		}

		return joinNonEmpty("\n\n", place, mediaCaption(b.Caption))
	default:
		return "[" + block.TypeName() + "]"
	}
}

func (r richRenderer) fileName(id int64, fallback string) string {
	i := slices.IndexFunc(r.documents, func(d tg.DocumentClass) bool { return d.GetID() == id })
	if i < 0 {
		return fallback
	}
	doc, ok := r.documents[i].(*tg.Document)
	if !ok {
		return fallback
	}

	return cmp.Or(documentFileName(doc), fallback)
}

func mediaLink(kind, name string, id int64, caption tg.PageCaption) string {
	title := mediaCaption(caption)
	if title != "" {
		title = " " + strconv.Quote(title)
	}

	return fmt.Sprintf("![%s](tg://%s?id=%d%s)", name, kind, id, title)
}

func mediaCaption(c tg.PageCaption) string {
	return joinNonEmpty(" — ", richInline(c.Text), richInline(c.Credit))
}

func (r richRenderer) list(items []tg.PageListItemClass) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, r.listItem("- ", item))
	}

	return strings.Join(lines, "\n")
}

func (r richRenderer) orderedList(items []tg.PageListOrderedItemClass) string {
	lines := make([]string, 0, len(items))
	for i, item := range items {
		num, _ := item.GetNum()
		lines = append(lines, r.listItem(cmp.Or(num, strconv.Itoa(i+1))+". ", item))
	}

	return strings.Join(lines, "\n")
}

func (r richRenderer) listItem(marker string, item interface{ GetCheckbox() bool }) string {
	var content string
	switch v := item.(type) {
	case interface{ GetText() tg.RichTextClass }:
		content = richInline(v.GetText())
	case interface{ GetBlocks() []tg.PageBlockClass }:
		content = r.blocks(v.GetBlocks())
	}

	if item.GetCheckbox() {
		box := "[ ] "
		if v, ok := item.(interface{ GetChecked() bool }); ok && v.GetChecked() {
			box = "[x] "
		}
		content = box + content
	}

	indent := strings.Repeat(" ", len(marker))

	return marker + strings.TrimPrefix(prefixLines(indent, content), indent)
}

func heading(block tg.PageBlockClass) string {
	switch block.(type) {
	case *tg.PageBlockHeading1:
		return "# "
	case *tg.PageBlockHeading2:
		return "## "
	case *tg.PageBlockHeading3:
		return "### "
	case *tg.PageBlockHeading4:
		return "#### "
	case *tg.PageBlockHeading5:
		return "##### "
	case *tg.PageBlockHeading6:
		return "###### "
	default:
		return ""
	}
}

func codeBlock(code, language string) string {
	fence := "```"
	for strings.Contains(code, fence) {
		fence += "`"
	}

	return fence + language + "\n" + code + "\n" + fence
}

func quote(content string, caption tg.RichTextClass) string {
	if c := richInline(caption); c != "" {
		content += "\n— " + c
	}

	return prefixLines("> ", content)
}

func prefixLines(prefix, text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(prefix+line, " ")
	}

	return strings.Join(lines, "\n")
}

func table(rows []tg.PageTableRow) string {
	if len(rows) == 0 {
		return ""
	}

	grid := tableGrid(rows)
	columns := 0
	for _, cells := range grid {
		columns = max(columns, len(cells))
	}
	if !slices.ContainsFunc(rows[0].Cells, func(c tg.PageTableCell) bool { return c.Header }) {
		grid = slices.Insert(grid, 0, make([]string, columns))
	}
	grid = slices.Insert(grid, 1, slices.Repeat([]string{"---"}, columns))

	lines := make([]string, 0, len(grid))
	for _, cells := range grid {
		cells = append(cells, make([]string, columns-len(cells))...)
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
	}

	return strings.Join(lines, "\n")
}

// tableGrid leaves the positions that merged cells cover empty, so that
// every value stays in its own column.
func tableGrid(rows []tg.PageTableRow) [][]string {
	escape := strings.NewReplacer("|", `\|`, "\n", "<br>")
	covered := map[int]int{}

	grid := make([][]string, 0, len(rows))
	for _, row := range rows {
		var line []string
		skipCovered := func() {
			for covered[len(line)] > 0 {
				covered[len(line)]--
				line = append(line, "")
			}
		}
		for _, cell := range row.Cells {
			skipCovered()
			text := escape.Replace(richInline(cell.Text))
			for range max(cell.Colspan, 1) {
				covered[len(line)] = max(cell.Rowspan, 1) - 1
				line = append(line, text)
				text = ""
			}
		}
		skipCovered()
		grid = append(grid, line)
	}

	return grid
}

func richInline(text tg.RichTextClass) string {
	switch t := text.(type) {
	case *tg.TextPlain:
		return t.Text
	case *tg.TextConcat:
		var sb strings.Builder
		for _, part := range t.Texts {
			sb.WriteString(richInline(part))
		}

		return sb.String()
	case *tg.TextURL:
		if strings.HasPrefix(t.URL, "#") {
			return richInline(t.Text)
		}

		return link(richInline(t.Text), t.URL)
	case *tg.TextEmail:
		return link(richInline(t.Text), "mailto:"+t.Email)
	case *tg.TextPhone:
		return link(richInline(t.Text), "tel:"+t.Phone)
	case *tg.TextMentionName:
		return link(richInline(t.Text), fmt.Sprintf("tg://user?id=%d", t.UserID))
	case *tg.TextMath:
		return "$" + t.Source + "$"
	case *tg.TextCustomEmoji:
		return t.Alt
	case *tg.TextDate:
		return fmt.Sprintf("%s (%s)", richInline(t.Text), time.Unix(int64(t.Date), 0).Format(time.DateTime))
	case *tg.TextDiff:
		return joinNonEmpty(" ", wrap("~~", richInline(t.OldText), "~~"), richInline(t.Text))
	case *tg.TextButton:
		return richButton(t.Text, t.Type)
	case interface{ GetText() tg.RichTextClass }:
		return styled(text, richInline(t.GetText()))
	default:
		return ""
	}
}

func styled(style tg.RichTextClass, text string) string {
	switch style.(type) {
	case *tg.TextBold:
		return wrap("**", text, "**")
	case *tg.TextItalic:
		return wrap("_", text, "_")
	case *tg.TextStrike:
		return wrap("~~", text, "~~")
	case *tg.TextFixed:
		return wrap("`", text, "`")
	case *tg.TextMarked:
		return wrap("==", text, "==")
	case *tg.TextSpoiler:
		return wrap("||", text, "||")
	case *tg.TextUnderline:
		return wrap("<u>", text, "</u>")
	case *tg.TextSubscript:
		return wrap("<sub>", text, "</sub>")
	case *tg.TextSuperscript:
		return wrap("<sup>", text, "</sup>")
	default:
		return text
	}
}

func richButton(text tg.RichTextClass, kind tg.InlineButtonTypeClass) string {
	if target, ok := kind.(interface{ GetURL() string }); ok {
		return link(richInline(text), target.GetURL())
	}

	return "[" + richInline(text) + "]"
}

func link(text, target string) string {
	if text == "" || text == target {
		return target
	}

	return "[" + text + "](" + target + ")"
}

func wrap(before, text, after string) string {
	if text == "" {
		return ""
	}

	return before + text + after
}

func joinNonEmpty(sep string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), sep)
}

package ui

import (
	"fmt"
	"strings"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

// visibleLines is how many lines of the text the box shows at once.
const visibleLines = 5

// textBox shows the part of the text around the cursor in a frame, followed by
// the line number.
func textBox(session *typing.Session) view {
	parts := wrap(session.Target, textWidth)
	current := lineAt(parts, session.Pos)
	first, last := window(len(parts), current)

	var rows view
	start := 0
	for i, part := range parts {
		if i >= first && i < last {
			rows = append(rows, framed(colorText(session, start, len(part)), len(part)))
		}
		start += len(part)
	}

	return stack(
		box(rows),
		text(styleDim, fmt.Sprintf("LINE %d OF %d", current+1, len(parts))),
	)
}

// box draws a border around rows made by framed.
func box(rows view) view {
	border := text(styleGreen, "+"+strings.Repeat("-", screenWidth-2)+"+")
	empty := view{framed("", 0)}
	return stack(border, empty, rows, empty, border)
}

// framed puts content between the side borders of the box. width is the visible
// length of content.
func framed(content string, width int) line {
	return line{
		content: styleGreen + "|  " + content + strings.Repeat(" ", textWidth-width) + styleGreen + "  |",
		width:   screenWidth,
	}
}

// colorText styles length characters of the target, beginning at start.
func colorText(session *typing.Session, start, length int) string {
	wordStart, wordEnd := currentWord(session.Target, session.Pos)

	var out strings.Builder
	for i := start; i < start+length; i++ {
		style := styleDim
		switch {
		case i == session.Pos:
			style = styleCursor
		case i < session.Pos && session.Correct(i):
			style = styleBright
		case i < session.Pos:
			style = styleWrong
		case i >= wordStart && i < wordEnd:
			style = styleWord
		}
		out.WriteString(style)
		out.WriteByte(session.Target[i])
	}
	return out.String()
}

// currentWord returns the bounds of the word containing position pos.
func currentWord(text string, pos int) (start, end int) {
	pos = min(pos, len(text))
	start = strings.LastIndexByte(text[:pos], ' ') + 1
	if length := strings.IndexByte(text[pos:], ' '); length >= 0 {
		return start, pos + length
	}
	return start, len(text)
}

// wrap splits text into lines of at most width characters, breaking after
// spaces where it can. Joining the lines gives back the original text.
func wrap(text string, width int) []string {
	var lines []string
	for len(text) > width {
		end := strings.LastIndexByte(text[:width], ' ') + 1
		if end == 0 {
			end = width // one very long word
		}
		lines = append(lines, text[:end])
		text = text[end:]
	}
	return append(lines, text)
}

// lineAt returns the index of the line holding position pos. The position just
// past the end belongs to the last line.
func lineAt(lines []string, pos int) int {
	end := 0
	for i, l := range lines {
		end += len(l)
		if pos < end {
			return i
		}
	}
	return len(lines) - 1
}

// window picks the lines to show, from first up to but not including last. It
// scrolls to keep one finished line above the current one.
func window(total, current int) (first, last int) {
	first = max(0, min(current-1, total-visibleLines))
	return first, min(total, first+visibleLines)
}

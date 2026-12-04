package ui

import (
	"fmt"
	"strings"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

// ShowCountdown draws the number of seconds left before the test starts.
func ShowCountdown(left int) {
	body := []line{plain(styleGreen, "GET READY"), {}}
	for _, row := range bigText(fmt.Sprint(left)) {
		body = append(body, plain(styleAmber, row))
	}
	draw(body)
}

// ShowMenu draws the start menu with one option highlighted.
func ShowMenu(options []string, selected int) {
	body := []line{plain(styleGreen, "SELECT MODE"), {}}
	for i, option := range options {
		// Padding to one width keeps the options aligned.
		label := fmt.Sprintf("   %-15s", option)
		style := styleDim
		if i == selected {
			label = fmt.Sprintf(" > %-15s", option)
			style = styleCursor
		}
		body = append(body, plain(style, label), line{})
	}
	draw(append(body, plain(styleDim, "UP/DOWN choose    ENTER start    CTRL+C quit")))
}

// ShowComingSoon draws the placeholder for multiplayer.
func ShowComingSoon() {
	draw([]line{
		plain(styleAmber, "MULTIPLAYER IS COMING SOON"),
		{},
		plain(styleDim, "PRESS ENTER TO EXIT"),
	})
}

// visibleLines is how many lines of the text the box shows at once.
const visibleLines = 5

// ShowTyping draws the stats, the framed text and the progress bar.
func ShowTyping(session *typing.Session) {
	stats := fmt.Sprintf("TIME %6.1fs    WPM %3.0f    MISTAKES %3d",
		session.Elapsed().Seconds(), session.WPM(), session.Mistakes)

	border := plain(styleGreen, "+"+strings.Repeat("-", screenWidth-2)+"+")
	empty := framed("", 0)

	parts := wrap(session.Target, textWidth)
	current := lineAt(parts, session.Pos)
	first, last := window(len(parts), current)

	body := []line{plain(styleAmber, stats), {}, border, empty}
	start := 0
	for i, part := range parts {
		if i >= first && i < last {
			body = append(body, framed(colorText(session, start, len(part)), len(part)))
		}
		start += len(part)
	}
	position := plain(styleDim, fmt.Sprintf("LINE %d OF %d", current+1, len(parts)))
	body = append(body, empty, border, position, line{}, progressBar(session), line{})

	hint := plain(styleDim, "BACKSPACE fix    CTRL+C quit")
	if session.Full() && !session.Done() {
		hint = plain(styleAmber, "FIX THE RED CHARACTERS TO FINISH")
	}
	draw(append(body, hint))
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

// framed puts text between the side borders of the box.
func framed(content string, width int) line {
	return line{
		content: styleGreen + "|  " + content + strings.Repeat(" ", textWidth-width) + styleGreen + "  |",
		width:   screenWidth,
	}
}

// colorText styles length characters of the target, beginning at start.
func colorText(session *typing.Session, start, length int) string {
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
		}
		out.WriteString(style)
		out.WriteByte(session.Target[i])
	}
	return out.String()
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

func progressBar(session *typing.Session) line {
	const size = 60
	done := session.Pos * size / len(session.Target)
	bar := "[" + strings.Repeat("#", done) + strings.Repeat(".", size-done) + "]"
	return plain(styleGreen, fmt.Sprintf("%s %3d%%", bar, session.Pos*100/len(session.Target)))
}

// ShowResults draws the final score.
func ShowResults(session *typing.Session) {
	body := []line{plain(styleAmber, "*** TEST COMPLETE ***"), {}}
	for _, row := range bigText(fmt.Sprintf("%.0f", session.WPM())) {
		body = append(body, plain(styleBright, row))
	}
	summary := fmt.Sprintf("ACCURACY %.1f%%    MISTAKES %d    TIME %.1fs",
		session.Accuracy(), session.Mistakes, session.Elapsed().Seconds())
	draw(append(body,
		plain(styleGreen, "WORDS PER MINUTE"),
		line{},
		plain(styleAmber, summary),
		line{},
		plain(styleDim, "PRESS ENTER TO EXIT"),
	))
}

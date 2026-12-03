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

// ShowTyping draws the stats, the framed text and the progress bar.
func ShowTyping(session *typing.Session) {
	stats := fmt.Sprintf("TIME %6.1fs    WPM %3.0f    MISTAKES %3d",
		session.Elapsed().Seconds(), session.WPM(), session.Mistakes)

	border := plain(styleGreen, "+"+strings.Repeat("-", screenWidth-2)+"+")
	empty := framed("", 0)

	body := []line{plain(styleAmber, stats), {}, border, empty}
	start := 0
	for _, part := range wrap(session.Target, textWidth) {
		body = append(body, framed(colorText(session, start, len(part)), len(part)))
		start += len(part)
	}
	body = append(body, empty, border, line{}, progressBar(session), line{})

	hint := plain(styleDim, "BACKSPACE fix    CTRL+C quit")
	if session.Full() && !session.Done() {
		hint = plain(styleAmber, "FIX THE RED CHARACTERS TO FINISH")
	}
	draw(append(body, hint))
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
	const size = 40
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

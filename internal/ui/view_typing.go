package ui

import (
	"fmt"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

// ShowTyping draws the stats, the text box and the progress bar.
func ShowTyping(session *typing.Session) {
	render(stack(
		liveStats(session),
		gap(),
		textBox(session),
		gap(),
		progressBar(session.Pos, len(session.Target)),
		gap(),
		typingHint(session),
	))
}

func liveStats(session *typing.Session) view {
	return text(styleAmber, fmt.Sprintf("TIME %6.1fs    WPM %3.0f    MISTAKES %3d",
		session.Elapsed().Seconds(), session.WPM(), session.Mistakes))
}

func typingHint(session *typing.Session) view {
	if session.Full() && !session.Done() {
		return text(styleAmber, "FIX THE RED CHARACTERS TO FINISH")
	}
	return hint("BACKSPACE fix    CTRL+C quit")
}

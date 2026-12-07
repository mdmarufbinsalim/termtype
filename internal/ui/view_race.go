package ui

import (
	"fmt"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

// ShowRaceCountdown draws the starting line. The text stays hidden.
func ShowRaceCountdown(left int, you string, lanes []Lane) {
	render(stack(
		text(styleAmber, "THE RACE IS ABOUT TO START"),
		gap(),
		track(you, lanes, 0),
		gap(),
		bigWord(styleAmber, fmt.Sprint(left)),
		gap(),
		hint("CTRL+C leave"),
	))
}

// ShowRace draws the track with the text to type below it, or with your result
// once you have finished. lost means the host can no longer be reached.
func ShowRace(session *typing.Session, you string, lanes []Lane, lost bool) {
	title := text(styleBright, "GO!  TYPE THE TEXT BELOW")
	below := stack(textBox(session), gap(), typingHint(session))

	if session.Done() {
		title = text(styleAmber, fmt.Sprintf("*** YOU FINISHED %s ***", ordinal(places(lanes)[you])))
		below = raceResult(session, lost)
	}

	render(stack(
		title,
		gap(),
		track(you, lanes, len(session.Target)),
		gap(),
		below,
	))
}

func raceResult(session *typing.Session, lost bool) view {
	note := text(styleGreen, "STANDINGS UPDATE AS OTHERS FINISH")
	if lost {
		note = text(styleAmber, "THE SESSION HAS ENDED - STANDINGS ARE FINAL")
	}
	return stack(
		bigWord(styleBright, fmt.Sprintf("%.0f", session.WPM())),
		text(styleGreen, "WORDS PER MINUTE"),
		gap(),
		text(styleAmber, fmt.Sprintf("ACCURACY %.1f%%    MISTAKES %d    TIME %.1fs",
			session.Accuracy(), session.Mistakes, session.Elapsed().Seconds())),
		gap(),
		note,
		hint("ENTER leave"),
	)
}

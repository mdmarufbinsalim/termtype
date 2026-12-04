package ui

import (
	"fmt"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

// ShowResults draws the final score.
func ShowResults(session *typing.Session) {
	summary := fmt.Sprintf("ACCURACY %.1f%%    MISTAKES %d    TIME %.1fs",
		session.Accuracy(), session.Mistakes, session.Elapsed().Seconds())

	render(stack(
		text(styleAmber, "*** TEST COMPLETE ***"),
		gap(),
		bigWord(styleBright, fmt.Sprintf("%.0f", session.WPM())),
		text(styleGreen, "WORDS PER MINUTE"),
		gap(),
		text(styleAmber, summary),
		gap(),
		exitHint(),
	))
}

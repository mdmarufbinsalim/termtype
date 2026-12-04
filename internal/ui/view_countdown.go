package ui

import "fmt"

// ShowCountdown draws the number of seconds left before the test starts.
func ShowCountdown(left int) {
	render(stack(
		text(styleGreen, "GET READY"),
		gap(),
		bigWord(styleAmber, fmt.Sprint(left)),
	))
}

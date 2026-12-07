package ui

import "strings"

// ShowStatus draws a short note while something is in progress.
func ShowStatus(message string) {
	render(text(styleAmber, message))
}

// ShowError draws a problem, wrapped to fit the screen.
func ShowError(message string) {
	oneLine := strings.Join(strings.Fields(message), " ")

	var body view
	for _, part := range wrap(oneLine, textWidth) {
		body = append(body, text(styleAmber, part)...)
	}
	render(stack(body, gap(), exitHint()))
}

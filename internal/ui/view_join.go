package ui

// ShowJoin draws the field where the host's code is typed.
func ShowJoin(code string) {
	render(stack(
		text(styleGreen, "ENTER THE JOIN CODE"),
		gap(),
		text(styleBright, "> "+code+"_"),
		gap(),
		hint("ENTER join    BACKSPACE fix    CTRL+C quit"),
	))
}

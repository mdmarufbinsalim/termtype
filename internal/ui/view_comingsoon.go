package ui

// ShowComingSoon draws the placeholder for multiplayer.
func ShowComingSoon() {
	render(stack(
		text(styleAmber, "MULTIPLAYER IS COMING SOON"),
		gap(),
		exitHint(),
	))
}

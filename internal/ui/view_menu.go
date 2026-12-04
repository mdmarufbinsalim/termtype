package ui

// ShowMenu draws the start menu with one option highlighted.
func ShowMenu(options []string, selected int) {
	render(stack(
		text(styleGreen, "SELECT MODE"),
		gap(),
		menu(options, selected),
		hint("UP/DOWN choose    ENTER start    CTRL+C quit"),
	))
}

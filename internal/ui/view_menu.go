package ui

// ShowMenu draws a menu with one option highlighted.
func ShowMenu(title string, options []string, selected int) {
	render(stack(
		text(styleGreen, title),
		gap(),
		menu(options, selected),
		hint("UP/DOWN choose    ENTER select    CTRL+C quit"),
	))
}

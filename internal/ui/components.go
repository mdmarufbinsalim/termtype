package ui

import (
	"fmt"
	"strings"
)

// text is a single line in one style.
func text(style, content string) view {
	return view{{content: style + content, width: len(content)}}
}

// gap is an empty line.
func gap() view {
	return view{{}}
}

// header is the logo shown above every screen that has room for it.
func header() view {
	return stack(
		gap(),
		bigWord(styleBright, "TERMTYPE"),
		text(styleDim, "=-=-=-=-=-=  A  RETRO  TYPING  TEST  =-=-=-=-=-="),
		gap(),
	)
}

// bigWord is text drawn in the block font.
func bigWord(style, word string) view {
	var out view
	for _, row := range bigText(word) {
		out = append(out, text(style, row)...)
	}
	return out
}

// hint explains the keys available on a screen.
func hint(content string) view {
	return text(styleDim, content)
}

func exitHint() view {
	return hint("PRESS ENTER TO EXIT")
}

// menu lists options, highlighting the selected one.
func menu(options []string, selected int) view {
	var out view
	for i, option := range options {
		out = append(out, stack(menuItem(option, i == selected), gap())...)
	}
	return out
}

func menuItem(label string, selected bool) view {
	// Padding to one width keeps the options aligned.
	if selected {
		return text(styleCursor, fmt.Sprintf(" > %-15s", label))
	}
	return text(styleDim, fmt.Sprintf("   %-15s", label))
}

// progressBar shows how much of the whole has been done.
func progressBar(done, total int) view {
	const size = 60
	filled := done * size / total
	bar := "[" + strings.Repeat("#", filled) + strings.Repeat(".", size-filled) + "]"
	return text(styleGreen, fmt.Sprintf("%s %3d%%", bar, done*100/total))
}

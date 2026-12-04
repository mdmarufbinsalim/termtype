# termtype

A small typing test that runs in your terminal, written in Go.

## Features

- Retro green-screen interface with ASCII art
- Start menu for single player or multiplayer (multiplayer is coming soon)
- Random practice passage of a few sentences on each run, scrolling as you type
- 3-second countdown before the timer starts
- Live timer, words per minute (WPM), mistakes and progress bar
- Correct characters light up green, wrong ones are marked red
- Mistakes must be fixed before the test can finish
- Final WPM, accuracy, mistake count and time

## Requirements

- Go 1.26 or newer
- A terminal that supports ANSI escape codes (developed on Linux)

## Run

```bash
git clone https://github.com/mdmarufbinsalim/termtype.git
cd termtype
go run ./cmd/termtype
```

## Controls

| Key       | Action              |
|-----------|---------------------|
| Up / Down | Choose a mode       |
| Backspace | Erase one character |
| Ctrl+C    | Quit                |
| Enter     | Select, or close    |

## How scores are calculated

- **WPM:** correct characters ÷ 5 ÷ minutes
- **Accuracy:** correct keystrokes ÷ all keystrokes, not counting Backspace

## Project layout

```
cmd/termtype/
  main.go          setup and main loop
  menu.go          mode selection
  input.go         countdown, key reading and handling
internal/typing/   session state and scoring
internal/texts/    practice texts (texts.json)
internal/ui/
  screen.go        writes a view to the terminal
  styles.go        colors and sizes
  components.go    reusable pieces: logo, menu, progress bar
  textbox.go       the scrolling text box
  view_*.go        one file per screen
  font.go          block letters for the ASCII art
```

To add your own practice text, add a string to `internal/texts/texts.json`. The
file is built into the program, so run or build it again afterwards.

## Limitations

- ASCII text only
- The terminal needs to be at least 76 columns wide; the logo is hidden if it is too short

## License

[MIT](LICENSE)

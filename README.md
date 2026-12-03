# termtype

A small typing test that runs in your terminal, written in Go.

## Features

- Random practice text on each run
- 3-second countdown before the timer starts
- Live timer and words per minute (WPM)
- Correct characters turn green, wrong ones red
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
| Backspace | Erase one character |
| Ctrl+C    | Quit                |

## How scores are calculated

- **WPM:** correct characters ÷ 5 ÷ minutes
- **Accuracy:** correct keystrokes ÷ all keystrokes, not counting Backspace

## Project layout

```
cmd/termtype/
  main.go          setup and main loop
  input.go         key reading and handling
  screen.go        colors and drawing
internal/typing/   session state and scoring
internal/texts/    practice texts (texts.json)
```

To add your own practice text, add a line to `internal/texts/texts.json`. The
file is built into the program, so run or build it again afterwards.

## Limitations

- ASCII text only, on a single terminal line

## License

[MIT](LICENSE)

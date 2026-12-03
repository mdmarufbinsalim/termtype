# termtype

A small typing test that runs in your terminal, written in Go.

## Features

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
cmd/termtype/      terminal input, drawing and the main loop
internal/typing/   session state and scoring
```

## Limitations

- The practice text is fixed in `cmd/termtype/main.go`
- ASCII text only, on a single terminal line

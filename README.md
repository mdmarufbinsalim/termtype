# termtype

A small typing test that runs in your terminal, written in Go.

## Features

- Retro green-screen interface with ASCII art
- Start menu for single player or multiplayer
- Multiplayer lobby: race others over the internet, TypeRacer style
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

## Multiplayer

1. One player chooses **Multiplayer**, then **Create session**, and shares the
   join code shown.
2. Others choose **Join session** and type or paste that code.

Everyone gets a random name and sees who is connected.

**Starting a race**

- The host presses **Enter** once at least 2 players are in.
- With 3 or more players, it also starts by itself after 60 seconds.
- After a 5-second countdown everyone types the same text.

Your car moves as far as your first uncorrected mistake. Places go by the time
each player takes. Nobody can join once a race has started, and each session
holds one race. The host should stay until everyone has finished, because the
session ends when the host leaves.

A join code is the host's public address written compactly. It is not
encryption, so anyone who has a code can join.

The public address comes from [localhost.run](https://localhost.run/), a third
party that forwards traffic to the host and can read it. All players need an
internet connection. Only the host needs the `ssh` command, and no account. The
first time, `ssh` records localhost.run's key in `~/.ssh/known_hosts`. If no
public address can be obtained, a session cannot be created.

## How scores are calculated

- **WPM:** correct characters ÷ 5 ÷ minutes
- **Accuracy:** correct keystrokes ÷ all keystrokes, not counting Backspace

## Project layout

```
cmd/termtype/
  main.go          setup and main loop
  menu.go          menus
  multiplayer.go   create and join
  race.go          lobby, countdown, race and standings
  input.go         countdown, key reading and handling
internal/network/  sessions, join codes and the public tunnel
internal/typing/   session state and scoring
internal/texts/    practice texts (texts.json)
internal/ui/
  screen.go        writes a view to the terminal
  styles.go        colors and sizes
  components.go    reusable pieces: logo, menu, progress bar
  textbox.go       the scrolling text box
  track.go         the race track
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

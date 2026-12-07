# termtype

**Race your friends at typing, right in the terminal.**

termtype is a retro, green-screen typing game written in Go. Practice on your
own, or create a session, share a short code and race TypeRacer style. No
accounts, no website, no server to set up.

![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## Installation

No Go is needed on Linux or Windows. Download, unpack and run. Make the terminal
window at least 76 columns wide.

### Linux, without Go

For 64-bit Intel or AMD:

```bash
curl -LO https://github.com/mdmarufbinsalim/termtype/releases/latest/download/termtype-linux-amd64.tar.gz
tar -xzf termtype-linux-amd64.tar.gz
./termtype
```

On 64-bit ARM, such as a Raspberry Pi with a 64-bit system, use `arm64` in place
of `amd64`. Checksums are on the
[releases page](https://github.com/mdmarufbinsalim/termtype/releases/latest).

### Windows, without Go

*Not tested on a real Windows machine yet. Reports are welcome.*

In PowerShell, on 64-bit Windows 10 or 11:

```powershell
curl.exe -LO https://github.com/mdmarufbinsalim/termtype/releases/latest/download/termtype-windows-amd64.zip
Expand-Archive termtype-windows-amd64.zip -DestinationPath termtype
.\termtype\termtype.exe
```

Windows Terminal is recommended. The program is not code-signed, so Windows may
warn you before running it. To create a race you need the OpenSSH Client, which
you can check with `ssh -V`; joining one does not need it.

### With Go

With Go 1.26 or newer:

```bash
go install github.com/mdmarufbinsalim/termtype/cmd/termtype@latest
termtype
```

If `termtype` is not found, add Go's binary folder (usually `~/go/bin`) to your
`PATH`.

Or run it from source:

```bash
git clone https://github.com/mdmarufbinsalim/termtype.git
cd termtype
go run ./cmd/termtype
```

## What it looks like

![A three-player race in progress](docs/part2/2-race.png)

## Highlights

- **Multiplayer racing** for up to 8 players, with a live track
- **Join by code**: the host shares something like `PXEU-4Y37-WC2C-Q`
- **Single player** practice with random passages
- **Live feedback**: correct, wrong and current word at a glance
- **WPM, accuracy and mistakes** for every run
- **Retro look** with ASCII art, in an ordinary terminal

## Race your friends

1. One player chooses **Multiplayer → Create session** and shares the join code.
2. Everyone else chooses **Multiplayer → Join session** and enters the code.
3. The host presses **Enter** once at least 2 players are in. With 3 or more,
   the race also starts by itself after 60 seconds.
4. After a 5-second countdown, everyone types the same text.

Your car moves as far as your first uncorrected mistake, and places go by the
time each player takes.

**Gather in the lobby**

![Lobby with a join code and three players](docs/part2/1-lobby.png)

**See where you placed**

![Finishing screen with places and scores](docs/part2/3-finish.png)

## Practice alone

Choose **Single player** for a 3-second countdown and a random passage. Mistakes
must be fixed before the test can finish.

| While typing | Results |
|---|---|
| ![Single player typing](docs/part1/1-typing.png) | ![Single player results](docs/part1/2-results.png) |

*Screenshots are rendered from the program's output with scripted typing, so
fonts and colors may differ slightly in your terminal.*

## Controls

| Key       | Action                      |
|-----------|-----------------------------|
| Up / Down | Move in a menu              |
| Enter     | Select, start a race, close |
| Backspace | Erase one character         |
| Ctrl+C    | Quit                        |

## Requirements

| For         | You need                                            |
|-------------|-----------------------------------------------------|
| Terminal    | ANSI escape codes, at least 76 columns wide         |
| System      | Linux; Windows builds are not yet tested            |
| Building    | Go 1.26 or newer (not needed for the release binary) |
| Multiplayer | Internet access; the host also needs `ssh`          |

## How multiplayer works

The host's computer is the server. [localhost.run](https://localhost.run/) gives
it a public address through an `ssh` tunnel, and the join code is that address
written compactly.

```
player ──https──> localhost.run ──ssh──> host's termtype
```

Players report their progress over HTTP twice a second and get everyone else's
in the reply.

### Privacy and safety

- localhost.run is a third party. It forwards the game traffic and can read it.
- A join code is **not encryption**. Anyone who has it can join.
- The host's server listens only on the host's own computer, and is reachable
  from outside only through the tunnel while the session is open.
- The first time you host, `ssh` records localhost.run's key in
  `~/.ssh/known_hosts`.
- Players report their own progress and times, so play with people you trust.

## Limitations

- One race per session, and nobody can join after it starts
- The session ends when the host leaves
- Free localhost.run addresses change after a few hours
- ASCII text only

## Scoring

- **WPM:** correct characters ÷ 5 ÷ minutes
- **Accuracy:** correct keystrokes ÷ all keystrokes, not counting Backspace

## Project layout

```
cmd/termtype/
  main.go          setup and single player loop
  menu.go          menus
  multiplayer.go   create and join
  race.go          lobby, countdown, race and standings
  input.go         countdown, key reading and handling
  console_*.go     color support on each system
internal/network/  server, client, join codes and the tunnel
internal/typing/   typing rules and scoring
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

## Contributing

Issues and pull requests are welcome. Before sending one:

```bash
go run ./cmd/termtype   # try your change
gofmt -l .              # should print nothing
go vet ./...            # should pass
```

Good places to start:

- Tests for the scoring and race rules (there are none yet)
- More practice passages in `internal/texts/texts.json` (rebuild after editing,
  because they are built into the program)
- "Race again" without creating a new session
- Trying it on Windows and macOS, and reporting what happens

## License

[MIT](LICENSE)

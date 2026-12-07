package ui

import "fmt"

// Lobby is what the lobby screen shows.
type Lobby struct {
	You       string
	Players   []string
	Code      string // the join code; only the host has it
	Host      bool   // whether this player can start the race
	Enough    bool   // whether there are enough players to start
	AutoStart int    // seconds until it starts by itself; zero if it won't
}

// ShowLobby lists the players waiting to race.
func ShowLobby(lobby Lobby) {
	render(stack(
		text(styleAmber, fmt.Sprintf("LOBBY  -  %d CONNECTED", len(lobby.Players))),
		gap(),
		inviteBox(lobby.Code),
		playerList(lobby.You, lobby.Players),
		gap(),
		startStatus(lobby),
		hint("CTRL+C leave"),
	))
}

func inviteBox(code string) view {
	if code == "" {
		return nil
	}
	return stack(text(styleGreen, "JOIN CODE"), text(styleBright, code), gap())
}

func playerList(you string, players []string) view {
	var out view
	for _, name := range players {
		// Fixed widths keep the names in one column.
		if name == you {
			out = append(out, text(styleBright, fmt.Sprintf("%-10s (YOU)", name))...)
		} else {
			out = append(out, text(styleGreen, fmt.Sprintf("%-16s", name))...)
		}
	}
	return out
}

// startStatus says how the race will start.
func startStatus(lobby Lobby) view {
	var main view
	switch {
	case !lobby.Enough:
		main = text(styleAmber, "WAITING FOR ANOTHER PLAYER")
	case lobby.Host:
		main = text(styleCursor, " PRESS ENTER TO START THE RACE ")
	default:
		main = text(styleAmber, "WAITING FOR THE HOST TO START")
	}

	if lobby.AutoStart > 0 {
		main = stack(main, text(styleGreen, fmt.Sprintf("STARTS BY ITSELF IN %d SECONDS", lobby.AutoStart)))
	}
	return stack(main, gap())
}

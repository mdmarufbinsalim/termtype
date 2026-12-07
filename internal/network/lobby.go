// Package network lets players share a session and race over HTTP.
//
// One player hosts a Server. Everyone, including the host, calls Join, which
// uses three ordinary requests:
//
//	POST /join                          get a name, once
//	GET  /lobby?name=OTTER&pos=12&ms=0  report progress and get everyone's
//	POST /leave?name=OTTER              say goodbye
//
// The second one is repeated twice a second. A player who stops asking is
// removed. Only the host can start a race, by calling Server.StartRace.
package network

import (
	"slices"
	"time"
)

// Lobby is the server's answer to a player: the state of the whole session.
type Lobby struct {
	You    string  `json:"you"` // the receiver's own name
	Racers []Racer `json:"racers"`

	// Text is empty until a race is started, so nobody can read it early.
	Text string `json:"text"`
	// StartsIn is how many milliseconds remain before typing may begin. It is
	// sent as a duration because the computers' clocks may differ.
	StartsIn int64 `json:"startsIn"`
	// AutoStartIn is how many milliseconds remain before the race starts by
	// itself. Zero means it will not.
	AutoStartIn int64 `json:"autoStartIn"`
}

// Racer is one player and how far they have got.
type Racer struct {
	Name     string `json:"name"`
	Position int    `json:"position"` // characters typed correctly
	WPM      int    `json:"wpm"`
	Millis   int64  `json:"millis"` // time taken; zero until finished
}

// names are handed out to players. There is one per player, so their number is
// also the size of a session.
var names = []string{
	"FALCON", "OTTER", "PANDA", "TIGER", "BADGER", "RAVEN", "LYNX", "WALRUS",
}

// Race rules.
const (
	MinRacers  = 2 // needed before the host can start
	AutoRacers = 3 // with this many, the race also starts by itself
)

var (
	autoStartDelay = time.Minute     // how long before it starts by itself
	countdown      = 5 * time.Second // warning before typing begins
)

const (
	pollInterval  = 500 * time.Millisecond // how often a player reports
	playerTimeout = 5 * time.Second        // silence after which a player is removed

	maxTextLength = 2000
)

// valid reports whether a lobby is safe to use. The host is another computer,
// so what it sends is checked before it is printed to the terminal.
func valid(lobby Lobby) bool {
	known := func(name string) bool { return slices.Contains(names, name) }
	if !known(lobby.You) || len(lobby.Racers) > len(names) || len(lobby.Text) > maxTextLength {
		return false
	}
	for _, c := range []byte(lobby.Text) {
		if c < ' ' || c > '~' { // printable ASCII only
			return false
		}
	}
	for _, r := range lobby.Racers {
		if !known(r.Name) || r.Position < 0 || r.Position > len(lobby.Text) {
			return false
		}
	}
	return true
}

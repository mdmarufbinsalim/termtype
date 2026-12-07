package main

import (
	"math"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/network"
	"github.com/mdmarufbinsalim/termtype/internal/typing"
	"github.com/mdmarufbinsalim/termtype/internal/ui"
)

// race is what one player knows while in a session.
type race struct {
	client *network.Client
	server *network.Server // nil unless this player is the host
	code   string          // what others type to join; empty unless host

	lobby   network.Lobby   // the latest from the host
	session *typing.Session // nil until the race is started
	startAt time.Time       // when typing may begin, by this computer's clock
	started bool
	lost    bool // the connection to the host is gone
}

// run handles the lobby, the countdown, the race and the standings, until the
// player leaves.
func (r *race) run(keys <-chan byte) {
	updates := r.client.Updates

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:

		case lobby, open := <-updates:
			if !open {
				// A finished player can still look at the standings.
				if r.session == nil || !r.session.Done() {
					showErrorAndWait(keys, "THE SESSION HAS ENDED")
					return
				}
				r.lost, updates = true, nil // a nil channel is never ready
				break
			}
			r.receive(lobby)

		case key, open := <-keys:
			if !open || key == keyCtrlC || r.press(key) {
				return
			}
		}

		if r.session != nil && !r.started && !time.Now().Before(r.startAt) {
			r.session.Start()
			r.started = true
		}
		r.draw()
	}
}

func (r *race) receive(lobby network.Lobby) {
	r.lobby = lobby
	if r.session == nil && lobby.Text != "" {
		r.session = &typing.Session{Target: lobby.Text}
		r.startAt = time.Now().Add(time.Duration(lobby.StartsIn) * time.Millisecond)
	}
}

// press handles one key. It returns true when the player wants to leave.
func (r *race) press(key byte) bool {
	switch {
	case r.session == nil: // in the lobby
		if key == keyEnter && r.server != nil {
			r.server.StartRace() // refused if too few; the screen says so
		}
	case !r.started: // typing during the countdown is ignored
	case r.session.Done():
		return key == keyEnter
	default:
		handleKey(r.session, key)

		var millis int64
		if r.session.Done() {
			millis = max(1, r.session.Elapsed().Milliseconds())
		}
		r.client.Report(r.session.Progress(), millis)
	}
	return false
}

func (r *race) draw() {
	you, racers := r.lobby.You, r.lanes()

	switch {
	case r.lobby.You == "": // nothing received yet
	case r.session == nil:
		ui.ShowLobby(ui.Lobby{
			You:       you,
			Players:   racerNames(r.lobby.Racers),
			Code:      r.code,
			Host:      r.server != nil,
			Enough:    len(r.lobby.Racers) >= network.MinRacers,
			AutoStart: seconds(time.Duration(r.lobby.AutoStartIn) * time.Millisecond),
		})
	case !r.started:
		ui.ShowRaceCountdown(seconds(time.Until(r.startAt)), you, racers)
	default:
		ui.ShowRace(r.session, you, racers, r.lost)
	}
}

// lanes prepares the racers for drawing. Our own lane uses what we know right
// now, so it moves without waiting for the host.
func (r *race) lanes() []ui.Lane {
	if r.session == nil {
		return nil
	}

	var lanes []ui.Lane
	for _, racer := range r.lobby.Racers {
		lane := ui.Lane{
			Name:     racer.Name,
			Position: racer.Position,
			WPM:      racer.WPM,
			Time:     time.Duration(racer.Millis) * time.Millisecond,
		}
		if racer.Name == r.lobby.You && r.started {
			lane.Position = r.session.Progress()
			lane.WPM = int(r.session.WPM())
			if r.session.Done() {
				lane.Time = r.session.Elapsed()
			}
		}
		lanes = append(lanes, lane)
	}
	return lanes
}

func racerNames(racers []network.Racer) []string {
	var out []string
	for _, r := range racers {
		out = append(out, r.Name)
	}
	return out
}

// seconds rounds up, so a countdown shows 1 until it is really over.
func seconds(d time.Duration) int {
	return max(0, int(math.Ceil(d.Seconds())))
}

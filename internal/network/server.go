package network

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Server is a hosted session.
type Server struct {
	port string
	http *http.Server
	text string // what will be typed

	// Requests run at the same time, so the fields below are only touched
	// while holding mu.
	mu      sync.Mutex
	players []*player // in joining order
	startAt time.Time // when typing begins; zero while in the lobby
	autoAt  time.Time // when the race will start by itself; zero if it won't
}

type player struct {
	Racer
	lastSeen time.Time
}

// StartServer starts a session on a free port, to race over text.
func StartServer(text string) (*Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0") // this computer only, any free port
	if err != nil {
		return nil, err
	}

	s := &Server{port: strconv.Itoa(listener.Addr().(*net.TCPAddr).Port), text: text}

	routes := http.NewServeMux()
	routes.HandleFunc("POST /join", s.handleJoin)
	routes.HandleFunc("GET /lobby", s.handleLobby)
	routes.HandleFunc("POST /leave", s.handleLeave)
	s.http = &http.Server{Handler: routes, ReadTimeout: 10 * time.Second}
	go s.http.Serve(listener)

	return s, nil
}

// LocalAddress is where the session listens on this computer. Others reach it
// only through a tunnel.
func (s *Server) LocalAddress() string {
	return net.JoinHostPort("127.0.0.1", s.port)
}

// Close ends the session.
func (s *Server) Close() {
	s.http.Close()
}

// StartRace begins the countdown. It does nothing if a race has already begun.
func (s *Server) StartRace() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.update()

	if len(s.players) < MinRacers && !s.started() {
		return errors.New("not enough players")
	}
	s.begin()
	return nil
}

// handleJoin adds a player under an unused name.
func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.update()

	if s.started() {
		http.Error(w, "race already started", http.StatusConflict)
		return
	}

	var free []string
	for _, name := range names {
		if s.find(name) == nil {
			free = append(free, name)
		}
	}
	if len(free) == 0 {
		http.Error(w, "session is full", http.StatusServiceUnavailable)
		return
	}

	p := &player{Racer: Racer{Name: free[rand.IntN(len(free))]}, lastSeen: time.Now()}
	s.players = append(s.players, p)
	s.update()
	s.reply(w, p.Name)
}

// handleLobby records a player's progress and sends the state of the session.
func (s *Server) handleLobby(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := r.URL.Query()
	p := s.find(query.Get("name"))
	if p == nil {
		http.Error(w, "unknown player", http.StatusNotFound)
		return
	}
	p.lastSeen = time.Now()
	s.update()

	// Progress counts only once typing may begin, and stops once finished.
	if s.started() && time.Now().After(s.startAt) && p.Millis == 0 {
		position, _ := strconv.Atoi(query.Get("pos"))
		millis, _ := strconv.ParseInt(query.Get("ms"), 10, 64)
		s.advance(p, position, millis)
	}
	s.reply(w, p.Name)
}

// handleLeave removes a player straight away. Finished racers stay listed.
func (s *Server) handleLeave(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := r.URL.Query().Get("name")
	s.players = slices.DeleteFunc(s.players, func(p *player) bool {
		return p.Name == name && p.Millis == 0
	})
	s.update()
}

// The methods below must be called while holding mu.

// update applies everything that happens because time has passed.
func (s *Server) update() {
	s.players = slices.DeleteFunc(s.players, func(p *player) bool {
		// Finished racers stay, so their result is not lost.
		return p.Millis == 0 && time.Since(p.lastSeen) > playerTimeout
	})

	if s.started() {
		return
	}
	switch {
	case len(s.players) < AutoRacers:
		s.autoAt = time.Time{} // too few: cancel the automatic start
	case s.autoAt.IsZero():
		s.autoAt = time.Now().Add(autoStartDelay)
	case time.Now().After(s.autoAt):
		s.begin()
	}
}

func (s *Server) started() bool {
	return !s.startAt.IsZero()
}

func (s *Server) begin() {
	if !s.started() {
		s.startAt = time.Now().Add(countdown)
		s.autoAt = time.Time{}
	}
}

// advance moves a racer. millis is their own measure of the time they took,
// which is fairer than ours because it does not include network delay.
func (s *Server) advance(p *player, position int, millis int64) {
	p.Position = min(max(position, 0), len(s.text))

	taken := time.Since(s.startAt)
	if p.Position == len(s.text) && millis > 0 {
		p.Millis = millis
		taken = time.Duration(millis) * time.Millisecond
	}
	// Five characters count as a word. Ignore the jumpy first second.
	if taken >= time.Second {
		p.WPM = int(float64(p.Position) / 5 / taken.Minutes())
	}
}

func (s *Server) find(name string) *player {
	for _, p := range s.players {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func (s *Server) reply(w http.ResponseWriter, you string) {
	lobby := Lobby{You: you}
	for _, p := range s.players {
		lobby.Racers = append(lobby.Racers, p.Racer)
	}
	if s.started() {
		lobby.Text = s.text
		lobby.StartsIn = time.Until(s.startAt).Milliseconds()
	}
	if !s.autoAt.IsZero() {
		lobby.AutoStartIn = time.Until(s.autoAt).Milliseconds()
	}
	json.NewEncoder(w).Encode(lobby)
}

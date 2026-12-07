// Package typing holds the rules of a typing session, independent of the terminal.
package typing

import "time"

// Session tracks progress through a target text. It assumes ASCII.
type Session struct {
	Target string
	Pos    int

	Keystrokes int // characters typed, including ones later erased
	Mistakes   int // wrong keystrokes, even if fixed afterwards

	results    []bool    // whether each position before Pos is correct
	startedAt  time.Time // set by Start
	finishedAt time.Time // set when the target is completed
}

// Start starts the timer. Call it when the user is allowed to type.
func (s *Session) Start() {
	s.startedAt = time.Now()
}

// Current returns the character expected next.
// Call it only while Full is false.
func (s *Session) Current() byte {
	return s.Target[s.Pos]
}

// Type records a key, moves forward and reports whether the key matched.
// Call it only while Full is false.
func (s *Session) Type(key byte) bool {
	ok := key == s.Current()
	s.Keystrokes++
	if !ok {
		s.Mistakes++
	}
	s.results = append(s.results, ok)
	s.Pos++

	if s.Done() {
		s.finishedAt = time.Now()
	}
	return ok
}

// Back moves one position back and reports whether it could.
func (s *Session) Back() bool {
	if s.Pos == 0 {
		return false
	}
	s.Pos--
	s.results = s.results[:s.Pos]
	return true
}

// Full reports whether every position has been typed, correctly or not.
func (s *Session) Full() bool {
	return s.Pos >= len(s.Target)
}

// Done reports whether the whole target has been typed with no mistakes left.
func (s *Session) Done() bool {
	return s.Full() && s.correct() == len(s.Target)
}

// Correct reports whether the typed character at position i is right.
// Call it only for i less than Pos.
func (s *Session) Correct(i int) bool {
	return s.results[i]
}

// Progress is how many characters are right from the start of the text, up to
// the first mistake that is still there.
func (s *Session) Progress() int {
	for i, ok := range s.results {
		if !ok {
			return i
		}
	}
	return len(s.results)
}

// correct counts the positions that currently hold the right character.
func (s *Session) correct() int {
	n := 0
	for _, ok := range s.results {
		if ok {
			n++
		}
	}
	return n
}

// Elapsed is the time from Start until completion, or until now.
func (s *Session) Elapsed() time.Duration {
	switch {
	case s.startedAt.IsZero():
		return 0
	case s.finishedAt.IsZero():
		return time.Since(s.startedAt)
	default:
		return s.finishedAt.Sub(s.startedAt)
	}
}

// WPM is words per minute, counting 5 correct characters as one word.
func (s *Session) WPM() float64 {
	minutes := s.Elapsed().Minutes()
	if minutes == 0 {
		return 0
	}

	return float64(s.correct()) / 5 / minutes
}

// Accuracy is the percentage of keystrokes that were correct.
func (s *Session) Accuracy() float64 {
	if s.Keystrokes == 0 {
		return 0
	}
	return float64(s.Keystrokes-s.Mistakes) / float64(s.Keystrokes) * 100
}

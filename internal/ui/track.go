package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Lane is one racer on the track.
type Lane struct {
	Name     string
	Position int // characters typed correctly
	WPM      int
	Time     time.Duration // zero until finished
}

const (
	trackLength = 42
	car         = "o=>"
)

// track draws one lane per racer, with each car as far along as its typing.
func track(you string, lanes []Lane, total int) view {
	places := places(lanes)
	edge := text(styleDim, strings.Repeat("=", screenWidth))

	out := edge
	for _, lane := range lanes {
		out = append(out, trackLane(lane, lane.Name == you, places[lane.Name], total)...)
	}
	return stack(out, edge)
}

func trackLane(lane Lane, isYou bool, place, total int) view {
	driven := 0
	if total > 0 {
		driven = lane.Position * (trackLength - len(car)) / total
	}
	road := strings.Repeat("-", driven) + car + strings.Repeat(" ", trackLength-len(car)-driven)

	marker := ""
	if isYou {
		marker = "YOU"
	}
	score := fmt.Sprintf("%3d WPM", lane.WPM)
	if place > 0 {
		score = fmt.Sprintf("%s %3d WPM", ordinal(place), lane.WPM)
	}

	style := styleGreen
	if isYou {
		style = styleBright
	}
	if place > 0 {
		style = styleAmber
	}
	return text(style, fmt.Sprintf("%-7s %-3s |%s| %-11s", lane.Name, marker, road, score))
}

// places numbers the finished racers, fastest first.
func places(lanes []Lane) map[string]int {
	finished := slices.DeleteFunc(slices.Clone(lanes), func(l Lane) bool { return l.Time == 0 })
	slices.SortStableFunc(finished, func(a, b Lane) int { return cmp.Compare(a.Time, b.Time) })

	out := make(map[string]int)
	for i, l := range finished {
		out[l.Name] = i + 1
	}
	return out
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "1ST"
	case 2:
		return "2ND"
	case 3:
		return "3RD"
	}
	return fmt.Sprintf("%dTH", n) // a session holds at most 8
}

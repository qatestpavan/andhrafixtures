package bcci

import (
	"fmt"
	"strings"
)

const ScorecardPath string = "scorecard/"

type Scorecard struct {
	Match MatchDetails `json:"match"`
	Teams []Team       `json:"team"`
}

func (s *Scorecard) String() string {
	var scoreString strings.Builder
	scoreString.Grow(2048)
	fmt.Fprintf(&scoreString, "Scorecard:\n%s\n%s\n", &s.Match, &s.Teams)

	return scoreString.String()
}

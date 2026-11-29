package bcci

import (
	"fmt"
	"strings"
)

type Team struct {
	Name          string   `json:"name"`
	TeamID        string   `json:"team_id"`
	TeamLogoURL   string   `json:""`
	TeamGID       string   `json:""`
	Abbrevaiation string   `json:"abbreviation"`
	Players       []Player `json:"player"`
}

func (t *Team) String() string {
	var teamString strings.Builder
	teamString.Grow(1024)
	fmt.Fprintf(&teamString, "%s \n ", t.Name)
	for _, j := range t.Players {
		fmt.Fprintf(&teamString, "%s\n", j)
	}
	return teamString.String()
}

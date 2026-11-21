package bcci

import (
	"fmt"
	"strings"
)

type MatchDetails struct {
	CompetetionName     string `json:"alt_comp_name"`
	CompetetionGID      string `json:"comp_gid"`
	CountryName         string `json:"country_name"`
	CountryID           string `json:"country_id"`
	CompetetionNameReal string `json:"comp_name"`
	GroundName          string `json:"ground_name"`
	StartDate           string `json:"start_date"`
	StartTime           string `json:"start_time_local"`
	EndDate             string `json:"end_date"`
	TeamA               string `json:"team1_name"`
	TeamB               string `json:"team2_name"`
	City                string `json:"ground_city"`
	RealTournamentName  string `json:"parent_comp_name"`
	MatchID             int    `json:"match_id,string"`
	CompetetionID       int    `json:"alt_comp_id,string"`
	AwayTeamID          int    `json:"away_team_id,string"`
	BattingFirstTeam    int    `json:"batting_first_team_id,string"`
	CompetetionRealID   int    `json:"comp_id,string"`
	GroundID            int    `json:"ground_id,string"`
}

type PlayerStats struct {
	BallsFaced    string `json:"balls_faced"`
	PlayerID      string `json:"player_id"`
	Batted        string `json:"batted"`
	DismissalName string `json:"dismissal_name"`
	Fours         string `json:"fours"`
	Sixes         string `json:"sixes"`
	Runs          string `json:"runs"`
}

type BattingStats struct {
}

type BowlingStats struct {
}

type InningStats struct {
	BallsBownled string        `json:"balls_bowled"`
	BallsLimits  string        `json:"ball_limit"`
	BallsLeft    string        `json:"balls_remaining"`
	Batting      []PlayerStats `json:"batting"`
	Runs         string        `json:"runs"`
	Wickets      string        `json:"wickets"`
}

type InningsDetails struct {
	Innings []InningStats `json:"innings"`
}

type Result struct {
	Match   MatchDetails  `json:"match"`
	Innings []InningStats `json:"innings"`
}

func (i *InningStats) String() string {
	var inn strings.Builder
	inn.Grow(2048)

	fmt.Fprintf(&inn, "%s : %s \t %s : %s \t %s : %s \t\n", "BallsBowled", i.BallsBownled, "Runs", i.Runs, "Wickets", i.Wickets)

	inn.WriteString("┌──────────────────┬──────────────────┬─────────────┬─────────────┬──────────┐\n")

	fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
		"Player ID", "Balls Faced", "Fours", "Sixes", "Runs")

	for _, j := range i.Batting {
		inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

		fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", j.PlayerID, j.BallsFaced, j.Fours, j.Sixes, j.Runs)
	}
	inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")

	return inn.String()
}

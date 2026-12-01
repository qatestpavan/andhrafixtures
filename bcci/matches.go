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

type PlayerBatStats struct {
	BallsFaced    string `json:"balls_faced"`
	PlayerID      string `json:"player_id"`
	Batted        string `json:"batted"`
	DismissalName string `json:"dismissal_name"`
	Fours         string `json:"fours"`
	Sixes         string `json:"sixes"`
	Runs          string `json:"runs"`
	StrikeRate    string `json:"strike_rate"`
}

type PlayerBowlStats struct {
	BallsBowled string `json:"balls"`
	PlayerID    string `json:"player_id"`
	Economy     string `json:"bowling_economy_rate"`
	Overs       string `json:"overs"`
	Wickets     string `json:"wickets"`
	Sixes       string `json:"sixes"`
	Runs        string `json:"conceded"`
	Dots        string `json:"dots"`
	Wides       string `json:"wides"`
	Noballs     string `json:"noballs"`
	Maidens     string `json:"maidens"`
}

type BattingStats struct {
}

type BowlingStats struct {
}

type InningStats struct {
	BallsBownled string            `json:"balls_bowled"`
	BallsLimits  string            `json:"ball_limit"`
	BallsLeft    string            `json:"balls_remaining"`
	Batting      []PlayerBatStats  `json:"batting"`
	Bowling      []PlayerBowlStats `json:"bowling"`
	Runs         string            `json:"runs"`
	Wickets      string            `json:"wickets"`
}

type InningsDetails struct {
	Innings []InningStats `json:"innings"`
}

type Result struct {
	Match   MatchDetails  `json:"match"`
	Innings []InningStats `json:"innings"`
	Teams   []Team        `json:"team"`
}

func (i *InningStats) String() string {
	var inn strings.Builder
	//var teams map[string]string
	inn.Grow(2048)

	fmt.Fprintf(&inn, "%s : %s \t %s : %s \t %s : %s \t\n", "BallsBowled", i.BallsBownled, "Runs", i.Runs, "Wickets", i.Wickets)

	inn.WriteString("┌──────────────────┬──────────────────┬─────────────┬─────────────┬──────────┐\n")

	fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
		"PlayerName", "Balls Faced", "Fours", "Sixes", "Runs")

	for _, j := range i.Batting {
		inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

		fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", j.PlayerID, j.BallsFaced, j.Fours, j.Sixes, j.Runs)
	}
	inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")

	return inn.String()
}

func (s *Result) String() string {
	//var i = &s.Innings[0]
	p := make(map[string]string)
	var inn strings.Builder
	//var teams map[string]string

	for _, player := range s.Teams[0].Players {
		p[player.PlayerID] = player.MatchName
	}

	for _, player := range s.Teams[1].Players {
		p[player.PlayerID] = player.MatchName
	}

	inn.Grow(2048)

	for k, i := range s.Innings {

		fmt.Fprintf(&inn, "Team: %s\t%s : %s\t%s : %s\t%s : %s\t\n", s.Teams[k%2].Name, "BallsBowled", i.BallsBownled, "Runs", i.Runs, "Wickets", i.Wickets)
		inn.WriteString("Batting:\n")
		inn.WriteString("┌──────────────────┬──────────────────┬─────────────┬─────────────┬──────────┐\n")

		fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
			"PlayerName", "Balls Faced", "Fours", "Sixes", "Runs")

		for _, j := range i.Batting {
			inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

			fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", p[j.PlayerID], j.BallsFaced, j.Fours, j.Sixes, j.Runs)
		}
		inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")
		inn.WriteString("Bowling\n")
		inn.WriteString("┌──────────────────┬──────────────────┬─────────────┬─────────────┬──────────┐\n")

		fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
			"PlayerName", "Balls Bowled", "Overs", "Wickets", "Economy")

		for _, j := range i.Bowling {
			inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

			fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", p[j.PlayerID], j.BallsBowled, j.Overs, j.Wickets, j.Economy)
		}
		inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")
	}
	//fmt.Printf("The values are :\n------------------\n%#v\n",p)
	return inn.String()

}

/*
func (r *Result) ToRecords() [][]string {
	var BattingHeaders []string = []string{"PlayerName", "Balls Faced", "Fours", "Sixes", "Runs"}
	var BowlingHeaders []string = []string{"PlayerName", "Balls Bowled", "Overs", "Wickets", "Economy"}
	var TeamBanner []string = []string{"Team","BallsBowled","Runs","Wickets"}
	p := make(map[string]string)
	var records [][]string
	var inn strings.Builder
	//var teams map[string]string

	for _, player := range r.Teams[0].Players {
		p[player.PlayerID] = player.MatchName
	}

	for _, player := range r.Teams[1].Players {
		p[player.PlayerID] = player.MatchName
	}

	for k, i := range r.Innings {
		var record []string
		record = append(record, r.Teams[k%2].Name)
		records = append(records,record)
		records = append(records,TeamBanner)
		record =

		fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
			"PlayerName", "Balls Faced", "Fours", "Sixes", "Runs")

		for _, j := range i.Batting {
			inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

			fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", p[j.PlayerID], j.BallsFaced, j.Fours, j.Sixes, j.Runs)
		}
		inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")
		inn.WriteString("Bowling\n")
		inn.WriteString("┌──────────────────┬──────────────────┬─────────────┬─────────────┬──────────┐\n")

		fmt.Fprintf(&inn, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-13.13s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
			"PlayerName", "Balls Bowled", "Overs", "Wickets", "Economy")

		for _, j := range i.Bowling {
			inn.WriteString("├──────────────────┼──────────────────┼─────────────┼─────────────┼──────────┤\n")

			fmt.Fprintf(&inn, "│%-18.18s│%-18.18s│%-13.13s│%-13.13s│%-10.10s│\n", p[j.PlayerID], j.BallsBowled, j.Overs, j.Wickets, j.Economy)
		}
		inn.WriteString("└──────────────────┴──────────────────┴─────────────┴─────────────┴──────────┘\n")
	}
	//fmt.Printf("The values are :\n------------------\n%#v\n",p)
	return records

}
*/

func (s *Result) ToRecords() [][]string {
	p := make(map[string]string)

	for _, player := range s.Teams[0].Players {
		p[player.PlayerID] = player.MatchName
	}
	for _, player := range s.Teams[1].Players {
		p[player.PlayerID] = player.MatchName
	}

	var records [][]string

	for _, i := range s.Innings {
		//records = append(records, []string {string(k)+" innings"})
		records = append(records, []string{})

		records = append(records, []string{
			"BallsBowled",
			"Runs",
			"Wickets",
		})

		records = append(records, []string{
			i.BallsBownled,
			i.Runs,
			i.Wickets,
		})

		records = append(records, []string{})

		// Batting section & header
		records = append(records, []string{"Batting"})

		records = append(records, []string{})

		records = append(records, []string{
			"PlayerName", "Runs", "Balls Faced", "Fours", "Sixes", "Strike Rate",
		})

		for _, j := range i.Batting {
			records = append(records, []string{
				p[j.PlayerID],
				j.Runs,
				j.BallsFaced,
				j.Fours,
				j.Sixes,
				j.StrikeRate,
			})
		}

		records = append(records, []string{})

		// Bowling section & header
		records = append(records, []string{"Bowling"})

		records = append(records, []string{})

		records = append(records, []string{
			"PlayerName", "Overs", "Maidens", "Runs Conceded", "Wickets", "Economy", "Balls Bowled", "Wides", "Noballs",
		})

		for _, j := range i.Bowling {
			records = append(records, []string{
				p[j.PlayerID],
				j.Overs,
				j.Maidens,
				j.Runs,
				j.Wickets,
				j.Economy,
				j.BallsBowled,
				j.Wides,
				j.Noballs,
			})
		}

		records = append(records, []string{})
		records = append(records, []string{})
		records = append(records, []string{})

	}

	return records
}

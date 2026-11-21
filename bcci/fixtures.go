//package bcciapi

package bcci

import (
	"fmt"
	"regexp"
	"strings"
)

const BaseURL = "https://stats.bcci.tv/"
const BaseFixtureURL = "https://stats.bcci.tv/match/fixtures/"

var AndhraTeams []string = []string{"2164", "2989", "3638", "3680", "3697", "3708", "3940", "4003"}

var CSVBanner []string = []string{"Competetion Name", "Team A", "Team B", "Start Date",
	"Start Time", "Venu", "City", "Country", "Tournment",
}

const regex_str string = "Andhra"

// Struct to hold the fixture data
/*
type Fixture struct {
	CompetetionName    string `json:"alt_comp_name"`
	TeamA              string `json:"team1_name"`
	TeamB              string `json:"team2_name"`
	Venu               string `json:"ground_name"`
	City               string `json:"ground_city"`
	Country            string `json:"country_name"`
	TournamentName     string `json:"comp_name"`
	RealTournamentName string `json:"parent_comp_name"`
	StartDate          string `json:"start_date"`
	StartTime          string `json:"start_time_local"`
	EndDate            string `json:"end_date"`
}
*/
type Fixture struct {
	MatchDetails
}

func (f *Fixture) ToRecords() []string {
	//Function generates a slice of strings for CSV serialization
	var record []string
	/*
		if matched, err := regexp.MatchString(regex_str, f.TeamB); err == nil && matched {
			f.TeamA, f.TeamB = f.TeamB, f.TeamA
		} else if err != nil {
			panic(err)
		}
	*/
	record = []string{
		f.CompetetionName, f.TeamA, f.TeamB, f.StartDate, f.StartTime,
		f.GroundName, f.City, f.CountryName, f.CompetetionNameReal,
	}

	return record
}

// Structure to hold the Page results stats
type Page struct {
	PageSize   int `json:"page_size"`
	TotalCount int `json:"total_rows"`
}

// Struct to hold serialize and deserialize the API response
type FixtureResponse struct {
	Fixtures []Fixture `json:"match"`
	PageData Page      `json:"page"`
}

func (fr *FixtureResponse) String() string {
	//Function to print the Response data in a table format on terminal
	var table strings.Builder

	table.Grow(16272)
	table.WriteString("┌──────────────────┬──────────────────┬───────────────────────────┬──────────┐\n")

	fmt.Fprintf(&table, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-27.27s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
		"TeamA", "TeamB", "Competetion Name", "Start Date")

	for _, u := range fr.Fixtures {
		if matched, err := regexp.MatchString(regex_str, u.TeamB); err == nil && matched {
			u.TeamA, u.TeamB = u.TeamB, u.TeamA
		} else if err != nil {
			panic(err)
		}
		table.WriteString("├──────────────────┼──────────────────┼───────────────────────────┼──────────┤\n")
		fmt.Fprintf(&table, "│%-18.18s│%-18.18s│%-27.27s│%-10.10s│\n", u.TeamA, u.TeamB, u.CompetetionNameReal, u.StartDate)

	}
	table.WriteString("└──────────────────┴──────────────────┴───────────────────────────┴──────────┘\n")

	//fmt.Printf("%#v\n", fr.PageData)
	return table.String()
}

// To-Do: Generates an email report HTML string from the API response
func (fr *FixtureResponse) ToEmail() string {
	return ""
}

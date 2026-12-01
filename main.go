package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"andhrafixtures/bcci"
)

//const test_url string = "https://stats.bcci.tv/match/fixtures/?min_start_date=2026-01-01&page=1&size=20&team_id=3708&team_id=3638&team_id=2989"
//const test_url string = "https://stats.bcci.tv/match/fixtures/?team_id=2164&team_id=2989&team_id=3638&team_id=3680&team_id=3697&team_id=3708&team_id=3940&team_id=4003"
//const test_url string = "https://stats.bcci.tv/match/fixtures/?page=1&size=10&team_id=2164&team_id=2989&team_id=3638&team_id=3680&team_id=3697&team_id=3708&team_id=3940&team_id=4003"
//const test_url string = "https://stats.bcci.tv/match/fixtures/"
//const url string = "https://stats.bcci.tv/match/fixtures/"

var nowArg bool
var teamsAndhra bool
var teamArgs string
var dateArg string
var outputName string
var resultArg string

func main() {
	var d bcci.FixtureResponse
	var date []string
	var teams []string = []string{}

	flag.BoolVar(&nowArg, "n", false, "eg: -n : Now, Gets data for today ")
	flag.BoolVar(&teamsAndhra, "a", true, "eg: -a: andhraTeams, Get Andhra Teams schedule")
	flag.StringVar(&teamArgs, "t", "", "eg: -t: comma seperated team ids list, Get the data fixtures for the data list")
	flag.StringVar(&dateArg, "d", "", "eg: -d 2026-11-23: gets the fixture data for the given date , use same format as example")
	flag.StringVar(&outputName, "o", "andhrafixtures.csv", "eg: -o file.csv,  on -o you can override the file name")
	flag.StringVar(&resultArg, "r", "", "Match_Id for getting the match results")
	flag.Parse()

	if nowArg {
		var t time.Time = time.Now()
		date = []string{t.Format("2006-01-02")}
	}

	if teamsAndhra {
		teams = bcci.AndhraTeams
	}

	if teamArgs != "" {
		teamArgs = strings.Trim(teamArgs, ",")
		teams = strings.Split(teamArgs, ",")
	}

	dateArg = strings.Trim(dateArg, " ")
	if dateArg != "" {
		date = strings.Split(dateArg, ",")
	}

	if resultArg != "" {
		GetResults(resultArg)
		return
	}

	//	var test_url string = URLBuilder(bcci.BaseFixtureURL, date, teams)
	var testURL string = URLbuilder(bcci.BaseFixtureURL, "date", date)
	//fmt.Printf("%s\n", test_url)

	testURL = URLbuilder(testURL, "team_id", teams)
	//fmt.Printf("%s\n", test_url)

	response, err := http.Get(testURL)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	json.NewDecoder(response.Body).Decode(&d)

	file, err := os.Create(outputName)
	if err != nil {
		panic(err)
	}

	writer := csv.NewWriter(file)
	//writer := csv.NewWriter(os.Stdout) //To test the data written to file
	defer writer.Flush()
	writer.Write(bcci.CSVBanner)
	for _, u := range d.Fixtures {
		err := writer.Write(u.ToRecords())
		if err != nil {
			panic(err)
		}
	}

	//fmt.Printf("%s\n %d\n", &d, len(d.String()))
	fmt.Printf("%s\n", &d)
}

func main1() {
	var d bcci.FixtureResponse
	var date []string
	var dateMap map[string]bool = make(map[string]bool)
	var teams []string = []string{}

	flag.BoolVar(&nowArg, "n", false, "eg: -n : Now, Gets data for today ")
	flag.BoolVar(&teamsAndhra, "a", true, "eg: -a: andhraTeams, Get Andhra Teams schedule")
	flag.StringVar(&teamArgs, "t", "", "eg: -t: comma seperated team ids list, Get the data fixtures for the data list")
	flag.StringVar(&dateArg, "d", "", "eg: -d 2026-11-23: gets the fixture data for the given date , use same format as example")
	flag.StringVar(&outputName, "o", "andhrafixtures.csv", "eg: -o file.csv,  on -o you can override the file name")
	flag.Parse()

	if nowArg {
		var t time.Time = time.Now()
		date = []string{t.Format("2006-01-02")}
	}

	if teamsAndhra {
		teams = bcci.AndhraTeams
	}

	if teamArgs != "" {
		teamArgs = strings.Trim(teamArgs, ",")
		teams = strings.Split(teamArgs, ",")
	}

	if dateArg != "" {
		dateArg = strings.Trim(dateArg, " ")
		date = strings.Split(dateArg, ",")
	}

	for _, u := range date {
		dateMap[u] = true
	}
	//	var test_url string = URLBuilder(bcci.BaseFixtureURL, date, teams)

	//var testURL string = URLbuilder(bcci.BaseFixtureURL, "date", date)
	//fmt.Printf("%s\n", test_url)

	var testURL string = URLbuilder(bcci.BaseFixtureURL, "team_id", teams)
	//fmt.Printf("%s\n", test_url)

	response, err := http.Get(testURL)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	json.NewDecoder(response.Body).Decode(&d)

	file, err := os.Create(outputName)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	//writer := csv.NewWriter(os.Stdout) //To test the data written to file
	defer writer.Flush()
	writer.Write(bcci.CSVBanner)

	for _, u := range d.Fixtures {
		err := writer.Write(u.ToRecords())
		if err != nil {
			panic(err)
		}
	}

	//fmt.Printf("%s\n %d\n", &d, len(d.String()))
	fmt.Printf("%s\n", &d)

	for _, u := range d.Fixtures {
		if _, ok := dateMap[u.StartDate]; ok {
			fmt.Printf("%s\n", u.CompetetionName)
		}
	}
}

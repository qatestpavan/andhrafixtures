package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"andhrafixtures/bcci"
)

func URLBuilder(base_url string, date string, team_id []string) string {
	//Builds URL based on the given date string and team_id list for querying
	//Gets the raw_url and extracts the queries, adds the arguments
	//to the queries and return the reconstruted URL back
	u, err := url.Parse(base_url)

	if err != nil {
		panic(err)
	}

	queries := u.Query()

	if len(date) != 0 {
		queries.Add("date", date)
	}
	if len(team_id) != 0 {
		for _, j := range team_id {
			queries.Add("team_id", j)
		}
	}

	u.RawQuery = queries.Encode()

	return u.String()
}

func URLbuilder(baseURL string, querystring string, query []string) string {

	u, err := url.Parse(baseURL)

	if err != nil {
		panic(err)
	}

	queries := u.Query()

	if len(query) != 0 {
		for _, u := range query {
			queries.Add(querystring, u)
		}
	}

	u.RawQuery = queries.Encode()

	return u.String()
}

func ScorecardURL(matchid string) string {
	var scorecardURL strings.Builder

	scorecardURL.WriteString("https://stats.bcci.tv/match/")
	scorecardURL.WriteString(matchid)
	scorecardURL.WriteString("/scorecard")

	return scorecardURL.String()
}

func GetResults(matchid string) {
	var r bcci.Result

	//h, err := http.Get("https://stats.bcci.tv/match/237203/scorecard")
	//h, err := http.Get("https://stats.bcci.tv/match/240586/scorecard")
	//h, err := http.Get("https://stats.bcci.tv/match/241706/scorecard")
	var url string = ScorecardURL(matchid)
	h, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer h.Body.Close()
	json.NewDecoder(h.Body).Decode(&r)
	fmt.Printf("%s\n", &r)

	file, err := os.Create(matchid + ".csv")
	if err != nil {
		panic(err)
	}

	writer := csv.NewWriter(file)
	//writer := csv.NewWriter(os.Stdout) //To test the data written to file
	defer writer.Flush()

	err = writer.WriteAll(r.ToRecords())
	if err != nil {
		panic(err)
	}
}

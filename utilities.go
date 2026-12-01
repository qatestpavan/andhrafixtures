package main

import (
	"net/url"
	"strings"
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

	return ScorecardURL.String()
}
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"andhrafixtures/bcci"
)

func maina() {
	var s bcci.Scorecard
	data, err := http.Get("https://stats.bcci.tv/match/246052/scorecard")
	if err != nil {
		panic(err)
	}
	defer data.Body.Close()
	json.NewDecoder(data.Body).Decode(&s)

	//fmt.Printf("%#v\n", s)
	file, err := os.Create("test.json")
	if err != nil {
		panic(err)
	}
	json.NewEncoder(file).Encode(&s)
	fmt.Printf("%s\n", &s)
}

func mainb() {
	var r bcci.Result

	//h, err := http.Get("https://stats.bcci.tv/match/237203/scorecard")
	//h, err := http.Get("https://stats.bcci.tv/match/240586/scorecard")
	//h, err := http.Get("https://stats.bcci.tv/match/241706/scorecard")
	h, err := http.Get("https://stats.bcci.tv/match/240612/scorecard")
	if err != nil {
		panic(err)
	}
	defer h.Body.Close()
	json.NewDecoder(h.Body).Decode(&r)
	fmt.Printf("%s\n", &r)

	file, err := os.Create("test.csv")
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

	//fmt.Printf("%#v\n", r)

	//fmt.Printf("%s\n", &r.Innings[1])

}

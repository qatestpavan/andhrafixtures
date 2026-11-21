package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"andhrafixtures/bcci"
)

func testmain() {
	var s bcci.Scorecard
	data, err := http.Get("https://stats.bcci.tv/match/246052/scorecard")
	if err != nil {
		panic(err)
	}
	defer data.Body.Close()
	json.NewDecoder(data.Body).Decode(&s)

	fmt.Printf("%#v\n", s)
	file, err := os.Create("test.json")
	if err != nil {
		panic(err)
	}
	json.NewEncoder(file).Encode(&s)
}

func main() {
	var r bcci.Result

	h, err := http.Get("https://stats.bcci.tv/match/241635/scorecard")
	if err != nil {
		panic(err)
	}
	defer h.Body.Close()

	json.NewDecoder(h.Body).Decode(&r)
	//fmt.Printf("%#v\n", r)
	fmt.Printf("%s\n", &r.Innings[0])
	fmt.Printf("%s\n", &r.Innings[1])

}

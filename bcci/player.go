package bcci

import (
	"fmt"
	"strings"
)

type Player struct {
	Name         string `json:"name"`
	MatchName    string `json:"known_as"`
	ShortName    string `json:"short_name"`
	Role         string `json:""`
	Gender       string `json:"sex"`
	Grade        string `json:""`
	Style        string `json:""`
	Status       string `json:""`
	ID           string `json:""`
	PlayerID     string `json:"player_id"`
	PlayerGID    string `json:""`
	ImageURL     string `json:""`
	CountryID    string `json:""`
	BattingType  string `json:""`
	BattingHand  string `json:"batting_hand"`
	BowlingType  string `json:"bowling_type"`
	BowlingHand  string `json:"bowling_hand"`
	BownlingDesc string `json:"bowling_desc	"`
	IsCaptian    bool   `json:"is_captain"`
	IsKeeper     bool   `json:"is_keeper"`
}

func (p *Player) String() string {
	var playerTable strings.Builder
	playerTable.Grow(2048)

	playerTable.WriteString("┌──────────────────┬──────────────────┬───────────────────────────┬──────────┐\n")

	fmt.Fprintf(&playerTable, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-27.27s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
		"Name", "Gender", "BattingType", "BattingHand")

	//playerTable.WriteString("├──────────────────┼──────────────────┼───────────────────────────┼──────────┤\n")
	fmt.Fprintf(&playerTable, "│%-18.18s│%-18.18s│%-27.27s│%-10.10s│\n", p.Name, p.Gender, p.BattingType, p.BattingHand)

	playerTable.WriteString("└──────────────────┴──────────────────┴───────────────────────────┴──────────┘\n")

	//fmt.Printf("%#v\n", fr.PageData)
	return playerTable.String()
}

/*
	func (p *Player) String() string {
		var playerTable strings.Builder
		playerTable.Grow(2048)

		playerTable.WriteString("┌──────────────────┬──────────────────┬───────────────────────────┬──────────┐\n")

		fmt.Fprintf(&playerTable, "│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-18.18s\033[0m│\033[38;5;45m%-27.27s\033[0m│\033[38;5;45m%-10.10s\033[0m│\n",
			"Name", "Gender", "BattingType", "BattingHand")

		//playerTable.WriteString("├──────────────────┼──────────────────┼───────────────────────────┼──────────┤\n")
		fmt.Fprintf(&playerTable, "│%-18.18s│%-18.18s│%-27.27s│%-10.10s│\n", p.Name, p.Gender, p.BattingType, p.BattingHand)

		playerTable.WriteString("└──────────────────┴──────────────────┴───────────────────────────┴──────────┘\n")

		//fmt.Printf("%#v\n", fr.PageData)
		return playerTable.String()
	}
*/
type PlayerStats1 struct {
	PlayerID        int
	BowlerPlayerID  int
	BattingPosition int
	DismisalID      int
	BallsFaced      int
	DotsFaced       int
	IsOut           int
	Batted          int
	Runs            int
	Sixes           int
	Fours           int
	StrikeRate      float32
	DismisalName    string
}

type MatchPlayer struct {
	Player
}

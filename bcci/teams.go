package bcci

type Team struct {
	Name          string
	TeamID        string
	TeamLogoURL   string
	TeamGID       string
	Abbrevaiation string
	Players       []Player
}

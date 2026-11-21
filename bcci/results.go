package bcci

const ScorecardPath string = "scorecard/"

type Scorecard struct {
	Match MatchDetails `json:"match"`
}

func (s *Scorecard) String() string {

	return ""
}

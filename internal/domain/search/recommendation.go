package search

import (
	"sort"
	"strings"
)

type Candidate struct {
	BandID       string
	Genres       []string
	Reputation   int
	DistanceTier int
	Available    bool
	EquipmentFit int
}
type Result struct {
	BandID  string
	Score   int
	Reasons []string
}

func Recommend(style string, candidates []Candidate) []Result {
	out := make([]Result, 0, len(candidates))
	for _, c := range candidates {
		if !c.Available {
			continue
		}
		score := c.Reputation/5 + c.EquipmentFit*4 - c.DistanceTier*3
		reasons := []string{"档期可用"}
		for _, genre := range c.Genres {
			if strings.EqualFold(genre, style) {
				score += 25
				reasons = append(reasons, "风格匹配")
				break
			}
		}
		if c.Reputation >= 80 {
			reasons = append(reasons, "履约信誉高")
		}
		out = append(out, Result{BandID: c.BandID, Score: score, Reasons: reasons})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].BandID < out[j].BandID
		}
		return out[i].Score > out[j].Score
	})
	return out
}

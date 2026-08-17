package compactscore
type Candidate struct { Name string; Score int }
func Pick(cands []Candidate) Candidate {
	best := cands[0]
	for _, c := range cands[1:] {
		if c.Score > best.Score { best = c }
	}
	return best
}

package compactscore_test
import ("testing"; "github.com/LYH2263/go-compact-score/internal/compactscore")
func TestPickMaxScore(t *testing.T) {
	cands := []compactscore.Candidate{{"a", 1}, {"b", 5}, {"c", 3}}
	got := compactscore.Pick(cands)
	if got.Name != "b" { t.Fatalf("picked=%s", got.Name) }
}

package highscores

import "slices"

type HighScores struct {
	scores []int
	sorted []int
}

// NewHighScores returns a new HighScores object.
func NewHighScores(scores []int) *HighScores {
	sorted := slices.Clone(scores)
	slices.Sort(sorted)
	slices.Reverse(sorted)

	return &HighScores{
		scores: scores,
		sorted: sorted,
	}
}

// Scores returns all the scores.
func (s *HighScores) Scores() []int {
	return s.scores
}

// Latest returns the latest (last) score.
func (s *HighScores) Latest() int {
	return s.scores[len(s.scores)-1]
}

// PersonalBest returns the best (highest) score.
func (s *HighScores) PersonalBest() int {
	return s.sorted[0]
}

// TopThree returns the top three scores.
func (s *HighScores) TopThree() []int {
	scoresCount := 3
	if max := len(s.sorted); max < 3 {
		scoresCount = max
	}

	return s.sorted[:scoresCount]
}
